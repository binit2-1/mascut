package draft

import (
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func same(at float64) float64 { return at }

func TestMoodsSwapInPlace(t *testing.T) {
	from := plan.Overlay{Type: "character", X: 21, Scale: 32, Mood: "sad", At: 1}
	got := play(from, turn{at: 1, end: 6}, []feeling{
		{At: 3, Does: "wonders", Mood: "thinking"}, {At: 1.1, Does: "presents", Mood: "open"}, {At: 3.4, Does: "too soon", Mood: "idea"}, {At: 4.2, Does: "unknown", Mood: "dancing"}, {At: 5.5, Does: "too late", Mood: "happy"},
	}, same)
	if len(got) != 2 || got[0].Mood != "open" || got[0].At != 1 || got[0].Dur != 2 || got[1].Mood != "thinking" || got[1].Dur != 3 || got[1].X != 21 {
		t.Errorf("%+v", got)
	}
	if play(from, turn{at: 1, end: 6}, nil, same) != nil {
		t.Error("without an answer the old moods stay")
	}
}

func TestTurnsJoinMoodsAtOnePlace(t *testing.T) {
	c := func(at, dur, x float64) plan.Overlay {
		return plan.Overlay{Type: "character", At: at, Dur: dur, X: x}
	}
	d := &job{board: &board{Beats: []plan.Beat{{ID: "b01", End: 8, Overlays: []plan.Overlay{
		c(1.5, 1.5, 21), {Type: "sticker", At: 1}, c(0, 1.5, 21), c(3, 1, 50), c(6, 0, 21),
	}}, {ID: "b02", Start: 8, End: 10, Overlays: []plan.Overlay{c(0, 0, 21)}}}}}
	got := d.turns(nil)
	if len(got) != 4 || got[0].at != 0 || got[0].end != 3 || len(got[0].overlays) != 2 || got[1].end != 4 || got[2].end != 8 || got[3].beat != 1 {
		t.Errorf("%+v", got)
	}
	if n := len(d.turns(map[string]bool{"b02": true})); n != 1 {
		t.Errorf("only the named sentences: %d", n)
	}
}

func TestAFaceIsAnotherMood(t *testing.T) {
	from := plan.Overlay{Type: "character", X: 21, At: 0}
	got := play(from, turn{at: 0, end: 6}, []feeling{
		{At: 0, Mood: "open"},
		{At: 1.5, Mood: "open", Face: &plan.Face{Brows: "left-up"}},
		{At: 3, Mood: "open", Face: &plan.Face{Brows: "left-up"}},    // the same again
		{At: 4.5, Mood: "idea", Face: &plan.Face{Eyes: "sparkling"}}, // no such eyes: the mood stays
	}, same)
	if len(got) != 3 || got[0].Face != nil || got[1].Face == nil || got[1].Dur != 3 || got[2].Mood != "idea" || got[2].Face != nil {
		t.Errorf("%+v", got)
	}
}
