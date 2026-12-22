package draft

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
)

func newsJob(t *testing.T, notes string, cards ...plan.Card) *job {
	t.Helper()
	pr, pl, err := project.Create(t.TempDir()+"/p", "x", "landscape", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := pr.Save(pl); err != nil {
		t.Fatal(err)
	}
	d := &job{pr: pr, pl: pl, o: Options{On: func(agent.Event) {}},
		sources: []*source{{Key: "article1", URL: "https://news.example/a", Title: "S&P downgrades Nvidia rating to 'AA-'", Outlet: "Reuters", Asset: "x-article1"}},
		refused: map[string]error{"https://made.up/story": errors.New("made.up has no such page (HTTP 404)")},
		needs:   []*need{{Key: "article1", How: "page", Asset: "x-article1"}},
		board: &board{Beats: []plan.Beat{{ID: "b01", Text: "news", End: 4, Notes: notes,
			Visual: plan.Visual{Type: "plain"},
			Shots:  []plan.Shot{{At: 1, Visual: plan.Visual{Type: "cards", Transition: "glitch", Cards: cards}}}}}}}
	if err := os.MkdirAll(pr.Path(".mascut"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if d.log != nil {
			d.log.Close()
		}
	})
	return d
}

func TestARealHeadlineBecomesTheArticleItself(t *testing.T) {
	d := newsJob(t, "", plan.Card{Style: "headline", Outlet: "CNN", Title: "S&P downgrades Nvidia"})
	if err := d.confirm(context.Background()); err != nil {
		t.Fatal(err)
	}
	v := d.board.Beats[0].Shots[0].Visual
	if v.Type != "image" || v.Asset != "@article1" || v.Transition != "glitch" {
		t.Fatalf("%+v", v)
	}
	if !strings.Contains(d.board.Beats[0].Notes, "https://news.example/a") {
		t.Error("the link belongs in the notes")
	}
}

func TestACardGetsTheRealWords(t *testing.T) {
	d := newsJob(t, "", plan.Card{Style: "headline", Outlet: "CNN", Title: "S&P downgrades Nvidia", Text: "Investors flee in panic", Mark: []string{"downgrades", "disaster"}})
	d.sources[0].Asset = ""
	if err := d.confirm(context.Background()); err != nil {
		t.Fatal(err)
	}
	c := d.board.Beats[0].Shots[0].Visual.Cards[0]
	if c.Title != d.sources[0].Title || c.Outlet != "Reuters" || len(c.Mark) != 1 || c.Text != "" {
		t.Fatalf("%+v", c)
	}
}

func TestAnInventedHeadlineIsAskedAboutThenLeftOut(t *testing.T) {
	d := newsJob(t, "https://made.up/story", plan.Card{Style: "headline", Outlet: "BBC", Title: "Moon confirmed to be cheese"})
	asked := ""
	d.o.Ask = func(_ context.Context, q string) (string, error) { asked = q; return "", nil }
	if err := d.confirm(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(asked, "Moon confirmed to be cheese") {
		t.Fatalf("asked %q", asked)
	}
	missing := d.assemble()
	if len(missing) != 1 || !strings.Contains(missing[0], "could not be confirmed") {
		t.Fatalf("%q", missing)
	}
	for _, v := range d.pl.Beats[0].Visuals() {
		if len(v.Visual.Cards) > 0 {
			t.Fatal("the invented headline is still in the video")
		}
	}
	asked = ""
	if err := d.confirm(context.Background()); err != nil || asked != "" {
		t.Fatalf("asked twice about the same card: %q %v", asked, err)
	}
}

func TestAPersonsLinkIsUsed(t *testing.T) {
	d := newsJob(t, "", plan.Card{Style: "headline", Title: "Moon confirmed to be cheese"})
	answers := []string{"no idea", "https://made.up/story", "here: https://news.example/a."}
	d.o.Ask = func(context.Context, string) (string, error) { a := answers[0]; answers = answers[1:]; return a, nil }
	if err := d.confirm(context.Background()); err != nil {
		t.Fatal(err)
	}
	if v := d.board.Beats[0].Shots[0].Visual; v.Asset != "@article1" {
		t.Fatalf("%+v", v)
	}
}

func TestLinks(t *testing.T) {
	got := links("see https://a.com/x?y=1, (https://b.com/z).")
	if len(got) != 2 || got[0] != "https://a.com/x?y=1" || got[1] != "https://b.com/z" {
		t.Fatalf("%q", got)
	}
}

func TestDocumentationIsQuotedWordForWord(t *testing.T) {
	body := "Channels. Do not communicate by sharing memory; instead, share memory by communicating. More text."
	for quote, want := range map[string]bool{
		"Do not communicate by sharing memory; instead, share memory by communicating.": true,
		"Do not communicate by sharing memory… share memory by communicating":           true,
		"Always communicate by sharing memory":                                          false,
		"...":                                                                           false,
	} {
		if onPage(quote, body) != want {
			t.Errorf("%q: want %v", quote, want)
		}
	}
	d := newsJob(t, "", plan.Card{Style: "doc", Title: "Effective Go", Text: "share memory by communicating"},
		plan.Card{Style: "doc", Title: "Effective Go", Text: "goroutines are free"})
	d.sources[0].Body = body
	if err := d.confirm(context.Background()); err != nil {
		t.Fatal(err)
	}
	if m := d.assemble(); len(m) != 1 || !strings.Contains(m[0], "goroutines are free") {
		t.Fatalf("%q", m)
	}
}

func TestEveryPageShownIsListed(t *testing.T) {
	d := newsJob(t, "")
	lib, err := assets.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.Put(assets.Entry{ID: "x-csp", Title: "Communicating sequential processes", Asset: plan.Asset{File: "files/x.png", Kind: "image", Author: "Wikipedia"}}); err != nil {
		t.Fatal(err)
	}
	d.lib = lib
	d.needs = append(d.needs, &need{Key: "csp", How: "page", URL: "https://en.wikipedia.org/wiki/CSP", Asset: "x-csp"})
	d.board.Beats[0].Visual = plan.Visual{Type: "image", Asset: "@csp"}
	d.pl.Beats = []plan.Beat{{Visual: plan.Visual{Type: "image", Asset: "x-csp"}}}
	if err := d.writeReferences(); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(d.pr.Path("sources.md"))
	for _, want := range []string{"Communicating sequential processes, Wikipedia (on screen)\n  https://en.wikipedia.org/wiki/CSP", "https://news.example/a"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("%q is missing in\n%s", want, got)
		}
	}
}
