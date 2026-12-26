package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Codex has no built-in quick model: its model names change too often.
var codex = Engine{ID: "codex", Name: "Codex", Program: "codex", Full: true,
	Login: []string{"codex", "login"},
	sees:  always, call: askCodex, read: readCodex, signed: codexAccount}

// codexOff are the tools Codex does not get: a question to Mascut needs only
// the web. "read-only" alone still lets it read every file of the person.
var codexOff = []string{"shell_tool", "unified_exec", "view_image", "plugins", "remote_plugin", "apps", "browser_use",
	"browser_use_external", "in_app_browser", "computer_use", "multi_agent", "image_generation"}

// codexFull are the ones it does get with full access.
var codexFull = []string{"shell_tool", "unified_exec", "view_image"}

func askCodex(r Request, model, _ string) (call, error) {
	// The person's own settings bring plugins and servers that can read files
	// too, so they stay out, except for the model they chose.
	args := []string{"exec", "--json", "--ephemeral", "--skip-git-repo-check", "--ignore-user-config",
		"-c", "model_reasoning_summary=auto", "-c", "web_search=live"}
	if r.Full {
		args = append(args, "--dangerously-bypass-approvals-and-sandbox")
		r.Prompt = systemFull + "\n\n" + r.Prompt
	} else {
		args = append(args, "--sandbox", "read-only")
	}
	for _, f := range codexOff {
		if r.Full && slices.Contains(codexFull, f) {
			continue
		}
		args = append(args, "-c", "features."+f+"=false")
	}
	own := codexSettings()
	if model == "" {
		model = own["model"]
	}
	if effort := cmp.Or(r.Effort, own["model_reasoning_effort"]); effort != "" {
		args = append(args, "-c", "model_reasoning_effort="+effort)
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	for _, f := range r.Images {
		args = append(args, "--image", f)
	}
	return call{args: append(args, "-"), stdin: r.Prompt}, nil
}

// codexSettings are the plain texts at the top of the person's config.toml.
func codexSettings() map[string]string {
	dir := os.Getenv("CODEX_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil
		}
		dir = filepath.Join(home, ".codex")
	}
	data, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil {
		return nil
	}
	out := map[string]string{}
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			break // tables follow
		}
		key, value, ok := strings.Cut(line, "=")
		value = strings.TrimSpace(value)
		if !ok || len(value) < 2 || (value[0] != '"' && value[0] != '\'') {
			continue
		}
		if end := strings.IndexByte(value[1:], value[0]); end >= 0 {
			out[strings.TrimSpace(key)] = value[1 : end+1]
		}
	}
	return out
}

func readCodex(line []byte, out *reply, on func(Event)) {
	var e struct {
		Type string `json:"type"`
		Item struct {
			Type string `json:"type"`
			Text string `json:"text"`
			Run  string `json:"command"`
		} `json:"item"`
	}
	if json.Unmarshal(line, &e) != nil || e.Type != "item.completed" {
		return
	}
	switch e.Item.Type {
	case "reasoning":
		on(Event{"thinking", strings.Trim(e.Item.Text, "* \n") + "\n\n"})
	case "command_execution":
		on(doing("Ran", e.Item.Run))
	case "agent_message":
		out.answer = e.Item.Text
	}
}

func codexAccount(ctx context.Context) (bool, string) {
	out, err := proc.CommandContext(ctx, "codex", "login", "status").CombinedOutput()
	return err == nil && strings.Contains(string(out), "Logged in"), ""
}
