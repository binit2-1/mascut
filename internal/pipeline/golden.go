package pipeline

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wrenlyte/mascut/internal/compile/hyperframes"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/theme"
	"github.com/wrenlyte/mascut/internal/transcript"
	"github.com/wrenlyte/mascut/internal/validate"
)

// SyntheticWords spreads each beat's words evenly over the beat, for plans
// that have no recording yet (golden examples, quick previews).
func SyntheticWords(p *plan.Plan) []transcript.Word {
	var out []transcript.Word
	for _, b := range p.Beats {
		words := strings.Fields(b.Text)
		if len(words) == 0 {
			continue
		}
		step := (b.End - b.Start) * 0.9 / float64(len(words))
		for i, w := range words {
			s := b.Start + step*float64(i)
			out = append(out, transcript.Word{Text: w, Start: s, End: s + step})
		}
	}
	return out
}

// GoldenResult is the outcome for one example plan.
type GoldenResult struct {
	Name   string
	Issues []validate.Issue
	Err    error
}

// Golden validates and compiles every approved example plan in skillDir/examples.
// It catches skill-pack or compiler changes that break known-good videos.
func Golden(skillDir string) ([]GoldenResult, error) {
	files, err := filepath.Glob(filepath.Join(skillDir, "examples", "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("no examples in %s/examples", skillDir)
	}
	var out []GoldenResult
	for _, f := range files {
		r := GoldenResult{Name: filepath.Base(f)}
		pl, err := plan.Load(f)
		if err != nil {
			r.Err = err
			out = append(out, r)
			continue
		}
		// Examples carry no media files; check structure and pacing only.
		rules := validate.Defaults()
		r.Issues = validate.Check(pl, rules)
		th, err1 := theme.Load(orDefault(pl.Theme, "catppuccin-mocha"))
		cs, err2 := theme.LoadCaption(orDefault(pl.Captions.Style, "pop"))
		if err1 != nil || err2 != nil {
			r.Err = fmt.Errorf("%v %v", err1, err2)
		} else {
			tmp, _ := os.MkdirTemp("", "mascut-golden-")
			_, r.Err = hyperframes.Compile(hyperframes.Input{Plan: pl, ProjectDir: tmp, Words: SyntheticWords(pl), Theme: th, Caption: cs,
				AssetFile: func(id string) (string, error) { return filepath.Join(tmp, id), nil }})
			os.RemoveAll(tmp)
		}
		out = append(out, r)
	}
	return out, nil
}
