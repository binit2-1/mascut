package gui

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	if p.Captions.Style != "boxed" || p.Theme != "newsroom" {
		t.Fatalf("plan.json: captions %s theme %s", p.Captions.Style, p.Theme)
	}
	info, err := s.OpenProject(dir)
	if err != nil || info.CaptionStyle != "boxed" || !info.HasDraft || info.SkillDir == "" {
		t.Fatalf("info %+v %v", info, err)
	}
}

func TestAllThemesListedWithAA(t *testing.T) {
	s, _ := setup(t)
	ts, err := s.Themes()
	if err != nil || len(ts) != 9 {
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

func TestOpenPathFromPlanAndForeignVideo(t *testing.T) {
	s, dir := setup(t)
	if info, err := s.OpenPath(filepath.Join(dir, "plan.json")); err != nil || info.Dir != dir {
		t.Fatalf("plan.json: %+v %v", info, err)
	}
	foreign := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(foreign, []byte("not a video"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.OpenPath(foreign); err == nil || !strings.Contains(err.Error(), "not exported by Mascut") {
		t.Fatalf("foreign video: %v", err)
	}
}

func TestApplyEditSavesAndWatchIgnoresOwnWrites(t *testing.T) {
	s, dir := setup(t)
	before, err := s.LoadEditor(dir)
	if err != nil {
		t.Fatal(err)
	}
	pl, _ := plan.Load(filepath.Join(dir, "plan.json"))
	b := pl.Beats[0]
	changes := make(chan struct{}, 4)
	s.Watch(dir, func() { changes <- struct{}{} })
	res, err := s.ApplyEdit(dir, plan.Edit{Op: "insert", Start: b.Start, Overlay: &plan.Overlay{Type: "sticker", Text: "hey"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Ref.Kind != "overlay" || !strings.Contains(res.Plan, `"hey"`) {
		t.Fatalf("result %+v", res.Ref)
	}
	select {
	case <-changes:
		t.Fatal("our own save must not trigger a reload")
	case <-time.After(600 * time.Millisecond):
	}
	// Someone else edits plan.json: the watcher notices.
	pl2, _ := plan.Load(filepath.Join(dir, "plan.json"))
	pl2.Title = "changed by an agent"
	if err := plan.Save(filepath.Join(dir, "plan.json"), pl2); err != nil {
		t.Fatal(err)
	}
	select {
	case <-changes:
	case <-time.After(2 * time.Second):
		t.Fatal("external change not noticed")
	}
	// Undo: restoring the earlier snapshot removes the sticker.
	if res, err = s.RestorePlan(dir, before.Plan); err != nil || strings.Contains(res.Plan, `"hey"`) {
		t.Fatalf("restore: %v", err)
	}
	if _, err := s.ApplyEdit(dir, plan.Edit{Op: "set", Ref: plan.Ref{Beat: b.ID, Kind: "shot"}, Field: "type", Value: []byte(`"nonsense"`)}); err == nil {
		t.Log("unknown visual type is a validator issue, not a build error")
	}
}

func TestPeaksScaleToLoudest(t *testing.T) {
	pcm := make([]byte, 0, 16)
	for _, v := range []int16{0, 100, -400, 50, 200, 0, 0, 10} {
		pcm = append(pcm, byte(uint16(v)), byte(uint16(v)>>8))
	}
	got := peaksOf(pcm, 2)
	want := []float64{0.25, 1, 0.5, 0.03}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("peaks %v, want %v", got, want)
		}
	}
}

func TestMediaBaseServesThePreviewWithRanges(t *testing.T) {
	s, dir := setup(t)
	pl, err := plan.Load(filepath.Join(dir, "plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range pl.Beats {
		pl.Beats[i].Start, pl.Beats[i].End = float64(i)*2, float64(i+1)*2
	}
	if err := plan.Save(filepath.Join(dir, "plan.json"), pl); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PreviewDoc(dir); err != nil {
		t.Fatal(err)
	}
	base, err := s.MediaBase()
	if err != nil || !strings.HasPrefix(base, "http://127.0.0.1:") {
		t.Fatalf("base %q %v", base, err)
	}
	req, _ := http.NewRequest("GET", base+"assets/gsap.min.js", nil)
	req.Header.Set("Range", "bytes=0-9")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusPartialContent || res.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("status %d, cors %q", res.StatusCode, res.Header.Get("Access-Control-Allow-Origin"))
	}
	// Without the secret path the server refuses.
	bad := strings.Replace(base, "/studio/", "x/studio/", 1)
	if res, err := http.Get(bad + "assets/gsap.min.js"); err == nil {
		res.Body.Close()
		if res.StatusCode != http.StatusNotFound {
			t.Fatalf("unknown path: %d", res.StatusCode)
		}
	}
}

func TestEditRevisionRejectsStaleBatch(t *testing.T) {
	s, dir := setup(t)
	initial, err := s.LoadEditor(dir)
	if err != nil {
		t.Fatal(err)
	}
	first := plan.Edit{Op: "mark", T: 0, Value: []byte(`"first"`)}
	second := plan.Edit{Op: "mark", T: 0, Value: []byte(`"second"`)}
	errs := make(chan error, 2)
	for _, edit := range []plan.Edit{first, second} {
		go func() {
			_, err := s.ApplyAtRevision(dir, initial.Revision, []plan.Edit{edit})
			errs <- err
		}()
	}
	success := 0
	for range 2 {
		if err := <-errs; err == nil {
			success++
		} else if !strings.Contains(err.Error(), "project changed") {
			t.Fatal(err)
		}
	}
	p, err := plan.Load(filepath.Join(dir, "plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	if success != 1 || len(p.Markers) != 1 {
		t.Fatalf("success=%d markers=%+v", success, p.Markers)
	}
}
