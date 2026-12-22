package gui

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Every kind of preview file must really appear, and be used once it does.
func TestPreviewFilesAreMade(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}
	dir := t.TempDir()
	clip, photo := filepath.Join(dir, "clip.mp4"), filepath.Join(dir, "photo.png")
	for _, args := range [][]string{
		{"-f", "lavfi", "-i", "testsrc=size=320x180:rate=30:duration=1", "-pix_fmt", "yuv420p", clip},
		// Noise does not compress, so the picture is large enough to shrink.
		{"-f", "lavfi", "-i", "nullsrc=size=1600x900,geq=random(1)*255:128:128", "-frames:v", "1", photo},
	} {
		if out, err := exec.Command("ffmpeg", append([]string{"-loglevel", "error", "-y"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	s := &Service{}
	ready := func() (strip, small, blur, thumb, proxy bool) {
		st, _ := s.strip(dir, clip)
		_, p := s.photo(dir, photo)
		_, v := s.proxy(dir, clip)
		_, b := s.backdrop(dir, photo)
		_, m := s.thumb(dir, photo)
		return st != nil, p != "", b != "", m != "", v != ""
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		strip, small, blur, thumb, proxy := ready()
		if strip && small && blur && thumb && proxy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("not made: strip %v, photo %v, backdrop %v, thumb %v, proxy %v", strip, small, blur, thumb, proxy)
		}
		time.Sleep(50 * time.Millisecond)
	}
	// Let the last worker finish before the folder is removed.
	for idle := false; !idle; time.Sleep(20 * time.Millisecond) {
		s.proxies.mu.Lock()
		idle = s.proxies.workers == 0
		s.proxies.mu.Unlock()
	}
}
