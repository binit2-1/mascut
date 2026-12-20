package skill

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallKeepsLearnedFiles(t *testing.T) {
	ws := t.TempDir()
	if _, err := Install(ws, false); err != nil {
		t.Fatal(err)
	}
	lessons := filepath.Join(ws, Rel, "references", "lessons.md")
	guide := filepath.Join(ws, Rel, "references", "style-guide.md")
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
