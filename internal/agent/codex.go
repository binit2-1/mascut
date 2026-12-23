package agent

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Codex has no built-in quick model: its model names change too often.
var codex = Engine{ID: "codex", Name: "Codex", Program: "codex",
	Login: []string{"codex", "login"},
	sees:  always, call: askCodex, read: readCodex, signed: codexAccount}

func askCodex(r Request, model, _ string) (call, error) {
	args := []string{"exec", "--json", "--ephemeral", "--skip-git-repo-check", "--sandbox", "read-only", "-c", "model_reasoning_summary=auto"}
	if r.Effort != "" {
		args = append(args, "-c", "model_reasoning_effort="+r.Effort)
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	for _, f := range r.Images {
		args = append(args, "--image", f)
	}
	return call{args: append(args, "-"), stdin: r.Prompt}, nil
}

func readCodex(line []byte, out *reply, on func(Event)) {
	var e struct {
		Type string `json:"type"`
		Item struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"item"`
	}
	if json.Unmarshal(line, &e) != nil || e.Type != "item.completed" {
		return
	}
	switch e.Item.Type {
	case "reasoning":
		on(Event{"thinking", strings.Trim(e.Item.Text, "* \n") + "\n\n"})
	case "agent_message":
		out.answer = e.Item.Text
	}
}

func codexAccount(ctx context.Context) (bool, string) {
	out, err := proc.CommandContext(ctx, "codex", "login", "status").CombinedOutput()
	return err == nil && strings.Contains(string(out), "Logged in"), ""
}
