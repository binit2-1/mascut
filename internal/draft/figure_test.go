package draft

import (
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestTheCharacterIsNeverThereTwice(t *testing.T) {
	c := func(mood string, at, dur float64) plan.Overlay {
		return plan.Overlay{Type: "character", Mood: mood, At: at, Dur: dur}
	}
	shots := []plan.Shot{{At: 0}, {At: 2}, {At: 4}}
	got := oneFigure([]plan.Overlay{
		c("sad", 1.4, 0), c("happy", 0, 3), {Type: "sticker", At: 1}, c("angry", 2.9, 0), c("neutral", 3.0, 0),
	}, shots, 6)
	want := []plan.Overlay{c("happy", 0, 1.4), {Type: "sticker", At: 1}, c("sad", 1.4, 1.5), c("angry", 2.9, 1.1)}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestTheCharacterStaysUntilTheCut(t *testing.T) {
	shots := []plan.Shot{{At: 0}, {At: 3}}
	for dur, exit := range map[float64]string{0: "", 3: "", 1.5: "bottom"} {
		o := oneFigure([]plan.Overlay{{Type: "character", Exit: "bottom", Dur: dur}}, shots, 6)[0]
		if o.Exit != exit {
			t.Errorf("for %.1f s it leaves with %q, not %q", dur, o.Exit, exit)
		}
	}
}

func TestTheCharacterStandsWhereNothingIsCovered(t *testing.T) {
	right := rect{63, 40, 32, 61}
	if _, moved, ok := stand(right, nil); moved || !ok {
		t.Error("with nothing in the way it stays")
	}
	card := item{rect{55, 30, 40, 50}, "card"}
	at, moved, ok := stand(right, []item{card})
	if !moved || !ok || at.shared(card.rect) > 0 || at.x > 50 {
		t.Errorf("it goes to the free side: %+v %v %v", at, moved, ok)
	}
	if _, _, ok := stand(right, []item{{rect{2, 5, 96, 90}, "card"}}); ok {
		t.Error("over a card as big as the frame it has no place")
	}
}
