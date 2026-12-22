package validate

import (
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestTheCharacterIsThereAboutHalfTheTime(t *testing.T) {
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
	if got := check(at("happy", 0, 5), at("sad", 5, 4)); got != "" {
		t.Errorf("nine of twenty seconds in two moods is right: %s", got)
	}
	if got := check(at("happy", 0, 2)); !strings.Contains(got, "on screen") {
		t.Errorf("a tenth of the time is too little: %q", got)
	}
	if got := check(at("happy", 0, 4), at("happy", 4, 4)); !strings.Contains(got, "stays") {
		t.Errorf("one mood for eight seconds is frozen: %q", got)
	}
}
