// Package skill installs the mascut-video skill pack into a video workspace
// and keeps it under git, so every change the learning loop makes is
// reviewable and reversible.
package skill

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut"
)

// Rel is where the skill lives inside a workspace (Claude Code reads it there;
// AGENTS.md points Codex at the same files).
const Rel = ".claude/skills/mascut-video"

// owned are files Mascut may overwrite on --upgrade. SKILL.md, lessons.md and
// examples/ hold learned or approved content and are never overwritten.
var owned = map[string]bool{
	"NOTICE.md":                    true,
	"references/fireship-study.md": true,
	"references/script.md":         true,
	"references/shots.md":          true,
	"references/assets.md":         true,
	"references/plan-schema.md":    true,
	"references/motion.md":         true,
	"references/audio.md":          true,
	"references/formats.md":        true,
	"references/character.md":      true,
	"references/collage.md":        true,
	"references/editing.md":        true,
	"references/memes.md":          true,
}

// Result reports what Install did.
type Result struct {
	Written, Kept []string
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
		return r.write(mascut.Files, p, filepath.Join(skillDir, rel), rel, upgrade && owned[rel])
	})
	if err != nil {
		return r, err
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
	if _, err := exec.LookPath("git"); err != nil {
		return false, nil
	}
	git := func(args ...string) (string, error) {
		cmd := exec.Command("git", args...)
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
