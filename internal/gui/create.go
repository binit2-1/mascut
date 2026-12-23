package gui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/voice"
)

// NewVideo says what to make: from a recording (Audio), or from a line of text
// (Idea), which Mascut writes a script for and reads aloud.
type NewVideo struct {
	Audio    string       `json:"audio"`
	Idea     string       `json:"idea"`
	Seconds  float64      `json:"seconds"` // 0: taken from the idea
	Voice    voice.Choice `json:"voice"`
	Language string       `json:"language"` // of the recording
	Format   string       `json:"format"`
	Engine   string       `json:"engine"`

	Background     plan.Background `json:"background"`
	BackgroundFile string          `json:"backgroundFile"` // a picture or video of your own

	Character string `json:"character"` // id of a saved character that tells the story

	OwnOnly bool `json:"ownOnly"` // no memes, photos, logos or clips from the internet

	Mine []draft.Mine `json:"mine"` // the person's own pictures and clips

	Sounds bool   `json:"sounds"` // a few sound effects
	Music  string `json:"music"`  // a mood; empty: none

	Approve bool `json:"approve"` // stop for a person to approve the script and the shots
}

// CreateVideo makes a new project with a whole first draft. It goes into the
// save folder, or Videos/Mascut.
func (s *Service) CreateVideo(ctx context.Context, v NewVideo, on func(agent.Event)) (ProjectInfo, error) {
	name := strings.TrimSuffix(filepath.Base(v.Audio), filepath.Ext(v.Audio))
	if v.Audio == "" {
		words := strings.Fields(v.Idea)
		name = strings.Join(words[:min(6, len(words))], " ")
	}
	dir, err := s.newDir(name)
	if err != nil {
		return ProjectInfo{}, err
	}
	o := draft.Options{Audio: v.Audio, Idea: v.Idea, Seconds: v.Seconds, Voice: v.Voice, Language: v.Language, Dir: dir, Format: v.Format, Engine: v.Engine, Looks: 1,
		Background: v.Background, BackgroundFile: v.BackgroundFile, Character: v.Character, OwnOnly: v.OwnOnly, Mine: v.Mine, Sounds: v.Sounds, Music: v.Music, On: on, Ask: s.asker(on)}
	if v.Approve {
		o.Review = s.reviewer(on)
	}
	if v.Audio != "" {
		return s.created(draft.FromAudio(ctx, o))
	}
	return s.created(draft.FromIdea(ctx, o))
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

// reviewer shows what is to be approved as a "review" event and waits for
// ReviewCreate, for as long as it takes.
func (s *Service) reviewer(on func(agent.Event)) func(context.Context, draft.Review) (draft.Decision, error) {
	return func(ctx context.Context, r draft.Review) (draft.Decision, error) {
		on(draft.ReviewEvent(r))
		defer on(agent.Event{Kind: "reviewed"})
		select {
		case d := <-s.decisions:
			return d, nil
		case <-ctx.Done():
			return draft.Decision{}, ctx.Err()
		}
	}
}

// ReviewCreate approves what a draft is waiting with, or asks for a change.
func (s *Service) ReviewCreate(d draft.Decision) {
	select {
	case s.decisions <- d:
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
