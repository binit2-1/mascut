// Package run is the only place Mascut starts external programs: the
// HyperFrames CLI (pinned), ffmpeg, ffprobe and headless Chrome. Keeping side effects here
// keeps the rest of the code pure and testable.
package run

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/wrenlyte/mascut/internal/proc"
)

// HyperframesVersion is the pinned engine version. Change it deliberately and
// run `mascut golden` afterwards.
const HyperframesVersion = "0.10.57"

// Verbose echoes commands to stderr when set (MASCUT_VERBOSE=1).
var Verbose = os.Getenv("MASCUT_VERBOSE") != ""

// Hyperframes runs `npx hyperframes@<pinned> args...` in dir with telemetry
// disabled, streaming output to the terminal.
func Hyperframes(dir string, args ...string) error {
	return HyperframesContext(context.Background(), dir, args...)
}

func HyperframesContext(ctx context.Context, dir string, args ...string) error {
	full := append([]string{"-y", "hyperframes@" + HyperframesVersion}, args...)
	cmd := proc.CommandContext(ctx, "npx", full...)
	proc.Stoppable(cmd)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HYPERFRAMES_NO_TELEMETRY=1", "DO_NOT_TRACK=1", "_ZO_DOCTOR=0")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return start(cmd)
}

// FFmpeg runs ffmpeg quietly, returning stderr in the error on failure.
func FFmpeg(args ...string) error {
	full := append([]string{"-hide_banner", "-loglevel", "error", "-y"}, args...)
	cmd := proc.Command("ffmpeg", full...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := start(cmd); err != nil {
		return fmt.Errorf("ffmpeg: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// Output runs a command and returns its combined stdout+stderr.
func Output(name string, args ...string) (string, error) {
	cmd := proc.Command(name, args...)
	if Verbose {
		fmt.Fprintln(os.Stderr, "$", cmd.String())
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Duration returns a media file's duration in seconds via ffprobe.
func Duration(path string) (float64, error) {
	out, err := proc.Command("ffprobe", "-v", "error", "-show_entries", "format=duration",
		"-of", "csv=p=0", path).Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe %s: %w", path, err)
	}
	return strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
}

// Probe returns width, height and duration of a video file.
func Probe(path string) (w, h int, dur float64, err error) {
	out, err := proc.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=width,height", "-of", "csv=p=0:s=x", path).Output()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("ffprobe %s: %w", path, err)
	}
	if _, err = fmt.Sscanf(strings.TrimSpace(string(out)), "%dx%d", &w, &h); err != nil {
		return 0, 0, 0, err
	}
	dur, err = Duration(path)
	return w, h, dur, err
}

// HasAudio reports whether a media file has an audio stream.
func HasAudio(path string) bool {
	out, err := proc.Command("ffprobe", "-v", "error", "-select_streams", "a",
		"-show_entries", "stream=index", "-of", "csv=p=0", path).Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

// Loudness measures integrated loudness (LUFS) and true peak (dBTP) with
// ffmpeg's ebur128 filter.
func Loudness(path string) (lufs, peak float64, err error) {
	out, _ := Output("ffmpeg", "-hide_banner", "-nostats", "-i", path,
		"-af", "ebur128=peak=true:framelog=verbose", "-f", "null", "-")
	lufs, ok1 := lastField(out, "I:")
	peak, ok2 := lastField(out, "Peak:")
	if !ok1 || !ok2 {
		return 0, 0, fmt.Errorf("could not read loudness of %s", path)
	}
	return lufs, peak, nil
}

func lastField(out, key string) (float64, bool) {
	idx := strings.LastIndex(out, key)
	if idx < 0 {
		return 0, false
	}
	f := strings.Fields(out[idx+len(key):])
	if len(f) == 0 {
		return 0, false
	}
	v, err := strconv.ParseFloat(f[0], 64)
	return v, err == nil
}

// Need checks that an external program is on PATH, with install advice.
func Need(name string) error {
	if _, err := exec.LookPath(name); err != nil {
		return fmt.Errorf("Mascut needs %s: %s", name, proc.Install(name))
	}
	return nil
}

func start(cmd *exec.Cmd) error {
	if Verbose {
		fmt.Fprintln(os.Stderr, "$", cmd.String())
	}
	return cmd.Run()
}
