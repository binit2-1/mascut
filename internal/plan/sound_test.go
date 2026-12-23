package plan

import (
	"encoding/json"
	"testing"
)

func soundPlan() *Plan {
	return &Plan{Assets: map[string]Asset{"boing": {Kind: "audio", Duration: 2}, "pic": {Kind: "image"}}, Beats: []Beat{
		{ID: "b01", Start: 0, End: 4, Visual: Visual{Type: "plain"}, Sounds: []Sound{{At: 1, Asset: "boing"}}},
		{ID: "b02", Start: 4, End: 8, Visual: Visual{Type: "plain"}},
	}}
}

func TestSoundsAreEditedLikeEverythingElse(t *testing.T) {
	p := soundPlan()
	apply := func(e Edit) Ref {
		t.Helper()
		r, err := p.Apply(e)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	first := Ref{"b01", "sound", 0}
	// Trimmed at both ends: the rest of the sound stays where it was.
	apply(Edit{Op: "trim", Ref: first, Start: 1.5, End: 2.5})
	if s := p.Beats[0].Sounds[0]; s.At != 1.5 || s.From != 0.5 || s.Dur != 1 {
		t.Errorf("trimmed: %+v", s)
	}
	// It cannot start before the file does.
	apply(Edit{Op: "trim", Ref: first, Start: 0, End: 3})
	if s := p.Beats[0].Sounds[0]; s.At != 1 || s.From != 0 || s.Dur != 0 {
		t.Errorf("grown back: %+v", s)
	}
	if r := apply(Edit{Op: "move", Ref: first, Start: 5}); r.String() != "b02:sound:0" || p.Beats[1].Sounds[0].At != 1 || len(p.Beats[0].Sounds) != 0 {
		t.Errorf("moved: %v %+v", r, p.Beats)
	}
	apply(Edit{Op: "insert", Start: 4.5, Sound: &Sound{Hush: 1}})
	if it := p.Items(); it[len(it)-2].Label != "music pauses" || it[len(it)-1].End != 7 {
		t.Errorf("items: %+v", it)
	}
	apply(Edit{Op: "edge", Ref: Ref{"b02", "beat", 0}, Start: 4.8})
	if len(p.Beats[0].Sounds) != 1 || p.Beats[1].Sounds[0].At != 0.2 {
		t.Errorf("after the edge moved: %+v", p.Beats)
	}
	apply(Edit{Op: "set", Ref: Ref{"b02", "sound", 0}, Field: "gain", Value: json.RawMessage("0.2")})
	apply(Edit{Op: "delete", Ref: Ref{"b01", "sound", 0}})
	for _, e := range []Edit{
		{Op: "insert", Start: 1, Sound: &Sound{}}, {Op: "insert", Start: 1, Sound: &Sound{Asset: "pic"}},
		{Op: "set", Ref: Ref{"b02", "sound", 0}, Field: "gain", Value: json.RawMessage("7")}, {Op: "delete", Ref: Ref{"b02", "sound", 4}},
	} {
		if _, err := p.Apply(e); err == nil {
			t.Errorf("%+v was accepted", e)
		}
	}
}

func TestSoundsStayOnTheirWord(t *testing.T) {
	p := soundPlan()
	p.Retime([]Knot{{0, 0}, {1, 2}, {4, 5}, {8, 9}})
	if at := p.Beats[0].Sounds[0].At; at != 2 {
		t.Errorf("after a new recording it is at %v", at)
	}
	p = soundPlan()
	p.Beats[1].Sounds = []Sound{{At: 1, Asset: "boing"}}
	p.Stretch(0, 4, 2)
	if a, b := p.Beats[0].Sounds[0].At, p.Beats[1].Sounds[0].At; a != 1.5 || b != 1 {
		t.Errorf("after stretching: %v %v", a, b)
	}
}
