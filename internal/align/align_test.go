package align

import (
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/transcript"
)

func w(text string, s, e float64) transcript.Word {
	return transcript.Word{Text: text, Start: s, End: e}
}

func TestWordsCorrectsMisheardWords(t *testing.T) {
	heard := []transcript.Word{w("the", 0, .2), w("moral", .2, .5), w("checker", .5, 1)}
	got := Words("The borrow checker.", heard)
	if len(got) != 3 || got[1].Text != "borrow" || got[1].Start != .2 || got[2].Text != "checker." {
		t.Fatalf("got %+v", got)
	}
}

func TestWordsInterpolatesUnheard(t *testing.T) {
	heard := []transcript.Word{w("one", 0, 1), w("four", 3, 4)}
	got := Words("one two three four", heard)
	if got[1].Start != 1 || got[2].Start != 2 || got[3].Start != 3 {
		t.Fatalf("interpolation wrong: %+v", got)
	}
}

func TestBeatsAreContiguous(t *testing.T) {
	p := &plan.Plan{Beats: []plan.Beat{{ID: "a", Text: "Hello there."}, {ID: "b", Text: "General Kenobi."}}}
	words := []transcript.Word{w("Hello", .3, .6), w("there.", .6, 1), w("General", 1.4, 1.8), w("Kenobi.", 1.8, 2.4)}
	Beats(p, words, 0.5)
	a, b := p.Beats[0], p.Beats[1]
	if a.Start != 0 || a.End != 1.4 || b.Start != 1.4 || b.End != 2.9 {
		t.Fatalf("got a=%v..%v b=%v..%v", a.Start, a.End, b.Start, b.End)
	}
}

func TestLockedBeatsKeepTheirTimes(t *testing.T) {
	p := &plan.Plan{Beats: []plan.Beat{{Text: "one two"}, {Text: "three", Locked: true, Start: 5, End: 6}, {Text: "four"}}}
	ws := []transcript.Word{w("one", 0, 0.5), w("two", 0.5, 1), w("three", 1, 1.5), w("four", 1.5, 2)}
	Beats(p, ws, 0.5)
	if b := p.Beats[1]; b.Start != 5 || b.End != 6 {
		t.Fatalf("locked beat moved: %+v", b)
	}
	if p.Beats[0].End != 5 || p.Beats[2].Start != 6 {
		t.Fatalf("neighbours should meet the locked beat: %+v", p.Beats)
	}
}
