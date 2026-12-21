package gui

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestProjectPosterExtractsARealFrameFromLocalExport(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not available")
	}
	s, dir := setup(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	pl, err := plan.Load(filepath.Join(dir, "plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	EstimateTiming(pl)
	if err := plan.Save(filepath.Join(dir, "plan.json"), pl); err != nil {
		t.Fatal(err)
	}
	renders := filepath.Join(dir, "renders")
	if err := os.MkdirAll(renders, 0o755); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i",
		"color=c=teal:s=640x360:d=2", "-threads", "1", filepath.Join(renders, "sample.mp4")).CombinedOutput(); err != nil {
		t.Fatalf("make test export: %v: %s", err, output)
	}
	url, err := s.ProjectPoster(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	encoded, ok := strings.CutPrefix(url, "data:image/jpeg;base64,")
	if !ok {
		t.Fatal("expected a JPEG data URL")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 520 {
		t.Fatalf("unexpected poster size %v", img.Bounds())
	}
}
