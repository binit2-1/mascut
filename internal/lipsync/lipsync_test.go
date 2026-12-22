package lipsync

import (
	"testing"

	"github.com/wrenlyte/mascut/internal/transcript"
)

func TestTheMouthFollowsWordsAndPauses(t *testing.T) {
	for name, words := range map[string][]transcript.Word{
		"English": {{Text: "Maybe", Start: 0.5, End: 1}, {Text: "yes", Start: 2, End: 2.4}},
		"Hindi":   {{Text: "मगर", Start: 0.5, End: 1}, {Text: "क्यों", Start: 2, End: 2.4}},
	} {
		loud := make([]float64, 150)
		for i := range loud {
			ts := float64(i) * Step
			if ts >= 0.5 && ts < 1 && !(ts >= 0.7 && ts < 0.8) || ts >= 2 && ts < 2.4 {
				loud[i] = 0.2
			}
		}
		cues := Track(words, loud)
		at := func(ts float64) (s int) {
			for _, c := range cues {
				if c.T <= ts {
					s = c.S
				}
			}
			return s
		}
		for _, ts := range []float64{0.2, 0.77, 1.5, 2.9} {
			if at(ts) != Closed {
				t.Errorf("%s: the mouth is open in the silence at %.2f: %v", name, ts, cues)
			}
		}
		opened := false
		for i, c := range cues {
			opened = opened || c.S == Wide || c.S == Round
			if i > 1 && c.T-cues[i-1].T < hold-1e-9 {
				t.Errorf("%s: a shape is too short to see: %v", name, cues)
			}
		}
		if !opened || len(cues) < 6 {
			t.Errorf("%s: it hardly talks: %v", name, cues)
		}
	}
	if len(Track(nil, nil)) != 1 {
		t.Error("without words the mouth stays closed")
	}
	if c := Track([]transcript.Word{{Text: "go", Start: 0, End: 0.4}}, nil); len(c) < 2 {
		t.Errorf("without a recording the words are enough: %v", c)
	}
}
