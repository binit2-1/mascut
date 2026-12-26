package agent

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wrenlyte/mascut/internal/proc"
)

// OpenCode runs many models, also free ones. Every tool is denied, and what it
// keeps of a question goes into a database that is thrown away.
var opencode = Engine{ID: "opencode", Name: "OpenCode", Program: "opencode", Full: true,
	Note: "Free models have a daily limit, and some makers may use what you send to improve them.",
	call: askOpenCode, read: readOpenCode, sees: openCodeSees, signed: openCodeAccount,
	models: openCodeModels, trouble: openCodeTrouble}

func askOpenCode(r Request, model, work string) (call, error) {
	deny := map[string]string{"*": "deny"}
	if r.Full { // the rest stays denied: helpers, and services the person connected
		for _, tool := range []string{"bash", "read", "edit", "glob", "grep", "list", "skill", "webfetch", "websearch", "external_directory"} {
			deny[tool] = "allow"
		}
	}
	rules, err := json.Marshal(map[string]any{"permission": deny, "share": "disabled", "autoupdate": false,
		"agent": map[string]any{"mascut": map[string]any{"mode": "primary", "prompt": role(r.Full), "permission": deny}}})
	if err != nil {
		return call{}, err
	}
	c := call{stdin: r.Prompt, args: []string{"run", "--pure", "--agent", "mascut", "--title", "Mascut", "--format", "json", "--thinking", "--print-logs"},
		env: []string{"OPENCODE_CONFIG_CONTENT=" + string(rules), "OPENCODE_DISABLE_PROJECT_CONFIG=1", "OPENCODE_DB=" + filepath.Join(work, "mascut.db")}}
	if model != "" {
		c.args = append(c.args, "--model", model)
		for _, e := range openCodeModel(model).Efforts {
			if e == r.Effort {
				c.args = append(c.args, "--variant", e)
			}
		}
	}
	for _, f := range r.Images {
		c.args = append(c.args, "--file", f)
	}
	return c, nil
}

func readOpenCode(line []byte, out *reply, on func(Event)) {
	var e struct {
		Type string `json:"type"`
		Part struct {
			ID    string `json:"id"`
			Text  string `json:"text"`
			Tool  string `json:"tool"`
			State struct {
				Input struct {
					Command string `json:"command"`
					File    string `json:"filePath"`
					URL     string `json:"url"`
					Pattern string `json:"pattern"`
					Name    string `json:"name"`
				} `json:"input"`
			} `json:"state"`
		} `json:"part"`
		Error struct {
			Name string `json:"name"`
			Data struct {
				Message string `json:"message"`
			} `json:"data"`
		} `json:"error"`
	}
	if json.Unmarshal(line, &e) != nil {
		return
	}
	switch e.Type {
	case "text":
		out.answer += e.Part.Text
		on(Event{"text", e.Part.Text})
	case "reasoning":
		on(Event{"thinking", e.Part.Text + "\n\n"})
	case "tool_use":
		in := e.Part.State.Input
		out.answer = "" // what it said before was not the answer yet
		on(doing(map[string]string{"bash": "Ran", "read": "Read", "edit": "Wrote", "write": "Wrote", "webfetch": "Opened", "skill": "Used the skill"}[e.Part.Tool],
			cmp.Or(in.Command, in.File, in.URL, in.Pattern, in.Name, e.Part.Tool)))
	case "error":
		if out.problem = e.Error.Data.Message; out.problem == "" {
			out.problem = e.Error.Name
		}
	}
}

var logged = regexp.MustCompile(`error\.error="(?:AI_\w+: )?(.*?)"?$`)

// openCodeTrouble ends a question at an error that will not go away: OpenCode
// itself waits and tries again without end, and says so only in its log.
func openCodeTrouble(line string) string {
	if !strings.Contains(line, "level=ERROR") || !strings.Contains(line, `message="stream error"`) || strings.Contains(line, "agent=title") {
		return ""
	}
	low := strings.ToLower(line)
	switch {
	case strings.Contains(low, "free usage limit"):
		return "the free models are used up for now. Wait until the limit starts again, or choose another model or agent"
	case strings.Contains(low, "update opencode"):
		return "this version is too old for its free models: update OpenCode"
	case strings.Contains(low, "ai_retryerror"), strings.Contains(low, "invalid api key"), strings.Contains(low, "unauthorized"), strings.Contains(low, "insufficient"):
		if m := logged.FindStringSubmatch(line); m != nil {
			return m[1][:min(len(m[1]), 240)]
		}
		return "the model did not answer"
	}
	return ""
}

func openCodeSees(model string) bool { return openCodeModel(model).Pictures }

func openCodeModel(id string) ModelInfo {
	for _, m := range openCodeList() {
		if m.ID == id {
			return m
		}
	}
	return ModelInfo{ID: id}
}

// openCodeList is the list of models, asked for once a day: it changes often.
func openCodeList() []ModelInfo { return listed("opencode", openCodeModels) }

func openCodeModels(ctx context.Context) ([]ModelInfo, error) {
	out, err := proc.CommandContext(ctx, "opencode", "models", "--verbose").Output()
	if err != nil {
		return nil, err
	}
	all := parseOpenCode(out)
	remember("opencode", all)
	return all, nil
}

// parseOpenCode reads "provider/model" lines, each followed by a JSON object.
func parseOpenCode(out []byte) (all []ModelInfo) {
	for len(out) > 0 {
		line, rest, _ := bytes.Cut(out, []byte("\n"))
		id := strings.TrimSpace(string(line))
		out = rest
		if !strings.Contains(id, "/") || strings.ContainsAny(id, " {\"") {
			continue
		}
		var m struct {
			Name   string `json:"name"`
			Status string `json:"status"`
			Cost   struct {
				Input  float64 `json:"input"`
				Output float64 `json:"output"`
			} `json:"cost"`
			Capabilities struct {
				Input struct {
					Text  bool `json:"text"`
					Image bool `json:"image"`
				} `json:"input"`
			} `json:"capabilities"`
			Variants map[string]json.RawMessage `json:"variants"`
		}
		dec := json.NewDecoder(bytes.NewReader(out))
		if dec.Decode(&m) != nil {
			continue
		}
		out = out[dec.InputOffset():]
		if !m.Capabilities.Input.Text || m.Status == "deprecated" {
			continue
		}
		info := ModelInfo{ID: id, Name: m.Name, Pictures: m.Capabilities.Input.Image, Free: strings.HasPrefix(id, "opencode/") && m.Cost.Input == 0 && m.Cost.Output == 0}
		for _, e := range []string{"low", "medium", "high"} {
			if _, ok := m.Variants[e]; ok {
				info.Efforts = append(info.Efforts, e)
			}
		}
		all = append(all, info)
	}
	return all
}

var small = regexp.MustCompile(`(?i)flash|lite|mini|nano|lightning|small`)

// freeModel is the choice when nobody chose: a free model that can see.
// Mascut never starts a paid one by itself.
func freeModel(tier string) string {
	best, points := "", -1
	for _, m := range openCodeList() {
		if !m.Free {
			continue
		}
		p := 0
		if m.Pictures {
			p += 4
		}
		if len(m.Efforts) > 0 { // it can think
			p += 2
		}
		if small.MatchString(m.ID) == (tier == Fast) {
			p++
		}
		if p > points {
			best, points = m.ID, p
		}
	}
	return best
}

// openCodeAccount: the free models need no account.
func openCodeAccount(context.Context) (bool, string) { return true, "" }
