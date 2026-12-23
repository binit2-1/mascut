package gui

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/validate"
)

// EditResult is what the editor needs after any change to plan.json.
type EditResult struct {
	Thumbnails map[string]string `json:"thumbnails,omitempty"`
	Revision   string            `json:"revision"`
	Doc        string            `json:"doc"`  // render document (JSON) for the preview
	Plan       string            `json:"plan"` // plan.json as saved, for undo
	Ref        plan.Ref          `json:"ref"`  // where the edited item is now
	Issues     []validate.Issue  `json:"issues"`
}

// LoadEditor returns the current plan, preview doc and validator issues.
func (s *Service) LoadEditor(dir string) (EditResult, error) {
	pr, pl, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	return s.result(pr, pl, plan.Ref{})
}

// ApplyEdit saves a single edit.
func (s *Service) ApplyEdit(dir string, e plan.Edit) (EditResult, error) {
	return s.ApplyEdits(dir, []plan.Edit{e})
}

func (s *Service) ApplyEdits(dir string, edits []plan.Edit) (EditResult, error) {
	return s.ApplyAtRevision(dir, "", edits)
}

// ApplyAtRevision rejects edits prepared against an older project revision.
func (s *Service) ApplyAtRevision(dir, revision string, edits []plan.Edit) (EditResult, error) {
	return s.changePlan(dir, revision, func(pl *plan.Plan) (plan.Ref, error) {
		pr, err := project.Open(dir)
		if err != nil {
			return plan.Ref{}, err
		}
		if edits, err = pipeline.PlaceSounds(pr, pl, edits); err != nil {
			return plan.Ref{}, err
		}
		refs, err := pl.ApplyAll(edits)
		if len(refs) == 0 {
			return plan.Ref{}, err
		}
		return refs[len(refs)-1], err
	})
}

func (s *Service) RestorePlan(dir, planJSON string) (EditResult, error) {
	return s.RestoreAtRevision(dir, "", planJSON)
}

func (s *Service) RestoreAtRevision(dir, revision, planJSON string) (EditResult, error) {
	return s.changePlan(dir, revision, func(pl *plan.Plan) (plan.Ref, error) {
		var restored plan.Plan
		d := json.NewDecoder(bytes.NewReader([]byte(planJSON)))
		d.DisallowUnknownFields()
		if err := d.Decode(&restored); err != nil {
			return plan.Ref{}, fmt.Errorf("plan: %w", err)
		}
		*pl = restored
		return plan.Ref{}, nil
	})
}

var errChanged = errors.New("the project changed since this edit was prepared. Reload the plan and try again")

func (s *Service) changePlan(dir, revision string, change func(*plan.Plan) (plan.Ref, error)) (EditResult, error) {
	pr, err := project.Open(dir)
	if err != nil {
		return EditResult{}, err
	}
	var res EditResult
	err = pr.WithPlanLock(func() error {
		pl, err := pr.Plan()
		if err != nil {
			return err
		}
		if revision != "" {
			raw, err := json.MarshalIndent(pl, "", "  ")
			if err != nil {
				return err
			}
			if planRevision(raw) != revision {
				return errChanged
			}
		}
		ref, err := change(pl)
		if err != nil {
			return err
		}
		res, err = s.commit(pr, pl, ref)
		return err
	})
	return res, err
}

func planRevision(raw []byte) string { return fmt.Sprintf("%x", sha256.Sum256(raw)) }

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
	res := EditResult{Revision: planRevision(raw), Plan: string(raw), Ref: ref, Issues: append(validate.Check(pl, validate.Defaults()), pipeline.SoundIssues(pr, pl)...)}
	if res.Issues == nil {
		res.Issues = []validate.Issue{}
	}
	if pl.Duration() > 0 {
		if res.Doc, res.Thumbnails, err = s.docFor(pr, pl); err != nil {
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
	mu      sync.Mutex
	dir     string
	stop    chan struct{}
	changed func()
	mine    [32]byte // hash of the last plan.json we wrote ourselves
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

func (w *watcher) notify(dir string) {
	w.mu.Lock()
	changed := w.changed
	active := dir == w.dir
	w.mu.Unlock()
	if active && changed != nil {
		changed()
	}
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
	w.dir, w.stop, w.changed = dir, stop, changed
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
	scenes string // and what else is drawn from files: the mouths of a character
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
	mouths, _ := filepath.Glob(filepath.Join(dir, ".mascut", pipeline.MouthFiles))
	st.scenes += strings.Join(mouths, ";")
	return st
}
