package audio

import (
	"math"
	"math/rand"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/wrenlyte/mascut/internal/run"
)

// bursts is noise that starts and stops, like syllables.
func bursts(n int) []float64 {
	r := rand.New(rand.NewSource(1))
	x := make([]float64, n)
	for i := range x {
		if i/(fs/5)%2 == 0 {
			x[i] = r.NormFloat64() * 0.1
		}
	}
	return x
}

func TestEchoIsTakenOut(t *testing.T) {
	x := bursts(6 * fs)
	wet := append([]float64{}, x...)
	for _, e := range []struct {
		at int
		k  float64
	}{{fs * 45 / 1000, 0.5}, {fs * 70 / 1000, 0.35}} {
		for i := e.at; i < len(wet); i++ {
			wet[i] += e.k * wet[i-e.at] * 0.7
		}
	}
	far := func(y []float64) float64 {
		d, all := 0.0, 0.0
		for i := range x {
			d += (y[i] - x[i]) * (y[i] - x[i])
			all += x[i] * x[i]
		}
		return 10 * math.Log10(d/all)
	}
	before, after := far(wet), far(wpe([][]float64{wet}, 0))
	if after > before-3 {
		t.Errorf("echo %.1f dB before, %.1f dB after", before, after)
	}
	if same := far(wpe([][]float64{x}, 0)); same > -10 {
		t.Errorf("a dry recording was changed: %.1f dB", same)
	}
}

func TestCleanKeepsLengthAcrossBlocks(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("no ffmpeg")
	}
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.wav"), filepath.Join(dir, "out.wav")
	if b, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "anoisesrc=r=48000:d=43:a=0.1:c=pink", "-af", "tremolo=f=3:d=0.9", "-ac", "1", in).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	if err := Process(in, out, Options{Clean: Natural}); err != nil {
		t.Fatal(err)
	}
	if d, err := run.Duration(out); err != nil || math.Abs(d-43) > 0.05 {
		t.Errorf("length %.3f, %v", d, err)
	}
	silent := filepath.Join(dir, "silent.wav")
	if b, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "anullsrc=r=48000:d=2", "-ac", "1", silent).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	if err := Process(silent, out, Options{Clean: Natural}); err == nil {
		t.Error("silence was accepted")
	}
}
