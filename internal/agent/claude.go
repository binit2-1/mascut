package agent

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/wrenlyte/mascut/internal/proc"
)

// system replaces Claude Code's own system prompt, which is written for coding
// and adds about 2,400 tokens to every call. The prompts carry all instructions.
const system = "You help make short explainer videos. You have no files or commands. Answer with exactly what the request asks for, in the format it asks for."

const systemFull = "You help make short explainer videos, on the person's own computer. They gave you full access to it. Your final answer is exactly what the request asks for, in the format it asks for, and nothing around it."

// claudeTools are what Claude Code gets with full access. Its helpers stay
// out, because each one costs as much as a whole question, and so do services
// the person connected, like their mail.
func claudeTools() string {
	tools := "Bash,Read,Write,Edit,Glob,Grep,Skill,WebFetch,WebSearch"
	if runtime.GOOS == "windows" {
		tools += ",PowerShell"
	}
	return tools
}

// Claude's quick tier is Sonnet.
var claude = Engine{ID: "claude", Name: "Claude", Program: "claude", Web: true, Full: true, Quick: "sonnet",
	Login: []string{"claude", "auth", "login"},
	sees:  always, call: askClaude, read: readClaude, signed: claudeAccount, models: claudeModels}

// claudeModels are the names Claude Code itself uses for the newest of each
// kind, so the list does not get old.
func claudeModels(context.Context) ([]ModelInfo, error) {
	return []ModelInfo{
		{ID: "fable", Name: "Fable", Pictures: true},
		{ID: "opus", Name: "Opus", Pictures: true},
		{ID: "sonnet", Name: "Sonnet", Pictures: true},
		{ID: "haiku", Name: "Haiku", Pictures: true},
	}, nil
}

func askClaude(r Request, model, work string) (call, error) {
	tools := ""
	if r.Web {
		tools = "WebSearch"
	}
	// In a file, because a command line has little room on Windows.
	guide := filepath.Join(work, "system.txt")
	if err := os.WriteFile(guide, []byte(strings.TrimSpace(role(r.Full)+"\n\n"+r.System)), 0o600); err != nil {
		return call{}, err
	}
	c := call{stdin: r.Prompt, args: []string{"-p", "--restricted", "--tools", tools, "--strict-mcp-config", "--mcp-config", `{"mcpServers":{}}`,
		"--system-prompt-file", guide,
		"--settings", `{"showThinkingSummaries":true}`, "--verbose", "--include-partial-messages", "--output-format", "stream-json"}}
	if r.Full { // its own instructions stay: they say how its tools are used
		c.args = []string{"-p", "--tools", claudeTools(), "--strict-mcp-config", "--mcp-config", `{"mcpServers":{}}`,
			"--permission-mode", "dontAsk", "--append-system-prompt-file", guide,
			"--settings", `{"showThinkingSummaries":true}`, "--verbose", "--include-partial-messages", "--output-format", "stream-json", "--allowedTools", claudeTools()}
	} else if r.Web {
		c.args = append(c.args, "--allowedTools", tools)
	}
	if r.Effort != "" {
		c.args = append(c.args, "--effort", r.Effort)
	}
	if model != "" {
		c.args = append(c.args, "--model", model)
	}
	if len(r.Images) == 0 {
		return c, nil
	}
	content := []map[string]any{}
	for _, f := range r.Images {
		data, err := os.ReadFile(f)
		if err != nil {
			return c, err
		}
		kind := "image/png"
		if e := strings.ToLower(filepath.Ext(f)); e == ".jpg" || e == ".jpeg" {
			kind = "image/jpeg"
		}
		content = append(content,
			map[string]any{"type": "text", "text": "Image: " + filepath.Base(f)},
			map[string]any{"type": "image", "source": map[string]string{"type": "base64", "media_type": kind, "data": base64.StdEncoding.EncodeToString(data)}})
	}
	content = append(content, map[string]any{"type": "text", "text": r.Prompt})
	body, err := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": content}})
	if err != nil {
		return c, err
	}
	c.stdin = string(body) + "\n"
	c.args = append(c.args, "--input-format", "stream-json")
	return c, nil
}

func readClaude(line []byte, out *reply, on func(Event)) {
	var e struct {
		Type    string `json:"type"`
		Subtype string `json:"subtype"`
		Attempt int    `json:"attempt"`
		Result  string `json:"result"`
		IsError bool   `json:"is_error"`
		Event   struct {
			Delta struct {
				Text     string `json:"text"`
				Thinking string `json:"thinking"`
			} `json:"delta"`
		} `json:"event"`
		Message struct {
			Content []struct {
				Type  string `json:"type"`
				Name  string `json:"name"`
				Input struct {
					Query   string `json:"query"`
					Command string `json:"command"`
					About   string `json:"description"`
					File    string `json:"file_path"`
					Pattern string `json:"pattern"`
					URL     string `json:"url"`
					Skill   string `json:"skill"`
				} `json:"input"`
			} `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &e) != nil {
		return
	}
	switch {
	case e.Subtype == "api_retry" && e.Attempt == 4: // after about 8 s; it goes on for minutes
		on(Event{"step", "Claude cannot be reached and keeps trying. Is the internet working?"})
	case e.Type == "result":
		out.answer = e.Result
		if e.IsError {
			out.problem = e.Result
		}
	case e.Type == "stream_event" && e.Event.Delta.Thinking != "":
		on(Event{"thinking", e.Event.Delta.Thinking})
	case e.Type == "stream_event" && e.Event.Delta.Text != "":
		on(Event{"text", e.Event.Delta.Text})
	case e.Type == "assistant":
		for _, c := range e.Message.Content {
			in := c.Input
			switch {
			case c.Type != "tool_use":
			case in.Query != "":
				on(Event{"search", in.Query})
			case in.Command != "":
				on(doing("Ran", in.Command))
			case in.File != "":
				on(doing(map[bool]string{true: "Read", false: "Wrote"}[c.Name == "Read"], in.File))
			case in.Pattern != "":
				on(doing("Looked for", in.Pattern))
			case in.URL != "":
				on(doing("Opened", in.URL))
			case in.Skill != "":
				on(doing("Used the skill", in.Skill))
			}
		}
	}
}

func claudeAccount(ctx context.Context) (bool, string) {
	out, _ := proc.CommandContext(ctx, "claude", "auth", "status").Output()
	var s struct {
		LoggedIn bool   `json:"loggedIn"`
		Plan     string `json:"subscriptionType"`
	}
	_ = json.Unmarshal(out, &s)
	return s.LoggedIn, s.Plan
}
