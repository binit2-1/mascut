package validate

import (
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func good() *plan.Plan {
	p := plan.New("t", "vertical")
	p.Beats = []plan.Beat{
		{ID: "hook", Text: "Hook.", Start: 0, End: 2, Visual: plan.Visual{Type: "keyword", Text: "WOW"}},
		{ID: "two", Text: "Two.", Start: 2, End: 4.5, Visual: plan.Visual{Type: "emoji", Emoji: "🦀"}},
	}
	return p
}

func has(is []Issue, lvl Level, sub string) bool {
	for _, i := range is {
		if i.Level == lvl && strings.Contains(i.Msg, sub) {
			return true
		}
	}
	return false
}

func TestGoodPlanHasNoIssues(t *testing.T) {
	if is := Check(good(), Defaults()); len(is) != 0 {
		t.Fatalf("unexpected issues: %v", is)
	}
}

func TestPacingAndStructure(t *testing.T) {
	p := good()
	p.Beats[0].End, p.Beats[1].Start, p.Beats[1].End = 4, 4, 11 // slow hook, long beat
	p.Beats = append(p.Beats, plan.Beat{ID: "two", Start: 11, End: 12, Visual: plan.Visual{Type: "gif"}})
	is := Check(p, Defaults())
	for _, want := range []struct {
		lvl Level
		sub string
	}{
		{Warning, "first shot holds 4.0s"},
		{Warning, "emoji shot runs 7.0s"},
		{Error, "duplicate beat id"},
		{Error, `unknown visual type "gif"`},
	} {
		if !has(is, want.lvl, want.sub) {
			t.Errorf("missing %s %q in %v", want.lvl, want.sub, is)
		}
	}
	if is[0].Level != Error {
		t.Errorf("errors should sort first")
	}
}

func TestUntimedPlanAsksForSync(t *testing.T) {
	p := good()
	p.Beats[1].End = 0
	if !has(Check(p, Defaults()), Error, "mascut plan sync") {
		t.Fatal("expected a sync hint")
	}
}

func TestThirdPartyClipRules(t *testing.T) {
	p := good()
	p.Beats[1].Visual = plan.Visual{Type: "clip", Asset: "meme"}
	p.Assets = map[string]plan.Asset{"meme": {File: "x.mp4", Kind: "video", Source: "user-url",
		SourceURL: "https://example.com/v", License: "unverified, user-supplied", Fetched: "2026-12-21"}}

	is := Check(p, Defaults())
	if !has(is, Warning, "talk over it") || HasErrors(is) {
		t.Fatalf("an unverified clip without commentary should only warn: %v", is)
	}
	p.Beats[1].Commentary = true
	r := Defaults()
	r.Final = true
	if is := Check(p, r); HasErrors(is) || has(is, Warning, "unverified") {
		t.Fatalf("any source is allowed (user decision): %v", is)
	}
}

func TestShotsOverlaysAndStills(t *testing.T) {
	p := good()
	b := &p.Beats[1]
	b.Start, b.End = 2.5, 7.5
	b.Visual = plan.Visual{Type: "keyword", Text: "HI"}
	is := Check(p, Defaults())
	if !has(is, Warning, "nothing changes for 5.0s") {
		t.Fatalf("a 5 s still should warn: %v", is)
	}
	b.Shots = []plan.Shot{{At: 2, Visual: plan.Visual{Type: "kinetic", Text: "WOW", Transition: "glitch"}}}
	b.Overlays = []plan.Overlay{{Type: "sticker", Text: "lol", At: 1}, {Type: "arrow", At: 3}, {Type: "nope"}}
	is = Check(p, Defaults())
	for _, want := range []string{"needs a head position", `unknown overlay type "nope"`} {
		if !has(is, Error, want) {
			t.Errorf("missing error %q in %v", want, is)
		}
	}
	if has(is, Warning, "nothing changes") {
		t.Errorf("cuts and stickers every <2.5 s should satisfy the still rule: %v", is)
	}
	b.Shots[0].At = 9
	if !has(Check(p, Defaults()), Error, "inside the beat") {
		t.Error("a shot after the beat ends should be an error")
	}
}

func TestDiagramArrowsNeedItems(t *testing.T) {
	p := good()
	p.Beats[1].Visual = plan.Visual{Type: "diagram", Items: []plan.DiagramItem{{ID: "a"}}, Arrows: []plan.DiagramArrow{{From: "a", To: "b"}}}
	if !has(Check(p, Defaults()), Error, "does not exist") {
		t.Fatal("arrow to a missing item should error")
	}
}

func TestMissingProvenance(t *testing.T) {
	p := good()
	p.Beats[1].Visual = plan.Visual{Type: "image", Asset: "pic"}
	if !has(Check(p, Defaults()), Error, "no provenance") {
		t.Fatal("expected missing provenance error")
	}
}

func TestCredits(t *testing.T) {
	p := good()
	p.Beats[1].Visual = plan.Visual{Type: "image", Asset: "crab"}
	p.Assets = map[string]plan.Asset{"crab": {Kind: "image", Source: "pexels", SourceURL: "https://pexels.com/p/1",
		License: "Pexels License", Author: "Ana", Fetched: "2026-12-21"}}
	c := Credits(p)
	if !strings.Contains(c, "crab by Ana (Pexels License), via pexels: https://pexels.com/p/1 (fetched 2026-12-21, 2.5s used)") {
		t.Fatalf("credits:\n%s", c)
	}
}

func TestNonCommercialAndNoDerivativesWarn(t *testing.T) {
	p := good()
	p.Beats[1].Visual = plan.Visual{Type: "image", Asset: "nc"}
	p.Assets = map[string]plan.Asset{"nc": {Kind: "image", Source: "openverse", SourceURL: "https://x", License: "CC BY-NC 2.0", Fetched: "2026-12-21"}}
	if !has(Check(p, Defaults()), Warning, "non-commercial") {
		t.Fatal("expected NC warning")
	}
	p.Assets["nc"] = plan.Asset{Kind: "image", Source: "openverse", SourceURL: "https://x", License: "CC BY-ND 2.0", Fetched: "2026-12-21"}
	if !has(Check(p, Defaults()), Warning, "no-derivatives") {
		t.Fatal("expected ND warning")
	}
}

func TestCreditsNameEveryPictureOnScreen(t *testing.T) {
	p := &plan.Plan{Title: "t", Assets: map[string]plan.Asset{
		"shot": {Source: "unsplash"}, "sticker": {Source: "giphy"}, "mine": {Source: "own"}},
		Beats: []plan.Beat{{Start: 0, End: 4, Visual: plan.Visual{Type: "image", Asset: "shot"},
			Overlays: []plan.Overlay{{Type: "image", Asset: "sticker", At: 1, Dur: 2}, {Type: "image", Asset: "mine"}}}}}
	c := Credits(p)
	if !strings.Contains(c, "- sticker by") || !strings.Contains(c, "2.0s used") || !strings.Contains(c, "- shot by") || strings.Contains(c, "mine") {
		t.Fatal(c)
	}
}
