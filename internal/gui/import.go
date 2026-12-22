package gui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
)

// projectMedia opens the project's own library. It knows the ids the plan
// already uses, so a new file never takes one of them.
func projectMedia(dir string, pl *plan.Plan) (*assets.Library, error) {
	library, err := assets.Open(filepath.Join(dir, "media"))
	if err != nil {
		return nil, err
	}
	for id, a := range pl.Assets {
		if _, exists := library.Entries[id]; !exists {
			library.Entries[id] = assets.Entry{ID: id, Asset: a}
		}
	}
	return library, nil
}

// keepMedia lists a file of the project's library in the plan.
func keepMedia(pl *plan.Plan, e assets.Entry) {
	if pl.Assets == nil {
		pl.Assets = make(map[string]plan.Asset)
	}
	a := e.Asset
	a.File = filepath.ToSlash(filepath.Join("media", a.File))
	pl.Assets[e.ID] = a
}

func (s *Service) ImportMedia(dir, revision string, paths []string) (EditResult, error) {
	if len(paths) == 0 {
		return EditResult{}, nil
	}
	for _, path := range paths {
		switch strings.ToLower(filepath.Ext(path)) {
		case ".png", ".jpg", ".jpeg", ".webp", ".svg", ".gif", ".mp4", ".mov", ".m4v", ".webm", ".mp3", ".wav", ".m4a", ".ogg", ".flac":
		default:
			return EditResult{}, fmt.Errorf("%s is not a supported media file", filepath.Base(path))
		}
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			return EditResult{}, fmt.Errorf("cannot read media file %s", filepath.Base(path))
		}
	}
	return s.changePlan(dir, revision, func(pl *plan.Plan) (plan.Ref, error) {
		library, err := projectMedia(dir, pl)
		if err != nil {
			return plan.Ref{}, err
		}
		for _, path := range paths {
			entry, err := library.AddFile(path, assets.AddOptions{})
			if err != nil {
				return plan.Ref{}, err
			}
			keepMedia(pl, entry)
		}
		return plan.Ref{}, nil
	})
}
