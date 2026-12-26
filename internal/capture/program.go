package capture

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/proc"
)

// Project is a website or app of the person's own that has to be started
// before it can be filmed.
type Project struct {
	Dir  string
	Run  string // how it is started; empty: found out
	Open string // where it opens; empty: read from what it prints
	On   func(string)
}

// command says how a project is started, or that nobody knows.
func (p Project) command() (string, error) {
	if p.Run != "" {
		return p.Run, nil
	}
	has := func(name string) bool { _, err := os.Stat(filepath.Join(p.Dir, name)); return err == nil }
	if data, err := os.ReadFile(filepath.Join(p.Dir, "package.json")); err == nil {
		var pkg struct{ Scripts map[string]string }
		if json.Unmarshal(data, &pkg) == nil {
			with := "npm run "
			for file, tool := range map[string]string{"pnpm-lock.yaml": "pnpm run ", "yarn.lock": "yarn run ", "bun.lock": "bun run ", "bun.lockb": "bun run "} {
				if has(file) {
					with = tool
				}
			}
			for _, s := range []string{"dev", "start", "serve", "preview"} {
				if pkg.Scripts[s] != "" {
					return with + s, nil
				}
			}
		}
	}
	if has("manage.py") {
		return "python3 manage.py runserver", nil
	}
	return "", fmt.Errorf("how is %s started? Say it with --run \"npm run dev\"", filepath.Base(p.Dir))
}

var (
	address = regexp.MustCompile(`https?://(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\])(?::\d+)?[^\s"'<>\x1b)]*`)
	colours = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

// Start runs the project and returns its address and how to stop it.
func (p Project) Start(ctx context.Context) (url string, stop func(), err error) {
	if p.On == nil {
		p.On = func(string) {}
	}
	if info, err := os.Stat(p.Dir); err != nil || !info.IsDir() {
		return "", nil, fmt.Errorf("%s is not a folder", p.Dir)
	}
	command, err := p.command()
	if err != nil {
		for _, d := range []string{".", "dist", "build", "public"} { // a finished website needs no program
			if _, e := os.Stat(filepath.Join(p.Dir, d, "index.html")); e == nil && p.Open == "" {
				return serve(filepath.Join(p.Dir, d))
			}
		}
		if p.Open == "" {
			return "", nil, err
		}
		return p.Open, func() {}, nil // it runs already
	}
	p.On("Starting your project: " + command)
	cmd := shell(ctx, command)
	cmd.Dir = p.Dir
	cmd.Env = append(os.Environ(), "BROWSER=none", "FORCE_COLOR=0", "NO_COLOR=1")
	proc.Family(cmd)
	r, w := io.Pipe()
	cmd.Stdout, cmd.Stderr = w, w
	if err := cmd.Start(); err != nil {
		return "", nil, fmt.Errorf("%s: %w", command, err)
	}
	ended := make(chan struct{})
	go func() { _ = cmd.Wait(); w.Close(); close(ended) }()
	stop = func() {
		proc.StopFamily(cmd.Process)
		_ = cmd.Process.Kill()
		<-ended
	}
	found := make(chan string, 1)
	var mu sync.Mutex
	var last []string
	go func() {
		sc := bufio.NewScanner(r)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			line := colours.ReplaceAllString(sc.Text(), "")
			mu.Lock()
			last = append(last, line)
			last = last[max(0, len(last)-6):]
			mu.Unlock()
			if a := address.FindString(line); a != "" {
				select {
				case found <- strings.NewReplacer("0.0.0.0", "localhost", "[::]", "localhost").Replace(strings.TrimRight(a, ".,;")):
				default:
				}
			}
		}
		_, _ = io.Copy(io.Discard, r)
	}()
	fail := func(why string) (string, func(), error) {
		stop()
		mu.Lock()
		defer mu.Unlock()
		return "", nil, fmt.Errorf("%s: %s\n%s", command, why, strings.Join(last, "\n"))
	}
	limit := time.After(90 * time.Second)
	url = p.Open
	for url == "" {
		select {
		case url = <-found:
		case <-ended:
			return fail("it stopped by itself")
		case <-limit:
			return fail("it names no address to open: say it with --open http://localhost:3000")
		case <-ctx.Done():
			stop()
			return "", nil, ctx.Err()
		}
	}
	for !answers(ctx, url) {
		select {
		case <-ended:
			return fail("it stopped by itself")
		case <-limit:
			return fail(url + " does not answer")
		case <-ctx.Done():
			stop()
			return "", nil, ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}
	return url, stop, nil
}

func answers(ctx context.Context, url string) bool {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode < 500
}

func serve(dir string) (string, func(), error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	s := &http.Server{Handler: http.FileServer(http.Dir(dir))}
	go func() { _ = s.Serve(l) }()
	return "http://" + l.Addr().String() + "/", func() { s.Close() }, nil
}

func shell(ctx context.Context, command string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return proc.CommandContext(ctx, "cmd", "/C", command)
	}
	return proc.CommandContext(ctx, "sh", "-c", "exec "+command)
}

// Program films a program with a window of its own on a screen nobody sees,
// so nothing of the person's desktop gets into the clip.
type Program struct {
	Run     string
	App     *App // instead of Run: an installed app, opened as if for the first time
	Dir     string
	Width   int
	Height  int
	Steps   []Step // wait, click (at "640,360"), type, press and shot
	Seconds float64
	Still   bool
	On      func(string)
}

// Hidden reports whether programs can be filmed on a screen of their own.
func Hidden() error {
	if runtime.GOOS == "windows" {
		return errors.New("on Windows, open the program yourself and film its window: mascut capture screen --window \"its title\"")
	}
	if _, err := exec.LookPath("Xvfb"); err != nil {
		return errors.New("this needs Xvfb, a screen that nobody sees. Install it (Ubuntu: xvfb, Arch: xorg-server-xvfb, Fedora: xorg-x11-server-Xvfb), or open the program yourself and use: mascut capture screen")
	}
	return nil
}

// Film runs the program and records it into dir.
func (p Program) Film(ctx context.Context, dir string) (*Film, error) {
	if err := Hidden(); err != nil {
		return nil, err
	}
	if p.On == nil {
		p.On = func(string) {}
	}
	if p.Width == 0 || p.Height == 0 {
		p.Width, p.Height = 1920, 1080
	}
	if len(p.Steps) > 0 {
		if _, err := exec.LookPath("xdotool"); err != nil {
			return nil, errors.New("clicking and typing in a program needs xdotool: install it, or leave out --do")
		}
	}
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	screen := proc.CommandContext(ctx, "Xvfb", "-displayfd", "3", "-screen", "0", fmt.Sprintf("%dx%dx24", p.Width, p.Height), "-nolisten", "tcp")
	screen.ExtraFiles = []*os.File{w}
	if err := screen.Start(); err != nil {
		w.Close()
		return nil, err
	}
	w.Close()
	defer func() { _ = screen.Process.Kill(); _ = screen.Wait() }()
	_ = r.SetReadDeadline(time.Now().Add(15 * time.Second))
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		return nil, errors.New("the hidden screen did not start")
	}
	display := ":" + strings.TrimSpace(line)
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "WAYLAND_") && !strings.HasPrefix(e, "DISPLAY=") {
			env = append(env, e)
		}
	}
	env = append(env, "DISPLAY="+display, "GDK_BACKEND=x11", "QT_QPA_PLATFORM=xcb", "SDL_VIDEODRIVER=x11", "ELECTRON_OZONE_PLATFORM_HINT=x11", "XDG_SESSION_TYPE=x11", "LIBGL_ALWAYS_SOFTWARE=1")
	app := shell(ctx, p.Run)
	if p.App != nil {
		p.Run = p.App.Name
		fresh, err := os.MkdirTemp("", "mascut-app-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(fresh)
		args := p.App.Args
		if env, args, err = alone(env, args, fresh); err != nil {
			return nil, err
		}
		app = proc.CommandContext(ctx, args[0], args[1:]...)
	}
	p.On("Starting " + p.Run)
	app.Dir, app.Env = p.Dir, env
	proc.Family(app)
	var said strings.Builder
	app.Stderr = &said
	if err := app.Start(); err != nil {
		return nil, err
	}
	ended := make(chan struct{})
	go func() { _ = app.Wait(); close(ended) }()
	defer func() { proc.StopFamily(app.Process); _ = app.Process.Kill(); <-ended }()
	if err := p.window(ctx, env, ended); err != nil {
		if s := strings.TrimSpace(said.String()); s != "" {
			err = fmt.Errorf("%w\n%s", err, s[max(0, len(s)-600):])
		}
		return nil, err
	}
	f := &Film{Title: p.Run}
	still := func() error {
		file := filepath.Join(dir, fmt.Sprintf("still-%d.png", len(f.Stills)+1))
		f.Stills = append(f.Stills, file)
		return grab(ctx, []string{"-f", "x11grab", "-draw_mouse", "0", "-video_size", fmt.Sprintf("%dx%d", p.Width, p.Height), "-i", display}, 0, file)
	}
	var began time.Time // of the clip; zero while a picture is taken
	act := func() error {
		for _, s := range p.Steps {
			if s.Do == "shot" {
				if err := still(); err != nil {
					return err
				}
				continue
			}
			from := time.Since(began).Seconds()
			if err := s.native(ctx, env); err != nil {
				return err
			}
			if m := spot.FindStringSubmatch(s.Target); m != nil && !began.IsZero() {
				x, _ := strconv.Atoi(m[1])
				y, _ := strconv.Atoi(m[2])
				at := plan.Spot{At: cents(from + moved.Seconds()), X: cents(min(100, float64(x)/float64(p.Width)*100)), Y: cents(min(100, float64(y)/float64(p.Height)*100)), Click: s.Do != "point"}
				if s.Do == "type" {
					at.Until = cents(time.Since(began).Seconds())
				}
				f.Spots = append(f.Spots, at)
			}
		}
		return nil
	}
	if p.Still {
		if err := act(); err != nil {
			return nil, err
		}
		if len(f.Stills) == 0 {
			err = still()
		}
		return f, err
	}
	p.On("Filming it")
	f.Clip = filepath.Join(dir, "film.mp4")
	filming, enough := context.WithCancel(ctx)
	defer enough()
	done := make(chan error, 1)
	pointer := "0" // nobody moves it: then it only lies on the picture
	if slices.ContainsFunc(p.Steps, func(s Step) bool { return spot.MatchString(s.Target) }) {
		pointer = "1"
	}
	began = time.Now()
	go func() {
		done <- grab(filming, []string{"-f", "x11grab", "-draw_mouse", pointer, "-framerate", fmt.Sprint(fps), "-video_size", fmt.Sprintf("%dx%d", p.Width, p.Height), "-i", display}, p.length(), f.Clip)
	}()
	if err := act(); err != nil {
		return nil, err
	}
	if err := <-done; err != nil {
		return nil, err
	}
	return f, media.Remember(f.Clip, f.Spots)
}

// alone gives an app a home and a message bus of its own. So nothing private is
// in the picture, there is no sound, and one that is open already does not
// answer instead, on the person's real desktop.
func alone(env, args []string, home string) ([]string, []string, error) {
	var out []string
	for _, e := range env {
		name, _, _ := strings.Cut(e, "=")
		if name != "HOME" && name != "DBUS_SESSION_BUS_ADDRESS" && !strings.HasPrefix(name, "PULSE_") && !(strings.HasPrefix(name, "XDG_") && strings.HasSuffix(name, "_HOME")) && name != "XDG_RUNTIME_DIR" {
			out = append(out, e)
		}
	}
	runtime := filepath.Join(home, "run")
	if err := os.Mkdir(runtime, 0o700); err != nil {
		return nil, nil, err
	}
	out = append(out, "HOME="+home, "XDG_RUNTIME_DIR="+runtime)
	if _, err := exec.LookPath("dbus-run-session"); err != nil {
		return nil, nil, errors.New("opening an app on its own needs dbus-run-session (Ubuntu: dbus-daemon, Arch: dbus, Fedora: dbus-daemon)")
	}
	return out, append([]string{"dbus-run-session", "--"}, args...), nil
}

// length is the asked one, or what the steps take.
func (p Program) length() float64 {
	if p.Seconds > 0 {
		return min(longest, p.Seconds)
	}
	s := 1.5
	for _, x := range p.Steps {
		switch x.Do {
		case "wait":
			s += x.Num
		case "type":
			s += 0.5 + 0.08*float64(len(x.Text))
		default:
			s += 0.9
		}
	}
	if len(p.Steps) == 0 {
		s = 6
	}
	return min(longest, s)
}

// window waits until the program shows something, and gives it the screen.
func (p Program) window(ctx context.Context, env []string, ended chan struct{}) error {
	_, err := exec.LookPath("xdotool")
	for t := time.Now(); time.Since(t) < 40*time.Second; {
		select {
		case <-ended:
			return errors.New("the program stopped by itself")
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(400 * time.Millisecond):
		}
		if err != nil { // nothing to ask with: give it time
			if time.Since(t) > 6*time.Second {
				return nil
			}
			continue
		}
		out, _ := tool(ctx, env, "search", "--onlyvisible", "--name", ".")
		ids := strings.Fields(out)
		if len(ids) == 0 {
			continue
		}
		id := ids[len(ids)-1]
		_, _ = tool(ctx, env, "windowmove", id, "0", "0")
		_, _ = tool(ctx, env, "windowsize", id, "100%", "100%")
		_, _ = tool(ctx, env, "windowfocus", id)
		time.Sleep(1500 * time.Millisecond) // it draws itself
		return nil
	}
	return errors.New("the program showed no window")
}

func tool(ctx context.Context, env []string, args ...string) (string, error) {
	cmd := proc.CommandContext(ctx, "xdotool", args...)
	cmd.Env = env
	out, err := cmd.Output()
	return string(out), err
}

var spot = regexp.MustCompile(`^(\d+)\s*[,x ]\s*(\d+)$`)

// moved is the pause after the pointer has moved, before it clicks.
const moved = 400 * time.Millisecond

func (s Step) native(ctx context.Context, env []string) error {
	run := func(args ...string) error {
		if _, err := tool(ctx, env, args...); err != nil {
			return fmt.Errorf("%s: %w", s.Do, err)
		}
		time.Sleep(moved)
		return nil
	}
	switch s.Do {
	case "wait":
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(s.Num * float64(time.Second))):
			return nil
		}
	case "press":
		key := map[string]string{"enter": "Return", "escape": "Escape", "tab": "Tab", "space": "space", "down": "Down", "up": "Up", "left": "Left", "right": "Right"}[s.Text]
		return run("key", key)
	case "click", "point", "type":
		if s.Do == "type" && s.Target == "" { // where the program put the cursor itself
			return run("type", "--delay", "70", "--", s.Text)
		}
		m := spot.FindStringSubmatch(s.Target)
		if m == nil {
			return fmt.Errorf("in a program, say where in pixels: %s at \"640,360\". Take a picture first (--shot) to see where things are", s.Do)
		}
		if err := run("mousemove", m[1], m[2]); err != nil || s.Do == "point" {
			return err
		}
		if err := run("click", "1"); err != nil || s.Do == "click" {
			return err
		}
		return run("type", "--delay", "70", "--", s.Text)
	}
	return fmt.Errorf("%s works on websites only: use click, type, press, wait and shot", s.Do)
}

// grab records a screen with FFmpeg: a picture, or a clip of some seconds.
func grab(ctx context.Context, from []string, seconds float64, out string) error {
	return record(ctx, nil, from, seconds, out)
}

// grabFrom does the same with pictures that are piped in as YUV4MPEG.
func grabFrom(ctx context.Context, in io.Reader, seconds float64, out string) error {
	return record(ctx, in, []string{"-f", "yuv4mpegpipe", "-i", "-"}, seconds, out)
}

func record(ctx context.Context, in io.Reader, from []string, seconds float64, out string) error {
	args := append([]string{"-hide_banner", "-loglevel", "error", "-y"}, from...)
	if seconds > 0 {
		args = append(args, "-t", fmt.Sprintf("%.2f", seconds), "-vf", "crop=trunc(iw/2)*2:trunc(ih/2)*2,format=yuv420p", "-r", fmt.Sprint(fps), "-c:v", "libx264", "-preset", "veryfast", "-crf", "16", "-movflags", "+faststart", out)
	} else {
		args = append(args, "-frames:v", "1", out)
	}
	cmd := proc.CommandContext(ctx, "ffmpeg", args...)
	cmd.Stdin = in
	msg, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("recording the screen: %s", strings.TrimSpace(string(msg)))
	}
	return nil
}
