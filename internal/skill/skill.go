// Package skill installs the mascut-video skill pack into a video workspace
// and keeps it under git, so every change the learning loop makes is
// reviewable and reversible.
package skill

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut"
	"github.com/wrenlyte/mascut/internal/proc"
)

// Rel is where the skill lives inside a workspace (Claude Code reads it there;
// AGENTS.md points Codex at the same files).
const Rel = ".claude/skills/mascut-video"

// owned are the files that are Mascut's alone: Install refreshes them on
// --upgrade, and Mascut itself always reads its built-in ones. lessons.md and
// examples/ hold learned or approved content and are never overwritten.
// SKILL.md may have learned rules too: it is refreshed only while it is still
// as Mascut wrote it.
var owned = map[string]bool{
	"NOTICE.md":                     true,
	"references/fireship-study.md":  true,
	"references/script.md":          true,
	"references/shots.md":           true,
	"references/assets.md":          true,
	"references/plan-schema.md":     true,
	"references/motion.md":          true,
	"references/audio.md":           true,
	"references/sound-study.md":     true,
	"references/formats.md":         true,
	"references/character.md":       true,
	"references/character-study.md": true,
	"references/collage.md":         true,
	"references/editing.md":         true,
	"references/memes.md":           true,
}

// Result reports what Install did.
type Result struct {
	Written, Kept []string
	Changed       bool // SKILL.md was changed here, so it was not refreshed
	Committed     bool
}

// Install writes the skill pack, CLAUDE.md and AGENTS.md into workspace.
func Install(workspace string, upgrade bool) (Result, error) {
	var r Result
	skillDir := filepath.Join(workspace, Rel)
	err := fs.WalkDir(mascut.Files, "templates/skill", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(p, "templates/skill/")
		dst := filepath.Join(skillDir, rel)
		over := upgrade && owned[rel]
		if rel == "SKILL.md" && upgrade {
			if now, err := os.ReadFile(dst); err == nil {
				ours, _ := os.ReadFile(filepath.Join(skillDir, stampFile))
				over = strings.TrimSpace(string(ours)) == sum(now)
				built, _ := fs.ReadFile(mascut.Files, p)
				r.Changed = !over && !bytes.Equal(now, built)
			}
		}
		if err := r.write(mascut.Files, p, dst, rel, over); err != nil || rel != "SKILL.md" || !slices.Contains(r.Written, rel) {
			return err
		}
		data, err := fs.ReadFile(mascut.Files, p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(skillDir, stampFile), []byte(sum(data)+"\n"), 0o644)
	})
	if err != nil {
		return r, err
	}
	if home, err := os.UserHomeDir(); err == nil && samePath(home, workspace) {
		return r, nil // the skill for every folder: no notes in, and no git over, somebody's home
	}
	for _, f := range []string{"CLAUDE.md", "AGENTS.md"} {
		if err := r.write(mascut.Files, "templates/"+f, filepath.Join(workspace, f), f, false); err != nil {
			return r, err
		}
	}
	if len(r.Written) > 0 {
		r.Committed, err = Commit(workspace, "mascut skill install: "+strings.Join(r.Written, ", "))
	}
	return r, err
}

func (r *Result) write(fsys fs.FS, src, dst, rel string, overwrite bool) error {
	if _, err := os.Stat(dst); err == nil && !overwrite {
		r.Kept = append(r.Kept, rel)
		return nil
	}
	data, err := fs.ReadFile(fsys, src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	r.Written = append(r.Written, rel)
	return os.WriteFile(dst, data, 0o644)
}

// stampFile remembers what SKILL.md looked like when Mascut wrote it.
const stampFile = ".installed"

func sum(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

func samePath(a, b string) bool {
	x, err1 := filepath.Abs(a)
	y, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && x == y
}

// Codex looks for its own skills here, below the home folder.
const codexRel = ".codex/skills/mascut-video"

// Global installs the skill for every folder: Claude Code reads it from the
// home folder, and Codex gets the same files when it is there. It returns the
// folders it wrote.
func Global() ([]string, Result, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, Result{}, err
	}
	r, err := Install(home, true)
	if err != nil {
		return nil, r, err
	}
	dirs := []string{filepath.Join(home, Rel)}
	if _, err := os.Stat(filepath.Join(home, ".codex")); err == nil {
		to := filepath.Join(home, codexRel)
		if err := mirror(dirs[0], to); err != nil {
			return dirs, r, err
		}
		dirs = append(dirs, to)
	}
	return dirs, r, nil
}

// Refresh brings an installed global skill up to date, and does nothing when
// there is none.
func Refresh() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(home, Rel, "SKILL.md")); err != nil {
		return nil
	}
	_, _, err = Global()
	return err
}

// mirror copies the files of one skill folder over another.
func mirror(from, to string) error {
	return filepath.WalkDir(from, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		dst := filepath.Join(to, rel)
		if now, err := os.ReadFile(dst); err == nil && bytes.Equal(now, data) {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
}

// Dir finds the skill pack for a project folder by walking up to a
// workspace that has one.
func Dir(start string) (string, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for d := abs; ; d = filepath.Dir(d) {
		if st, err := os.Stat(filepath.Join(d, Rel, "SKILL.md")); err == nil && !st.IsDir() {
			return filepath.Join(d, Rel), nil
		}
		if filepath.Dir(d) == d {
			return "", fmt.Errorf("no %s found above %s: run `mascut skill install <workspace>`", Rel, abs)
		}
	}
}

// Commit stages the skill pack and agent files in the workspace's git repo
// (creating one if needed) and commits them. It returns false if git is not
// installed or nothing changed.
func Commit(workspace, msg string) (bool, error) {
	if home, err := os.UserHomeDir(); err == nil && samePath(home, workspace) {
		return false, Refresh() // never a git repository out of a home folder
	}
	if _, err := exec.LookPath("git"); err != nil {
		return false, nil
	}
	git := func(args ...string) (string, error) {
		cmd := proc.Command("git", args...)
		cmd.Dir = workspace
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if _, err := git("rev-parse", "--git-dir"); err != nil {
		if out, err := git("init", "-q"); err != nil {
			return false, fmt.Errorf("git init: %s", out)
		}
	}
	paths := []string{Rel}
	for _, f := range []string{"CLAUDE.md", "AGENTS.md"} {
		if _, err := os.Stat(filepath.Join(workspace, f)); err == nil {
			paths = append(paths, f)
		}
	}
	if out, err := git(append([]string{"add", "--"}, paths...)...); err != nil {
		return false, fmt.Errorf("git add: %s", out)
	}
	if _, err := git("diff", "--cached", "--quiet"); err == nil {
		return false, nil // nothing staged
	}
	if out, err := git("commit", "-q", "-m", msg); err != nil {
		return false, fmt.Errorf("git commit: %s", out)
	}
	return true, nil
}
