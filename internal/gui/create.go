package gui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/draft"
)

// CreateFromAudio makes a new project with a whole first draft from only a
// recording. It goes into the save folder, or Videos/Mascut.
func (s *Service) CreateFromAudio(ctx context.Context, file, format, engine string, on func(agent.Event)) (ProjectInfo, error) {
	parent := s.Settings().SaveFolder
	if parent == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ProjectInfo{}, err
		}
		parent = filepath.Join(home, "Videos", "Mascut")
	}
	name := Slug(strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)))
	dir := filepath.Join(parent, name)
	for n := 2; exists(dir); n++ {
		dir = filepath.Join(parent, fmt.Sprintf("%s-%d", name, n))
	}
	r, err := draft.FromAudio(ctx, draft.Options{Audio: file, Dir: dir, Format: format, Engine: engine, Looks: 1, On: on})
	if err != nil {
		return ProjectInfo{}, err
	}
	return s.OpenProject(r.Dir)
}
