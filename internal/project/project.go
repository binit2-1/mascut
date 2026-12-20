// Package project knows the layout of a Mascut video project folder:
//
//	plan.json          the edit plan (source of truth, you edit this)
//	plan.draft.json    the agent's first draft, frozen for `mascut learn`
//	script.txt         narration script
//	audio/             narration.wav, transcript.json
//	fonts/             optional font files used by plan.fonts
//	build/             generated engine project (do not edit)
//	renders/           MP4s, check frames, credits
package project

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/wrenlyte/mascut/internal/plan"
)

type Project struct{ Dir string }

// Open checks that dir holds a plan.json.
func Open(dir string) (*Project, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(abs, "plan.json")); err != nil {
		return nil, fmt.Errorf("%s is not a mascut project (no plan.json): run `mascut new %s` first", abs, dir)
	}
	return &Project{Dir: abs}, nil
}

func (p *Project) Path(rel ...string) string {
	return filepath.Join(append([]string{p.Dir}, rel...)...)
}

func (p *Project) PlanPath() string   { return p.Path("plan.json") }
func (p *Project) DraftPath() string  { return p.Path("plan.draft.json") }
func (p *Project) ScriptPath() string { return p.Path("script.txt") }
func (p *Project) BuildDir() string   { return p.Path("build") }
func (p *Project) RendersDir() string { return p.Path("renders") }
func (p *Project) Abs(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return p.Path(rel)
}

func (p *Project) Plan() (*plan.Plan, error) { return plan.Load(p.PlanPath()) }
func (p *Project) Save(pl *plan.Plan) error  { return plan.Save(p.PlanPath(), pl) }

// Gitignore is written into new projects so derived files stay out of git.
const Gitignore = "build/\nbuild.bak/\nrenders/\n"

// Create makes a new project folder with plan.json, script.txt, audio/,
// fonts/ and a .gitignore. The script (may be empty) is split into beats.
func Create(dir, title, format, script string) (*Project, *plan.Plan, error) {
	if _, err := os.Stat(filepath.Join(dir, "plan.json")); err == nil {
		return nil, nil, fmt.Errorf("%s already has a plan.json", dir)
	}
	if _, err := plan.LookupFormat(format); err != nil {
		return nil, nil, err
	}
	for _, d := range []string{"audio", "fonts"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			return nil, nil, err
		}
	}
	if title == "" {
		title = filepath.Base(dir)
	}
	pl := plan.FromScript(title, format, script)
	if err := os.WriteFile(filepath.Join(dir, "script.txt"), []byte(script), 0o644); err != nil {
		return nil, nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(Gitignore), 0o644); err != nil {
		return nil, nil, err
	}
	if err := plan.Save(filepath.Join(dir, "plan.json"), pl); err != nil {
		return nil, nil, err
	}
	pr, err := Open(dir)
	return pr, pl, err
}
