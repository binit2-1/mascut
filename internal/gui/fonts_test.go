package gui

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/wrenlyte/mascut"
	"github.com/wrenlyte/mascut/internal/compile/studio"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
)

func TestProjectFontIsAppliedAndIncludedInRender(t *testing.T) {
	s, dir := setup(t)
	pr, err := project.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	p, err := pr.Plan()
	if err != nil {
		t.Fatal(err)
	}
	EstimateTiming(p)
	if err := pr.Save(p); err != nil {
		t.Fatal(err)
	}
	original, err := fs.ReadFile(mascut.Files, "assets/fonts/Anton-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "Anton.ttf")
	if err := os.WriteFile(src, original, 0o644); err != nil {
		t.Fatal(err)
	}
	current, err := s.LoadEditor(dir)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := s.ImportFont(dir, current.Revision, src, plan.Ref{Beat: p.Beats[0].ID, Kind: "shot"})
	if err != nil {
		t.Fatal(err)
	}
	var preview studio.Doc
	if err := json.Unmarshal([]byte(imported.Edit.Doc), &preview); err != nil {
		t.Fatal(err)
	}
	if preview.Beats[0].Visual.Typeface != imported.Font || preview.Fonts[imported.Font].URL == "" {
		t.Fatal("the editor did not receive the imported font and title assignment")
	}
	p, err = pr.Plan()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}
	out, doc, err := pipeline.StudioBundle(pr, p)
	if err != nil {
		t.Fatal(err)
	}
	url := doc.Fonts[imported.Font].URL
	if _, err := os.Stat(out.Copies[url]); err != nil {
		t.Fatalf("the export cannot read its project copy: %v", err)
	}
}
