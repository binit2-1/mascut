package character

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A made-up figure: a round head on a box, and a face of a few lines.
const testFace = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200"><g id="Frame 1" fill="none" stroke="#000" stroke-width="6">
<path id="browL" d="M30 40H80"/><path id="browR" d="M120 40H170"/>
<path id="eyeL-top" d="M30 80Q55 50 80 80"/><path id="eyeL-bottom" d="M80 80Q55 110 30 80"/>
<g transform="translate(90 0)"><path id="eyeR-top" d="M30 80Q55 50 80 80"/><path id="eyeR-bottom" d="M30 80Q55 110 80 80"/></g>
<circle id="irisL" cx="55" cy="80" r="10"/><circle id="irisR" cx="145" cy="80" r="10"/>
<path id="mouth-smile-closed" d="M60 140Q100 170 140 140"/><ellipse id="mouth-smile-open" cx="100" cy="150" rx="40" ry="20"/></g></svg>`

func testPose(skin string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 600"><g id="Frame 2"><rect id="body" x="100" y="300" width="200" height="300"/>` + skin + `<path id="hair" d="M100 100H300V130H100Z" onclick="alert(1)"/></g></svg>`
}

const testSkin = `<g transform="translate(100 100)"><circle id="face" cx="100" cy="100" r="100" fill="#dca383"/></g>`

func folder(t *testing.T, face string, poses map[string]string, figure string) string {
	t.Helper()
	dir := t.TempDir()
	put := func(name, text string) {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("face.svg", face)
	for n, p := range poses {
		put("poses/"+n+".svg", p)
	}
	if figure != "" {
		put("figure.json", figure)
	}
	return dir
}

func TestBuildFromAFolder(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	e, err := newEasel(context.Background())
	if err != nil {
		t.Skip("no browser here: ", err)
	}
	e.close()
	poses := map[string]string{"palm": testPose(testSkin), "fists": testPose(testSkin)}
	c, err := Build(context.Background(), folder(t, testFace, poses, `{"poses":{"fists":{"move":[10,0],"face":[200,210,120,0]}},"moods":{"sad":{"body":"fists"}}}`), "Testy")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Missing()) > 0 || c.Moods["explaining"].Body != "palm" || c.Moods["angry"].Body != "fists" || c.Moods["sad"].Body != "fists" {
		t.Errorf("moods: %+v", c.Moods)
	}
	if c.View != [4]float64{100, 100, 210, 500} {
		t.Errorf("the view holds every pose where it was moved to: %v", c.View)
	}
	b := c.Bodies["palm"]
	if strings.Contains(b.Back, "M100 100H300") || !strings.Contains(b.Front, "M100 100H300") || !strings.Contains(b.Back, "circle") {
		t.Error("the face has to come after the skin and before the hair")
	}
	if strings.Contains(b.Front+b.Back, "onclick") {
		t.Error("a handler came through")
	}
	eye := c.Face.Eyes["L"]
	right := c.Face.Eyes["R"]
	if n := len(eye.Bottom); eye.Bottom[0][0] != 30 || eye.Bottom[n-1][0] != 80 || right.Top[0][0] != 120 || c.Face.Line != 6 {
		t.Errorf("lids run from left to right in the face's own coordinates: %v, %v, line %v", eye.Bottom[0], right.Top[0], c.Face.Line)
	}
	again, _, err := Open(c.ID)
	if err != nil || again.Face == nil || len(again.Bodies) != 2 {
		t.Fatalf("it is saved: %v", err)
	}
	if two, err := Build(context.Background(), folder(t, testFace, poses, ""), "Testy"); err != nil || two.ID != c.ID {
		t.Errorf("building again takes the place of the old one: %v", err)
	}

	for what, dir := range map[string]string{
		`layer "face"`:  folder(t, testFace, map[string]string{"palm": testPose("")}, ""),
		`"browL"`:       folder(t, strings.Replace(testFace, "browL", "x", 1), poses, ""),
		"no mouth":      folder(t, strings.ReplaceAll(testFace, "mouth-", "m-"), poses, ""),
		"no drawings":   folder(t, testFace, nil, ""),
		`no mood "mad"`: folder(t, testFace, poses, `{"moods":{"mad":{}}}`),
		`pose "tail"`:   folder(t, testFace, poses, `{"moods":{"sad":{"body":"tail"}}}`),
	} {
		if _, err := Build(context.Background(), dir, "Bad"); err == nil || !strings.Contains(err.Error(), what) {
			t.Errorf("want an error about %s, got %v", what, err)
		}
	}
}

func TestCheckRefusesBadFaces(t *testing.T) {
	lid := [][2]float64{{0, 0}, {5, 5}, {10, 0}}
	fresh := func() *Character {
		eye, brow := Eye{Top: lid, Bottom: lid, Iris: "<circle r=\"3\"/>"}, Brow{SVG: "<path d=\"M0 0H9\"/>"}
		return &Character{View: [4]float64{0, 0, 100, 100},
			Bodies: map[string]Body{"palm": {Back: "<path d=\"M0 0H9\"/>", Clip: "<path d=\"M0 0H9\"/>", Face: [6]float64{1, 0, 0, 1, 0, 0}}},
			Face:   &Face{Line: 3, Eyes: map[string]Eye{"L": eye, "R": eye}, Brows: map[string]Brow{"L": brow, "R": brow}, Mouths: map[string]map[string]string{"smile": {"open": "<path d=\"M0 0H9\"/>"}}},
			Moods:  map[string]Mood{"open": {Body: "palm"}}}
	}
	if err := fresh().Check(); err != nil {
		t.Fatal(err)
	}
	for name, spoil := range map[string]func(*Character){
		"no bodies":      func(c *Character) { c.Bodies = nil },
		"no face":        func(c *Character) { c.Face = nil },
		"unknown body":   func(c *Character) { c.Moods["open"] = Mood{Body: "tail"} },
		"flat face":      func(c *Character) { b := c.Bodies["palm"]; b.Face = [6]float64{}; c.Bodies["palm"] = b },
		"odd name":       func(c *Character) { c.Bodies["../x"] = c.Bodies["palm"] },
		"one lid":        func(c *Character) { c.Face.Eyes["L"] = Eye{Top: lid} },
		"no mouth":       func(c *Character) { c.Face.Mouths = nil },
		"unknown mouth":  func(c *Character) { c.Face.Mouths["grin"] = map[string]string{} },
		"unknown shut":   func(c *Character) { c.Moods["open"] = Mood{Body: "palm", Look: &Look{Shut: "wink"}} },
		"unknown temper": func(c *Character) { c.Moods["open"] = Mood{Body: "palm", Look: &Look{Mouth: "grin"}} },
	} {
		c := fresh()
		spoil(c)
		if c.Check() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	c := fresh()
	c.Bodies["palm"] = Body{Back: `<path d="M0 0H9" onclick="x()"/><script>x()</script>`, Clip: `<path d="M0 0"/>`, Face: [6]float64{1, 0, 0, 1, 0, 0}}
	c.Moods["open"] = Mood{Body: "palm", Look: &Look{BrowL: [2]float64{9, 90}}}
	if err := c.Check(); err != nil || strings.Contains(c.Bodies["palm"].Back, "x()") || c.Moods["open"].Look.BrowL != [2]float64{0.9, 35} {
		t.Errorf("a face is cleaned and kept within limits: %v %+v", err, c.Moods["open"].Look)
	}
}
