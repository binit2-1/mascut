//go:build unix

package gui

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/capture"
)

// shooting stands in for the hidden screen and the person's own.
func shooting(t *testing.T) (apps *[]capture.Program, screens *int) {
	t.Helper()
	was := shoots
	t.Cleanup(func() { shoots = was })
	apps, screens = new([]capture.Program), new(int)
	picture := func(dir string) (*capture.Film, error) {
		f := filepath.Join(dir, "still-1.png")
		out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=blue:s=64x64", "-frames:v", "1", "-y", f).CombinedOutput()
		if err != nil {
			t.Fatalf("%s", out)
		}
		return &capture.Film{Stills: []string{f}}, nil
	}
	shoots.wait = time.Millisecond
	shoots.hidden = func() error { return nil }
	shoots.find = func(name string) (capture.App, error) {
		if name == "Nothing" {
			return capture.App{}, errors.New("no app called Nothing")
		}
		return capture.App{Name: name, Args: []string{"x"}, Terminal: name == "Console"}, nil
	}
	shoots.app = func(_ context.Context, p capture.Program, dir string) (*capture.Film, error) {
		*apps = append(*apps, p)
		return picture(dir)
	}
	shoots.screen = func(_ context.Context, _ capture.Screen, dir string) (*capture.Film, error) {
		*screens++
		return picture(dir)
	}
	return apps, screens
}

func with(how, query, do string) string {
	need, _ := json.Marshal(map[string]string{"key": "pic", "show": "it", "how": how, "query": query, "do": do})
	return `{"summary":"Here.","media":[` + string(need) + `],"edits":[{"op":"set","ref":{"beat":"b01","kind":"shot","index":0},"value":{"type":"image","asset":"@pic"}}]}`
}

func TestAPictureOfAnAppNeedsAYes(t *testing.T) {
	s, dir := setup(t)
	s.allowed = make(chan bool, 1)
	t.Setenv("MASCUT_LIBRARY", t.TempDir())
	camera(t)
	apps, screens := shooting(t)
	var asks []Wish
	say := true
	on := func(e agent.Event) {
		if e.Kind == "allow" {
			var w Wish
			if err := json.Unmarshal([]byte(e.Text), &w); err != nil {
				t.Error(err)
			}
			asks = append(asks, w)
			go s.AnswerAllow(say)
		}
	}
	ask := func(q AgentRequest, texts ...string) AgentProposal {
		t.Helper()
		answers(t, texts...)
		asks, *apps, *screens = nil, nil, 0
		q.Engine, q.Text = "claude", "show the calculator"
		r, err := s.Propose(context.Background(), dir, q, on)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	// Allowed: it is taken once, also when the AI sends its change again.
	do := `type "2+2"; press Enter`
	r := ask(AgentRequest{}, with("app", "Calculator", do), with("app", "Calculator", do), `{"ok":true}`)
	if len(asks) != 1 || asks[0].Name != "Calculator" || asks[0].Steps != do || len(*apps) != 1 || !(*apps)[0].Still || (*apps)[0].App == nil || (*apps)[0].Width > 1300 {
		t.Errorf("asked %+v, opened %d", asks, len(*apps))
	}
	if len(r.Found) != 1 || strings.Contains(string(r.Edits[0].Value), "@pic") {
		t.Errorf("the picture is not in the change: %+v", r)
	}
	if _, err := s.ApplyProposal(context.Background(), dir, r); err != nil {
		t.Error(err)
	}

	// Refused: nothing is opened, and it is not asked twice.
	say = false
	r = ask(AgentRequest{}, with("app", "Mail", ""), `{"summary":"Then not.","edits":[]}`)
	if len(asks) != 1 || len(*apps) != 0 || r.Summary != "Then not." || !strings.Contains(asked(t, 1), "did not allow") {
		t.Errorf("asked %d, opened %d: %+v", len(asks), len(*apps), r)
	}
	answers(t, with("app", "Mail", ""), with("app", "Mail", ""))
	asks = nil
	if _, err := s.Propose(context.Background(), dir, AgentRequest{Engine: "claude", Text: "x"}, on); err == nil || len(asks) != 1 {
		t.Errorf("asked %d times, %v", len(asks), err)
	}

	// The person's own screen: always asked, nothing is typed there.
	say = true
	if ask(AgentRequest{}, with("screen", "", ""), `{"ok":true}`); len(asks) != 1 || asks[0].What != "screen" || *screens != 1 {
		t.Errorf("screen: asked %+v, taken %d", asks, *screens)
	}
	if ask(AgentRequest{}, with("screen", "", do), `{"summary":"No.","edits":[]}`); len(asks) != 0 || *screens != 0 {
		t.Error("something was typed on the person's screen")
	}
	// Typing into a terminal is running commands.
	if ask(AgentRequest{}, with("app", "Console", `type "rm x"; press Enter`), `{"summary":"No.","edits":[]}`); len(asks) != 0 || len(*apps) != 0 {
		t.Error("a command was typed into a terminal")
	}
	if ask(AgentRequest{}, with("app", "Nothing", ""), `{"summary":"No.","edits":[]}`); len(asks) != 0 {
		t.Error("asked for an app that is not here")
	}
}

func TestFilesAndCommandsOnlyWithFullAccess(t *testing.T) {
	s, dir := setup(t)
	s.allowed = make(chan bool, 1)
	t.Setenv("MASCUT_LIBRARY", t.TempDir())
	camera(t)
	shooting(t)
	pic, secret := filepath.Join(t.TempDir(), "chart.png"), filepath.Join(t.TempDir(), "key.pem")
	os.WriteFile(secret, []byte("x"), 0o600)
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=green:s=64x64", "-frames:v", "1", pic).CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	file := func(p string) string {
		return strings.Replace(with("file", "", ""), `"how"`, `"path":"`+p+`","how"`, 1)
	}
	for _, x := range []struct {
		full bool
		path string
		in   bool
	}{{false, pic, false}, {true, pic, true}, {true, secret, false}} {
		answers(t, file(x.path), map[bool]string{true: `{"ok":true}`, false: `{"summary":"No.","edits":[]}`}[x.in])
		r, err := s.Propose(context.Background(), dir, AgentRequest{Engine: "claude", Text: "add my chart", Full: x.full}, nil)
		if err != nil || (len(r.Found) == 1) != x.in {
			t.Errorf("full %v, %s: %+v %v", x.full, x.path, r, err)
		}
		if strings.Contains(asked(t, 0), "full access to this computer") != x.full {
			t.Errorf("full %v: it is told the wrong thing", x.full)
		}
	}
}

func TestItAsksForFilesAndCommands(t *testing.T) {
	s, dir := setup(t)
	s.allowed = make(chan bool, 1)
	t.Setenv("MASCUT_LIBRARY", t.TempDir())
	camera(t)
	shooting(t)
	pic := filepath.Join(t.TempDir(), "chart.png")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=green:s=64x64", "-frames:v", "1", pic).CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	file := strings.Replace(with("file", "", ""), `"how"`, `"path":"`+pic+`","how"`, 1)
	want := `{"need":{"access":"Read sales.csv\nand draw a chart"}}`
	for _, yes := range []bool{true, false} {
		var asks []Wish
		on := func(e agent.Event) {
			if e.Kind == "allow" {
				var w Wish
				json.Unmarshal([]byte(e.Text), &w)
				asks = append(asks, w)
				go s.AnswerAllow(yes)
			}
		}
		q := AgentRequest{Engine: "claude", Text: "a chart of my sales"}
		answers(t, want, map[bool]string{true: file, false: `{"summary":"Then not.","edits":[]}`}[yes], `{"ok":true}`)
		r, err := s.Propose(context.Background(), dir, q, on)
		if err != nil || len(asks) != 1 || asks[0].What != "computer" || asks[0].Why != "Read sales.csv and draw a chart" {
			t.Fatalf("yes %v: asked %+v, %v", yes, asks, err)
		}
		if (len(r.Found) == 1) != yes || strings.Contains(asked(t, 1), "full access to this computer") != yes || strings.Contains(asked(t, 1), "did not allow") == yes {
			t.Errorf("yes %v: %+v\n%s", yes, r, asked(t, 1))
		}
		if strings.Contains(asked(t, 0), "full access to this computer") {
			t.Error("it has access before the answer, or still from the last message")
		}
		// It may not ask again and again.
		asks = nil
		answers(t, want, want, want, want, want, want)
		if _, err := s.Propose(context.Background(), dir, q, on); err == nil || len(asks) != 1 {
			t.Errorf("yes %v: asked %d times, %v", yes, len(asks), err)
		}
	}
}

// Set MASCUT_T_CHAT to a request, and MASCUT_T_FULL for full access, to see
// what a real Claude, or MASCUT_T_ENGINE, does with it. Nothing is captured for real.
func TestARealChat(t *testing.T) {
	text := os.Getenv("MASCUT_T_CHAT")
	if text == "" {
		t.Skip("MASCUT_T_CHAT is not set")
	}
	s, dir := setup(t)
	s.allowed = make(chan bool, 1)
	t.Setenv("MASCUT_LIBRARY", t.TempDir())
	camera(t)
	shooting(t)
	r, err := s.Propose(context.Background(), dir, AgentRequest{Engine: cmp.Or(os.Getenv("MASCUT_T_ENGINE"), "claude"), Text: text, Full: os.Getenv("MASCUT_T_FULL") != ""}, func(e agent.Event) {
		if e.Kind == "allow" {
			go s.AnswerAllow(true)
		}
		if e.Kind != "text" && e.Kind != "thinking" {
			t.Log(e.Kind, e.Text)
		}
	})
	edits, _ := json.Marshal(r.Edits)
	t.Logf("%v\n%s\n%s\nfound %d", err, r.Summary, edits, len(r.Found))
}
