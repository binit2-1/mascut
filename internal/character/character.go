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
	Marks  []string        `json:"marks,omitempty"` // signs of the feeling, see renderer/marks.ts
}

// MoodInfo describes a mood for people and for the AI.
type MoodInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
	From  string `json:"-"` // made from this mood when nobody drew it
}

// Moods are the ones every character gets.
var Moods = []MoodInfo{
	{ID: "explaining", Name: "Explaining", About: "talking to you, friendly; one hand open in front of the body, slightly raised"},
	{ID: "open", Name: "Open hands", About: "\"there it is\": both arms open and low, palms up, relaxed confident smile, level brows, shoulders down"},
	{ID: "pointing", Name: "Pointing", About: "one arm stretched out to the right side of the picture, pointing at something there, head turned a little that way"},
	{ID: "idea", Name: "Finger up", About: "making a point: one hand raised beside the head with only the index finger up, brows raised, friendly"},
	{ID: "happy", Name: "Happy", About: "big smile, happy eyes, chest out, arms proud: hands on the hips or a thumb up"},
	{ID: "excited", Name: "Excited", About: "ready to go: both fists up in front of the shoulders, wide grin, bright eyes"},
	{ID: "thinking", Name: "Thinking", About: "a hand at the chin, head tilted, one brow up, mouth small and flat"},
	{ID: "unsure", Name: "Unsure", About: "a shrug: both hands out with palms up, shoulders up, crooked brows, mouth pulled down a little"},
	{ID: "worried", Name: "Worried", About: "a problem: one hand on the forehead or in the hair, brows up in the middle, uneasy mouth"},
	{ID: "surprised", Name: "Shocked", About: "wide eyes, brows high, leaning back, hands up beside the face or on the cheeks"},
	{ID: "sad", Name: "Sad", About: "head down, brows up in the middle, mouth down, a tear, arms hanging"},
	{ID: "angry", Name: "Angry", About: "brows down in the middle, mouth down, head forward, fists, a red anger mark or steam"},
	{ID: "neutral", Name: "Listening", About: "calm, standing still, small smile, arms down"},
	{ID: "proud", Name: "Proud", About: "pleased with itself: chest out, big smile, blushing cheeks, sparkling eyes", From: "happy"},
	{ID: "disappointed", Name: "Disappointed", About: "let down and tired: bags under half-closed eyes, a grey forehead, mouth down", From: "sad"},
	{ID: "crying", Name: "Crying", About: "crying like in a cartoon: streams of tears from white eyes, mouth down", From: "sad"},
	{ID: "tired", Name: "Tired", About: "worn out: heavy lids, a wrinkled and drained face, the mouth hanging open with the tongue out", From: "sad"},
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
		for _, k := range m.Marks {
			if !slices.Contains(Marks, k) {
				return fmt.Errorf("%s: a mark is %s, not %q", id, strings.Join(Marks, ", "), k)
			}
		}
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

// complete gives a character the moods that can be made from others, so the
// ones made before such a mood existed have it too.
func (c *Character) complete() {
	for _, m := range Moods {
		if _, ok := c.Moods[m.ID]; ok || m.From == "" {
			continue
		}
		from, ok := c.Moods[m.From]
		if !ok {
			continue
		}
		now := Mood{Poses: from.Poses, Mouth: from.Mouth, Eyes: from.Eyes, Hide: from.Hide, Draw: from.Draw, Art: from.Art, Body: from.Body}
		now.Marks = slices.Clone(moodMarks[m.ID])
		if c.Face != nil {
			look := looks[m.ID]
			now.Look, now.Body = &look, c.pose(m.ID, from.Body)
		}
		switch m.ID {
		case "proud":
			now.Eyes, now.Mouth = "open", max(from.Mouth, 0.8) // sparkles need open eyes
		case "disappointed", "tired":
			now.Eyes, now.Mouth = "half", min(from.Mouth, -0.5)
			now.Draw = nil // the tears of a sad figure
		case "crying":
			now.Eyes, now.Mouth, now.Motion = "closed", -1, "sob"
			now.Draw = nil
		}
		if c.Face != nil {
			now.Motion = ""
		}
		c.Moods[m.ID] = now
	}
}

// pose is the drawing that suits a mood best.
func (c *Character) pose(mood, other string) string {
	for _, p := range bodyOf[mood] {
		if _, ok := c.Bodies[p]; ok {
			return p
		}
	}
	return other
}

// Marks are the signs of a feeling a mood can show, and moodMarks the ones
// that belong to it. renderer/marks.ts draws them.
var (
	Marks     = []string{"anger", "gloom", "bags", "tears", "tear", "blush", "sparkle", "weary", "tongue"}
	moodMarks = map[string][]string{
		"angry": {"anger"}, "disappointed": {"gloom", "bags"}, "crying": {"tears"}, "proud": {"blush", "sparkle"}, "tired": {"weary", "tongue"},
	}
)

// Missing lists the usual moods this character does not have.
func (c *Character) Missing() (out []string) {
	for _, m := range Moods {
		if _, ok := c.Moods[m.ID]; !ok && m.From == "" {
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
	if err := c.Check(); err != nil {
		return nil, err
	}
	c.complete()
	return &c, nil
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
