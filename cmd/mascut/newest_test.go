package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewest(t *testing.T) {
	dir := t.TempDir()
	if got := newest(dir, ".mp4"); got != "" {
		t.Fatalf("empty folder gave %q", got)
	}
	for i, name := range []string{"b.mp4", "z.mp4", "a.mp4", "later.png"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	if got := filepath.Base(newest(dir, ".mp4")); got != "a.mp4" {
		t.Fatalf("got %s, want the newest video a.mp4", got)
	}
}
