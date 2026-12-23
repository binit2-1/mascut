// Package agent asks a coding agent installed on this computer (Claude Code or
// Codex) one question and streams what it is doing while it works. The agent
// gets no access to files or commands: Mascut does the work itself.
package agent

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Event is something worth showing while the agent works.
type Event struct {
	Kind string `json:"kind"` // step | thinking | text | search; while a video is made also project | script | plan | ask
	Text string `json:"text"` // thinking and text arrive in pieces, to be joined
}

// Request is one question.
type Request struct {
	Engine string // claude | codex
	Prompt string
	Images []string // PNG or JPEG files to look at
	Web    bool     // may search the web (Claude only)
	Effort string   // "", low, medium, high
	Tier   string   // "" for the engine's own default model, Fast for simple checks
}

// Fast is the tier for simple, frequent checks (choosing between pictures,
// fixing a list of style problems): a cheaper model does them as well.
const Fast = "fast"

// Model is the model a request runs on, or "" for the agent's own default.
// MASCUT_CLAUDE_MODEL, MASCUT_CLAUDE_FAST_MODEL, MASCUT_CODEX_MODEL and
// MASCUT_CODEX_FAST_MODEL override it; Claude's fast tier is Sonnet unless set.
// Codex has no built-in fast model: its model names change too often.
func Model(engine, tier string) string {
	key := "MASCUT_CLAUDE"
	if engine == "codex" {
		key = "MASCUT_CODEX"
	}
	if tier == Fast {
		if m := os.Getenv(key + "_FAST_MODEL"); m != "" {
			return m
		}
		if engine != "codex" {
			return "sonnet"
		}
	}
	return os.Getenv(key + "_MODEL")
}

// system replaces Claude Code's own system prompt, which is written for coding
// and adds about 2,400 tokens to every call. The prompts carry all instructions.
const system = "You help make short explainer videos. You have no files or commands. Answer with exactly what the request asks for, in the format it asks for."

// Ask runs the agent and returns its final answer. on may be nil.
func Ask(ctx context.Context, r Request, on func(Event)) (string, error) {
	if on == nil {
		on = func(Event) {}
	}
	// An empty working folder keeps the project's own agent instructions out.
	work, err := os.MkdirTemp("", "mascut-agent-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	cmd, err := command(ctx, r)
	if err != nil {
		return "", err
	}
	cmd.Dir = work
	said := &tail{}
	cmd.Stderr = said
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return "", fmt.Errorf("%s is not installed on this computer", name(r.Engine))
		}
		return "", fmt.Errorf("start %s: %w", name(r.Engine), err)
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64<<10), 16<<20)
	var answer, problem string
	for scanner.Scan() {
		var e event
		if json.Unmarshal(scanner.Bytes(), &e) != nil {
			continue
		}
		switch {
		case e.Type == "result":
			answer = e.Result
			if e.IsError {
				problem = e.Result
			}
		case e.Type == "stream_event" && e.Event.Delta.Thinking != "":
			on(Event{"thinking", e.Event.Delta.Thinking})
		case e.Type == "stream_event" && e.Event.Delta.Text != "":
			on(Event{"text", e.Event.Delta.Text})
		case e.Type == "assistant":
			for _, c := range e.Message.Content {
				if c.Type == "tool_use" && c.Input.Query != "" {
					on(Event{"search", c.Input.Query})
				}
			}
		case e.Type == "item.completed" && e.Item.Type == "reasoning":
			on(Event{"thinking", strings.Trim(e.Item.Text, "* \n") + "\n\n"})
		case e.Type == "item.completed" && e.Item.Type == "agent_message":
			answer = e.Item.Text
		}
	}
	if err := scanner.Err(); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return "", err
	}
	runErr := cmd.Wait()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if problem != "" && len(problem) < 300 {
		return "", fmt.Errorf("%s: %s", name(r.Engine), problem)
	}
	if runErr != nil || problem != "" {
		return "", fmt.Errorf("%s could not answer. %s", name(r.Engine), why(said.String()))
	}
	if strings.TrimSpace(answer) == "" {
		return "", errors.New("the AI sent an empty answer. Try again")
	}
	return strings.TrimSpace(answer), nil
}

// JSON finds the JSON object in an answer, with or without a code fence.
func JSON(answer string) (string, bool) {
	from, to := strings.Index(answer, "{"), strings.LastIndex(answer, "}")
	if from < 0 || to < from {
		return "", false
	}
	return answer[from : to+1], true
}

type event struct {
	Type    string `json:"type"`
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
			Input struct {
				Query string `json:"query"`
			} `json:"input"`
		} `json:"content"`
	} `json:"message"`
	Item struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"item"`
}

// Name is what people call an agent.
func Name(engine string) string { return name(engine) }

func name(engine string) string {
	if engine == "codex" {
		return "Codex"
	}
	return "Claude"
}

func command(ctx context.Context, r Request) (*exec.Cmd, error) {
	var cmd *exec.Cmd
	stdin := r.Prompt
	switch r.Engine {
	case "codex":
		args := []string{"exec", "--json", "--ephemeral", "--skip-git-repo-check", "--sandbox", "read-only", "-c", "model_reasoning_summary=auto"}
		if r.Effort != "" {
			args = append(args, "-c", "model_reasoning_effort="+r.Effort)
		}
		if m := Model(r.Engine, r.Tier); m != "" {
			args = append(args, "--model", m)
		}
		for _, f := range r.Images {
			args = append(args, "--image", f)
		}
		cmd = proc.CommandContext(ctx, "codex", append(args, "-")...)
	case "claude":
		tools := ""
		if r.Web {
			tools = "WebSearch"
		}
		args := []string{"-p", "--restricted", "--tools", tools, "--strict-mcp-config", "--mcp-config", `{"mcpServers":{}}`,
			"--system-prompt", system,
			"--settings", `{"showThinkingSummaries":true}`, "--verbose", "--include-partial-messages", "--output-format", "stream-json"}
		if r.Web {
			args = append(args, "--allowedTools", tools)
		}
		if r.Effort != "" {
			args = append(args, "--effort", r.Effort)
		}
		if m := Model(r.Engine, r.Tier); m != "" {
			args = append(args, "--model", m)
		}
		if len(r.Images) > 0 {
			content := []map[string]any{}
			for _, f := range r.Images {
				data, err := os.ReadFile(f)
				if err != nil {
					return nil, err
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
				return nil, err
			}
			stdin = string(body) + "\n"
			args = append(args, "--input-format", "stream-json")
		}
		cmd = proc.CommandContext(ctx, "claude", args...)
	default:
		return nil, errors.New("choose Claude or Codex")
	}
	cmd.Stdin = strings.NewReader(stdin)
	cmd.WaitDelay = 3 * time.Second // do not wait for its helpers when stopped
	return cmd, nil
}

// tail keeps the end of what a program prints.
type tail struct{ b []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if n := len(t.b) - 4096; n > 0 {
		t.b = t.b[n:]
	}
	return len(p), nil
}

func (t *tail) String() string { return string(t.b) }

// why turns the last words of a failed AI command into something to act on.
func why(said string) string {
	low := strings.ToLower(said)
	for _, sign := range []string{"read-only file system", "permission denied", "operation not permitted"} {
		if strings.Contains(low, sign) {
			return "It may not write its own files here, which happens inside another agent's sandbox: run this command outside of the sandbox"
		}
	}
	return "Check that it is installed and signed in"
}
