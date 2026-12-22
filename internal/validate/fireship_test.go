package validate

import (
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestFireshipCheck(t *testing.T) {
	good := &plan.Plan{Beats: []plan.Beat{
		{ID: "b1", Start: 0, End: 4, Visual: plan.Visual{Type: "footage", Asset: "a"},
			Shots:    []plan.Shot{{At: 2, Visual: plan.Visual{Type: "image", Asset: "b"}}},
			Overlays: []plan.Overlay{{Type: "sticker", Text: "X", At: 1}, {Type: "sticker", Text: "Y", At: 3}}},
		{ID: "b2", Start: 4, End: 6, Visual: plan.Visual{Type: "cutout", Asset: "c"},
			Overlays: []plan.Overlay{{Type: "sticker", Text: "Z", At: 1}}},
	}}
	if got := Fireship(good); len(got) != 0 {
		t.Fatalf("a good draft failed: %v", got)
	}
	if pace := PaceOf(good); pace.Cut != 2 || pace.Change != 1 {
		t.Fatalf("pace %+v", pace)
	}
	bad := &plan.Plan{Beats: []plan.Beat{
		{ID: "b1", Start: 0, End: 6, Visual: plan.Visual{Type: "kinetic", Text: "HI"}},
		{ID: "b2", Start: 6, End: 8, Visual: plan.Visual{Type: "keyword", Text: "again"}},
		{ID: "b3", Start: 8, End: 10, Visual: plan.Visual{Type: "cards", Cards: []plan.Card{{Style: "headline", Title: "Made up"}}}},
	}}
	var all []string
	for _, i := range Fireship(bad) {
		all = append(all, i.Msg)
	}
	for _, want := range []string{"cuts come every", "first shot holds", "runs 6.0s", "second text card", "no source link", "nothing new"} {
		if !strings.Contains(strings.Join(all, "\n"), want) {
			t.Errorf("missed %q in %v", want, all)
		}
	}
}
