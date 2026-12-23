package character

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
)

// Body is one drawing of a character that has a pose per drawing. Its face is
// drawn between Back and Front, so hair and hands lie over it.
type Body struct {
	Back  string     `json:"back"`
	Front string     `json:"front"`
	Clip  string     `json:"clip"` // the empty face; nothing is drawn outside it
	Defs  string     `json:"defs,omitempty"`
	At    [2]float64 `json:"at"`   // moves it, so the body stays put between poses
	Face  [6]float64 `json:"face"` // from the face's own coordinates to the drawing's
}

// Eye is made of its two lid lines, so it can be squeezed without its line
// getting thinner. See renderer/face.ts.
type Eye struct {
	Top    [][2]float64 `json:"top"`
	Bottom [][2]float64 `json:"bottom"`
	Iris   string       `json:"iris"`
	Pupil  string       `json:"pupil,omitempty"`
	Mid    [2]float64   `json:"mid"`
}

// Brow is a drawing and the point it turns around.
type Brow struct {
	SVG string     `json:"svg"`
	Mid [2]float64 `json:"mid"`
}

// Face is the one face all bodies share.
type Face struct {
	Line   float64                      `json:"line"`
	Eyes   map[string]Eye               `json:"eyes"` // L and R
	Brows  map[string]Brow              `json:"brows"`
	Mouths map[string]map[string]string `json:"mouths"` // smile, flat, frown; then the shape
	Mid    [2]float64                   `json:"mid"`    // of the mouth
}

// Look is how the face is in a mood. Heights are shares of the eye's height.
type Look struct {
	BrowL [2]float64  `json:"browL"` // up, and degrees its inner end goes down
	BrowR [2]float64  `json:"browR"`
	EyeL  [3]float64  `json:"eyeL"` // cut off at the top, at the bottom, tilt of the top edge
	EyeR  [3]float64  `json:"eyeR"`
	Open  float64     `json:"open,omitempty"` // 0 means 1
	Shut  string      `json:"shut,omitempty"`
	Gaze  *[2]float64 `json:"gaze,omitempty"`
	Pupil float64     `json:"pupil,omitempty"` // 0 means 1
	Mouth string      `json:"mouth,omitempty"`
	Blank bool        `json:"blank,omitempty"` // white eyes, without iris
}

const maxFacePart = 200 << 10 // a person's own strokes can be long

var (
	feelings = []string{"smile", "flat", "frown"}
	shapeIDs = []string{"closed", "slight", "wide", "round", "teeth", "open", "pucker", "lip"}
)

func (l *Look) check() error {
	all := append(append([]float64{l.Open, l.Pupil}, l.BrowL[:]...), l.BrowR[:]...)
	all = append(append(all, l.EyeL[:]...), l.EyeR[:]...)
	if l.Gaze != nil {
		all = append(all, l.Gaze[:]...)
	}
	for _, v := range all {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.New("its face has a number that is none")
		}
	}
	if !slices.Contains([]string{"", "closed", "happy"}, l.Shut) {
		return fmt.Errorf("eyes are shut as closed or happy, not %q", l.Shut)
	}
	if l.Mouth != "" && l.Mouth != "smirk" && !slices.Contains(feelings, l.Mouth) {
		return fmt.Errorf("a mouth is smile, smirk, flat or frown, not %q", l.Mouth)
	}
	within := func(v *float64, lo, hi float64) { *v = min(hi, max(lo, *v)) }
	for _, b := range []*[2]float64{&l.BrowL, &l.BrowR} {
		within(&b[0], -0.6, 0.9)
		within(&b[1], -35, 35)
	}
	for _, e := range []*[3]float64{&l.EyeL, &l.EyeR} {
		within(&e[0], 0, 0.9)
		within(&e[1], 0, 0.7)
		within(&e[2], -30, 30)
	}
	if l.Open != 0 {
		within(&l.Open, 0.8, 1.35)
	}
	if l.Pupil != 0 {
		within(&l.Pupil, 0.4, 1.5)
	}
	if l.Gaze != nil {
		g := *l.Gaze
		within(&g[0], -1, 1)
		within(&g[1], -1, 1)
		l.Gaze = &g
	}
	return nil
}

// checkFace cleans the bodies and the face, which may come from anywhere.
func (c *Character) checkFace() error {
	if len(c.Bodies) == 0 {
		return errors.New("a character with a face needs its bodies")
	}
	if len(c.Bodies) > 24 {
		return errors.New("at most 24 bodies")
	}
	ok := func(vs ...float64) bool {
		for _, v := range vs {
			if math.IsNaN(v) || math.Abs(v) > 1e5 {
				return false
			}
		}
		return true
	}
	c.Bodies = maps.Clone(c.Bodies)
	for name, b := range c.Bodies {
		if !idName.MatchString(name) {
			return fmt.Errorf("a body cannot be called %q: small letters, digits and dashes only", name)
		}
		if !ok(b.At[:]...) || !ok(b.Face[:]...) || b.Face[0]*b.Face[3]-b.Face[1]*b.Face[2] == 0 {
			return fmt.Errorf("body %q: its face has no place", name)
		}
		if strings.TrimSpace(b.Back) == "" || strings.TrimSpace(b.Clip) == "" {
			return fmt.Errorf("body %q has no drawing or no empty face", name)
		}
		for _, s := range []*string{&b.Back, &b.Front, &b.Clip, &b.Defs} {
			var err error
			if len(*s) > maxSVG {
				return fmt.Errorf("body %q is larger than 3 MB", name)
			}
			if *s, err = rewrite(*s); err != nil {
				return fmt.Errorf("body %q: %w", name, err)
			}
		}
		c.Bodies[name] = b
	}
	f := *c.Face
	if !ok(f.Line, f.Mid[0], f.Mid[1]) || f.Line <= 0 {
		return errors.New("the lids of the face have no line width")
	}
	f.Eyes, f.Brows = maps.Clone(f.Eyes), maps.Clone(f.Brows)
	var err error
	for _, s := range []string{"L", "R"} {
		e, b := f.Eyes[s], f.Brows[s]
		for _, line := range [][][2]float64{e.Top, e.Bottom} {
			if len(line) < 3 || len(line) > 200 {
				return fmt.Errorf("eye%s needs an upper and a lower lid line", s)
			}
			for _, p := range line {
				if !ok(p[:]...) {
					return fmt.Errorf("eye%s has a point that is nowhere", s)
				}
			}
		}
		if !ok(e.Mid[:]...) || !ok(b.Mid[:]...) {
			return fmt.Errorf("the eye or brow on side %s has no middle", s)
		}
		for _, x := range []*string{&e.Iris, &e.Pupil, &b.SVG} {
			if *x, err = fragment(*x, maxFacePart); err != nil {
				return fmt.Errorf("face: %w", err)
			}
		}
		f.Eyes[s], f.Brows[s] = e, b
	}
	mouths := map[string]map[string]string{}
	for feeling, set := range f.Mouths {
		if !slices.Contains(feelings, feeling) {
			return fmt.Errorf("mouths are for %s, not %q", strings.Join(feelings, ", "), feeling)
		}
		mouths[feeling] = map[string]string{}
		for shape, svg := range set {
			if !slices.Contains(shapeIDs, shape) {
				return fmt.Errorf("a mouth is %s, not %q", strings.Join(shapeIDs, ", "), shape)
			}
			if mouths[feeling][shape], err = fragment(svg, maxFacePart); err != nil {
				return fmt.Errorf("mouth %s %s: %w", feeling, shape, err)
			}
		}
	}
	if len(mouths) == 0 {
		return errors.New("the face has no mouth")
	}
	f.Mouths = mouths
	c.Face = &f
	return nil
}

// bodyOf names the poses that suit a mood, the best first.
var bodyOf = map[string][]string{
	"explaining": {"palm", "open", "pockets"},
	"open":       {"open", "palm", "pockets"},
	"pointing":   {"pointing", "palm"},
	"idea":       {"finger", "palm"},
	"happy":      {"pockets", "hips", "palm"},
	"excited":    {"fists", "finger"},
	"thinking":   {"chin", "pockets"},
	"unsure":     {"shrug", "palm", "pockets"},
	"worried":    {"forehead", "chin", "pockets"},
	"surprised":  {"shock", "fists", "finger"},
	"sad":        {"pockets", "forehead"},
	"angry":      {"fists", "pointing"},
	"neutral":    {"pockets", "palm"},

	"proud":        {"proud", "hips", "pockets"},
	"disappointed": {"disappointed", "pockets", "forehead"},
	"crying":       {"crying", "fists", "pockets"},
	"tired":        {"tired", "slump", "pockets"},
}

func at(x, y float64) *[2]float64 { return &[2]float64{x, y} }

// looks are the faces of the moods. The brows are never the same on both
// sides, and a low brow always comes with a lid that is cut off at the top:
// see references/character-study.md.
var looks = map[string]Look{
	"explaining": {BrowL: [2]float64{0.04, 0}, BrowR: [2]float64{0.16, -3}, Mouth: "smile"},
	"open":       {BrowL: [2]float64{0.2, -2}, BrowR: [2]float64{0.12, 0}, EyeL: [3]float64{0, 0.14, 0}, EyeR: [3]float64{0, 0.14, 0}, Mouth: "smile"},
	"pointing":   {BrowL: [2]float64{0, 2}, BrowR: [2]float64{0.24, -4}, Gaze: at(1, 0.05), Mouth: "smile"},
	"idea":       {BrowL: [2]float64{0.3, -2}, BrowR: [2]float64{0.36, -4}, Open: 1.06, Mouth: "smile"},
	"happy":      {BrowL: [2]float64{0.2, 0}, BrowR: [2]float64{0.26, -3}, EyeL: [3]float64{0, 0.3, 0}, EyeR: [3]float64{0, 0.26, 0}, Mouth: "smile"},
	"excited":    {BrowL: [2]float64{0.34, -4}, BrowR: [2]float64{0.38, -5}, EyeL: [3]float64{0, 0.24, 0}, EyeR: [3]float64{0, 0.24, 0}, Open: 1.12, Mouth: "smile"},
	"thinking":   {BrowL: [2]float64{-0.4, 6}, BrowR: [2]float64{0.34, -5}, EyeL: [3]float64{0.32, 0, 4}, Gaze: at(0.5, -0.9), Mouth: "flat"},
	"unsure":     {BrowL: [2]float64{-0.26, -6}, BrowR: [2]float64{0.24, -16}, EyeL: [3]float64{0.26, 0, -4}, EyeR: [3]float64{0.08, 0, -8}, Gaze: at(-0.7, 0.2), Mouth: "frown"},
	"worried":    {BrowL: [2]float64{0.12, -20}, BrowR: [2]float64{0.16, -18}, EyeL: [3]float64{0.18, 0, -14}, EyeR: [3]float64{0.16, 0, -14}, Pupil: 0.8, Mouth: "frown"},
	"surprised":  {BrowL: [2]float64{0.5, -4}, BrowR: [2]float64{0.56, -6}, Open: 1.24, Pupil: 0.6, Mouth: "flat"},
	"sad":        {BrowL: [2]float64{0.02, -20}, BrowR: [2]float64{0.06, -20}, EyeL: [3]float64{0.34, 0, -14}, EyeR: [3]float64{0.34, 0, -14}, Gaze: at(-0.4, 0.9), Mouth: "frown"},
	"angry":      {BrowL: [2]float64{-0.46, 18}, BrowR: [2]float64{-0.44, 18}, EyeL: [3]float64{0.32, 0.1, 16}, EyeR: [3]float64{0.32, 0.1, 16}, Pupil: 0.85, Mouth: "frown"},
	"neutral":    {BrowL: [2]float64{0, 0}, BrowR: [2]float64{0.08, -2}, Mouth: "smile"},

	"proud":        {BrowL: [2]float64{0.22, -2}, BrowR: [2]float64{0.3, -5}, EyeL: [3]float64{0, 0.12, 0}, EyeR: [3]float64{0, 0.1, 0}, Open: 1.08, Pupil: 1.2, Mouth: "smile"},
	"disappointed": {BrowL: [2]float64{-0.06, -16}, BrowR: [2]float64{0, -14}, EyeL: [3]float64{0.52, 0, -6}, EyeR: [3]float64{0.5, 0, -6}, Gaze: at(-0.3, 0.6), Mouth: "frown"},
	"crying":       {BrowL: [2]float64{0.2, -24}, BrowR: [2]float64{0.26, -22}, EyeL: [3]float64{0.3, 0.2, 0}, EyeR: [3]float64{0.3, 0.2, 0}, Blank: true, Mouth: "frown"},
	"tired":        {BrowL: [2]float64{0.1, -22}, BrowR: [2]float64{0.06, -20}, EyeL: [3]float64{0.55, 0, -8}, EyeR: [3]float64{0.5, 0, -8}, Gaze: at(0, 0.35), Pupil: 0.9, Mouth: "frown"},
}

const lookHelp = `How a mood is written: {"body":"palm","look":{"browL":[0.1,0],"browR":[0.25,-4],"eyeL":[0,0,0],"eyeR":[0.3,0,4],"open":1,"shut":"","gaze":[0,0],"pupil":1,"mouth":"smile"},"motion":"still","marks":[],"draw":[]}
- "body" is one of the drawings of the pose.
- L and R are the sides of the picture.
- browL, browR: [how far up, slant]. Up is a share of the height of an eye: 0 as drawn, 0.35 raised, -0.45 pressed onto the eye. Slant in degrees: positive turns the end near the nose down (angry), negative turns it up (worried, sad).
- eyeL, eyeR: [cut off at the top, cut off at the bottom, slant of the top edge in degrees], shares of the eye's height. A low brow always cuts its eye: about 0.3 at the top, with the brow's slant. Cheeks of a grin cut about 0.25 at the bottom.
- open: 1 as drawn, up to 1.3 for shock. shut: "closed" or "happy" instead of open eyes.
- gaze: [right, down], each -1 to 1; [0,0] looks at the viewer. pupil: 0.6 for fright, 1 normal.
- mouth: smile | smirk | flat | frown. It moves to the voice by itself.
- blank: true for white eyes without iris, for crying.
- marks: ready-made signs of a feeling, drawn in the right place by themselves: anger (red vein) | gloom (grey forehead) | bags (under the eyes) | tears (streams) | tear (one) | blush | sparkle (in the eyes) | weary (wrinkles, sunken cheeks) | tongue (the mouth hangs open, tongue out).
- motion: still (usual) | shake | bounce. draw: at most 12 small extra shapes in the drawing's coordinates, such as a tear or sweat: {"svg":"<path .../>","move":"fall"}.
Faces look human when the two sides differ a little.`

// redoFace changes the pose and the face of one mood as a person asks.
func (c *Character) redoFace(ctx context.Context, e *easel, dir, engine, mood, remark string, on func(agent.Event)) error {
	big, err := e.sheet(c, dir, "mood.png", []cell{{mood, 5, 1.2, mood}}, 2)
	if err != nil {
		return err
	}
	all, err := e.sheet(c, dir, "all.png", c.cells(c.order()), 5)
	if err != nil {
		return err
	}
	now, err := json.Marshal(c.Moods[mood])
	if err != nil {
		return err
	}
	bodies := map[string][]string{}
	for _, id := range c.order() {
		bodies[c.Moods[id].Body] = append(bodies[c.Moods[id].Body], id)
	}
	var poses strings.Builder
	for _, b := range slices.Sorted(maps.Keys(c.Bodies)) {
		fmt.Fprintf(&poses, "- %q", b)
		if len(bodies[b]) > 0 {
			fmt.Fprintf(&poses, ", to be seen in %s", strings.Join(bodies[b], ", "))
		}
		poses.WriteString("\n")
	}
	prompt := fmt.Sprintf(`You are an animator. The first image shows a character in the mood %q (%s), the second one in all its moods.
The person who owns it wants this mood changed:
<remark>
%s
</remark>
Do what they ask, and keep the rest. The drawings of the pose are:
%s
%s

The mood is now: %s
View box of the drawing: %v.
Answer with only the JSON of the changed mood.`, mood, moodList([]string{mood}), remark, poses.String(), lookHelp, now, c.View)
	for try := range 2 {
		answer, err := agent.Ask(ctx, agent.Request{Engine: engine, Prompt: prompt, Images: []string{big, all}}, quiet(on))
		if err != nil {
			return err
		}
		raw, _ := agent.JSON(answer)
		next, m := c.copy(), Mood{}
		if err = json.Unmarshal([]byte(raw), &m); err == nil {
			m.Art = ""
			next.Moods[mood] = m
			err = next.Check()
		}
		if err == nil {
			if after, _ := json.Marshal(next.Moods[mood]); string(after) == string(now) {
				return errors.New("the AI found nothing to change. Say it differently")
			}
			*c = *next
			return nil
		}
		if try == 1 {
			return err
		}
		prompt += fmt.Sprintf("\n\nYour last answer could not be used: %v. Send the JSON again.", err)
	}
	return nil
}
