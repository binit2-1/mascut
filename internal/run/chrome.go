package run

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Chrome is a headless Chrome driven over the DevTools protocol. It knows
// just enough of the protocol to load a page, run JavaScript and take
// screenshots, which is all the export needs.
type Chrome struct {
	cmd  *exec.Cmd
	dir  string
	lock *os.File // see inUse
	conn *websocket.Conn
	end  sync.Once
	mu   sync.Mutex
	next int
}

// FindChrome returns the browser to use: $MASCUT_CHROME, or the first
// Chrome, Chromium or Edge on this computer.
func FindChrome() (string, error) {
	if p := os.Getenv("MASCUT_CHROME"); p != "" {
		return p, nil
	}
	snap := false
	for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome", "microsoft-edge", "microsoft-edge-stable"} {
		if p, err := exec.LookPath(n); err == nil {
			if !isSnap(p) {
				return p, nil
			}
			snap = true
		}
	}
	for _, p := range windowsBrowsers() {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	if snap {
		return "", errors.New("Ubuntu's Chromium is a snap and may not read Mascut's files: install Google Chrome from https://www.google.com/chrome, or set MASCUT_CHROME")
	}
	return "", errors.New("Chrome or Chromium not found: install Google Chrome from https://www.google.com/chrome, or set MASCUT_CHROME")
}

// isSnap recognises a browser that is locked into its own folders.
func isSnap(p string) bool {
	if real, err := filepath.EvalSymlinks(p); err == nil && (strings.HasPrefix(p, "/snap/") || filepath.Base(real) == "snap") {
		return true
	}
	st, err := os.Stat(p) // Ubuntu's /usr/bin/chromium-browser is a script that starts the snap
	if err != nil || st.Size() > 16<<10 {
		return false
	}
	b, _ := os.ReadFile(p)
	return bytes.Contains(b, []byte("/snap/bin/"))
}

// windowsBrowsers lists where Windows keeps them: they are not on PATH there.
// Edge is part of Windows, so there is always one.
func windowsBrowsers() (files []string) {
	if runtime.GOOS != "windows" {
		return nil
	}
	for _, app := range []string{`Google\Chrome\Application\chrome.exe`, `Microsoft\Edge\Application\msedge.exe`} {
		for _, base := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
			if d := os.Getenv(base); d != "" {
				files = append(files, filepath.Join(d, app))
			}
		}
	}
	return files
}

var devtoolsRe = regexp.MustCompile(`DevTools listening on (ws://[^\s]+)`)

// StartChrome launches a headless browser with a w×h viewport.
func StartChrome(w, h int) (*Chrome, error) {
	return StartChromeContext(context.Background(), w, h)
}

func StartChromeContext(ctx context.Context, w, h int) (*Chrome, error) {
	bin, err := FindChrome()
	if err != nil {
		return nil, err
	}
	closeLeftovers()
	dir, lock, err := chromeDir()
	if err != nil {
		return nil, err
	}
	c := &Chrome{dir: dir, lock: lock}
	cmd := proc.CommandContext(ctx, bin,
		"--headless=new", "--remote-debugging-port=0", "--password-store=basic", // basic: never ask for the desktop wallet
		"--user-data-dir="+dir,
		"--no-first-run", "--no-default-browser-check", "--hide-scrollbars", "--mute-audio",
		"--autoplay-policy=no-user-gesture-required", "--force-device-scale-factor=1",
		"--disable-background-timer-throttling", "--disable-renderer-backgrounding",
		"--disable-backgrounding-occluded-windows", "--disable-extensions",
		fmt.Sprintf("--window-size=%d,%d", w, h), "about:blank")
	proc.Family(cmd) // so Close can end all of it
	stderr, err := cmd.StderrPipe()
	if err != nil {
		c.Close()
		return nil, err
	}
	if Verbose {
		fmt.Fprintln(os.Stderr, "$", cmd.String())
	}
	if err := cmd.Start(); err != nil {
		c.Close()
		return nil, err
	}
	c.cmd = cmd
	wsURL, ended := make(chan string, 1), make(chan string, 1)
	go func() {
		said := ""
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			if m := devtoolsRe.FindStringSubmatch(sc.Text()); m != nil {
				wsURL <- m[1]
			}
			if line := strings.TrimSpace(sc.Text()); line != "" {
				said = line
			}
		}
		ended <- said
	}()
	var browserURL string
	select {
	case browserURL = <-wsURL:
	case <-ctx.Done():
		c.Close()
		return nil, ctx.Err()
	case said := <-ended:
		c.Close()
		if strings.Contains(said, "no-sandbox") && os.Getuid() == 0 {
			return nil, errors.New("Chrome does not run as root. Run Mascut as a normal user")
		}
		return nil, fmt.Errorf("Chrome ended at once: %s", said)
	case <-time.After(20 * time.Second):
		c.Close()
		return nil, fmt.Errorf("chrome did not start within 20 s")
	}
	pageURL, err := firstPage(ctx, browserURL)
	if err != nil {
		c.Close()
		return nil, err
	}
	c.conn, _, err = websocket.DefaultDialer.DialContext(ctx, pageURL, nil)
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("connect to chrome: %w", err)
	}
	c.conn.SetReadLimit(256 << 20) // screenshots of 4K frames are large
	if err := c.Call("Emulation.setDeviceMetricsOverride", map[string]any{
		"width": w, "height": h, "deviceScaleFactor": 1, "mobile": false,
	}, nil); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// firstPage finds the page target's websocket URL from the browser's
// /json/list endpoint.
func firstPage(ctx context.Context, browserURL string) (string, error) {
	host := strings.TrimPrefix(browserURL, "ws://")
	host = host[:strings.Index(host, "/")]
	for range 50 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+host+"/json/list", nil)
		if err != nil {
			return "", err
		}
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			var targets []struct {
				Type, WebSocketDebuggerURL string
			}
			err = json.NewDecoder(resp.Body).Decode(&targets)
			resp.Body.Close()
			for _, t := range targets {
				if err == nil && t.Type == "page" {
					return t.WebSocketDebuggerURL, nil
				}
			}
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return "", fmt.Errorf("chrome has no page target")
}

// ErrLost means that Chrome is gone or no longer listens, for example after the
// computer slept. A new one can do the work again.
var ErrLost = errors.New("the connection to Chrome was lost")

// Call sends one DevTools command and waits for its reply, decoding the
// result into out (if not nil). Events that arrive meanwhile are ignored.
func (c *Chrome) Call(method string, params any, out any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.next++
	id := c.next
	if err := c.conn.WriteJSON(map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return fmt.Errorf("%s: %w: %w", method, ErrLost, err)
	}
	for {
		var msg struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := c.conn.ReadJSON(&msg); err != nil {
			return fmt.Errorf("%s: %w: %w", method, ErrLost, err)
		}
		if msg.ID != id {
			continue
		}
		if msg.Error != nil {
			return fmt.Errorf("%s: %s", method, msg.Error.Message)
		}
		if out != nil {
			return json.Unmarshal(msg.Result, out)
		}
		return nil
	}
}

// Eval runs a JavaScript expression, awaiting it if it is a promise, and
// returns its JSON value.
func (c *Chrome) Eval(expr string) (json.RawMessage, error) {
	var res struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text      string `json:"text"`
			Exception *struct {
				Description string `json:"description"`
			} `json:"exception"`
		} `json:"exceptionDetails"`
	}
	if err := c.Call("Runtime.evaluate", map[string]any{
		"expression": expr, "awaitPromise": true, "returnByValue": true,
	}, &res); err != nil {
		return nil, err
	}
	if e := res.ExceptionDetails; e != nil {
		msg := e.Text
		if e.Exception != nil {
			msg = e.Exception.Description
		}
		return nil, fmt.Errorf("page script: %s", msg)
	}
	return res.Result.Value, nil
}

// Navigate loads url.
func (c *Chrome) Navigate(url string) error {
	return c.Call("Page.navigate", map[string]any{"url": url}, nil)
}

// Screenshot writes the current viewport as a JPEG to w.
func (c *Chrome) Screenshot(w io.Writer, quality int) error {
	var res struct {
		Data string `json:"data"`
	}
	if err := c.Call("Page.captureScreenshot", map[string]any{
		"format": "jpeg", "quality": quality, "fromSurface": true,
	}, &res); err != nil {
		return err
	}
	data, err := base64.StdEncoding.DecodeString(res.Data)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// Rect is a page area in CSS pixels.
type Rect struct{ X, Y, W, H float64 }

// ScreenshotPNG writes the viewport, or just clip when it is set, as a PNG.
func (c *Chrome) ScreenshotPNG(w io.Writer, clip *Rect) error {
	params := map[string]any{"format": "png", "fromSurface": true}
	if clip != nil {
		params["clip"] = map[string]any{"x": clip.X, "y": clip.Y, "width": clip.W, "height": clip.H, "scale": 1}
		params["captureBeyondViewport"] = true
	}
	var res struct {
		Data string `json:"data"`
	}
	if err := c.Call("Page.captureScreenshot", params, &res); err != nil {
		return err
	}
	data, err := base64.StdEncoding.DecodeString(res.Data)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// Close stops the browser and removes its profile directory. A second call
// waits for the first and does nothing.
func (c *Chrome) Close() { c.end.Do(c.close) }

func (c *Chrome) close() {
	if c.conn != nil {
		c.conn.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		// Chrome is a family of processes. Any that outlive the first one keep
		// memory, and keep writing to the folder while it is being removed.
		proc.StopFamily(c.cmd.Process)
		_ = c.cmd.Process.Kill()
		_ = c.cmd.Wait()
	}
	if c.lock != nil {
		c.lock.Close()
	}
	removeDir(c.dir)
}
