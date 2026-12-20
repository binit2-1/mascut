package gui

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestNewProjectRecentAndForget(t *testing.T) {
	s, _ := setup(t)
	parent := t.TempDir()
	info, err := s.NewProject(parent, "Why Rust Is Fast!", "portrait")
	if err != nil {
		t.Fatal(err)
	}
	if info.Dir != filepath.Join(parent, "why-rust-is-fast") || info.Format != "portrait" {
		t.Fatalf("info %+v", info)
	}
	if _, err := s.NewProject(parent, "Why Rust Is Fast!", "portrait"); err == nil {
		t.Fatal("creating over an existing folder should fail")
	}
	second, _ := s.NewProject(parent, "Second", "vertical")
	rec := s.RecentProjects()
	if len(rec) != 2 || rec[0].Dir != second.Dir {
		t.Fatalf("recent should be newest first: %+v", rec)
	}
	if err := s.ForgetProject(second.Dir); err != nil || len(s.RecentProjects()) != 1 {
		t.Fatal("forget did not remove the project from the list")
	}
}

func TestSaveFolderAndExportPath(t *testing.T) {
	s, dir := setup(t)
	if p, _ := s.ExportPath(dir); p != "" {
		t.Fatal("without a save folder the app must ask")
	}
	if err := s.SetSaveFolder("/does/not/exist"); err == nil {
		t.Fatal("a missing folder should be refused")
	}
	out := t.TempDir()
	if err := s.SetSaveFolder(out); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.ExportPath(dir); p != filepath.Join(out, "vid-vertical.mp4") {
		t.Fatalf("export path %q", p)
	}
}

func TestSetFormatAcceptsAliases(t *testing.T) {
	s, dir := setup(t)
	if err := s.SetFormat(dir, "reels"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFormat(dir, "cinema"); err == nil {
		t.Fatal("unknown format should be refused")
	}
	p, _ := plan.Load(filepath.Join(dir, "plan.json"))
	if p.Format != "vertical" {
		t.Fatalf("format %q", p.Format)
	}
}

func TestPreviewDocAndHandler(t *testing.T) {
	s, dir := setup(t)
	pl, _ := plan.Load(filepath.Join(dir, "plan.json"))
	for i := range pl.Beats {
		pl.Beats[i].Start, pl.Beats[i].End = float64(i), float64(i+1)
		pl.Beats[i].Visual = plan.Visual{Type: "keyword", Text: "HI"}
	}
	plan.Save(filepath.Join(dir, "plan.json"), pl)
	doc, err := s.PreviewDoc(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc, `"width":1080`) {
		t.Fatalf("doc: %.120s", doc)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/studio/assets/mascut-render.js", nil))
	if rec.Code != 200 || rec.Body.Len() == 0 {
		t.Fatalf("handler: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/studio/../plan.json", nil))
	if rec.Code != 404 {
		t.Fatalf("paths outside the bundle must 404, got %d", rec.Code)
	}
}
