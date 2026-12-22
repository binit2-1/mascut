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

func TestFireshipWantsCollagesCutoutsAndGIFs(t *testing.T) {
	long := &plan.Plan{Assets: map[string]plan.Asset{
		"doge": {File: "files/doge.webm", Source: "giphy"}, "chip": {File: "files/chip.png", Source: "wikimedia"}}}
	for i := range 10 {
		at := float64(i * 2)
		long.Beats = append(long.Beats, plan.Beat{ID: string(rune('a' + i)), Start: at, End: at + 2,
			Visual: plan.Visual{Type: "footage", Asset: string(rune('a' + i))}})
	}
	find := func(want string) bool {
		for _, i := range Fireship(long) {
			if strings.Contains(i.Msg, want) {
				return true
			}
		}
		return false
	}
	if !find("background-free") || !find("GIF stickers") || !find("collages") {
		t.Fatal("a draft of plain footage must fail")
	}
	for i := 0; i < 10; i += 2 {
		long.Beats[i].Visual = plan.Visual{Type: "plain"}
		long.Beats[i].Overlays = []plan.Overlay{{Type: "image", Asset: "chip"}, {Type: "image", Asset: "doge", At: 0.6}}
	}
	if find("background-free") || find("GIF stickers") || find("collages") || find("has 1 pictures") {
		t.Fatalf("collages must count: %v", Fireship(long))
	}
	long.Beats[0].Overlays = nil
	if !find("a collage needs") {
		t.Fatal("an empty stage must fail")
	}
}
