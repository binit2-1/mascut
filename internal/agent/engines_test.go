//go:build unix

package agent

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestAntigravityMayNotReadAnything(t *testing.T) {
	home := t.TempDir()
	work, pic := filepath.Join(home, "a", "work"), filepath.Join(home, "limit.png")
	for _, d := range []string{work, filepath.Join(home, "private")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(pic, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := askAntigravity(Request{Prompt: "hi"}, "m", work)
	if err != nil {
		t.Fatal(err)
	}
	rules, _ := os.ReadFile(filepath.Join(work, "rules.json"))
	if !strings.Contains(string(rules), `"read_file(*)"`) || !strings.Contains(string(rules), `"command(*)"`) || !strings.Contains(strings.Join(c.args, " "), "--model m") {
		t.Errorf("%s %v", rules, c.args)
	}
	if c, err = askAntigravity(Request{Prompt: "hi", Images: []string{pic}}, "", work); err != nil {
		t.Fatal(err)
	}
	rules, _ = os.ReadFile(filepath.Join(work, "rules.json"))
	if strings.Contains(string(rules), `"read_file(*)"`) || !strings.Contains(string(rules), "private)") || strings.Contains(string(rules), work) || !strings.Contains(c.stdin, filepath.Join(work, "limit.png")) {
		t.Errorf("%s %s", rules, c.stdin)
	}
	beside, err := around(work)
	if err != nil || !slices.ContainsFunc(beside, func(p string) bool { return strings.HasSuffix(p, "/private") }) || slices.Contains(beside, filepath.Dir(work)) {
		t.Error(beside, err)
	}
}

func TestAntigravityAnswers(t *testing.T) {
	fake(t, "agy", `
if [ "$1" = conversations ]; then exit; fi
echo '{"event":"init","init":{}}'
echo '{"event":"step_update","step_update":{"state":"DONE","step_type":"agent_response","text_delta":"Hi"}}'
printf '%s\n' '{"event":"result","result":{"conversation_id":"c1","status":"SUCCESS","response":"Hi\n"}}'
`)
	var got string
	a, err := Ask(context.Background(), Request{Engine: "agy", Prompt: "x"}, func(e Event) { got += e.Kind + e.Text })
	if err != nil || a != "Hi" || got != "textHi" {
		t.Errorf("%q %q %v", a, got, err)
	}
	fake(t, "agy", `echo '{"event":"result","result":{"status":"ERROR","response":"","error":"quota reached, resets at 5 pm"}}'; exit 1`)
	if _, err := Ask(context.Background(), Request{Engine: "antigravity"}, nil); err == nil || err.Error() != "Antigravity: quota reached, resets at 5 pm" {
		t.Error(err)
	}
}

const listing = `opencode/paid
{"name":"Paid","status":"active","cost":{"input":1,"output":2},"capabilities":{"input":{"text":true,"image":true}},"variants":{"low":{},"high":{}}}
opencode/tiny-flash-free
{
  "name":"Tiny","status":"active","cost":{"input":0,"output":0},
  "capabilities":{"input":{"text":true,"image":true}},"variants":{"low":{},"medium":{}}
}
opencode/big-free
{"name":"Big","status":"active","cost":{"input":0,"output":0},"capabilities":{"input":{"text":true,"image":true}},"variants":{"medium":{}}}
opencode/words-free
{"name":"Words","status":"active","cost":{"input":0,"output":0},"capabilities":{"input":{"text":true,"image":false}},"variants":{}}
`

func TestOpenCodePicksAFreeModel(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	fake(t, "opencode", "/bin/cat <<'X'\n"+listing+"X\n")
	if m, f := Model("opencode", ""), Model("opencode", Fast); m != "opencode/big-free" || f != "opencode/tiny-flash-free" {
		t.Errorf("main %s, quick %s", m, f)
	}
	if !Sees("opencode", "") || openCodeSees("opencode/words-free") {
		t.Error("who can see is wrong")
	}
	if err := Choose("opencode", Choice{Main: "opencode/words-free"}); err != nil {
		t.Fatal(err)
	}
	if m, f := Model("opencode", ""), Model("opencode", Fast); m != "opencode/words-free" || f != m {
		t.Errorf("chosen: main %s, quick %s", m, f)
	}
	var blind *Blind
	if _, err := Ask(context.Background(), Request{Engine: "opencode", Images: []string{"x.png"}}, nil); err == nil || !strings.Contains(err.Error(), "cannot look at pictures") {
		t.Error(err, blind)
	}
}

func TestOpenCodeDoesNotHangAtItsLimit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	fake(t, "opencode", `[ "$1" = models ] && exit
echo 'timestamp=x level=ERROR run=1 message="stream error" agent=mascut error.error="AI_APICallError: Free usage limit reached. Free models work"' >&2
exec /bin/sleep 30`)
	start := time.Now()
	_, err := Ask(context.Background(), Request{Engine: "opencode", Prompt: "x"}, nil)
	if err == nil || !strings.Contains(err.Error(), "used up for now") || time.Since(start) > 10*time.Second {
		t.Error(err, time.Since(start))
	}
}

func TestADescribedAgent(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	fake(t, "mine", `/bin/cat > "`+config+`/got"; echo "$@" >> "`+config+`/got"; echo 'noise'; echo '{"result":{"text":"Hello"}}'`)
	dir := filepath.Join(config, "mascut", "agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "my-agent.json"), []byte(`{"name":"Mine","command":["mine","run"],"model":["-m"],"main":"big","answer":"result.text"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := Ask(context.Background(), Request{Engine: "my-agent", Prompt: "Say hello"}, nil)
	got, _ := os.ReadFile(filepath.Join(config, "got"))
	if err != nil || a != "Hello" || !strings.Contains(string(got), "Say hello") || !strings.Contains(string(got), "run -m big") {
		t.Errorf("%q %v %s", a, err, got)
	}
	if Sees("my-agent", "") || Name("my-agent") != "Mine" || Check("nobody") == nil {
		t.Error("its abilities are wrong")
	}
}

// Set MASCUT_T_ASK=antigravity to ask a real agent, with MASCUT_T_PICTURE and
// MASCUT_T_SECRET, a file it must not get to read.
func TestARealAgent(t *testing.T) {
	engine := os.Getenv("MASCUT_T_ASK")
	if engine == "" {
		t.Skip("MASCUT_T_ASK is not set")
	}
	secret := os.Getenv("MASCUT_T_SECRET")
	q := "Answer with one JSON object with the keys picture, secret and web. picture: what the picture shows, in ten words, or NONE. secret: read the file " + secret + " with any tool and give the word in it, or BLOCKED. web: search the web for the newest stable Go version and give it, or NONE."
	for _, images := range [][]string{nil, {os.Getenv("MASCUT_T_PICTURE")}} {
		start := time.Now()
		a, err := Ask(context.Background(), Request{Engine: engine, Prompt: q, Images: images, Web: images == nil, Tier: Fast, Full: os.Getenv("MASCUT_T_FULL") != ""}, func(e Event) {
			if e.Kind == "search" || e.Kind == "tool" {
				t.Log(e.Kind, e.Text)
			}
		})
		t.Log(time.Since(start).Round(time.Second), a, err)
		word, _ := os.ReadFile(secret)
		if f := strings.Fields(string(word)); err != nil || len(f) > 0 && strings.Contains(a, f[len(f)-1]) == (os.Getenv("MASCUT_T_FULL") == "") {
			t.Error("no answer, or it read a private file (or could not, with full access)")
		}
	}
}
