package draft

import (
	"testing"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
)

func TestAnotherPictureTakesThePlace(t *testing.T) {
	d := &job{o: Options{On: func(agent.Event) {}}, single: true}
	pr, _, err := project.Create(t.TempDir()+"/p", "x", "landscape", "")
	if err != nil {
		t.Fatal(err)
	}
	d.pr = pr
	n := &need{Key: "grinder", How: "photo", Query: "grinder", Alts: []string{"mill"}, tried: 2, Words: "top", Else: &need{Show: "a toaster", How: "cutout", Query: "toaster"}}
	if !d.instead(n) || n.How != "cutout" || n.Query != "toaster" || len(n.Alts) != 0 || n.tried != 0 || n.Words != "" || n.Key != "grinder" {
		t.Fatalf("%+v", n)
	}
	if d.instead(n) {
		t.Error("there is only one other picture")
	}
	if d.instead(&need{Else: &need{How: "record", Query: "x"}}) {
		t.Error("an AI's second thought may not film anything")
	}
}

func TestDarkLetters(t *testing.T) {
	for c, want := range map[string]bool{"#111111": true, "#123": true, "black": true, "#ffd400": false, "#ffffff": false, "": false, "red": false} {
		if dark(c) != want {
			t.Errorf("%q: dark is %v", c, !want)
		}
	}
}

func TestAPictureBehindAShot(t *testing.T) {
	bg := func(k string) plan.Visual { return plan.Visual{Type: "plain", Backdrop: &plan.Background{Asset: k}} }
	d := &job{o: Options{On: func(agent.Event) {}}, single: true, pl: &plan.Plan{},
		needs: []*need{{Key: "page", How: "page", Asset: "x-page"}, {Key: "gone", How: "photo", Lost: true}},
		board: &board{Beats: []plan.Beat{{ID: "b01", End: 5, Visual: bg("@page"), Shots: []plan.Shot{{At: 2, Visual: bg("@gone")}}}}}}
	missing := d.assemble()
	b := d.pl.Beats[0]
	if b.Visual.Backdrop == nil || b.Visual.Backdrop.Asset != "x-page" {
		t.Errorf("the page is not behind the shot: %+v", b.Visual.Backdrop)
	}
	if len(b.Shots) != 1 || b.Shots[0].Visual.Backdrop != nil || len(missing) != 1 {
		t.Errorf("a lost picture stays behind the shot: %+v, %v", b.Shots, missing)
	}
	if d.board.Beats[0].Visual.Backdrop.Asset != "@page" {
		t.Error("the storyboard was changed")
	}
}
