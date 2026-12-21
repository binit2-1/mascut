package gui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
)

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
		library, err := assets.Open(filepath.Join(dir, "media"))
		if err != nil {
			return plan.Ref{}, err
		}
		if pl.Assets == nil {
			pl.Assets = make(map[string]plan.Asset)
		}
		for id := range pl.Assets {
			if _, exists := library.Entries[id]; !exists {
				library.Entries[id] = assets.Entry{ID: id, Asset: pl.Assets[id]}
			}
		}
		for _, path := range paths {
			entry, err := library.AddFile(path, assets.AddOptions{})
			if err != nil {
				return plan.Ref{}, err
			}
			asset := entry.Asset
			asset.File = filepath.ToSlash(filepath.Join("media", asset.File))
			pl.Assets[entry.ID] = asset
		}
		return plan.Ref{}, nil
	})
}
