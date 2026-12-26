//go:build unix

package gui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
)

// camera stands in for Chrome and counts what it was asked to draw.
func camera(t *testing.T) *[][]float64 {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("needs ffmpeg")
	}
	var drawn [][]float64
	draw = func(_ context.Context, _ *project.Project, _ *plan.Plan, ts []float64, outs []string) error {
		drawn = append(drawn, ts)
		for _, f := range outs {
			if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
				return err
			}
			if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=red:s=64x64", "-frames:v", "1", "-y", f).CombinedOutput(); err != nil {
				return fmt.Errorf("%s", out)
			}
		}
		return nil
	}
	t.Cleanup(func() { draw = pipeline.StillsContext })
	return &drawn
}

// asked is what `claude` was asked the nth time.
func asked(t *testing.T, n int) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(strings.Split(os.Getenv("PATH"), ":")[0], fmt.Sprint("asked", n)))
	if err != nil {
		return ""
	}
	return string(data)
}

const sticker = `{"summary":"A sticker.","edits":[{"op":"insert","start":0.2,"end":1,"overlay":{"type":"sticker","text":"WOW","style":"red"}}]}`

func TestTheAILooksAtItsChange(t *testing.T) {
	s, dir := setup(t)
	drawn := camera(t)
	q := AgentRequest{Engine: "claude", Text: "make it pop"}

	answers(t, sticker, `{"ok":true}`)
	r, err := s.Propose(context.Background(), dir, q, nil)
	if err != nil || len(r.Edits) != 1 || r.Summary != "A sticker." || r.OK {
		t.Fatalf("%+v %v", r, err)
	}
	if !strings.Contains(asked(t, 1), "image/jpeg") || !strings.Contains(asked(t, 1), "WOW") {
		t.Error("it did not see its own change")
	}
	if len(r.Looks) != 1 || !strings.HasPrefix(r.Looks[0].Before, "data:image/jpeg") || r.Looks[0].After == "" || len(*drawn) != 2 {
		t.Errorf("before and after are missing: %d looks, drawn %v", len(r.Looks), *drawn)
	}
	if _, err := s.ApplyProposal(context.Background(), dir, r); err != nil {
		t.Error(err)
	}

	// It does not like what it sees, and what it sends then counts.
	better := strings.Replace(sticker, "WOW", "BETTER", 1)
	answers(t, sticker, better, `{"ok":true}`)
	s, dir = setup(t)
	if r, err = s.Propose(context.Background(), dir, q, nil); err != nil || r.Edits[0].Overlay.Text != "BETTER" {
		t.Fatalf("%+v %v", r, err)
	}

	// A correction that cannot be used, or no answer at all, loses nothing.
	answers(t, sticker, `{"summary":"x","edits":[{"op":"delete","ref":{"beat":"b99","kind":"shot","index":0}}]}`)
	if r, err = s.Propose(context.Background(), dir, q, nil); err != nil || r.Edits[0].Overlay.Text != "WOW" {
		t.Fatalf("the first change was fine: %+v %v", r, err)
	}
}

func TestItNeverLooksForEver(t *testing.T) {
	s, dir := setup(t)
	camera(t)
	var all []string
	for i := range 9 {
		all = append(all, strings.Replace(sticker, "WOW", fmt.Sprint("TRY", i), 1))
	}
	answers(t, all...)
	r, err := s.Propose(context.Background(), dir, AgentRequest{Engine: "claude", Text: "x"}, nil)
	if err != nil || r.Edits[0].Overlay.Text != "TRY2" || asked(t, 3) != "" {
		t.Fatalf("one answer and two corrections: %+v %v", r.Edits, err)
	}
	all = nil
	for range 9 {
		all = append(all, `{"need":{"frames":[0.5]}}`)
	}
	answers(t, all...)
	if _, err := s.Propose(context.Background(), dir, AgentRequest{Engine: "claude", Text: "x"}, nil); err == nil || asked(t, 5) != "" {
		t.Errorf("it may not only look: %v", err)
	}
}

func TestSmallChangesAreOneQuestion(t *testing.T) {
	s, dir := setup(t)
	drawn := camera(t)
	answers(t, `{"summary":"Red.","edits":[{"op":"set","ref":{"beat":"b02","kind":"overlay","index":0},"field":"color","value":"#ff0000"}]}`)
	r, err := s.Propose(context.Background(), dir, AgentRequest{Engine: "claude", Text: "make it red"}, nil)
	if err != nil || len(r.Edits) != 1 || asked(t, 1) != "" || len(r.Looks) != 0 || len(*drawn) != 0 {
		t.Fatalf("%+v %v, drawn %v", r, err, *drawn)
	}
}

func TestItCanAskToSeeFirst(t *testing.T) {
	s, dir := setup(t)
	drawn := camera(t)
	var steps []string
	answers(t, `{"need":{"frames":[0.5,1.5],"guides":["memes","../../notes"]}}`, `{"summary":"It is fine.","edits":[]}`)
	r, err := s.Propose(context.Background(), dir, AgentRequest{Engine: "claude", Text: "is it empty?"}, func(e agent.Event) { steps = append(steps, e.Text) })
	if err != nil || r.Summary != "It is fine." || r.Need != nil {
		t.Fatalf("%+v %v", r, err)
	}
	q := asked(t, 1)
	if len(*drawn) != 1 || !strings.Contains(q, "image/jpeg") || !strings.Contains(q, `guide name=\"memes\"`) || strings.Contains(q, "../../notes") {
		t.Errorf("it did not get what it asked for: drawn %v, steps %q", *drawn, steps)
	}
}

func TestPrivatePicturesAreNotShown(t *testing.T) {
	s, dir := setup(t)
	drawn := camera(t)
	p := plan.FromScript("Vid", "vertical", "First idea here. Second idea here.")
	p.Assets = map[string]plan.Asset{"secret": {File: "secret.png", Kind: "image"}}
	p.Beats[0].Visual = plan.Visual{Type: "image", Asset: "secret"}
	pr, _, err := openPlan(dir)
	if err != nil {
		t.Fatal(err)
	}
	var said []agent.Event
	mine := media.List{{ID: "secret", Name: "secret.png", Hidden: true}}
	talk := &talk{pr: pr, p: p, mine: mine, q: AgentRequest{Engine: "claude"}, on: func(e agent.Event) { said = append(said, e) }}
	note, pictures := s.supply(context.Background(), talk, Need{Frames: []float64{0.2}}, t.TempDir())
	if len(pictures) != 0 || len(*drawn) != 0 || !strings.Contains(note, "private") {
		t.Errorf("a private file was drawn for the AI: %q %v", note, pictures)
	}
}

func TestTheStyleCheckReadsTheChat(t *testing.T) {
	s, dir := setup(t)
	camera(t)
	p := plan.FromScript("Vid", "landscape", "Every value has one single owner in Rust.")
	p.Beats[0].End = 4
	if err := plan.Save(filepath.Join(dir, "plan.json"), p); err != nil {
		t.Fatal(err)
	}
	var edits []map[string]any
	for i, w := range []string{"every value has", "one single owner", "in Rust"} {
		edits = append(edits, map[string]any{"op": "insert", "start": i, "end": i + 1, "overlay": map[string]any{"type": "text", "text": w}})
	}
	raw, _ := json.Marshal(map[string]any{"summary": "Text!", "edits": edits})
	answers(t, string(raw), `{"ok":true}`)
	if _, err := s.Propose(context.Background(), dir, AgentRequest{Engine: "claude", Text: "more text"}, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(asked(t, 1), "spoken words are also written on the screen") {
		t.Error("nobody told it that it writes the narration on the screen")
	}
}

func TestOnlyNewProblemsCount(t *testing.T) {
	p := plan.FromScript("Vid", "landscape", "Every value has one single owner in Rust.")
	p.Beats[0].End = 9 // too long already
	after, _ := copyPlan(p)
	after.Beats[0].End = 10
	if l := styleLost(p, after); len(l) != 0 {
		t.Errorf("the same problem with other numbers: %v", l)
	}
	if got := sample([]float64{1, 2, 3, 4, 5}, 3); len(got) != 3 || got[0] != 1 || got[2] != 5 {
		t.Error(got)
	}
}
