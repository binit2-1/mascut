package character

import (
	"image"
	"image/color"
	"image/draw"
	"slices"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestTheSampleHasEveryMood(t *testing.T) {
	c, err := Load("../../assets/characters/milo/character.json")
	if err != nil {
		t.Fatal(err)
	}
	if m := c.Missing(); len(m) > 0 {
		t.Errorf("missing %v", m)
	}
	var ids []string
	for _, m := range Moods {
		ids = append(ids, m.ID)
	}
	if !slices.Equal(ids, plan.Moods) {
		t.Errorf("the plan knows %v, characters have %v", plan.Moods, ids)
	}
}

func TestCheckRefusesWhatCannotBeDrawn(t *testing.T) {
	box := &[4]float64{50, 50, 20, 10}
	fresh := func() *Character {
		return &Character{View: [4]float64{0, 0, 100, 100}, Units: []Unit{{SVG: "<path/>"}},
			Parts: map[string]Part{"mouth": {Box: box}}, Moods: map[string]Mood{}}
	}
	if err := fresh().Check(); err != nil {
		t.Fatal(err)
	}
	for name, spoil := range map[string]func(*Character){
		"unknown piece": func(c *Character) { c.Parts["head"] = Part{Units: []int{7}} },
		"unknown part":  func(c *Character) { c.Parts["tail"] = Part{} },
		"no mouth":      func(c *Character) { delete(c.Parts, "mouth") },
		"unknown eyes":  func(c *Character) { c.Moods["sad"] = Mood{Eyes: "laser"} },
		"no drawing":    func(c *Character) { c.Moods["sad"] = Mood{Draw: []Extra{{SVG: "<script>x</script>"}}} },
		"other folder":  func(c *Character) { c.Moods["sad"] = Mood{Art: "../../secret.png"} },
	} {
		c := fresh()
		spoil(c)
		if c.Check() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	c := fresh()
	c.Ink = `red" onload="x`
	c.Moods["sad"] = Mood{Draw: []Extra{{SVG: `<path d="M0 0" onclick="x"/>`}}}
	if err := c.Check(); err != nil || !colour.MatchString(c.Ink) || c.Moods["sad"].Draw[0].SVG != `<path d="M0 0"/>` {
		t.Errorf("%v %+v", err, c)
	}
}

func TestAPlainBackgroundGoesButWhiteEyesStay(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 60, 60))
	fill := func(r image.Rectangle, c color.Color) {
		draw.Draw(img, r, image.NewUniform(c), image.Point{}, draw.Src)
	}
	fill(img.Rect, color.White)
	fill(image.Rect(15, 10, 45, 60), color.NRGBA{200, 90, 30, 255})
	fill(image.Rect(25, 20, 30, 25), color.White)
	if clear(img) || !clearEdges(img) {
		t.Fatal("the background was not recognised")
	}
	if img.NRGBAAt(2, 2).A != 0 || img.NRGBAAt(27, 22).A != 255 {
		t.Error("only the background may go")
	}
	if b := visible(img); b != image.Rect(15, 10, 45, 60) {
		t.Errorf("trimmed to %v", b)
	}
}
