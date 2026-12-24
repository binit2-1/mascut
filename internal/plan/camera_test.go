package plan

import (
	"slices"
	"testing"
)

func TestTheCameraGoesFromClickToClick(t *testing.T) {
	a := Asset{Spots: []Spot{{At: 2, X: 20, Y: 30, Click: true}, {At: 3, X: 25, Y: 33, Click: true}, {At: 5, X: 80, Y: 70, Click: true, Until: 7}, {At: 14, X: 10, Y: 10, Click: true}}}
	v := Visual{Type: "screen", Asset: "a"}
	got := v.CameraFor(a, 15)
	want := []CameraPoint{
		{At: 2.2, X: 20, Y: 30, Closer: 1.8},       // the second click is beside it: it stays
		{At: 5.2, X: 80, Y: 70, Closer: 1.8},       // straight there, without going out first
		{At: 9.2, X: 50, Y: 50, Closer: 1, Dur: 1}, // after the typing, before a long wait
		{At: 14.2, X: 10, Y: 10, Closer: 1.8},      // the shot ends close
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	v.Trim = []float64{1.9, 4}
	if got := v.CameraFor(a, 2.1); len(got) != 1 || got[0].At != 0 || got[0].X != 20 {
		t.Fatalf("a click at the start of a cut clip: %+v", got)
	}
	v.Zoom = "none"
	if got := v.CameraFor(a, 15); len(got) != 0 {
		t.Fatalf("switched off, but it moves: %+v", got)
	}
	v.Camera = []CameraPoint{{At: 1, X: 5, Y: 5, Closer: 2}}
	if got := v.CameraFor(a, 15); len(got) != 1 || got[0].X != 5 {
		t.Fatalf("its own points were not used: %+v", got)
	}
}

func TestClicksThatAreSeen(t *testing.T) {
	p := &Plan{Assets: map[string]Asset{"a": {Spots: []Spot{{At: 0.5, Click: true}, {At: 2, Click: true}, {At: 2.5}, {At: 6, Click: true}}}},
		Beats: []Beat{{ID: "b01", Start: 10, End: 15, Visual: Visual{Type: "title"}, Shots: []Shot{{At: 1, Visual: Visual{Type: "screen", Asset: "a", Trim: []float64{1, 4}}}, {At: 4, Visual: Visual{Type: "title"}}}}}}
	if got := p.Clicks(); len(got) != 1 || got[0] != (ClickAt{"b01", 2}) {
		t.Fatalf("got %+v", got)
	}
}
