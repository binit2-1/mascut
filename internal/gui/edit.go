package gui

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/validate"
)

// EditResult is what the editor needs after any change to plan.json.
type EditResult struct {
	Doc    string           `json:"doc"`  // render document (JSON) for the preview
	Plan   string           `json:"plan"` // plan.json as saved, for undo
	Ref    plan.Ref         `json:"ref"`  // where the edited item is now
	Issues []validate.Issue `json:"issues"`
}

// LoadEditor returns the current plan, preview doc and validator issues.
func (s *Service) LoadEditor(dir string) (EditResult, error) {
	pr, pl, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	return s.result(pr, pl, plan.Ref{})
}

// ApplyEdit makes one hand edit, saves plan.json and returns the new state.
// An edit that would leave the video unbuildable is not saved.
func (s *Service) ApplyEdit(dir string, e plan.Edit) (EditResult, error) {
	pr, pl, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	ref, err := pl.Apply(e)
	if err != nil {
		return EditResult{}, err
	}
	return s.commit(pr, pl, ref)
}

// ApplyEdits makes several edits as one change (one undo step): multi-select
// delete, paste, duplicate. Nothing is saved if any of them fails.
func (s *Service) ApplyEdits(dir string, edits []plan.Edit) (EditResult, error) {
	pr, pl, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	refs, err := pl.ApplyAll(edits)
	if err != nil {
		return EditResult{}, err
	}
	ref := plan.Ref{}
	if len(refs) > 0 {
		ref = refs[len(refs)-1]
	}
	return s.commit(pr, pl, ref)
}

// RestorePlan saves a whole plan (undo and redo send an earlier snapshot).
func (s *Service) RestorePlan(dir, planJSON string) (EditResult, error) {
	pr, err := project.Open(dir)
	if err != nil {
		return EditResult{}, err
	}
	var pl plan.Plan
	d := json.NewDecoder(bytes.NewReader([]byte(planJSON)))
	d.DisallowUnknownFields()
	if err := d.Decode(&pl); err != nil {
		return EditResult{}, fmt.Errorf("plan: %w", err)
	}
	return s.commit(pr, &pl, plan.Ref{})
}

func (s *Service) commit(pr *project.Project, pl *plan.Plan, ref plan.Ref) (EditResult, error) {
	res, err := s.result(pr, pl, ref)
	if err != nil {
		return res, fmt.Errorf("not saved: %w", err)
	}
	if err := pipeline.Save(pr, pl); err != nil {
		return res, err
	}
	s.watch.wrote(pr.PlanPath())
	return res, nil
}

func (s *Service) result(pr *project.Project, pl *plan.Plan, ref plan.Ref) (EditResult, error) {
	raw, err := json.MarshalIndent(pl, "", "  ")
	if err != nil {
		return EditResult{}, err
	}
	res := EditResult{Plan: string(raw), Ref: ref, Issues: validate.Check(pl, validate.Defaults())}
	if res.Issues == nil {
		res.Issues = []validate.Issue{}
	}
	if pl.Duration() > 0 {
		if res.Doc, err = s.docFor(pr, pl); err != nil {
			return res, err
		}
	}
	return res, nil
}

func openPlan(dir string) (*project.Project, *plan.Plan, error) {
	pr, err := project.Open(dir)
	if err != nil {
		return nil, nil, err
	}
	pl, err := pr.Plan()
	return pr, pl, err
}

// ---- live reload -----------------------------------------------------------

// watcher polls the open project's plan.json and scenes/ folder, and calls
// back when someone else (an agent, a text editor) changed them. Polling every
// 250 ms is cheap and needs no platform file-watch API.
type watcher struct {
	mu   sync.Mutex
	dir  string
	stop chan struct{}
	mine [32]byte // hash of the last plan.json we wrote ourselves
}

func (w *watcher) wrote(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	w.mu.Lock()
	w.mine = sha256.Sum256(data)
	w.mu.Unlock()
}

// Watch starts watching dir (stopping any earlier watch). changed is called
// from a background goroutine.
func (s *Service) Watch(dir string, changed func()) {
	w := &s.watch
	w.mu.Lock()
	if w.stop != nil {
		close(w.stop)
	}
	stop := make(chan struct{})
	w.dir, w.stop = dir, stop
	w.mu.Unlock()
	w.wrote(filepath.Join(dir, "plan.json"))
	go func() {
		last := stamp(dir)
		t := time.NewTicker(250 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
			}
			now := stamp(dir)
			planMoved, scenesMoved := now.plan != last.plan, now.scenes != last.scenes
			last = now
			if scenesMoved {
				changed()
				continue
			}
			if !planMoved {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, "plan.json"))
			if err != nil {
				continue
			}
			w.mu.Lock()
			ours := sha256.Sum256(data) == w.mine
			w.mu.Unlock()
			if !ours {
				changed()
			}
		}
	}()
}

type fileStamp struct {
	plan   string
	scenes string
}

func stamp(dir string) fileStamp {
	var st fileStamp
	if fi, err := os.Stat(filepath.Join(dir, "plan.json")); err == nil {
		st.plan = fmt.Sprint(fi.ModTime().UnixNano(), fi.Size())
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "scenes"))
	for _, e := range entries {
		if fi, err := e.Info(); err == nil {
			st.scenes += fmt.Sprint(e.Name(), fi.ModTime().UnixNano(), fi.Size(), ";")
		}
	}
	return st
}
