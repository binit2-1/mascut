package pipeline

import (
	"math"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/transcript"
)

func TestSoundsGoAfterSpokenWords(t *testing.T) {
	pl := &plan.Plan{Assets: map[string]plan.Asset{"boing": {Kind: "audio", Duration: 0.5}},
		Beats: []plan.Beat{{ID: "b01", Start: 0, End: 2, Text: "I panic."}, {ID: "b02", Start: 2, End: 4, Text: "Then I panic again."}}}
	pl.Captions.Words = []transcript.Word{{Text: "I", Start: 0, End: 0.3}, {Text: "panic.", Start: 0.4, End: 1}, {Text: "Then", Start: 2, End: 2.3},
		{Text: "I", Start: 2.3, End: 2.5}, {Text: "panic", Start: 2.5, End: 3.1}, {Text: "again.", Start: 3.2, End: 3.8}}
	pr := &project.Project{Dir: t.TempDir()}
	for _, c := range []struct {
		word, beat string
		near, want float64
	}{{"panic", "", 0, 1}, {"Panic!", "b02", 0, 3.1}, {"panic", "", 3.5, 3.1}, {"I panic again", "", 0, 3.8}} {
		got, err := PlaceSounds(pr, pl, []plan.Edit{{Op: "insert", Word: c.word, Start: c.near, Ref: plan.Ref{Beat: c.beat}, Sound: &plan.Sound{Asset: "boing"}}})
		if err != nil || math.Abs(got[0].Start-c.want) > 1e-6 || got[0].Word != "" {
			t.Errorf("%+v: %+v %v", c, got, err)
		}
	}
	for _, bad := range []plan.Edit{{Op: "insert", Word: "zebra", Sound: &plan.Sound{Asset: "boing"}}, {Op: "insert", Word: "panic", Overlay: &plan.Overlay{}},
		{Op: "insert", Sound: &plan.Sound{Asset: "sfx:no-such-sound"}}} {
		if _, err := PlaceSounds(pr, pl, []plan.Edit{bad}); err == nil {
			t.Errorf("accepted: %+v", bad)
		}
	}
}
