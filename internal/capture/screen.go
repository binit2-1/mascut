package capture

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Screen films what the person sees. Other things of theirs may be on it, so
// it is only ever done when they ask. On Wayland the system asks them first,
// and lets them choose the window or screen.
type Screen struct {
	Window  string // part of a window's title; empty: the whole screen
	Seconds float64
	Still   bool
	On      func(string)
}

// Asks reports whether the system lets the person choose what is captured.
func Asks() bool { return runtime.GOOS == "linux" && os.Getenv("WAYLAND_DISPLAY") != "" }

// Film records the screen into dir.
func (s Screen) Film(ctx context.Context, dir string) (*Film, error) {
	if s.On == nil {
		s.On = func(string) {}
	}
	f := &Film{Title: "the screen"}
	out := filepath.Join(dir, "still-1.png")
	seconds := 0.0
	if s.Still {
		f.Stills = []string{out}
	} else {
		if seconds = min(longest, s.Seconds); seconds <= 0 {
			seconds = 8
		}
		out = filepath.Join(dir, "film.mp4")
		f.Clip = out
	}
	if Asks() {
		s.On("Your system asks what may be captured: choose the window or screen")
		if s.Still {
			return f, portalShot(ctx, out)
		}
		return f, portalFilm(ctx, seconds, out, s.On)
	}
	from, err := s.source(ctx)
	if err != nil {
		return nil, err
	}
	return f, grab(ctx, from, seconds, out)
}

func (s Screen) source(ctx context.Context) ([]string, error) {
	rate := []string{"-framerate", fmt.Sprint(fps)}
	switch runtime.GOOS {
	case "windows":
		if s.Window != "" {
			return append([]string{"-f", "gdigrab"}, append(rate, "-i", "title="+s.Window)...), nil
		}
		return append([]string{"-f", "gdigrab"}, append(rate, "-i", "desktop")...), nil
	case "linux":
		display := os.Getenv("DISPLAY")
		if display == "" {
			return nil, errors.New("there is no screen to capture here")
		}
		if s.Window == "" {
			return append([]string{"-f", "x11grab"}, append(rate, "-i", display)...), nil
		}
		if _, err := exec.LookPath("xdotool"); err != nil {
			return nil, errors.New("finding a window by its title needs xdotool: install it, or capture the whole screen")
		}
		out, _ := tool(ctx, os.Environ(), "search", "--onlyvisible", "--name", s.Window)
		ids := strings.Fields(out)
		if len(ids) == 0 {
			return nil, fmt.Errorf("no window is called %q", s.Window)
		}
		return append([]string{"-f", "x11grab"}, append(rate, "-window_id", ids[len(ids)-1], "-i", display)...), nil
	}
	return nil, errors.New("the screen can be captured on Linux and Windows only")
}
