package studio

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/theme"
	"github.com/wrenlyte/mascut/internal/transcript"
)

func input(t *testing.T) Input {
	th, err := theme.Load("catppuccin-mocha")
	if err != nil {
		t.Fatal(err)
	}
	cs, err := theme.LoadCaption("pop")
	if err != nil {
		t.Fatal(err)
	}
	p := plan.New("Studio test", "landscape")
	p.Audio.Narration = "audio/narration.wav"
	p.Captions.Enabled = true
	p.Beats = []plan.Beat{
		{ID: "hook", Text: "Rust is fast.", Start: 0, End: 1.5, Visual: plan.Visual{Type: "keyword", Text: "FAST"}},
		{ID: "gif", Text: "lol", Start: 1.5, End: 3, Visual: plan.Visual{Type: "image", Asset: "meme"}},
		{ID: "pic", Text: "look", Start: 3, End: 4, Visual: plan.Visual{Type: "image", Asset: "pic"},
			Shots:    []plan.Shot{{At: 0.5, Visual: plan.Visual{Type: "cutout", Asset: "cut", Transition: "glitch"}}},
			Overlays: []plan.Overlay{{Type: "sticker", Text: "lol", At: 0.2}, {Type: "image", Asset: "face", At: 0.4}},
			Sfx:      []plan.Sfx{{At: 0.1, Sound: "boom"}}},
	}
	p.Assets = map[string]plan.Asset{
		"meme": {File: "/lib/meme.gif", Kind: "gif"},
		"pic":  {File: "/lib/pic.png", Kind: "image"},
		"cut":  {File: "/lib/cut.png", Kind: "image"},
		"face": {File: "/lib/face.png", Kind: "image"},
	}
	files := map[string]string{"meme": "/cache/meme.mp4", "pic": "/lib/pic.png", "cut": "/lib/cut.png", "face": "/lib/face.png"}
	return Input{Plan: p, ProjectDir: "/proj", Theme: th, Caption: cs,
		Words:     []transcript.Word{{Text: "Rust", Start: 0.1, End: 0.4}, {Text: "is", Start: 0.4, End: 0.6}},
		AssetFile: func(id string) (string, error) { return files[id], nil }}
}

func TestCompile(t *testing.T) {
	out, doc, err := Compile(input(t))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Width != 1920 || doc.Height != 1080 || doc.Duration != 4 || doc.FPS != FPS {
		t.Fatalf("size/duration: %+v", doc)
	}
	if m := doc.Media["meme"]; m.Kind != "video" || !m.Loop || out.Copies[m.URL] != "/cache/meme.mp4" {
		t.Fatalf("converted gif should be a looping video: %+v", m)
	}
	if m := doc.Media["pic"]; m.Kind != "image" || m.Loop {
		t.Fatalf("png should be an image: %+v", m)
	}
	if doc.Captions == nil || len(doc.Captions.Lines) != 1 || doc.Captions.Style.Fill != "#ffffff" {
		t.Fatalf("captions: %+v", doc.Captions)
	}
	for _, id := range []string{"cut", "face"} {
		if _, ok := doc.Media[id]; !ok {
			t.Errorf("asset %q from a shot or overlay was not collected", id)
		}
	}
	// Sound effects from older plans are ignored: nothing ships, nothing plays.
	for name := range out.Files {
		if strings.Contains(name, "sfx") {
			t.Errorf("sound effect shipped: %s", name)
		}
	}
	if f := doc.Fonts["pixel"]; f.Family != "Press Start 2P" || out.Files[f.URL] == nil {
		t.Errorf("pixel font: %+v", f)
	}
	if doc.Narration == "" || out.Copies[doc.Narration] != "/proj/audio/narration.wav" {
		t.Fatalf("narration: %q", doc.Narration)
	}
	for _, f := range []string{"index.html", "doc.json", "assets/gsap.min.js", "assets/mascut-render.js", "assets/fonts/Geist-Variable.woff2"} {
		if _, ok := out.Files[f]; !ok {
			t.Errorf("missing %s", f)
		}
	}
	var back Doc
	if err := json.Unmarshal(out.Files["doc.json"], &back); err != nil || back.Version != DocVersion {
		t.Fatalf("doc.json: %v", err)
	}
}

func TestDeterministic(t *testing.T) {
	a, _, err := Compile(input(t))
	if err != nil {
		t.Fatal(err)
	}
	b, _, _ := Compile(input(t))
	if !bytes.Equal(a.Files["doc.json"], b.Files["doc.json"]) {
		t.Fatal("doc.json differs between runs")
	}
}

func TestNoBeats(t *testing.T) {
	in := input(t)
	in.Plan.Beats = nil
	if _, _, err := Compile(in); err == nil {
		t.Fatal("want an error for a plan without timed beats")
	}
}

func TestHindiGetsItsLetters(t *testing.T) {
	in := input(t)
	_, doc, err := Compile(in)
	if err != nil || doc.Fonts["devanagari"].URL != "" {
		t.Fatalf("an English video needs no Hindi font (%v)", err)
	}
	in.Plan.Beats[0].Overlays = append(in.Plan.Beats[0].Overlays, plan.Overlay{Type: "sticker", Text: "क्या?", At: 0.2})
	out, doc, err := Compile(in)
	if f := doc.Fonts["devanagari"]; err != nil || out.Files[f.URL] == nil {
		t.Fatalf("Hindi text without a font for it: %+v %v", f, err)
	}
}

func TestBackgroundMedia(t *testing.T) {
	in := input(t)
	in.Plan.Background = &plan.Background{Asset: "pic", Dim: 0.3}
	in.Plan.Beats[0].Visual.Backdrop = &plan.Background{Asset: "cut"}
	_, doc, err := Compile(in)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Background == nil || doc.Media["pic"].Luma == nil || doc.Media["cut"].Luma == nil || doc.Media["face"].Luma != nil {
		t.Fatalf("background: %+v, media: %+v", doc.Background, doc.Media)
	}
}
