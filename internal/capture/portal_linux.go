package capture

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/wrenlyte/mascut/internal/proc"
)

// The desktop portal is how a program asks for the screen on Wayland: the
// system shows its own dialog, and the person decides.

const portalPath = "/org/freedesktop/portal/desktop"

type portal struct {
	conn    *dbus.Conn
	signals chan *dbus.Signal
	n       int
}

func openPortal() (*portal, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("the desktop cannot be asked for its screen: %w", err)
	}
	p := &portal{conn: conn, signals: make(chan *dbus.Signal, 20)}
	if err := conn.AddMatchSignal(dbus.WithMatchInterface("org.freedesktop.portal.Request"), dbus.WithMatchMember("Response")); err != nil {
		conn.Close()
		return nil, err
	}
	conn.Signal(p.signals)
	return p, nil
}

var errRefused = errors.New("nothing was captured: it was cancelled in the system's window")

// ask calls the portal and waits for the person's answer.
func (p *portal) ask(ctx context.Context, method string, args func(token string) []any) (map[string]dbus.Variant, error) {
	p.n++
	token := fmt.Sprintf("mascut%d_%d", os.Getpid(), p.n)
	var handle dbus.ObjectPath
	if err := p.conn.Object("org.freedesktop.portal.Desktop", portalPath).CallWithContext(ctx, "org.freedesktop.portal."+method, 0, args(token)...).Store(&handle); err != nil {
		return nil, fmt.Errorf("this desktop does not let programs capture the screen. Use its own screenshot tool and drop the file into Mascut (%w)", err)
	}
	limit := time.After(3 * time.Minute)
	for {
		select {
		case s := <-p.signals:
			if s == nil || len(s.Body) != 2 || s.Path != handle && !strings.HasSuffix(string(s.Path), "/"+token) {
				continue
			}
			code, _ := s.Body[0].(uint32)
			result, _ := s.Body[1].(map[string]dbus.Variant)
			if code != 0 {
				return nil, errRefused
			}
			return result, nil
		case <-limit:
			return nil, errors.New("nobody chose what to capture")
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func portalShot(ctx context.Context, out string) error {
	p, err := openPortal()
	if err != nil {
		return err
	}
	defer p.conn.Close()
	r, err := p.ask(ctx, "Screenshot.Screenshot", func(token string) []any {
		return []any{"", map[string]dbus.Variant{"handle_token": dbus.MakeVariant(token), "interactive": dbus.MakeVariant(true)}}
	})
	if err != nil {
		return err
	}
	where, _ := r["uri"].Value().(string)
	u, err := url.Parse(where)
	if err != nil || u.Path == "" {
		return errors.New("the desktop gave no picture")
	}
	in, err := os.Open(u.Path)
	if err != nil {
		return err
	}
	defer in.Close()
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, in); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func portalFilm(ctx context.Context, seconds float64, out string, on func(string)) error {
	if err := proc.Command("gst-inspect-1.0", "pipewiresrc").Run(); err != nil {
		return errors.New("filming the screen needs GStreamer with its PipeWire plugin (Ubuntu: gstreamer1.0-tools and gstreamer1.0-pipewire, Arch: gst-plugin-pipewire, Fedora: pipewire-gstreamer)")
	}
	p, err := openPortal()
	if err != nil {
		return err
	}
	defer p.conn.Close() // ends the session, too
	text := func(s string) dbus.Variant { return dbus.MakeVariant(s) }
	r, err := p.ask(ctx, "ScreenCast.CreateSession", func(token string) []any {
		return []any{map[string]dbus.Variant{"handle_token": text(token), "session_handle_token": text(token)}}
	})
	if err != nil {
		return err
	}
	name, _ := r["session_handle"].Value().(string)
	session := dbus.ObjectPath(name)
	if _, err := p.ask(ctx, "ScreenCast.SelectSources", func(token string) []any {
		return []any{session, map[string]dbus.Variant{"handle_token": text(token), "types": dbus.MakeVariant(uint32(3)), "cursor_mode": dbus.MakeVariant(uint32(2))}}
	}); err != nil {
		return err
	}
	if r, err = p.ask(ctx, "ScreenCast.Start", func(token string) []any {
		return []any{session, "", map[string]dbus.Variant{"handle_token": text(token)}}
	}); err != nil {
		return err
	}
	var streams []struct {
		Node  uint32
		Props map[string]dbus.Variant
	}
	if err := r["streams"].Store(&streams); err != nil || len(streams) == 0 {
		return errors.New("the desktop gave no picture of the screen")
	}
	var fd dbus.UnixFD
	if err := p.conn.Object("org.freedesktop.portal.Desktop", portalPath).CallWithContext(ctx, "org.freedesktop.portal.ScreenCast.OpenPipeWireRemote", 0, session, map[string]dbus.Variant{}).Store(&fd); err != nil {
		return err
	}
	remote := os.NewFile(uintptr(fd), "pipewire")
	defer remote.Close()
	on(fmt.Sprintf("Filming for %.0f seconds", seconds))
	// GStreamer only fetches the picture; FFmpeg writes the clip as always.
	gst := proc.CommandContext(ctx, "gst-launch-1.0", "-q", "pipewiresrc", "fd=3", fmt.Sprintf("path=%d", streams[0].Node), "do-timestamp=true", "keepalive-time=33",
		"!", "videoconvert", "!", "videorate", "!", fmt.Sprintf("video/x-raw,format=I420,framerate=%d/1", fps), "!", "y4menc", "!", "fdsink", "fd=1")
	gst.ExtraFiles = []*os.File{remote}
	pictures, err := gst.StdoutPipe()
	if err != nil {
		return err
	}
	if err := gst.Start(); err != nil {
		return err
	}
	defer func() { _ = gst.Process.Kill(); _ = gst.Wait() }()
	return grabFrom(ctx, pictures, seconds, out)
}
