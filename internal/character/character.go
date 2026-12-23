package character

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Character is what character.json holds. It mirrors renderer/character.ts.
type Character struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	View  [4]float64      `json:"view"`
	Defs  string          `json:"defs,omitempty"`
	Units []Unit          `json:"units"`
	Art   string          `json:"art,omitempty"` // PNG next to character.json, for a figure without units
	Ink   string          `json:"ink"`           // colour of its outlines
	Skin  string          `json:"skin"`          // colour around the mouth and eyes
	Parts map[string]Part `json:"parts"`
	Moods map[string]Mood `json:"moods"`

	// A character with one drawing per pose and a face that acts has these
	// instead of units and parts. See build.go.
	Bodies map[string]Body `json:"bodies,omitempty"`
	Face   *Face           `json:"face,omitempty"`
}

// Part is a piece of the body: body, head, armL, armR, eyeL, eyeR, browL,
// browR or mouth. L and R are the sides of the picture, not of the person.
type Part struct {
	Units []int       `json:"units,omitempty"`
	Pivot *[2]float64 `json:"pivot,omitempty"`
	Box   *[4]float64 `json:"box,omitempty"`  // centre x, centre y, width, height
	Skin  string      `json:"skin,omitempty"` // colour around it, measured, for painting over it
}

// Pose is how a part stands.
type Pose struct {
	Rot   float64 `json:"rot,omitempty"`
	X     float64 `json:"x,omitempty"`
	Y     float64 `json:"y,omitempty"`
	SX    float64 `json:"sx,omitempty"`
	SY    float64 `json:"sy,omitempty"`
	Swing float64 `json:"swing,omitempty"`
}

// Extra is something drawn for one mood: a tear, a raised arm.
type Extra struct {
	Part  string `json:"part,omitempty"`
	Under bool   `json:"under,omitempty"`
	Move  string `json:"move,omitempty"`
	SVG   string `json:"svg"`
}

// Mood is one way to stand and look.
type Mood struct {
	Poses  map[string]Pose `json:"poses,omitempty"`
	Mouth  float64         `json:"mouth"`
	Eyes   string          `json:"eyes,omitempty"`
	Hide   []int           `json:"hide,omitempty"`
	Draw   []Extra         `json:"draw,omitempty"`
	Motion string          `json:"motion,omitempty"`
	Art    string          `json:"art,omitempty"` // a picture of the person's own for this mood, next to character.json
	Body   string          `json:"body,omitempty"`
	Look   *Look           `json:"look,omitempty"`
}

// MoodInfo describes a mood for people and for the AI.
type MoodInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
}

// Moods are the ones every character gets.
var Moods = []MoodInfo{
	{"explaining", "Explaining", "talking to you, friendly; one hand open in front of the body, slightly raised"},
	{"open", "Open hands", "\"there it is\": both arms open and low, palms up, relaxed confident smile, level brows, shoulders down"},
	{"pointing", "Pointing", "one arm stretched out to the right side of the picture, pointing at something there, head turned a little that way"},
	{"idea", "Finger up", "making a point: one hand raised beside the head with only the index finger up, brows raised, friendly"},
	{"happy", "Happy, proud", "big smile, happy eyes, chest out, arms proud: hands on the hips or a thumb up"},
	{"excited", "Excited", "ready to go: both fists up in front of the shoulders, wide grin, bright eyes"},
	{"thinking", "Thinking", "a hand at the chin, head tilted, one brow up, mouth small and flat"},
	{"unsure", "Unsure", "a shrug: both hands out with palms up, shoulders up, crooked brows, mouth pulled down a little"},
	{"worried", "Worried", "a problem: one hand on the forehead or in the hair, brows up in the middle, uneasy mouth"},
	{"surprised", "Shocked", "wide eyes, brows high, leaning back, hands up beside the face or on the cheeks"},
	{"sad", "Sad", "head down, brows up in the middle, mouth down, a tear, arms hanging"},
	{"angry", "Angry", "brows down in the middle, mouth down, head forward, fists, a red anger mark or steam"},
	{"neutral", "Listening", "calm, standing still, small smile, arms down"},
}

var partNames = []string{"body", "head", "armL", "armR", "eyeL", "eyeR", "browL", "browR", "mouth"}

var artName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*\.png$`)

var colour = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Check cleans and limits what an AI, or a file, says about a character. After
// it, a Character is safe to draw.
func (c *Character) Check() error {
	finite := func(vs ...float64) bool {
		for _, v := range vs {
			if math.IsNaN(v) || math.Abs(v) > 1e5 {
				return false
			}
		}
		return true
	}
	if !finite(c.View[:]...) || c.View[2] <= 0 || c.View[3] <= 0 {
		return errors.New("the drawing has no size")
	}
	if !colour.MatchString(c.Ink) {
		c.Ink = "#1e1e2e"
	}
	if !colour.MatchString(c.Skin) {
		c.Skin = "#f2c29b"
	}
	unit := func(i int) error {
		if i < 0 || i >= len(c.Units) {
			return fmt.Errorf("there is no piece %d", i)
		}
		return nil
	}
	for name, p := range c.Parts {
		if !slices.Contains(partNames, name) {
			return fmt.Errorf("there is no part called %q; parts are %v", name, partNames)
		}
		if p.Skin != "" && !colour.MatchString(p.Skin) {
			p.Skin = ""
			c.Parts[name] = p
		}
		for _, u := range p.Units {
			if err := unit(u); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		if p.Pivot != nil && !finite(p.Pivot[:]...) || p.Box != nil && (!finite(p.Box[:]...) || p.Box[2] <= 0 || p.Box[3] <= 0) {
			return fmt.Errorf("%s: pivot is [x,y], box is [centre x, centre y, width, height]", name)
		}
	}
	if c.Face != nil {
		if err := c.checkFace(); err != nil {
			return err
		}
	} else if len(c.Bodies) > 0 {
		return errors.New("a character with bodies needs a face")
	} else if c.Parts["mouth"].Box == nil {
		return errors.New("the mouth needs a box")
	}
	for id, m := range c.Moods {
		if c.Face != nil {
			if _, ok := c.Bodies[m.Body]; !ok {
				return fmt.Errorf("%s: there is no body %q; there are %s", id, m.Body, strings.Join(slices.Sorted(maps.Keys(c.Bodies)), ", "))
			}
			if m.Look == nil {
				m.Look = &Look{}
			}
			look := *m.Look
			if err := look.check(); err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
			m.Look = &look
		}
		for part, p := range m.Poses {
			if !slices.Contains(partNames, part) {
				return fmt.Errorf("%s: there is no part called %q", id, part)
			}
			if !finite(p.Rot, p.X, p.Y, p.SX, p.SY, p.Swing) || p.SX < 0 || p.SY < 0 || p.SX > 3 || p.SY > 3 {
				return fmt.Errorf("%s: %s stands in an impossible way", id, part)
			}
		}
		if !slices.Contains([]string{"", "open", "wide", "half", "happy", "closed"}, m.Eyes) {
			return fmt.Errorf("%s: eyes are open, wide, half, happy or closed, not %q", id, m.Eyes)
		}
		if !slices.Contains([]string{"", "still", "sway", "bounce", "shake", "sob"}, m.Motion) {
			return fmt.Errorf("%s: motion is still, sway, bounce, shake or sob, not %q", id, m.Motion)
		}
		m.Mouth = max(-1, min(1, m.Mouth))
		if m.Art != "" && !artName.MatchString(m.Art) {
			return fmt.Errorf("%s: its picture has to lie next to character.json", id)
		}
		for _, u := range m.Hide {
			if err := unit(u); err != nil {
				return fmt.Errorf("%s hide: %w", id, err)
			}
		}
		if len(m.Draw) > 12 {
			return fmt.Errorf("%s: at most 12 extra drawings", id)
		}
		m.Draw = slices.Clone(m.Draw)
		for i := range m.Draw {
			e := &m.Draw[i]
			if e.Part != "" && !slices.Contains(partNames, e.Part) {
				return fmt.Errorf("%s: there is no part called %q", id, e.Part)
			}
			if !slices.Contains([]string{"", "fall", "rise", "pulse", "shake"}, e.Move) {
				return fmt.Errorf("%s: an extra can fall, rise, pulse or shake, not %q", id, e.Move)
			}
			var err error
			if e.SVG, err = Fragment(e.SVG); err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
			if strings.TrimSpace(e.SVG) == "" {
				return fmt.Errorf("%s: one of its extra drawings has no shapes", id)
			}
		}
		c.Moods[id] = m
	}
	return nil
}

// Files are the pictures that belong to it.
func (c *Character) Files() (out []string) {
	if c.Art != "" {
		out = append(out, c.Art)
	}
	for _, id := range slices.Sorted(maps.Keys(c.Moods)) {
		if a := c.Moods[id].Art; a != "" {
			out = append(out, a)
		}
	}
	return out
}

// Missing lists the usual moods this character does not have.
func (c *Character) Missing() (out []string) {
	for _, m := range Moods {
		if _, ok := c.Moods[m.ID]; !ok {
			out = append(out, m.ID)
		}
	}
	return out
}

// Load reads character.json and checks it, wherever it came from.
func Load(file string) (*Character, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var c Character
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if c.Art != "" && !artName.MatchString(c.Art) {
		return nil, fmt.Errorf("%s: the picture has to lie next to it", file)
	}
	for i := range c.Units {
		clean, err := rewrite(c.Units[i].SVG)
		if err != nil {
			return nil, err
		}
		c.Units[i].SVG = clean
	}
	if c.Defs, err = rewrite(c.Defs); err != nil {
		return nil, err
	}
	return &c, c.Check()
}

// Save writes character.json into dir.
func (c *Character) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", " ")
	if err != nil {
		return err
	}
	file := filepath.Join(dir, "character.json")
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

func (c *Character) copy() *Character {
	n := *c
	n.Parts, n.Moods = maps.Clone(c.Parts), maps.Clone(c.Moods)
	return &n
}
