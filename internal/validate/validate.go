// Package validate checks a plan against Mascut's style and legal rules:
// structure, pacing (1-5 s visuals, a strong hook) and provenance of every
// third-party asset. It also produces the credits list.
package validate

import (
	"fmt"
	"slices"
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
	MaxStill         float64 // seconds with nothing changing on a still shot
	MaxBuild         float64 // seconds a building shot (diagram, counter, cards, code) may run
	Final            bool    // final render: unverified assets become errors
	AllowUnverified  bool    // explicit human decision to use unverified assets
}

func Defaults() Rules {
	return Rules{MinBeat: 1, MaxBeat: 5, HookMax: 3.5, HookWindow: 60, HookWindowMax: 4,
		MaxClip: 5, MaxMusic: 30, MaxKeywordWords: 6, MaxCodeLines: 12, MaxStill: 2.5, MaxBuild: 40}
}

var visualTypes = map[string]bool{"title": true, "keyword": true, "emoji": true, "code": true,
	"image": true, "clip": true, "screen": true, "footage": true, "kinetic": true, "cutout": true,
	"cards": true, "diagram": true, "counter": true, "logo": true, "plain": true}

// moving visuals change on their own (video plays, numbers roll, parts build).
var moving = map[string]bool{"clip": true, "screen": true, "footage": true, "counter": true}

// building visuals may hold the screen longer because something keeps arriving.
var building = map[string]bool{"diagram": true, "counter": true, "cards": true, "code": true, "plain": true}

var overlayTypes = map[string]bool{"text": true, "sticker": true, "nametag": true, "arrow": true, "pointer": true, "character": true,
	"image": true, "emoji": true, "label": true}

var imageStyles = map[string]bool{"": true, "bw": true, "outline": true, "glow": true, "soft": true}
var enters = map[string]bool{"": true, "none": true, "pop": true, "left": true, "right": true, "top": true, "bottom": true, "drop": true, "slam": true, "spin": true, "fade": true}
var exits = map[string]bool{"": true, "pop": true, "left": true, "right": true, "top": true, "bottom": true, "fade": true}
var moves = map[string]bool{"": true, "float": true, "bob": true, "wiggle": true, "shake": true, "spin": true, "grow": true}

var transitions = map[string]bool{"": true, "cut": true, "glitch": true, "bulge": true, "wipe": true, "smear": true, "flash": true}

// Check returns all issues, errors first.
func Check(p *plan.Plan, r Rules) []Issue {
	var out []Issue
	add := func(l Level, beat, f string, a ...any) {
		out = append(out, Issue{Level: l, Beat: beat, Msg: fmt.Sprintf(f, a...)})
	}
	if p.Version != plan.Version && p.Version != 1 {
		add(Error, "", "plan version %d is not supported (want %d)", p.Version, plan.Version)
	}
	if _, err := plan.LookupFormat(p.Format); err != nil {
		add(Error, "", "%v", err)
	}
	if msg := p.Background.Problem(p.Assets); msg != "" {
		add(Error, "", "%s", msg)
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
		shots := b.Visuals()
		for j, sh := range shots {
			checkVisual(add, id, sh.Visual, r)
			if msg := sh.Visual.Backdrop.Problem(p.Assets); msg != "" {
				add(Error, id, "%s", msg)
			}
			if j > 0 && (sh.At <= shots[j-1].At || (d > 0 && sh.At >= d)) {
				add(Error, id, "shot %d starts at %.2fs: shots must be in order and inside the beat (0–%.2fs)", j+1, sh.At, d)
			}
		}
		checkOverlays(add, id, b)
		if !timed {
			continue
		}
		for j, sh := range shots {
			end := d
			if j+1 < len(shots) {
				end = shots[j+1].At
			}
			sd := end - sh.At
			t := sh.Visual.Type
			switch {
			case building[t] && sd > r.MaxBuild:
				add(Warning, id, "%s shot runs %.1fs (> %.0fs): split it", t, sd, r.MaxBuild)
			case !building[t] && sd > r.MaxBeat:
				add(Warning, id, "%s shot runs %.1fs (> %.0fs): add a cut (\"shots\") or split the beat", t, sd, r.MaxBeat)
			case b.Start < r.HookWindow && !building[t] && sd > r.HookWindowMax && i > 0:
				add(Warning, id, "%.1fs shot inside the first %.0fs: keep the opening fast (≤ %.0fs)", sd, r.HookWindow, r.HookWindowMax)
			}
			if !moving[t] && !building[t] {
				if still := longestStill(b, sh.At, end); still > r.MaxStill {
					add(Warning, id, "nothing changes for %.1fs on the %s shot at %.1fs: add a sticker, pointer, arrow or another cut", still, t, b.Start+sh.At)
				}
			}
		}
		if d < r.MinBeat && i < len(p.Beats)-1 && len(shots) == 1 {
			add(Warning, id, "visual lasts only %.2fs (< %.0fs): too short to read; merge with a neighbour", d, r.MinBeat)
		}
	}
	if !timed {
		add(Error, "", "some beats have no timing: run `mascut plan sync` after transcribing")
	} else {
		first := p.Beats[0]
		firstShot := first.End - first.Start
		if len(first.Shots) > 0 {
			firstShot = first.Shots[0].At
		}
		if firstShot > r.HookMax {
			add(Warning, first.ID, "the first shot holds %.1fs: cut to a second picture within %.1fs", firstShot, r.HookMax)
		}
		if first.Visual.Type == "title" && len(first.Shots) == 0 {
			add(Warning, first.ID, "the video opens on a title card: open on the hook (kinetic words or a real picture) and put the title after it")
		}
	}
	out = append(out, checkAssets(p, r)...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Level == Error && out[j].Level != Error })
	return out
}

func checkVisual(add func(Level, string, string, ...any), id string, v plan.Visual, r Rules) {
	if !visualTypes[v.Type] {
		add(Error, id, "unknown visual type %q (see references/plan-schema.md)", v.Type)
		return
	}
	if !transitions[v.Transition] {
		add(Error, id, "unknown transition %q (cut, glitch, bulge, wipe, smear, flash)", v.Transition)
	}
	switch v.Zoom {
	case "", "push", "punch", "out", "none", "clicks":
	default:
		add(Error, id, "unknown zoom %q (push, punch, out, none, clicks)", v.Zoom)
	}
	for i, c := range v.Camera {
		if c.X < 0 || c.X > 100 || c.Y < 0 || c.Y > 100 || c.Closer < 1 || c.Closer > 6 || c.At < 0 || c.Dur < 0 {
			add(Error, id, "camera point %d: x and y are 0 to 100 (%% of the frame), closer is 1 to 6, at and dur are seconds", i+1)
		}
		if i > 0 && c.At <= v.Camera[i-1].At {
			add(Error, id, "camera point %d comes before the one in front of it: sort them by at", i+1)
		}
	}
	switch v.Type {
	case "title", "keyword", "kinetic":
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
	case "image", "clip", "screen", "footage", "cutout", "logo":
		if v.Asset == "" {
			add(Error, id, "%s visual needs an asset id", v.Type)
		}
		for _, f := range []*float64{v.FocusX, v.FocusY} {
			if f != nil && (*f < 0 || *f > 100) {
				add(Error, id, "focusX and focusY are a point in the picture, in %% from 0 to 100")
			}
		}
		if v.Closer != 0 && (v.Closer < 1 || v.Closer > 6) {
			add(Error, id, "closer is 1 to 6")
		}
		if len(v.Trim) != 0 && (len(v.Trim) != 2 || v.Trim[1] <= v.Trim[0]) {
			add(Error, id, "trim must be [from, to] with to > from")
		}
	case "cards":
		if len(v.Cards) == 0 {
			add(Error, id, "cards visual needs at least one card")
		}
		for _, c := range v.Cards {
			switch c.Style {
			case "tweet", "headline", "doc":
			default:
				add(Error, id, "card style %q (tweet, headline, doc)", c.Style)
			}
			if c.Text == "" && c.Title == "" {
				add(Error, id, "a %s card needs text or a title", c.Style)
			}
		}
	case "diagram":
		if len(v.Items) == 0 {
			add(Error, id, "diagram needs items")
		}
		ids := map[string]bool{}
		for _, it := range v.Items {
			ids[it.ID] = true
		}
		for _, a := range v.Arrows {
			if !ids[a.From] || !ids[a.To] {
				add(Error, id, "diagram arrow %s→%s points at an item that does not exist", a.From, a.To)
			}
		}
	case "counter":
		if v.To == nil {
			add(Error, id, "counter needs \"to\"")
		}
	}
}

func checkOverlays(add func(Level, string, string, ...any), id string, b plan.Beat) {
	for _, o := range b.Overlays {
		if !overlayTypes[o.Type] {
			add(Error, id, "unknown overlay type %q (text, sticker, nametag, arrow, pointer, image, emoji, label, character)", o.Type)
			continue
		}
		if !enters[o.Enter] || !exits[o.Exit] || !moves[o.Move] {
			add(Error, id, "%s overlay: enter is pop, left, right, top, bottom, drop, slam, spin, fade or none; exit is pop, left, right, top, bottom or fade; move is float, bob, wiggle, shake, spin or grow", o.Type)
		}
		switch o.Type {
		case "image":
			if o.Asset == "" {
				add(Error, id, "image overlay needs an asset id")
			}
			if !imageStyles[o.Style] {
				add(Error, id, "image overlay style %q (bw, outline, glow, soft, or empty)", o.Style)
			}
		case "character":
			if o.Asset == "" {
				add(Error, id, "character overlay needs an asset id")
			}
			if o.Mood != "" && !slices.Contains(plan.Moods, o.Mood) {
				add(Error, id, "there is no mood %q (%s)", o.Mood, strings.Join(plan.Moods, ", "))
			}
			if err := o.Face.Check(); err != nil {
				add(Error, id, "%v", err)
			}
		case "arrow":
			if o.TX == 0 && o.TY == 0 {
				add(Error, id, "arrow overlay needs a head position (tx, ty)")
			}
		case "text", "sticker", "nametag", "label", "emoji":
			if o.Text == "" {
				add(Error, id, "%s overlay needs text", o.Type)
			}
		}
		if d := b.End - b.Start; d > 0 && o.At >= d {
			add(Warning, id, "%s overlay at %.2fs never shows (the beat lasts %.2fs)", o.Type, o.At, d)
		}
	}
}

// longestStill is the longest stretch inside [from, to) (seconds into the
// beat) with no new element: overlay entrances and the shot's own builds
// (cards, diagram parts) count as changes.
func longestStill(b plan.Beat, from, to float64) float64 {
	marks := []float64{from, to}
	for _, o := range b.Overlays {
		if o.At > from && o.At < to {
			marks = append(marks, o.At)
		}
	}
	for _, sh := range b.Visuals() {
		if sh.At != from {
			continue
		}
		for _, c := range sh.Visual.Cards {
			marks = append(marks, from+c.At)
		}
		for _, it := range sh.Visual.Items {
			marks = append(marks, from+it.At)
		}
		if sh.Visual.Zoom == "punch" {
			marks = append(marks, from+sh.Visual.ZoomAt)
		}
	}
	sort.Float64s(marks)
	longest := 0.0
	for i := 1; i < len(marks); i++ {
		longest = max(longest, marks[i]-marks[i-1])
	}
	return longest
}

// outside finds what breaks the promise of a video with only own material.
func outside(p *plan.Plan) []Issue {
	var out []Issue
	say := func(beat, id string) {
		if a, ok := p.Assets[id]; ok && a.Outside() {
			out = append(out, Issue{Error, beat, fmt.Sprintf("%q comes from the internet (%s), but this video uses only own material: draw it instead, or use a file of your own", id, a.Source)})
		}
	}
	for _, b := range p.Beats {
		for _, id := range b.Assets() {
			say(b.ID, id)
		}
		for _, s := range b.Visuals() {
			for _, c := range s.Visual.Cards {
				if c.Style != "" {
					out = append(out, Issue{Error, b.ID, fmt.Sprintf("a %s card quotes something from the internet, but this video uses only own material", c.Style)})
				}
			}
		}
	}
	if p.Background != nil {
		say("", p.Background.Asset)
	}
	say("", p.Audio.Music)
	return out
}

func checkAssets(p *plan.Plan, r Rules) []Issue {
	var out []Issue
	used := p.SecondsUsed()
	for _, b := range p.Beats {
		for _, id := range b.Assets() {
			if _, ok := p.Assets[id]; !ok {
				out = append(out, Issue{Error, b.ID, fmt.Sprintf("asset %q has no provenance in plan.assets: run `mascut assets use %s .`", id, id)})
			}
		}
		for _, sh := range b.Visuals() {
			v := sh.Visual
			a, ok := p.Assets[v.Asset]
			if !ok || a.Source == "own" || (v.Type != "clip" && v.Type != "footage") {
				continue
			}
			if !b.Commentary {
				out = append(out, Issue{Warning, b.ID, fmt.Sprintf("third-party %s %q: talk over it and set \"commentary\": true on the beat", v.Type, v.Asset)})
			}
			if v.Muted != nil && !*v.Muted {
				out = append(out, Issue{Warning, b.ID, fmt.Sprintf("%s %q plays its original audio: higher Content ID risk", v.Type, v.Asset)})
			}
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
		if a.Source != "own" && (a.Kind == "video" || a.Kind == "gif") && used[id] > 2*r.MaxClip {
			out = append(out, Issue{Warning, "", fmt.Sprintf("asset %q is on screen %.1fs in total: vary the footage", id, used[id])})
		}
		if lic := " " + strings.ToUpper(a.License) + " "; strings.Contains(lic, "-NC") || strings.Contains(lic, " NC ") {
			out = append(out, Issue{Warning, "", fmt.Sprintf("asset %q is %s: non-commercial licenses do not fit a company or monetised channel", id, a.License)})
		} else if strings.Contains(lic, "-ND") || strings.Contains(lic, " ND ") {
			out = append(out, Issue{Warning, "", fmt.Sprintf("asset %q is %s: no-derivatives licenses forbid cropping, overlays or edits", id, a.License)})
		}
		if a.Source != "own" && a.SourceURL == "" {
			out = append(out, Issue{Warning, "", fmt.Sprintf("asset %q has no source URL: credits.md will not list where it came from", id)})
		}
	}
	if p.OwnOnly {
		out = append(out, outside(p)...)
	}
	if b := p.Background; b != nil && b.Asset != "" {
		if _, ok := p.Assets[b.Asset]; !ok {
			out = append(out, Issue{Error, "", fmt.Sprintf("background %q has no provenance in plan.assets", b.Asset)})
		}
	}
	if m := p.Audio.Music; m != "" {
		if a, ok := p.Assets[m]; !ok {
			out = append(out, Issue{Error, "", fmt.Sprintf("music %q has no provenance in plan.assets", m)})
		} else if a.Source != "own" && !free(a.License) && a.Duration > r.MaxMusic && p.Duration() > r.MaxMusic {
			out = append(out, Issue{Warning, "", fmt.Sprintf("music %q runs %.0fs: long third-party songs are a strike risk", m, a.Duration)})
		}
	}
	return out
}

// free licences allow a song or sound in any video, at any length.
func free(license string) bool {
	l := strings.ToUpper(license)
	return (strings.HasPrefix(l, "CC0") || strings.HasPrefix(l, "CC BY") || strings.Contains(l, "PUBLIC DOMAIN")) &&
		!strings.Contains(l, "NC") && !strings.Contains(l, "ND")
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
	if p.Background != nil && p.Background.Asset != "" {
		used[p.Background.Asset] = p.Duration()
	}
	// Pictures on top of a shot, logos, backgrounds and avatars need credit too.
	for _, b := range p.Beats {
		for _, o := range b.Overlays {
			if o.Asset != "" {
				end := b.End - b.Start
				if o.Dur > 0 {
					end = min(end, o.At+o.Dur)
				}
				used[o.Asset] += max(end-o.At, 0)
			}
		}
		for _, x := range b.Sounds {
			if x.Asset != "" {
				used[x.Asset] += p.SoundLen(x)
			}
		}
		for _, id := range b.Assets() {
			if _, ok := used[id]; !ok {
				used[id] = 0
			}
		}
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
