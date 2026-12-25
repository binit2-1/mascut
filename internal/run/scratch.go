package run

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/proc"
)

// scratchDir is where working files go: ~/.cache/mascut/tmp.
func scratchDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "mascut", "tmp")
	return dir, os.MkdirAll(dir, 0o755)
}

// Scratch keeps working files on the disk. On many systems /tmp lives in the
// memory, where the clips of a few drafts leave too little for Chrome. It also
// clears what stopped runs left there two days ago or earlier, and ends the
// Chromes of a killed one at once. A TMPDIR that is already set is respected.
func Scratch() {
	if os.Getenv("TMPDIR") != "" {
		return
	}
	dir, err := scratchDir()
	if err != nil {
		return
	}
	os.Setenv("TMPDIR", dir)
	closeLeftovers()
	old, _ := os.ReadDir(dir)
	for _, e := range old {
		if _, err := os.Stat(filepath.Join(dir, e.Name(), inUse)); err == nil {
			continue // still in use, however old
		}
		if i, err := e.Info(); err == nil && strings.HasPrefix(e.Name(), "mascut-") && time.Since(i.ModTime()) > 48*time.Hour {
			os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
}

// Turn waits until no other Mascut on this computer is exporting: two exports
// at once can use up the memory. waiting is called once if it has to wait.
// The lock ends with the process, so a crash never leaves it behind.
func Turn(ctx context.Context, waiting func()) (done func(), err error) {
	dir, err := scratchDir()
	if err != nil {
		return func() {}, nil // no place for a lock is no reason not to export
	}
	f, err := os.OpenFile(filepath.Join(dir, "export.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return func() {}, nil
	}
	for first := true; ; first = false {
		busy, err := proc.TryLock(f)
		if err == nil {
			return func() { f.Close() }, nil
		}
		if !busy {
			f.Close()
			return func() {}, nil
		}
		if first && waiting != nil {
			waiting()
		}
		select {
		case <-ctx.Done():
			f.Close()
			return nil, ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}
}
