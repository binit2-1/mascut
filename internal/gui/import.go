package gui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/plan"
)

func (s *Service) ImportMedia(dir, revision string, paths []string) (EditResult, error) {
	if len(paths) == 0 {
		return EditResult{}, nil
	}
	var pictures, sounds []string
	for _, path := range paths {
		switch strings.ToLower(filepath.Ext(path)) {
		case ".mp3", ".wav", ".m4a", ".ogg", ".flac":
			sounds = append(sounds, path)
		default:
			if info, err := os.Stat(path); media.Is(path) || err == nil && info.IsDir() {
				pictures = append(pictures, path)
				continue
			}
			return EditResult{}, fmt.Errorf("%s is not a supported media file", filepath.Base(path))
		}
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			return EditResult{}, fmt.Errorf("cannot read media file %s", filepath.Base(path))
		}
	}
	return s.changePlan(dir, revision, func(pl *plan.Plan) (plan.Ref, error) {
		library, err := assets.ForProject(dir, pl)
		if err != nil {
			return plan.Ref{}, err
		}
		for _, path := range sounds {
			entry, err := library.AddFile(path, assets.AddOptions{})
			if err != nil {
				return plan.Ref{}, err
			}
			assets.Keep(pl, entry)
		}
		if len(pictures) == 0 {
			return plan.Ref{}, nil
		}
		added, skipped, err := media.Add(dir, pl, pictures, media.Options{})
		if err == nil && len(added) == 0 && len(skipped) > 0 {
			err = fmt.Errorf("%s", skipped[0])
		}
		return plan.Ref{}, err
	})
}

// UseBackground imports a picture or video and puts it behind the whole video,
// or, with a shot, behind that one.
func (s *Service) UseBackground(dir, revision, file string, shot plan.Ref) (EditResult, error) {
	switch strings.ToLower(filepath.Ext(file)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".svg", ".gif", ".mp4", ".mov", ".m4v", ".webm":
	default:
		return EditResult{}, fmt.Errorf("%s is not a picture or video", filepath.Base(file))
	}
	return s.changePlan(dir, revision, func(pl *plan.Plan) (plan.Ref, error) {
		library, err := assets.ForProject(dir, pl)
		if err != nil {
			return plan.Ref{}, err
		}
		e, err := library.AddFile(file, assets.AddOptions{})
		if err != nil {
			return plan.Ref{}, err
		}
		assets.Keep(pl, e)
		value, err := json.Marshal(plan.Background{Asset: e.ID, Dim: 0.3})
		if err != nil {
			return plan.Ref{}, err
		}
		if shot.Beat == "" {
			return pl.Apply(plan.Edit{Op: "background", Value: value})
		}
		return pl.Apply(plan.Edit{Op: "set", Ref: shot, Field: "backdrop", Value: value})
	})
}
