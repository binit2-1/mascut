package theme

import (
	"math"
	"testing"
)

func TestContrastKnownValues(t *testing.T) {
	r, _ := Contrast("#000000", "#ffffff")
	if math.Abs(r-21) > 0.01 {
		t.Fatalf("black/white = %v, want 21", r)
	}
	r, _ = Contrast("#777777", "#ffffff")
	if math.Abs(r-4.48) > 0.01 {
		t.Fatalf("#777/#fff = %v, want 4.48", r)
	}
}

// TestAllThemesPassWCAGAA is the brief's per-theme accessibility gate.
func TestAllThemesPassWCAGAA(t *testing.T) {
	ids := List()
	if len(ids) != 10 {
		t.Fatalf("want 10 themes, got %v", ids)
	}
	for _, id := range ids {
		th, err := Load(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range Required {
			if th.Colors[k] == "" {
				t.Errorf("%s: missing colour %q", id, k)
			}
		}
		for _, f := range CheckAA(th) {
			t.Errorf("%s: %s", id, f)
		}
	}
}

func TestCaptionStylesResolve(t *testing.T) {
	th, _ := Load("catppuccin-mocha")
	for _, id := range ListCaptions() {
		cs, err := LoadCaption(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []string{cs.Fill, cs.Active} {
			if got := th.Color(c); got == "#ff00ff" {
				t.Errorf("caption %s: colour %q does not resolve", id, c)
			}
		}
	}
}

func TestChunkyShowsOneWordInItsOwnFace(t *testing.T) {
	c, err := LoadCaption("chunky")
	if err != nil {
		t.Fatal(err)
	}
	if c.PerLine(3) != 1 || c.Face("") != "chunky" || c.Face("geist") != "geist" {
		t.Errorf("chunky: %d words, face %q, chosen face %q", c.PerLine(3), c.Face(""), c.Face("geist"))
	}
	pop, _ := LoadCaption("pop")
	if pop.PerLine(3) != 3 || pop.Face("") != "" {
		t.Errorf("pop changed: %d words, face %q", pop.PerLine(3), pop.Face(""))
	}
}
