package run

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// Chrome is a headless Chrome driven over the DevTools protocol. It knows
// just enough of the protocol to load a page, run JavaScript and take
// screenshots, which is all the export needs.
type Chrome struct {
	cmd  *exec.Cmd
	dir  string
	conn *websocket.Conn
	mu   sync.Mutex
	next int
}

// FindChrome returns the browser to use: $MASCUT_CHROME, or the first
// Chrome/Chromium on PATH.
func FindChrome() (string, error) {
	if p := os.Getenv("MASCUT_CHROME"); p != "" {
		return p, nil
	}
	for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("Chrome or Chromium not found on PATH: install Google Chrome (needed for H.264 clips) or set MASCUT_CHROME")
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
	dir, err := os.MkdirTemp("", "mascut-chrome-")
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, bin,
		"--headless=new", "--remote-debugging-port=0", "--password-store=basic", // basic: never ask for the desktop wallet
		"--user-data-dir="+dir,
		"--no-first-run", "--no-default-browser-check", "--hide-scrollbars", "--mute-audio",
		"--autoplay-policy=no-user-gesture-required", "--force-device-scale-factor=1",
		"--disable-background-timer-throttling", "--disable-renderer-backgrounding",
		"--disable-backgrounding-occluded-windows", "--disable-extensions",
		fmt.Sprintf("--window-size=%d,%d", w, h), "about:blank")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // so Close can end the whole family
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if Verbose {
		fmt.Fprintln(os.Stderr, "$", cmd.String())
	}
	if err := cmd.Start(); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	c := &Chrome{cmd: cmd, dir: dir}
	wsURL := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			if m := devtoolsRe.FindStringSubmatch(sc.Text()); m != nil {
				wsURL <- m[1]
			}
		}
	}()
	var browserURL string
	select {
	case browserURL = <-wsURL:
	case <-ctx.Done():
		c.Close()
		return nil, ctx.Err()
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

// Call sends one DevTools command and waits for its reply, decoding the
// result into out (if not nil). Events that arrive meanwhile are ignored.
func (c *Chrome) Call(method string, params any, out any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.next++
	id := c.next
	if err := c.conn.WriteJSON(map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return fmt.Errorf("%s: %w", method, err)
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
			return fmt.Errorf("%s: %w", method, err)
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

// Close stops the browser and removes its profile directory.
func (c *Chrome) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		// Chrome is a family of processes. Any that outlive the first one keep
		// memory, and keep writing to the folder while it is being removed.
		_ = syscall.Kill(-c.cmd.Process.Pid, syscall.SIGKILL)
		_ = c.cmd.Process.Kill()
		_ = c.cmd.Wait()
	}
	for range 20 {
		if os.RemoveAll(c.dir) == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}
