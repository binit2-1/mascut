package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
)

// Drafting says that a video is still being made, and by which process.
type Drafting struct {
	PID  int    `json:"pid"`
	Step string `json:"step"`
	Have int    `json:"have"` // pictures in the video
	Need int    `json:"need"`
}

func draftingFile(dir string) string { return filepath.Join(dir, ".mascut", "drafting.json") }

// SetDrafting notes the progress; nil removes the note.
func SetDrafting(dir string, d *Drafting) {
	f := draftingFile(dir)
	if d == nil {
		_ = os.Remove(f)
		return
	}
	d.PID = os.Getpid()
	data, err := json.Marshal(d)
	if err != nil {
		return
	}
	if os.WriteFile(f+".tmp", data, 0o644) == nil {
		_ = os.Rename(f+".tmp", f)
	}
}

// DraftingOf returns the progress of a video that is being made right now,
// or nil. A note left by a process that is gone does not count.
func DraftingOf(dir string) *Drafting {
	data, err := os.ReadFile(draftingFile(dir))
	if err != nil {
		return nil
	}
	var d Drafting
	if json.Unmarshal(data, &d) != nil || d.PID <= 0 {
		return nil
	}
	if err := syscall.Kill(d.PID, 0); err != nil && err != syscall.EPERM {
		return nil
	}
	return &d
}
