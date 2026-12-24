//go:build unix

package assets

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wrenlyte/mascut/internal/proc"
)

// A download tool that never answers once held up a whole video.
func TestAStalledDownloadIsStopped(t *testing.T) {
	bin := t.TempDir()
	// The tool starts a helper that keeps its output open, as on Windows.
	if err := os.WriteFile(filepath.Join(bin, "yt-dlp"), []byte("#!/bin/sh\nsleep 40 &\nsleep 40\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	look, clip := lookTime, clipTime
	defer func() { lookTime, clipTime = look, clip }()
	lookTime, clipTime = 200*time.Millisecond, 200*time.Millisecond

	start := time.Now()
	if _, err := ytInfo("https://example.com/v"); !errors.Is(err, proc.ErrSlow) {
		t.Errorf("got %v", err)
	}
	if _, err := SearchVideos(context.Background(), "x", 3); err == nil {
		t.Error("a search that never ends must fail")
	}
	if took := time.Since(start); took > 12*time.Second {
		t.Errorf("it took %s", took)
	}
}
