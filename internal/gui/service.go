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
	"sync"

	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/skill"
	"github.com/wrenlyte/mascut/internal/theme"
	"github.com/wrenlyte/mascut/internal/voice"
)

// Service holds the GUI's state: just where settings live.
type Service struct {
	SettingsPath string
	preview      preview
	watch        watcher
	media        mediaServer
	proxies      previewCache
	posterMu     sync.Mutex
	found        found
	answers      chan string // to the question a draft is waiting with
	decisions    chan draft.Decision
	allowed      chan bool
}

// New uses ~/.config/mascut/gui.json for settings.
func New() *Service {
	dir, _ := os.UserConfigDir()
	return &Service{SettingsPath: filepath.Join(dir, "mascut", "gui.json"), answers: make(chan string), decisions: make(chan draft.Decision), allowed: make(chan bool, 1)}
}

// Settings are the GUI's own preferences (not part of any video).
type Settings struct {
	Theme       string       `json:"theme"`
	LastProject string       `json:"lastProject"`
	Recent      []string     `json:"recent"`     // project folders, newest first
	SaveFolder  string       `json:"saveFolder"` // where exports go; empty = ask each time
	Voice       voice.Choice `json:"voice"`      // the voice used last
}

// maxRecent is how many projects the home screen remembers.
const maxRecent = 20

func (s *Service) Settings() Settings {
	st := Settings{Theme: "studio-dark"}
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
	Modified     int64   `json:"modified"` // plan modification time in milliseconds
	SkillDir     string  `json:"skillDir"`
	ThumbnailOf  string  `json:"thumbnailOf,omitempty"` // the video it was made for
}

// OpenPath opens a project from what the person picked: the project folder,
// its plan.json, or a video Mascut exported from it.
func (s *Service) OpenPath(path string) (ProjectInfo, error) {
	st, err := os.Stat(path)
	if err != nil {
		return ProjectInfo{}, err
	}
	switch {
	case st.IsDir():
		return s.OpenProject(path)
	case filepath.Base(path) == "plan.json":
		return s.OpenProject(filepath.Dir(path))
	}
	dir, made := run.ProjectOf(path)
	if made && dir == "" {
		return ProjectInfo{}, fmt.Errorf("%s was made on another computer, or before Mascut's settings were cleared. Pick the plan.json in its project folder instead", filepath.Base(path))
	}
	if dir == "" {
		return ProjectInfo{}, fmt.Errorf("%s was not exported by Mascut, so there is no project to open. Pick a video Mascut made, or the plan.json in a project folder", filepath.Base(path))
	}
	if _, err := os.Stat(filepath.Join(dir, "plan.json")); err != nil {
		return ProjectInfo{}, fmt.Errorf("this video was made from %s, but that project folder is gone or was moved", dir)
	}
	return s.OpenProject(dir)
}

func (s *Service) OpenProject(dir string) (ProjectInfo, error) {
	info, err := describe(dir)
	if err != nil {
		return info, err
	}
	if info.ThumbnailOf != "" {
		return info, nil // it belongs to its video, not among the projects
	}
	st := s.Settings()
	st.LastProject = info.Dir
	st.Recent = remember(st.Recent, info.Dir)
	_ = s.SaveSettings(st)
	return info, nil
}

// describe reads a project's summary without touching settings.
func describe(dir string) (ProjectInfo, error) {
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
	if st, err := os.Stat(pr.PlanPath()); err == nil {
		info.Modified = st.ModTime().UnixMilli()
	}
	_, err = os.Stat(pr.DraftPath())
	info.HasDraft = err == nil
	info.SkillDir, _ = skill.Dir(pr.Dir)
	info.ThumbnailOf = thumbnailOf(pr.Dir)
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
