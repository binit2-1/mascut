package gui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/voice"
)

// CreateFromAudio makes a new project with a whole first draft from only a
// recording. It goes into the save folder, or Videos/Mascut.
func (s *Service) CreateFromAudio(ctx context.Context, file, language, format, engine string, on func(agent.Event)) (ProjectInfo, error) {
	dir, err := s.newDir(strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)))
	if err != nil {
		return ProjectInfo{}, err
	}
	return s.created(draft.FromAudio(ctx, draft.Options{Audio: file, Language: language, Dir: dir, Format: format, Engine: engine, Looks: 1, On: on, Ask: s.asker(on)}))
}

// CreateFromIdea does the same from a line of text: Mascut writes the script
// and reads it aloud. seconds 0 takes the length from the text.
func (s *Service) CreateFromIdea(ctx context.Context, idea string, seconds float64, c voice.Choice, format, engine string, on func(agent.Event)) (ProjectInfo, error) {
	words := strings.Fields(idea)
	dir, err := s.newDir(strings.Join(words[:min(6, len(words))], " "))
	if err != nil {
		return ProjectInfo{}, err
	}
	return s.created(draft.FromIdea(ctx, draft.Options{Idea: idea, Seconds: seconds, Voice: c, Dir: dir, Format: format, Engine: engine, Looks: 1, On: on, Ask: s.asker(on)}))
}

// asker shows a draft's question as an "ask" event and waits for AnswerCreate.
// An "answered" event takes it away again, also when nobody answered in time.
func (s *Service) asker(on func(agent.Event)) func(context.Context, string) (string, error) {
	if on == nil {
		return nil
	}
	return func(ctx context.Context, q string) (string, error) {
		on(agent.Event{Kind: "ask", Text: q})
		defer on(agent.Event{Kind: "answered"})
		select {
		case a := <-s.answers:
			return a, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

// AnswerCreate answers the question a draft is waiting with. "" skips it.
func (s *Service) AnswerCreate(text string) {
	select {
	case s.answers <- text:
	default: // nobody is waiting any more
	}
}

func (s *Service) created(r *draft.Result, err error) (ProjectInfo, error) {
	if err != nil {
		return ProjectInfo{}, err
	}
	return s.OpenProject(r.Dir)
}

func (s *Service) newDir(title string) (string, error) {
	parent := s.Settings().SaveFolder
	if parent == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		parent = filepath.Join(home, "Videos", "Mascut")
	}
	name := Slug(title)
	dir := filepath.Join(parent, name)
	for n := 2; exists(dir); n++ {
		dir = filepath.Join(parent, fmt.Sprintf("%s-%d", name, n))
	}
	return dir, nil
}

// Drafting is the progress of a video that is still being made, or nil.
func (s *Service) Drafting(dir string) *project.Drafting { return project.DraftingOf(dir) }
