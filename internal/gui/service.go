// Package gui is the GUI's backend. It exposes plain methods over the same
// packages the CLI uses (plan, theme, learn, pipeline), so the GUI and the
// terminal edit the same files and cannot drift. The Wails app in gui/ only
// wraps this service.
package gui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wrenlyte/mascut/internal/learn"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/skill"
	"github.com/wrenlyte/mascut/internal/theme"
)

// Service holds the GUI's state: just where settings live.
type Service struct {
	SettingsPath string
}

// New uses ~/.config/mascut/gui.json for settings.
func New() *Service {
	dir, _ := os.UserConfigDir()
	return &Service{SettingsPath: filepath.Join(dir, "mascut", "gui.json")}
}

// Settings are the GUI's own preferences (not part of any video).
type Settings struct {
	Theme       string `json:"theme"`
	LastProject string `json:"lastProject"`
}

func (s *Service) Settings() Settings {
	st := Settings{Theme: "catppuccin-mocha"}
	if b, err := os.ReadFile(s.SettingsPath); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	return st
}

func (s *Service) SaveSettings(st Settings) error {
	if _, err := theme.Load(st.Theme); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.SettingsPath), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(st, "", "  ")
	return os.WriteFile(s.SettingsPath, b, 0o644)
}

// ThemeInfo is a theme plus its accessibility result.
type ThemeInfo struct {
	theme.Theme
	AAFailures []string `json:"aaFailures"`
}

func (s *Service) Themes() ([]ThemeInfo, error) {
	var out []ThemeInfo
	for _, id := range theme.List() {
		t, err := theme.Load(id)
		if err != nil {
			return nil, err
		}
		fails := theme.CheckAA(t)
		if fails == nil {
			fails = []string{} // JSON [] rather than null for the frontend
		}
		out = append(out, ThemeInfo{Theme: *t, AAFailures: fails})
	}
	return out, nil
}

func (s *Service) CaptionStyles() ([]theme.CaptionStyle, error) {
	var out []theme.CaptionStyle
	for _, id := range theme.ListCaptions() {
		c, err := theme.LoadCaption(id)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, nil
}

// ProjectInfo summarises a video project for the sidebar.
type ProjectInfo struct {
	Dir          string  `json:"dir"`
	Title        string  `json:"title"`
	Format       string  `json:"format"`
	Theme        string  `json:"theme"`
	CaptionStyle string  `json:"captionStyle"`
	Beats        int     `json:"beats"`
	Duration     float64 `json:"duration"`
	HasDraft     bool    `json:"hasDraft"`
	SkillDir     string  `json:"skillDir"`
}

func (s *Service) OpenProject(dir string) (ProjectInfo, error) {
	pr, err := project.Open(dir)
	if err != nil {
		return ProjectInfo{}, err
	}
	pl, err := pr.Plan()
	if err != nil {
		return ProjectInfo{}, err
	}
	info := ProjectInfo{Dir: pr.Dir, Title: pl.Title, Format: pl.Format, Theme: pl.Theme,
		CaptionStyle: pl.Captions.Style, Beats: len(pl.Beats), Duration: pl.Duration()}
	_, err = os.Stat(pr.DraftPath())
	info.HasDraft = err == nil
	info.SkillDir, _ = skill.Dir(pr.Dir)
	st := s.Settings()
	st.LastProject = pr.Dir
	_ = s.SaveSettings(st)
	return info, nil
}

// SetCaptionStyle writes the caption style into the project's plan.json, the
// same file the CLI and the agent read. The video's colours stay whatever
// plan.json says; the theme picker in this app is for the app itself.
func (s *Service) SetCaptionStyle(dir, captionID string) error {
	if _, err := theme.LoadCaption(captionID); err != nil {
		return err
	}
	pr, err := project.Open(dir)
	if err != nil {
		return err
	}
	pl, err := pr.Plan()
	if err != nil {
		return err
	}
	pl.Captions.Style = captionID
	return pr.Save(pl)
}

// Background is the saved app theme's background colour, so the native
// window matches the theme before the web view paints (no dark flash on
// light themes).
func (s *Service) Background() (r, g, b uint8) {
	r, g, b = 30, 30, 46 // Catppuccin Mocha base
	t, err := theme.Load(s.Settings().Theme)
	if err != nil {
		return
	}
	var x, y, z uint8
	if n, _ := fmt.Sscanf(t.Color("bg"), "#%02x%02x%02x", &x, &y, &z); n == 3 {
		return x, y, z
	}
	return
}

// LessonProposal is one lesson for the review screen.
type LessonProposal struct {
	Key      string   `json:"key"`
	Text     string   `json:"text"`
	Evidence []string `json:"evidence"`
	Diff     string   `json:"diff"`
}

type LessonReview struct {
	Changes        []string         `json:"changes"`
	Lessons        []LessonProposal `json:"lessons"`
	Promotable     []learn.Entry    `json:"promotable"`
	AlreadyLearned bool             `json:"alreadyLearned"`
	Current        []learn.Entry    `json:"current"` // lessons already in lessons.md
}

func (s *Service) open(dir string) (*learn.Session, error) {
	sd, err := skill.Dir(dir)
	if err != nil {
		return nil, err
	}
	return learn.Open(dir, sd)
}

// Lessons proposes lessons for a project without changing anything.
func (s *Service) Lessons(dir string) (LessonReview, error) {
	ses, err := s.open(dir)
	if err != nil {
		return LessonReview{}, err
	}
	r := LessonReview{AlreadyLearned: ses.AlreadyLearned(), Promotable: ses.Promotable(), Current: learn.Parse(ses.LessonsMD)}
	for _, c := range ses.Changes {
		r.Changes = append(r.Changes, c.String())
	}
	for _, l := range ses.Lessons {
		r.Lessons = append(r.Lessons, LessonProposal{l.Key, l.Text, l.Evidence, ses.Hunk(l).String()})
	}
	return r, nil
}

// Decision is what the human chose on the review screen.
type Decision struct {
	Approve    []string `json:"approve"`    // lesson keys
	Promote    []string `json:"promote"`    // lesson keys to move into SKILL.md
	SaveGolden bool     `json:"saveGolden"` // keep the final plan as a regression example
}

// ApplyDecision writes only what the human approved and commits it.
func (s *Service) ApplyDecision(dir string, d Decision) (string, error) {
	ses, err := s.open(dir)
	if err != nil {
		return "", err
	}
	want := map[string]bool{}
	for _, k := range d.Approve {
		want[k] = true
	}
	n := 0
	for _, l := range ses.Lessons {
		if want[l.Key] {
			ses.Approve(l)
			n++
		}
	}
	promote := map[string]bool{}
	for _, k := range d.Promote {
		promote[k] = true
	}
	p := 0
	for _, e := range ses.Promotable() {
		if promote[e.Key] {
			ses.Promote(e)
			p++
		}
	}
	if d.SaveGolden {
		if err := ses.SaveGolden(filepath.Base(dir)); err != nil {
			return "", err
		}
	}
	committed, err := ses.Save()
	if err != nil {
		return "", err
	}
	msg := fmt.Sprintf("Applied %d lesson(s) and %d promotion(s).", n, p)
	if committed {
		msg += " Committed to the workspace git."
	}
	return msg, nil
}
