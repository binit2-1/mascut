package project

import (
	"os"
	"path/filepath"
)

// WithPlanLock serializes read-modify-write operations across editor and CLI processes.
func (p *Project) WithPlanLock(fn func() error) error {
	dir := p.Path(".mascut")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(dir, "plan.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := lockPlan(file); err != nil {
		return err
	}
	return fn()
}
