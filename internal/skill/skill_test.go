package skill

import (
	"io/fs"
	"os"
	"os/exec"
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

func TestUpgradeRefreshesSkillUnlessItWasChanged(t *testing.T) {
	ws := t.TempDir()
	if _, err := Install(ws, false); err != nil {
		t.Fatal(err)
	}
	file, stamp := filepath.Join(ws, Rel, "SKILL.md"), filepath.Join(ws, Rel, stampFile)
	built, _ := os.ReadFile(file)
	older := []byte("as an older Mascut wrote it")
	os.WriteFile(file, older, 0o644)
	os.WriteFile(stamp, []byte(sum(older)), 0o644)
	if r, err := Install(ws, true); err != nil || r.Changed {
		t.Fatal(r, err)
	}
	if now, _ := os.ReadFile(file); string(now) != string(built) {
		t.Error("an untouched SKILL.md is refreshed")
	}
	os.WriteFile(file, []byte("with a rule of my own"), 0o644)
	if r, _ := Install(ws, true); !r.Changed {
		t.Error("a changed SKILL.md is reported")
	}
	if now, _ := os.ReadFile(file); string(now) != "with a rule of my own" {
		t.Error("a changed SKILL.md is kept")
	}
}

func TestGlobalReachesCodexAndLeavesTheHomeAlone(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", os.Getenv("HOME")) // its name on Windows
	os.Mkdir(filepath.Join(home, ".codex"), 0o755)
	if err := Refresh(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude")); err == nil {
		t.Fatal("nothing is installed unasked")
	}
	if dirs, _, err := Global(); err != nil || len(dirs) != 2 {
		t.Fatal(dirs, err)
	}
	lessons := filepath.Join("references", "lessons.md")
	os.WriteFile(filepath.Join(home, Rel, lessons), []byte("learned"), 0o644)
	if _, err := Commit(home, "learned something"); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.ReadFile(filepath.Join(home, sharedRel, lessons)); string(now) != "learned" {
		t.Error("Codex gets the lessons too")
	}
	// An older Mascut put a copy where Codex would now find it twice.
	old := filepath.Join(home, codexRel)
	if err := mirror(filepath.Join(home, Rel), old); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(old, "mine.md"), []byte("by hand"), 0o644)
	if _, _, err := Global(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(old, "SKILL.md")); err == nil {
		t.Error("two copies of the skill")
	}
	if _, err := os.Stat(filepath.Join(old, "mine.md")); err != nil {
		t.Error("a file of the person was deleted")
	}
	for _, f := range []string{".git", "CLAUDE.md", "AGENTS.md"} {
		if _, err := os.Stat(filepath.Join(home, f)); err == nil {
			t.Errorf("%s does not belong in a home folder", f)
		}
	}
}

// Most computers have a git that nobody told a name. A project is made there too.
func TestCommitWithoutAGitName(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("needs git")
	}
	none := filepath.Join(t.TempDir(), "gitconfig")
	os.WriteFile(none, []byte("[user]\n\tuseConfigOnly = true\n"), 0o644) // do not guess one either
	t.Setenv("GIT_CONFIG_GLOBAL", none)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL", "EMAIL"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	ws := t.TempDir()
	if _, err := Install(ws, false); err != nil { // makes the first commit
		t.Fatal(err)
	}

	// A name that is there is used.
	os.WriteFile(none, []byte("[user]\n\tname = Ada\n\temail = ada@example.com\n"), 0o644)
	os.WriteFile(filepath.Join(ws, "AGENTS.md"), []byte("changed"), 0o644)
	if done, err := Commit(ws, "second"); err != nil || !done {
		t.Fatal(done, err)
	}
	cmd := exec.Command("git", "log", "--format=%an")
	cmd.Dir = ws
	if out, _ := cmd.Output(); string(out) != "Ada\nMascut\n" {
		t.Errorf("%q", out)
	}
}
