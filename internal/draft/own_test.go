package draft

import (
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/validate"
)

func TestAskingForOwnMaterialInWords(t *testing.T) {
	for text, want := range map[string]bool{
		"why Go has no exceptions, in 30 seconds": false,
		"the history of memes":                    false,
		"how git works, no memes and all":         true,
		"I want no memes":                         true,
		"explain DNS without any external media":  true,
		"explain DNS, no stock photos":            true,
		"make a raw video about pointers":         true,
		"remove all memes":                        true,
		"don't use gifs":                          true,
		"use only my own material":                true,
		"no memes, but real photos of the people": false,
		"no gifs, only logos":                     false,
		"why social media has no privacy":         false,
		"DNS कैसे काम करता है, बिना मीम के":                       true,
		"no internet pictures please, explain what a compiler is": true,
	} {
		if got := WantsOwnOnly(text); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
}

func TestOwnOnlyKeepsTheInternetOut(t *testing.T) {
	d := &job{pl: &plan.Plan{}, o: Options{On: func(agent.Event) {}}}
	d.ownOnly("")
	b := &board{Media: []*need{{Key: "cat", How: "meme"}}, Names: []name{{Say: "Google", Media: "logo"}}}
	d.strip(b)
	if len(b.Media)+len(b.Names) != 0 || !d.pl.OwnOnly {
		t.Fatalf("%+v", b)
	}
	for _, text := range []string{d.o.standing() + storyboardPrompt(d.o, plan.FormatSpec{}, "", ""), d.o.standing() + revisePrompt(d.o, b2(), "", "", nil), d.o.standing() + watchPrompt(d.o, b2(), "", "")} {
		if strings.Contains(text, "Giphy") || strings.Contains(text, "%!") || !strings.Contains(text, "nothing is fetched from the internet") {
			t.Error("the prompt still talks about memes, or is broken")
		}
	}
	p := &plan.Plan{OwnOnly: true, Assets: map[string]plan.Asset{"m": {Source: "giphy", Kind: "gif"}, "mine": {Source: "own", Kind: "image"}, "me": {Kind: "character", Source: "character"}},
		Beats: []plan.Beat{{ID: "b01", Text: "x", End: 2, Visual: plan.Visual{Type: "image", Asset: "mine"}, Overlays: []plan.Overlay{{Type: "image", Asset: "m", Dur: 1}, {Type: "character", Asset: "me", Dur: 1}}}}}
	bad := 0
	for _, i := range validate.Check(p, validate.Defaults()) {
		if strings.Contains(i.Msg, "only own material") {
			bad++
		}
	}
	if bad != 1 {
		t.Errorf("%d files refused, want only the meme", bad)
	}
}

func b2() *board { return &board{} }

func TestThingsStayInsideTheBoxOfADiagram(t *testing.T) {
	v := plan.Visual{Type: "diagram", Items: []plan.DiagramItem{{Kind: "box", Text: "FILES", X: 78, Y: 60, W: 18, H: 26}}}
	drawn := []item{{rect{69, 45, 18, 28}, "card"}}
	inside, half := item{rect{74, 54, 8, 12}, "text"}, item{rect{64, 54, 10, 12}, "text"}
	if clash(inside, outsideOf(inside.rect, v, drawn)) != 0 {
		t.Error("an icon inside the box was pushed out")
	}
	if clash(half, outsideOf(half.rect, v, drawn)) == 0 {
		t.Error("something over the edge of the box may stay")
	}
	if two := append(drawn, item{rect{75, 55, 6, 8}, "text"}); clash(inside, outsideOf(inside.rect, v, two)) == 0 {
		t.Error("two things in one box cover each other")
	}
}
