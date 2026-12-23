// Package proc holds what differs between Linux, macOS and Windows when
// Mascut starts other programs, waits for them and stops them.
package proc

import (
	"context"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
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

// searchPath puts the bundled programs first and the folder Claude Code
// installs itself to last: an app started from a menu often lacks it.
func searchPath(path string, bundled []string, home string) string {
	dirs := slices.Concat(bundled, filepath.SplitList(path))
	if home != "" {
		if own := filepath.Join(home, ".local", "bin"); !slices.Contains(dirs, own) {
			dirs = append(dirs, own)
		}
	}
	return strings.Join(dirs, string(os.PathListSeparator))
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
