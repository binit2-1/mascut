// Package proc holds what differs between Linux, macOS and Windows when
// Mascut starts other programs, waits for them and stops them.
package proc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

func init() { os.Setenv("PATH", searchPath(os.Getenv("PATH"), Bundled(), home())) }

func home() string { h, _ := os.UserHomeDir(); return h }

// Bundled lists the folders of the helper programs an installer put beside
// Mascut (FFmpeg on Windows, whisper.cpp everywhere).
func Bundled() []string {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	at := filepath.Dir(exe)
	var dirs []string
	for _, d := range []string{
		filepath.Join(at, "tools", "ffmpeg"), filepath.Join(at, "tools", "whisper"), // Windows
		filepath.Join(filepath.Dir(at), "lib", "mascut", "whisper"), // /usr/bin -> /usr/lib/mascut
	} {
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

// searchPath puts the bundled programs first and the folders coding agents
// install themselves to last. Their installers add these to the settings of the
// terminal only, so an app started from a menu would not find the agents.
func searchPath(path string, bundled []string, home string) string {
	dirs := slices.Concat(bundled, filepath.SplitList(path))
	if home != "" {
		for _, own := range agentDirs(home) {
			if !slices.Contains(dirs, own) {
				dirs = append(dirs, own)
			}
		}
	}
	return strings.Join(dirs, string(os.PathListSeparator))
}

// agentDirs: ~/.local/bin (Claude Code, Antigravity), and of the others those
// that are there: OpenCode's own folder, and where npm, pnpm, Bun and Volta put
// programs. Of nvm's Node versions the newest comes first.
func agentDirs(home string) []string {
	dirs := []string{filepath.Join(home, ".local", "bin")}
	more := []string{
		filepath.Join(home, ".opencode", "bin"),
		filepath.Join(home, ".npm-global", "bin"),
		filepath.Join(home, ".local", "share", "pnpm"),
		filepath.Join(home, ".bun", "bin"),
		filepath.Join(home, ".volta", "bin"),
	}
	node, _ := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "*", "bin"))
	slices.SortFunc(node, func(a, b string) int { return slices.Compare(version(b), version(a)) })
	more = append(more, node...)
	if runtime.GOOS == "windows" {
		more = append(more,
			filepath.Join(home, "AppData", "Local", "agy", "bin"),
			filepath.Join(home, "AppData", "Roaming", "npm"),
			filepath.Join(home, "AppData", "Local", "pnpm"))
	}
	for _, d := range more {
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

// version reads the numbers of ".../v22.19.0/bin".
func version(dir string) (n []int) {
	for _, s := range strings.Split(strings.TrimPrefix(filepath.Base(filepath.Dir(dir)), "v"), ".") {
		i, _ := strconv.Atoi(s)
		n = append(n, i)
	}
	return n
}

// Command is exec.Command without a console window flashing up on Windows.
func Command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	quiet(cmd)
	return cmd
}

// CommandContext is exec.CommandContext without a console window on Windows.
func CommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	quiet(cmd)
	return cmd
}

// ErrSlow is a program that was stopped because it took too long.
var ErrSlow = errors.New("it took too long and was stopped")

// Stoppable makes a command end together with what it started, and nobody wait
// for a helper that stays behind. A download tool may otherwise hang for ever.
func Stoppable(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		StopFamily(cmd.Process)
		_ = cmd.Process.Kill()
		return nil
	}
	cmd.WaitDelay = 3 * time.Second
}

// Within runs a program that must end in time. It returns what the program
// printed and what it said about errors.
func Within(limit time.Duration, name string, args ...string) (out, said []byte, err error) {
	ctx, stop := context.WithTimeout(context.Background(), limit)
	defer stop()
	cmd := CommandContext(ctx, name, args...)
	Stoppable(cmd)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	if err = cmd.Run(); err != nil && ctx.Err() != nil {
		err = fmt.Errorf("%s: %w", name, ErrSlow)
	}
	return o.Bytes(), e.Bytes(), err
}

// FileURL is the address of a local file for a browser.
func FileURL(file string) string {
	p := filepath.ToSlash(file)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p // C:/Users/… -> /C:/Users/…
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

// Rename is os.Rename that waits a moment on Windows, where a file cannot be
// replaced while another program is reading it.
func Rename(from, to string) error {
	err := os.Rename(from, to)
	for range 20 {
		if err == nil || runtime.GOOS != "windows" {
			break
		}
		time.Sleep(50 * time.Millisecond)
		err = os.Rename(from, to)
	}
	return err
}

// Install says how to get a program on this system.
func Install(name string) string {
	if runtime.GOOS == "windows" {
		id := map[string]string{"ffmpeg": "Gyan.FFmpeg", "yt-dlp": "yt-dlp.yt-dlp", "git": "Git.Git", "npx": "OpenJS.NodeJS.LTS", "espeak-ng": "eSpeak-NG.eSpeak-NG"}[name]
		if id == "" {
			return "install " + name
		}
		return "run `winget install " + id + "` in a terminal, then start Mascut again"
	}
	pack := name
	if name == "npx" {
		pack = "nodejs"
	}
	for _, m := range [][2]string{{"apt", "sudo apt install "}, {"pacman", "sudo pacman -S "}, {"dnf", "sudo dnf install "}, {"brew", "brew install "}} {
		if _, err := exec.LookPath(m[0]); err == nil {
			if name == "npx" && m[0] != "dnf" {
				pack = "npm"
			}
			return "run `" + m[1] + pack + "`"
		}
	}
	return "install " + pack
}
