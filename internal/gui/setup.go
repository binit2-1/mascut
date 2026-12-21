package gui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/audio"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
)

// Setup is how far a project has got: script, narration, word timings.
type Setup struct {
	Script      string `json:"script"`
	Beats       int    `json:"beats"`
	Narration   bool   `json:"narration"`   // audio/narration.* exists
	Transcribed bool   `json:"transcribed"` // word timings exist
	Timed       bool   `json:"timed"`       // beats have start/end (estimated or synced)
}

func (s *Service) Setup(dir string) (Setup, error) {
	pr, pl, err := load(dir)
	if err != nil {
		return Setup{}, err
	}
	text, _ := os.ReadFile(pr.ScriptPath())
	st := Setup{Script: string(text), Beats: len(pl.Beats), Timed: pl.Duration() > 0}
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

// ImportNarration copies an audio (or video) file into audio/narration.wav,
// cleaned and normalised to -14 LUFS.
func (s *Service) ImportNarration(dir, file string) error {
	pr, pl, err := load(dir)
	if err != nil {
		return err
	}
	out := narrationPath(pr, pl)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	tmp := out + ".import.wav"
	defer os.Remove(tmp)
	if err := run.FFmpeg("-i", file, "-vn", "-ac", "1", "-ar", "48000", tmp); err != nil {
		return fmt.Errorf("could not read %s: %w", filepath.Base(file), err)
	}
	if err := audio.Process(tmp, out, audio.Defaults()); err != nil {
		return err
	}
	return s.useNarration(pr, pl, out)
}

// GenerateVoice reads script.txt aloud with the free local espeak-ng voice
// (robotic, good for timing drafts).
func (s *Service) GenerateVoice(dir string) error {
	pr, pl, err := load(dir)
	if err != nil {
		return err
	}
	text, err := os.ReadFile(pr.ScriptPath())
	if err != nil || strings.TrimSpace(string(text)) == "" {
		return fmt.Errorf("write the narration script first")
	}
	out := narrationPath(pr, pl)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := audio.Espeak(string(text), out); err != nil {
		return err
	}
	if err := audio.Process(out, out, audio.Defaults()); err != nil {
		return err
	}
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
