package skill

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut"
)

func TestInstallKeepsLearnedFiles(t *testing.T) {
	ws := t.TempDir()
	if _, err := Install(ws, false); err != nil {
		t.Fatal(err)
	}
	lessons := filepath.Join(ws, Rel, "references", "lessons.md")
	guide := filepath.Join(ws, Rel, "references", "shots.md")
	for _, f := range []string{lessons, guide, filepath.Join(ws, Rel, "SKILL.md"), filepath.Join(ws, "AGENTS.md")} {
		if _, err := os.Stat(f); err != nil {
			t.Fatalf("missing %s", f)
		}
	}
	os.WriteFile(lessons, []byte("learned"), 0o644)
	os.WriteFile(guide, []byte("old guide"), 0o644)

	if _, err := Install(ws, true); err != nil { // upgrade
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(lessons); string(b) != "learned" {
		t.Fatal("upgrade must never overwrite lessons.md")
	}
	if b, _ := os.ReadFile(guide); string(b) == "old guide" {
		t.Fatal("upgrade should refresh the Mascut-owned style guide")
	}
	d, err := Dir(filepath.Join(ws, "some", "project"))
	if err != nil || d != filepath.Join(ws, Rel) {
		t.Fatalf("Dir: %v %v", d, err)
	}
}

// A guide missing from owned would never reach a workspace that has an older copy.
func TestUpgradeRefreshesEveryGuide(t *testing.T) {
	files, err := fs.Glob(mascut.Files, "templates/skill/references/*.md")
	if err != nil || len(files) == 0 {
		t.Fatal("no guides found", err)
	}
	main, err := fs.ReadFile(mascut.Files, "templates/skill/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		rel := strings.TrimPrefix(f, "templates/skill/")
		if want := rel != "references/lessons.md"; owned[rel] != want {
			t.Errorf("%s: refreshed on upgrade is %v, want %v", rel, owned[rel], want)
		}
		if !strings.Contains(string(main), "`"+rel+"`") {
			t.Errorf("SKILL.md does not list %s", rel)
		}
	}
}
