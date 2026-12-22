package draft

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
)

// answering makes `claude` answer every request with the same text, and keeps
// the last request in the returned file.
func answering(t *testing.T, answer string) string {
	t.Helper()
	dir := t.TempDir()
	line, _ := json.Marshal(map[string]string{"type": "result", "result": answer})
	if err := os.WriteFile(filepath.Join(dir, "answer"), append(line, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	asked := filepath.Join(dir, "asked")
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte("#!/bin/sh\ncat >"+asked+"\ncat "+filepath.Join(dir, "answer")+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	return asked
}

// deciding answers reviews in turn and keeps what was shown.
func deciding(seen *[]Review, ds ...Decision) func(context.Context, Review) (Decision, error) {
	return func(_ context.Context, r Review) (Decision, error) {
		*seen = append(*seen, r)
		if len(ds) == 0 {
			return Decision{}, context.Canceled // the person pressed Stop
		}
		d := ds[0]
		ds = ds[1:]
		return d, nil
	}
}

func reviewJob(t *testing.T) *job {
	t.Helper()
	pr, pl, err := project.Create(filepath.Join(t.TempDir(), "v"), "v", "landscape", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(pr.Path(".mascut"), 0o755); err != nil {
		t.Fatal(err)
	}
	pl.Beats = []plan.Beat{{ID: "b01", Text: "Go is fast.", End: 2, Visual: plan.Visual{Type: "plain"}}}
	return &job{pr: pr, pl: pl, o: Options{Engine: "claude", Dir: pr.Dir, On: func(agent.Event) {}},
		board: &board{Title: "v", Beats: append([]plan.Beat{}, pl.Beats...)}}
}

func TestTheScriptWaitsForApproval(t *testing.T) {
	asked := answering(t, `{"title":"new","script":"A funnier script."}`)
	d := reviewJob(t)
	var seen []Review
	d.o.Review = deciding(&seen, Decision{Script: "My own words.", Change: "funnier"}, Decision{Script: "A funnier script, edited."})
	title, script, err := d.reviewScript(context.Background(), "old", "First try.")
	if err != nil || title != "new" || script != "A funnier script, edited." {
		t.Fatalf("%q %q %v", title, script, err)
	}
	if len(seen) != 2 || seen[0].Script != "First try." || seen[1].Script != "A funnier script." {
		t.Fatalf("shown: %+v", seen)
	}
	q, _ := os.ReadFile(asked)
	if !strings.Contains(string(q), "My own words.") || !strings.Contains(string(q), "funnier") {
		t.Error("the change was asked for without the edited script")
	}
	if b, _ := os.ReadFile(d.pr.ScriptPath()); strings.TrimSpace(string(b)) != script {
		t.Errorf("script.txt: %s", b)
	}

	d.o.Review = deciding(&seen)
	if _, _, err := d.reviewScript(context.Background(), "", "x"); err == nil {
		t.Error("stopping must stop the draft before the voice is made")
	}
}

func TestThePlanWaitsForApproval(t *testing.T) {
	answering(t, `{"beats":[{"id":"b01","visual":{"type":"kinetic","text":"FAST"}}],"media":[]}`)
	d := reviewJob(t)
	var seen []Review
	d.o.Review = deciding(&seen, Decision{Change: "just big words"})
	if err := d.reviewShots(context.Background(), ""); err == nil {
		t.Fatal("stopped at the second look, so it must not go on")
	}
	if len(seen) != 2 || d.board.Beats[0].Visual.Text != "FAST" {
		t.Fatalf("%+v %+v", seen, d.board.Beats)
	}

	// Carrying on later shows the changed plan again, and keeps the wish.
	r := &job{pr: d.pr, pl: d.pl, o: d.o}
	r.o.Resume, r.o.wishes = true, nil
	r.o.Review = deciding(&seen, Decision{})
	if !r.load() || r.board.Approved {
		t.Fatal("the plan must still wait")
	}
	if p := revisePrompt(r.o, r.board, "", "", []string{"needs a meme"}, false); !strings.Contains(p, "just big words") {
		t.Error("a later round does not know what the person asked for")
	}
	if err := r.reviewShots(context.Background(), ""); err != nil || !r.board.Approved {
		t.Fatal(err)
	}
	n := len(seen)
	again := &job{pr: d.pr, pl: d.pl, o: r.o}
	if !again.load() || again.reviewShots(context.Background(), "") != nil || len(seen) != n {
		t.Error("an approved plan must not ask twice")
	}
}
