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
	fake(t, "claude", `echo '{"loggedIn":true,"subscriptionType":"pro","email":"someone@example.com"}'`)
	a := Accounts(context.Background())
	if a[0] != (Account{"claude", true, true, "pro"}) || a[1] != (Account{Engine: "codex"}) {
		t.Fatalf("%+v", a)
	}
}
