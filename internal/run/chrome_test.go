package run

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestChromeLeavesNothingBehind(t *testing.T) {
	c, err := StartChrome(320, 240)
	if err != nil {
		t.Skip("needs Chrome:", err)
	}
	dir := c.dir
	if err := c.Navigate("data:text/html,<h1>hi</h1>"); err != nil {
		t.Error(err)
	}
	time.Sleep(300 * time.Millisecond)
	c.Close()
	time.Sleep(500 * time.Millisecond)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("%s is still there", dir)
	}
	if out, err := exec.Command("pgrep", "-f", "user-data-dir="+dir).Output(); err == nil {
		t.Errorf("still running: %s", out)
	}
}

// A Chrome that cannot start says why, and nobody waits for it.
func TestChromeThatEnds(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "chrome")
	if err := os.WriteFile(bad, []byte("#!/bin/sh\necho 'missing libnss3.so' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	t.Setenv("MASCUT_CHROME", bad)
	start := time.Now()
	_, err := StartChrome(100, 100)
	if err == nil || !strings.Contains(err.Error(), "missing libnss3.so") || time.Since(start) > 5*time.Second {
		t.Fatalf("after %s: %v", time.Since(start), err)
	}
}
