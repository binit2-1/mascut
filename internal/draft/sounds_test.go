package draft

import (
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/transcript"
)

func TestWantsSounds(t *testing.T) {
	for text, want := range map[string]bool{"why Go exists, with sound effects": true, "a video on Go, add some SFX": true,
		"the speed of sound": false, "a video on Go without sound effects": false, "no sfx please": false} {
		if WantsSounds(text) != want {
			t.Errorf("%q: %v", text, !want)
		}
	}
}

func TestEffectsNeverBreakTheRules(t *testing.T) {
	d := &job{pr: &project.Project{Dir: t.TempDir()}, pl: &plan.Plan{Beats: []plan.Beat{
		{ID: "b01", Start: 0, End: 4, Text: "It worked."}, {ID: "b02", Start: 4, End: 20, Text: "Then it broke."}}}}
	d.pl.Captions.Words = []transcript.Word{{Text: "It", Start: 0, End: 0.5}, {Text: "worked.", Start: 0.5, End: 1}, {Text: "Then", Start: 1.2, End: 2.2}, {Text: "it", Start: 4.1, End: 5}, {Text: "broke.", Start: 5, End: 6}}
	if err := d.addEffect(effect{Beat: "b02", Word: "broke", Sound: "sfx:sad-trombone"}); err != nil {
		t.Fatal(err)
	}
	if s := d.pl.Beats[1].Sounds; len(s) != 1 || s[0].Dur != 0 || s[0].Gain != nil {
		t.Errorf("in a pause it plays as it is: %+v", s)
	}
	// Over speech it is cut short.
	if err := d.addEffect(effect{Beat: "b01", Word: "worked", Sound: "sfx:applause"}); err != nil {
		t.Fatal(err)
	}
	if s := d.pl.Beats[0].Sounds; len(s) != 1 || s[0].Dur != 0.6 {
		t.Errorf("over speech: %+v", s)
	}
	if err := d.addEffect(effect{Beat: "b01", Word: "worked", Sound: "sfx:coin"}); err == nil {
		t.Error("a second sound at the same moment was accepted")
	}
	if len(d.pl.Beats[0].Sounds) != 1 {
		t.Error("the refused sound stayed")
	}
}
