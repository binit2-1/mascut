package run

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScratchIsOnTheDiskAndClearsOldLeftovers(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	t.Setenv("USERPROFILE", os.Getenv("HOME")) // its name on Windows
	t.Setenv("TMPDIR", "")
	dir, err := scratchDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"mascut-draft-old", "mascut-draft-new", "other"} {
		os.Mkdir(filepath.Join(dir, n), 0o755)
	}
	past := time.Now().Add(-72 * time.Hour)
	os.Chtimes(filepath.Join(dir, "mascut-draft-old"), past, past)
	os.Chtimes(filepath.Join(dir, "other"), past, past)
	Scratch()
	if os.TempDir() != dir {
		t.Error(os.TempDir())
	}
	left, _ := os.ReadDir(dir)
	if len(left) != 2 || left[0].Name() != "mascut-draft-new" {
		t.Error(left)
	}
}

func TestExportsTakeTurns(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", cache)
	t.Setenv("USERPROFILE", os.Getenv("HOME")) // its name on Windows
	done, err := Turn(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer stop()
	waited := false
	if _, err := Turn(ctx, func() { waited = true }); err == nil || !waited {
		t.Error("the second export waits")
	}
	done()
	if done, err = Turn(context.Background(), func() { t.Error("nothing to wait for") }); err != nil {
		t.Fatal(err)
	}
	done()
}
