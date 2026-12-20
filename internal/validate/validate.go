// Package validate checks a plan against Mascut's style and legal rules:
// structure, pacing (1-5 s visuals, a strong hook) and provenance of every
// third-party asset. It also produces the credits list.
package validate

import (
	"fmt"
	"sort"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
)

// Level of an issue. Errors block rendering; warnings are for review.
type Level string

const (
	Error   Level = "error"
	Warning Level = "warning"
)

type Issue struct {
	Level Level  `json:"level"`
	Beat  string `json:"beat,omitempty"`
	Msg   string `json:"msg"`
}

func (i Issue) String() string {
	where := ""
	if i.Beat != "" {
		where = " [" + i.Beat + "]"
	}
	return fmt.Sprintf("%-7s%s %s", i.Level, where, i.Msg)
}

// Rules are the tunable limits. Defaults() matches the style guide.
type Rules struct {
	MinBeat, MaxBeat float64 // seconds a single visual stays on screen
	HookMax          float64 // first beat must land within this many seconds
	HookWindow       float64 // "first 60 seconds" get stricter pacing
	HookWindowMax    float64 // max beat length inside the hook window
	MaxClip          float64 // max seconds of a single third-party clip
	MaxMusic         float64 // max seconds of third-party music
	MaxKeywordWords  int
	MaxCodeLines     int
	Final            bool // final render: unverified assets become errors
	AllowUnverified  bool // explicit human decision to use unverified assets
}

func Defaults() Rules {
	return Rules{MinBeat: 1, MaxBeat: 5, HookMax: 3.5, HookWindow: 60, HookWindowMax: 4,
		MaxClip: 5, MaxMusic: 30, MaxKeywordWords: 6, MaxCodeLines: 12}
}

var visualTypes = map[string]bool{"title": true, "keyword": true, "emoji": true, "code": true,
	"image": true, "clip": true, "screen": true}

// Check returns all issues, errors first.
func Check(p *plan.Plan, r Rules) []Issue {
	var out []Issue
	add := func(l Level, beat, f string, a ...any) {
		out = append(out, Issue{Level: l, Beat: beat, Msg: fmt.Sprintf(f, a...)})
	}
	if p.Version != plan.Version {
		add(Error, "", "plan version %d is not supported (want %d)", p.Version, plan.Version)
	}
	if p.Format != "vertical" && p.Format != "landscape" {
		add(Error, "", "format must be \"vertical\" or \"landscape\", got %q", p.Format)
	}
	if len(p.Beats) == 0 {
		add(Error, "", "plan has no beats")
		return out
	}

	ids := map[string]bool{}
	timed := true
	for i, b := range p.Beats {
		id := b.ID
		if id == "" {
			id = fmt.Sprintf("#%d", i+1)
			add(Error, id, "beat has no id")
		} else if ids[id] {
			add(Error, id, "duplicate beat id")
		}
		ids[id] = true
		if strings.TrimSpace(b.Text) == "" {
			add(Warning, id, "beat has no narration text (silent beat)")
		}
		d := b.End - b.Start
		if d <= 0 {
			timed = false
		}
		if i > 0 && b.Start < p.Beats[i-1].End-0.001 {
			add(Error, id, "overlaps the previous beat (starts %.2fs, previous ends %.2fs)", b.Start, p.Beats[i-1].End)
		}
		checkVisual(add, id, b, r)
		if !timed {
			continue
		}
		switch {
		case d > r.MaxBeat:
			add(Warning, id, "visual lasts %.1fs (> %.0fs): split the beat or add a second visual", d, r.MaxBeat)
		case b.Start < r.HookWindow && d > r.HookWindowMax && i > 0:
			add(Warning, id, "%.1fs beat inside the first %.0fs: keep the opening fast (≤ %.0fs)", d, r.HookWindow, r.HookWindowMax)
		case d < r.MinBeat && i < len(p.Beats)-1:
			add(Warning, id, "visual lasts only %.2fs (< %.0fs): too short to read; merge with a neighbour", d, r.MinBeat)
		}
	}
	if !timed {
		add(Error, "", "some beats have no timing: run `mascut plan sync` after transcribing")
	} else {
		first := p.Beats[0]
		if first.End-first.Start > r.HookMax {
			add(Warning, first.ID, "hook takes %.1fs: the first beat should land within %.1fs", first.End-first.Start, r.HookMax)
		}
		if t := first.Visual.Type; t != "keyword" && t != "title" && t != "emoji" && t != "code" {
			add(Warning, first.ID, "hook visual is %q: open with a bold keyword, title, emoji or code", t)
		}
	}
	out = append(out, checkAssets(p, r)...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Level == Error && out[j].Level != Error })
	return out
}

func checkVisual(add func(Level, string, string, ...any), id string, b plan.Beat, r Rules) {
	v := b.Visual
	if !visualTypes[v.Type] {
		add(Error, id, "unknown visual type %q (title, keyword, emoji, code, image, clip, screen)", v.Type)
		return
	}
	switch v.Type {
	case "title", "keyword":
		if v.Text == "" {
			add(Error, id, "%s visual needs text", v.Type)
		}
		if n := len(strings.Fields(v.Text)); v.Type == "keyword" && n > r.MaxKeywordWords {
			add(Warning, id, "keyword card has %d words (> %d): one idea per visual", n, r.MaxKeywordWords)
		}
	case "emoji":
		if v.Emoji == "" {
			add(Error, id, "emoji visual needs emoji")
		}
	case "code":
		if strings.TrimSpace(v.Code) == "" {
			add(Error, id, "code visual needs code")
		}
		if n := len(strings.Split(strings.TrimRight(v.Code, "\n"), "\n")); n > r.MaxCodeLines {
			add(Warning, id, "code has %d lines (> %d): show only the lines that matter", n, r.MaxCodeLines)
		}
	case "image", "clip", "screen":
		if v.Asset == "" {
			add(Error, id, "%s visual needs an asset id", v.Type)
		}
		if len(v.Trim) != 0 && (len(v.Trim) != 2 || v.Trim[1] <= v.Trim[0]) {
			add(Error, id, "trim must be [from, to] with to > from")
		}
	}
}

func checkAssets(p *plan.Plan, r Rules) []Issue {
	var out []Issue
	used := p.SecondsUsed()
	for _, b := range p.Beats {
		id := b.Visual.Asset
		if id == "" {
			continue
		}
		a, ok := p.Assets[id]
		if !ok {
			out = append(out, Issue{Error, b.ID, fmt.Sprintf("asset %q has no provenance in plan.assets: run `mascut assets use %s .`", id, id)})
			continue
		}
		thirdParty := a.Source != "own"
		if thirdParty && (b.Visual.Type == "clip") && !b.Commentary {
			out = append(out, Issue{Error, b.ID, fmt.Sprintf("third-party clip %q needs your commentary over it: set \"commentary\": true only if the narration comments on the clip", id)})
		}
		if thirdParty && b.Visual.Type == "clip" && b.Visual.Muted != nil && !*b.Visual.Muted {
			out = append(out, Issue{Warning, b.ID, fmt.Sprintf("clip %q plays its original audio: higher Content ID risk", id)})
		}
	}
	ids := make([]string, 0, len(used))
	for id := range used {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		a, ok := p.Assets[id]
		if !ok {
			continue
		}
		if a.Source != "own" && (a.Kind == "video" || a.Kind == "gif") && used[id] > r.MaxClip {
			out = append(out, Issue{Warning, "", fmt.Sprintf("asset %q is on screen %.1fs in total (> %.0fs cap for third-party clips)", id, used[id], r.MaxClip)})
		}
		if !a.Verified() {
			lvl, extra := Warning, ""
			if r.Final && !r.AllowUnverified {
				lvl, extra = Error, " (final render needs --allow-unverified, your explicit decision)"
			}
			out = append(out, Issue{lvl, "", fmt.Sprintf("asset %q is unverified (%s)%s", id, a.SourceURL, extra)})
		}
		if lic := " " + strings.ToUpper(a.License) + " "; strings.Contains(lic, "-NC") || strings.Contains(lic, " NC ") {
			out = append(out, Issue{Warning, "", fmt.Sprintf("asset %q is %s: non-commercial licenses do not fit a company or monetised channel", id, a.License)})
		} else if strings.Contains(lic, "-ND") || strings.Contains(lic, " ND ") {
			out = append(out, Issue{Warning, "", fmt.Sprintf("asset %q is %s: no-derivatives licenses forbid cropping, overlays or edits", id, a.License)})
		}
		if a.Source != "own" && (a.SourceURL == "" || a.License == "" || a.Fetched == "") {
			out = append(out, Issue{Error, "", fmt.Sprintf("asset %q is missing provenance (sourceUrl, license, fetched)", id)})
		}
	}
	if m := p.Audio.Music; m != "" {
		if a, ok := p.Assets[m]; !ok {
			out = append(out, Issue{Error, "", fmt.Sprintf("music %q has no provenance in plan.assets", m)})
		} else if !a.Verified() {
			out = append(out, Issue{Error, "", fmt.Sprintf("music %q is unverified: use licensed music only", m)})
		} else if a.Source != "own" && a.Duration > r.MaxMusic && p.Duration() > r.MaxMusic {
			out = append(out, Issue{Warning, "", fmt.Sprintf("music %q runs %.0fs: long third-party songs are a strike risk", m, a.Duration)})
		}
	}
	return out
}

// HasErrors reports whether any issue is an error.
func HasErrors(is []Issue) bool {
	for _, i := range is {
		if i.Level == Error {
			return true
		}
	}
	return false
}

// Credits renders a Markdown sources list for the video description.
func Credits(p *plan.Plan) string {
	used := p.SecondsUsed()
	if p.Audio.Music != "" {
		used[p.Audio.Music] = p.Duration()
	}
	ids := make([]string, 0, len(used))
	for id := range used {
		if a, ok := p.Assets[id]; ok && a.Source != "own" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	var b strings.Builder
	fmt.Fprintf(&b, "# Sources: %s\n\n", p.Title)
	if len(ids) == 0 {
		b.WriteString("No third-party media used.\n")
		return b.String()
	}
	for _, id := range ids {
		a := p.Assets[id]
		author := a.Author
		if author == "" {
			author = "unknown author"
		}
		fmt.Fprintf(&b, "- %s by %s (%s), via %s: %s (fetched %s, %.1fs used)\n", id, author, a.License, a.Source, a.SourceURL, a.Fetched, used[id])
	}
	return b.String()
}
