package audio

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestFilters(t *testing.T) {
	got := strings.Join(Filters(Options{Denoise: true, Tighten: 0.6, DeEss: true}), ",")
	for _, want := range []string{"highpass", "afftdn", "silenceremove", "stop_duration=0.60", "deesser"} {
		if !strings.Contains(got, want) {
			t.Errorf("filters %q missing %q", got, want)
		}
	}
	if strings.Contains(strings.Join(Filters(Defaults()), ","), "afftdn") {
		t.Error("denoise must be opt-in")
	}
}

// TestProcessHitsTarget runs real ffmpeg on a quiet tone.
func TestProcessHitsTarget(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "in.wav")
	if b, err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "sine=f=220:d=4,volume=0.05", in).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, b)
	}
	out := filepath.Join(dir, "out.wav")
	if err := Process(in, out, Defaults()); err != nil {
		t.Fatal(err)
	}
	res, _ := exec.Command("ffmpeg", "-hide_banner", "-nostats", "-i", out, "-af", "ebur128=framelog=verbose", "-f", "null", "-").CombinedOutput()
	m := regexp.MustCompile(`I:\s+(-?[\d.]+) LUFS`).FindAllSubmatch(res, -1)
	if len(m) == 0 {
		t.Fatalf("no loudness in %s", res)
	}
	lufs, _ := strconv.ParseFloat(string(m[len(m)-1][1]), 64)
	if lufs < -15.5 || lufs > -12.5 {
		t.Fatalf("loudness %.1f LUFS, want about -14", lufs)
	}
}
