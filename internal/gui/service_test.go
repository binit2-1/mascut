package gui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/skill"
)

func setup(t *testing.T) (*Service, string) {
	t.Helper()
	ws := t.TempDir()
	if _, err := skill.Install(ws, false); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(ws, "vid")
	os.MkdirAll(dir, 0o755)
	draft := plan.FromScript("Vid", "vertical", "First idea here. Second idea here.")
	plan.Save(filepath.Join(dir, "plan.draft.json"), draft)
	final := plan.FromScript("Vid", "vertical", "First idea here. Second idea here.")
	final.Beats[1].Overlays = []plan.Overlay{{Type: "label", Text: "lol"}}
	plan.Save(filepath.Join(dir, "plan.json"), final)
	return &Service{SettingsPath: filepath.Join(t.TempDir(), "gui.json")}, dir
}

func TestSettingsPersistAndRejectUnknownTheme(t *testing.T) {
	s, _ := setup(t)
	if s.Settings().Theme != "catppuccin-mocha" {
		t.Fatal("default theme should be Catppuccin Mocha")
	}
	if err := s.SaveSettings(Settings{Theme: "nord"}); err != nil {
		t.Fatal(err)
	}
	if s.Settings().Theme != "nord" {
		t.Fatal("theme not persisted")
	}
	if err := s.SaveSettings(Settings{Theme: "neon"}); err == nil {
		t.Fatal("unknown theme should be refused")
	}
}

func TestSetCaptionStyleLeavesVideoThemeAlone(t *testing.T) {
	s, dir := setup(t)
	if err := s.SetCaptionStyle(dir, "boxed"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCaptionStyle(dir, "nope"); err == nil {
		t.Fatal("unknown caption style should be refused")
	}
	p, _ := plan.Load(filepath.Join(dir, "plan.json"))
	if p.Captions.Style != "boxed" || p.Theme != "catppuccin-mocha" {
		t.Fatalf("plan.json: captions %s theme %s", p.Captions.Style, p.Theme)
	}
	info, err := s.OpenProject(dir)
	if err != nil || info.CaptionStyle != "boxed" || !info.HasDraft || info.SkillDir == "" {
		t.Fatalf("info %+v %v", info, err)
	}
}

func TestLessonsReviewAndApply(t *testing.T) {
	s, dir := setup(t)
	r, err := s.Lessons(dir)
	if err != nil || len(r.Lessons) != 1 || r.Lessons[0].Key != "overlays:more" {
		t.Fatalf("review %+v %v", r, err)
	}
	if msg, err := s.ApplyDecision(dir, Decision{}); err != nil || msg == "" {
		t.Fatal(err)
	}
	r, _ = s.Lessons(dir)
	if len(r.Current) != 0 {
		t.Fatal("nothing approved, nothing written")
	}
	// New edit so the pair is new again, then approve.
	p, _ := plan.Load(filepath.Join(dir, "plan.json"))
	p.Title = "Vid 2"
	plan.Save(filepath.Join(dir, "plan.json"), p)
	if _, err := s.ApplyDecision(dir, Decision{Approve: []string{"overlays:more"}, SaveGolden: true}); err != nil {
		t.Fatal(err)
	}
	r, _ = s.Lessons(dir)
	if len(r.Current) != 1 || r.Current[0].Key != "overlays:more" {
		t.Fatalf("current %+v", r.Current)
	}
}

func TestAllThemesListedWithAA(t *testing.T) {
	s, _ := setup(t)
	ts, err := s.Themes()
	if err != nil || len(ts) != 8 {
		t.Fatalf("%d themes, %v", len(ts), err)
	}
	for _, th := range ts {
		if th.AAFailures == nil {
			t.Errorf("%s: AAFailures must be [] not null (frontend reads .length)", th.ID)
		}
		if len(th.AAFailures) != 0 {
			t.Errorf("%s fails AA: %v", th.ID, th.AAFailures)
		}
	}
}

func TestBackgroundFollowsAppTheme(t *testing.T) {
	s, _ := setup(t)
	if r, g, b := s.Background(); r != 0x1e || g != 0x1e || b != 0x2e {
		t.Fatalf("mocha bg = %02x%02x%02x", r, g, b)
	}
	s.SaveSettings(Settings{Theme: "catppuccin-latte"})
	if r, g, b := s.Background(); r != 0xef || g != 0xf1 || b != 0xf5 {
		t.Fatalf("latte bg = %02x%02x%02x", r, g, b)
	}
}
