package gui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/audio"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/voice"
)

// Setup is how far a project has got: script, narration, word timings.
type Setup struct {
	Script      string `json:"script"`
	Beats       int    `json:"beats"`
	Lines       []Line `json:"lines"`       // the sentences, to record one again
	Narration   bool   `json:"narration"`   // audio/narration.* exists
	Transcribed bool   `json:"transcribed"` // word timings exist
	Timed       bool   `json:"timed"`       // beats have start/end (estimated or synced)
}

// Line is one sentence of the narration.
type Line struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func (s *Service) Setup(dir string) (Setup, error) {
	pr, pl, err := load(dir)
	if err != nil {
		return Setup{}, err
	}
	text, _ := os.ReadFile(pr.ScriptPath())
	st := Setup{Script: string(text), Beats: len(pl.Beats), Timed: pl.Duration() > 0}
	st.Lines = []Line{}
	for _, b := range pl.Beats {
		st.Lines = append(st.Lines, Line{b.ID, b.Text})
	}
	st.Narration = pl.Audio.Narration != "" && exists(pr.Abs(pl.Audio.Narration))
	st.Transcribed = pl.Audio.Transcript != "" && exists(pr.Abs(pl.Audio.Transcript))
	return st, nil
}

// SaveScript writes script.txt and rebuilds the beats from it: one beat per
// sentence with a placeholder visual, timed by an estimate (about 170 words
// a minute) so the preview works before there is any narration. Syncing to
// real narration replaces the estimate.
func (s *Service) SaveScript(dir, text string) error {
	pr, pl, err := load(dir)
	if err != nil {
		return err
	}
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("write the narration script first")
	}
	if err := os.WriteFile(pr.ScriptPath(), []byte(text), 0o644); err != nil {
		return err
	}
	fresh := plan.FromScript(pl.Title, pl.Format, text)
	pl.Beats = fresh.Beats
	pl.Captions.Words = nil
	EstimateTiming(pl)
	if pl.Audio.Transcript != "" {
		pipeline.KeepTimes(pr, pl)                 // Sync moves the pictures from these to the new ones
		_ = os.Remove(pr.Abs(pl.Audio.Transcript)) // old timings no longer match the script
	}
	return pr.Save(pl)
}

// EstimateTiming gives every beat a duration from its word count.
func EstimateTiming(pl *plan.Plan) {
	t := 0.0
	for i := range pl.Beats {
		d := max(1.2, float64(len(strings.Fields(pl.Beats[i].Text)))*60/170)
		d = float64(int(d*100+0.5)) / 100
		pl.Beats[i].Start, pl.Beats[i].End = t, t+d
		t += d
	}
}

// ImportNarration cleans a person's recording and puts it into the project:
// the whole script, or only the sentence line. In a timed video the pictures
// move along with their words. It returns what changed, in plain words.
func (s *Service) ImportNarration(ctx context.Context, dir, file, clean, line string) (string, error) {
	pr, pl, err := load(dir)
	if err != nil {
		return "", err
	}
	if clean == "off" {
		clean = ""
	}
	if line != "" {
		if err := pipeline.NewLine(ctx, pr, line, "", file, clean); err != nil {
			return "", err
		}
		return "Only this line was replaced. What comes after it moved along.", nil
	}
	if pl.Audio.Transcript != "" && exists(pr.Abs(pl.Audio.Transcript)) && len(pl.Beats) > 0 {
		rep, err := pipeline.NewRecording(pr, file, clean)
		if err != nil {
			return "", err
		}
		return rep.String(), nil
	}
	out := narrationPath(pr, pl)
	if err := pipeline.ImportNarration(file, out, clean); err != nil {
		return "", err
	}
	pl.Audio.Voice = nil // a person
	return "", s.useNarration(pr, pl, out)
}

// GenerateVoice reads script.txt aloud with the chosen voice.
func (s *Service) GenerateVoice(ctx context.Context, dir string, c voice.Choice) error {
	pr, pl, err := load(dir)
	if err != nil {
		return err
	}
	text, err := os.ReadFile(pr.ScriptPath())
	if err != nil || strings.TrimSpace(string(text)) == "" {
		return fmt.Errorf("write the narration script first")
	}
	out := narrationPath(pr, pl)
	raw := out + ".voice.wav" // a failed reading leaves the old narration alone
	defer os.Remove(raw)
	if err := voice.Say(ctx, c, string(text), raw, 0); err != nil {
		return err
	}
	if err := audio.Process(raw, out, audio.Defaults()); err != nil {
		return err
	}
	pl.Audio.Language = c.Language
	pl.Audio.Voice = &plan.Reader{Engine: c.Engine, Voice: c.Voice}
	return s.useNarration(pr, pl, out)
}

// SyncToNarration transcribes the narration locally and times every beat to
// the spoken words.
func (s *Service) SyncToNarration(dir string) error {
	pr, pl, err := load(dir)
	if err != nil {
		return err
	}
	if pl.Audio.Narration == "" || !exists(pr.Abs(pl.Audio.Narration)) {
		return fmt.Errorf("add narration first (import a recording or generate a voice)")
	}
	if pl.Audio.Transcript == "" {
		pl.Audio.Transcript = "audio/transcript.json"
	}
	if err := pipeline.Transcribe(pr, pl, ""); err != nil {
		return err
	}
	return pipeline.Sync(pr, pl)
}

func (s *Service) useNarration(pr *project.Project, pl *plan.Plan, out string) error {
	rel, err := filepath.Rel(pr.Dir, out)
	if err != nil {
		return err
	}
	pl.Audio.Narration = rel
	pl.Captions.Words = nil
	if pl.Audio.Transcript != "" {
		_ = os.Remove(pr.Abs(pl.Audio.Transcript)) // timings were for the old audio
	}
	return pr.Save(pl)
}

func narrationPath(pr *project.Project, pl *plan.Plan) string {
	if pl.Audio.Narration != "" && strings.EqualFold(filepath.Ext(pl.Audio.Narration), ".wav") {
		return pr.Abs(pl.Audio.Narration)
	}
	return pr.Path("audio", "narration.wav")
}

func load(dir string) (*project.Project, *plan.Plan, error) {
	pr, err := project.Open(dir)
	if err != nil {
		return nil, nil, err
	}
	pl, err := pr.Plan()
	return pr, pl, err
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
