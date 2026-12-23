package validate

import (
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestTheCharacterIsThereMostOfTheTimeAndCalm(t *testing.T) {
	check := func(os ...plan.Overlay) string {
		p := &plan.Plan{Assets: map[string]plan.Asset{"me": {Kind: "character"}},
			Beats: []plan.Beat{{ID: "a", End: 10, Overlays: os}, {ID: "b", Start: 10, End: 20}}}
		var out []string
		figures(p, func(_, f string, _ ...any) { out = append(out, f) })
		return strings.Join(out, "|")
	}
	at := func(mood string, from, dur float64) plan.Overlay {
		return plan.Overlay{Type: "character", Asset: "me", Mood: mood, At: from, Dur: dur}
	}
	if got := check(at("open", 0, 5), at("worried", 5, 5)); got != "" {
		t.Errorf("half of the time in two calm moods is right: %s", got)
	}
	if got := check(at("happy", 0, 2)); !strings.Contains(got, "on screen") {
		t.Errorf("a tenth of the time is too little: %q", got)
	}
	if got := check(at("happy", 0, 4), at("happy", 4, 4)); !strings.Contains(got, "stays") {
		t.Errorf("one mood for eight seconds is frozen: %q", got)
	}
	if got := check(at("happy", 0, 5), at("sad", 5, 5)); !strings.Contains(got, "jumps") {
		t.Errorf("from joy to tears in one sentence: %q", got)
	}
	if got := check(at("open", 0, 5), at("idea", 5, 0.4), at("open", 5.4, 4.6)); !strings.Contains(got, "for only") {
		t.Errorf("a mood nobody can read: %q", got)
	}
	if got := check(at("sad", 0, 3), at("open", 3, 2), at("angry", 5, 2), at("open", 7, 1), at("surprised", 8, 2)); !strings.Contains(got, "shocked, sad, angry, let down or crying") {
		t.Errorf("three outbursts in twenty seconds: %q", got)
	}
}
