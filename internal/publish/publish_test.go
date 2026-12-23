package publish

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/transcript"
)

func film(t *testing.T) (*project.Project, *plan.Plan) {
	t.Helper()
	pr, pl, err := project.Create(filepath.Join(t.TempDir(), "p"), "Budget", "landscape", "")
	if err != nil {
		t.Fatal(err)
	}
	pl.Beats = nil
	for i, id := range []string{"b01", "b02", "b03", "b04", "b05"} {
		pl.Beats = append(pl.Beats, plan.Beat{ID: id, Text: "A sentence.", Start: float64(i) * 15, End: float64(i+1) * 15, Visual: plan.Visual{Type: "image", Asset: "photo"},
			Overlays: []plan.Overlay{{Type: "image", Asset: "gif"}, {Type: "image", Asset: "mine"}, {Type: "image", Asset: "logo"}}})
	}
	pl.Assets = map[string]plan.Asset{
		"photo":  {Kind: "image", Source: "wikimedia", SourceURL: "https://example.org/p", License: "CC BY-SA 4.0", Author: "Ada <b>"},
		"gif":    {Kind: "gif", Source: "giphy", SourceURL: "https://giphy.com/x", License: "underlying content unverified"},
		"mine":   {Kind: "image", Source: "own", SourceURL: "file", License: "supplied by the maker of this video"},
		"logo":   {Kind: "image", Source: "svgl", SourceURL: "https://svgl.app", License: "trademark of its owner (logo)"},
		"unused": {Kind: "image", Source: "wikimedia", SourceURL: "https://example.org/u", License: "CC BY 4.0"},
	}
	return pr, pl
}

func TestKitFitsWhatTheSitesAccept(t *testing.T) {
	pr, pl := film(t)
	k := Kit{Titles: []string{"One", " One", "Two <3", "Three", "Four"}, Description: "What it is.", Tags: []string{"budget app", "#money", "a,b", strings.Repeat("x", 600)},
		Chapters: []Chapter{{Beat: "b03", Title: "Later"}, {Beat: "b01", Title: "Start"}, {Beat: "b04", Title: "End"}}}
	if err := k.tidy(pl); err != nil {
		t.Fatal(err)
	}
	if strings.Join(k.Titles, "|") != "One|Two 3|Three" || strings.Join(k.Tags, "|") != "budget app|money|a b" {
		t.Errorf("%q %q", k.Titles, k.Tags)
	}
	r, err := Write(pr, pl, k)
	if err != nil {
		t.Fatal(err)
	}
	want := "What it is.\n\n0:00 Start\n0:30 Later\n0:45 End\n\nCredits\nPicture: Ada b, CC BY-SA 4.0, https://example.org/p\nGIFs found on GIPHY"
	if r.Full != want {
		t.Errorf("got\n%s\nwant\n%s", r.Full, want)
	}
	if len(r.Notes) != 2 { // the GIF nobody cleared, and no words yet
		t.Error(r.Notes)
	}
	if again, err := Load(pr); err != nil || again.Titles[2] != "Three" {
		t.Error(again, err)
	}
	if data, _ := os.ReadFile(filepath.Join(Dir(pr), "description.txt")); string(data) != want+"\n" {
		t.Error("the file differs")
	}
	// Two chapters are none for YouTube.
	if c := chapters([]Chapter{{Beat: "b01", Title: "a"}, {Beat: "b02", Title: "b"}}, pl); c != nil {
		t.Error(c)
	}
	k.Description = strings.Repeat("long ", 1100)
	if _, err := Write(pr, pl, k); err == nil {
		t.Error("too long for YouTube")
	}
}

func TestSubtitles(t *testing.T) {
	var words []transcript.Word
	at := 0.0
	for _, w := range strings.Fields("In November I spent four hundred twelve dollars on pizza. Sal's Pizza basically had me on payroll, backwards, and nobody at the bank said anything at all about it.") {
		words = append(words, transcript.Word{Text: w, Start: at, End: at + 0.25})
		at += 0.3
	}
	got := Subtitles(words)
	if !strings.HasPrefix(got, "1\n00:00:00,000 --> 00:00:03,000\nIn November I spent four\nhundred twelve dollars on pizza.\n\n2\n00:00:03,000 --> ") {
		t.Errorf("got\n%s", got)
	}
	for _, l := range strings.Split(got, "\n") {
		if len(l) > 42 {
			t.Errorf("too long: %q", l)
		}
	}
}
