//go:build unix

package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fake(t *testing.T, name, script string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
}

func TestAskStreamsThinkingSearchesAndWords(t *testing.T) {
	fake(t, "claude", `
echo '{"type":"stream_event","event":{"delta":{"thinking":"Hmm."}}}'
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","input":{"query":"nvidia news"}}]}}'
echo '{"type":"stream_event","event":{"delta":{"text":"Hi"}}}'
echo '{"type":"result","result":"Hi"}'
`)
	var got []string
	answer, err := Ask(context.Background(), Request{Engine: "claude", Prompt: "x"}, func(e Event) { got = append(got, e.Kind+":"+e.Text) })
	if err != nil || answer != "Hi" || strings.Join(got, "|") != "thinking:Hmm.|search:nvidia news|text:Hi" {
		t.Fatalf("%q %q %v", answer, got, err)
	}
}

func TestAskErrorsArePlain(t *testing.T) {
	fake(t, "claude", `echo '{"type":"result","is_error":true,"result":"You have reached your limit"}'; exit 1`)
	if _, err := Ask(context.Background(), Request{Engine: "claude"}, nil); err == nil || !strings.Contains(err.Error(), "Claude: You have reached your limit") {
		t.Fatal(err)
	}
	if _, err := Ask(context.Background(), Request{Engine: "codex"}, nil); err == nil || !strings.Contains(err.Error(), "Codex is not installed") {
		t.Fatal(err)
	}
}

func TestAccounts(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	fake(t, "claude", `echo '{"loggedIn":true,"subscriptionType":"pro","email":"someone@example.com"}'`)
	a := Accounts(context.Background())
	if a[0] != (Account{Engine: "claude", Name: "Claude", Installed: true, SignedIn: true, CanSignIn: true, Plan: "pro", Models: true, Full: true}) || a[1] != (Account{Engine: "codex", Name: "Codex", CanSignIn: true, Full: true}) {
		t.Fatalf("%+v", a)
	}
}

func TestModelPerTier(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir()) // not the settings of this computer
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, k := range []string{"MASCUT_CLAUDE_MODEL", "MASCUT_CLAUDE_FAST_MODEL", "MASCUT_CODEX_MODEL", "MASCUT_CODEX_FAST_MODEL"} {
		t.Setenv(k, "")
	}
	args := func(r Request) string {
		e, err := find(r.Engine)
		if err != nil {
			t.Fatal(err)
		}
		c, err := e.call(r, Model(r.Engine, r.Tier), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(c.args, " ")
	}
	if a := args(Request{Engine: "claude"}); strings.Contains(a, "--model") || !strings.Contains(a, "--system-prompt") {
		t.Fatalf("default tier should keep Claude's own model and replace its system prompt: %s", a)
	}
	if a := args(Request{Engine: "claude", Tier: Fast}); !strings.Contains(a, "--model sonnet") {
		t.Fatalf("fast tier: %s", a)
	}
	if a := args(Request{Engine: "codex", Tier: Fast}); strings.Contains(a, "--model") {
		t.Fatalf("codex has no built-in fast model: %s", a)
	}
	t.Setenv("MASCUT_CLAUDE_FAST_MODEL", "haiku")
	t.Setenv("MASCUT_CODEX_MODEL", "some-model")
	if a := args(Request{Engine: "claude", Tier: Fast}); !strings.Contains(a, "--model haiku") {
		t.Fatalf("override: %s", a)
	}
	if a := args(Request{Engine: "codex"}); !strings.HasSuffix(a, "--model some-model -") {
		t.Fatalf("codex override: %s", a)
	}
}

func TestCodexKeepsTheChosenModelButNotThePlugins(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	t.Setenv("MASCUT_CODEX_MODEL", "")
	ask := func(r Request, model string) string {
		c, err := askCodex(r, model, "")
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(c.args, " ")
	}
	if a := ask(Request{}, ""); strings.Contains(a, "--model ") || strings.Contains(a, "reasoning_effort") {
		t.Errorf("without settings: %s", a)
	}
	os.WriteFile(filepath.Join(home, "config.toml"), []byte("# mine\nmodel = \"their-model\" # good\nmodel_reasoning_effort='low'\n[profiles.x]\nmodel = \"other\"\n"), 0o644)
	a := ask(Request{}, "")
	for _, want := range []string{"--ignore-user-config", "--model their-model ", "model_reasoning_effort=low", "features.plugins=false", "features.shell_tool=false", "web_search=live"} {
		if !strings.Contains(a, want) {
			t.Errorf("no %q in %s", want, a)
		}
	}
	if a := ask(Request{Effort: "high"}, "mine"); !strings.Contains(a, "--model mine ") || !strings.Contains(a, "effort=high") {
		t.Errorf("a choice in Mascut comes first: %s", a)
	}
}
