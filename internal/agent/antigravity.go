package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Antigravity has no way to switch its tools off, so everything they could
// reach is denied. It looks at a picture by reading the file, so with pictures
// it may read its own working folder and nothing around it.
var antigravity = Engine{ID: "antigravity", Name: "Antigravity", Program: "agy", Web: true, Full: true,
	Main: "gemini-4-hydrogen-medium", Quick: "gemini-helium-low",
	Login: []string{"agy", "login"},
	sees:  always, call: askAntigravity, read: readAntigravity, signed: antigravityAccount,
	models: antigravityModels, forget: antigravityForget}

func askAntigravity(r Request, model, work string) (call, error) {
	if r.Full {
		return fullAntigravity(r, model, work)
	}
	deny := []string{"command(*)", "write_file(*)", "mcp(*)", "read_url(*)", "execute_url(*)", "download_url(*)"}
	prompt := system + "\nUse no tools"
	switch {
	case r.Web && len(r.Images) > 0:
		prompt += " except the web search and looking at the pictures below"
	case r.Web:
		prompt += " except the web search"
	case len(r.Images) > 0:
		prompt += " except to look at the pictures below"
	}
	prompt += ".\n\n"
	if len(r.Images) == 0 {
		deny = append(deny, "read_file(*)")
	} else {
		around, err := around(work)
		if err != nil {
			return call{}, err
		}
		for _, p := range around {
			deny = append(deny, "read_file("+p+")")
		}
		prompt += "Look at every one of these pictures first:\n"
		for _, f := range r.Images {
			to := filepath.Join(work, filepath.Base(f))
			if err := copyFile(f, to); err != nil {
				return call{}, err
			}
			prompt += to + "\n"
		}
		prompt += "\n"
	}
	rules, err := json.Marshal(map[string]any{"allowNonWorkspaceAccess": false, "permissions": map[string][]string{"allow": {}, "deny": deny}})
	if err != nil {
		return call{}, err
	}
	// In a file, because a command line has little room on Windows.
	file := filepath.Join(work, "rules.json")
	if err := os.WriteFile(file, rules, 0o600); err != nil {
		return call{}, err
	}
	msg, err := json.Marshal(map[string]any{"event": "user", "message": map[string]string{"content": prompt + r.Prompt}})
	if err != nil {
		return call{}, err
	}
	c := call{stdin: string(msg) + "\n", args: []string{"--input-format", "stream-json", "--output-format", "stream-json",
		"--sandbox", "--disable-slash-commands", "--settings", file}}
	if model != "" {
		c.args = append(c.args, "--model", model)
	}
	c.args = append(c.args, "-p=") // the question comes from stdin
	return c, nil
}

func fullAntigravity(r Request, model, work string) (call, error) {
	prompt := systemFull + "\n\n"
	if len(r.Images) > 0 {
		prompt += "Look at every one of these pictures first:\n" + strings.Join(r.Images, "\n") + "\n\n"
	}
	// Services the person connected stay out, like their mail.
	rules := filepath.Join(work, "rules.json")
	if err := os.WriteFile(rules, []byte(`{"allowNonWorkspaceAccess":true,"permissions":{"allow":[],"deny":["mcp(*)"]}}`), 0o600); err != nil {
		return call{}, err
	}
	msg, err := json.Marshal(map[string]any{"event": "user", "message": map[string]string{"content": prompt + r.Prompt}})
	if err != nil {
		return call{}, err
	}
	c := call{stdin: string(msg) + "\n", args: []string{"--input-format", "stream-json", "--output-format", "stream-json",
		"--dangerously-skip-permissions", "--settings", rules}}
	if model != "" {
		c.args = append(c.args, "--model", model)
	}
	c.args = append(c.args, "-p=")
	return c, nil
}

// around lists everything beside the way from the root of the disk to a
// folder. Denying it leaves only the folder itself.
func around(dir string) ([]string, error) {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for {
		up := filepath.Dir(dir)
		if up == dir {
			return out, nil
		}
		all, err := os.ReadDir(up)
		if err != nil {
			return nil, err
		}
		for _, e := range all {
			if e.Name() != filepath.Base(dir) {
				out = append(out, filepath.Join(up, e.Name()))
			}
		}
		dir = up
	}
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func readAntigravity(line []byte, out *reply, on func(Event)) {
	var e struct {
		Event string `json:"event"`
		Step  struct {
			State    string `json:"state"`
			Type     string `json:"step_type"`
			Text     string `json:"text_delta"`
			Thinking string `json:"thinking_delta"`
			Tool     string `json:"tool_name"`
			Info     struct {
				Parameters struct {
					Query, CommandLine, Path, URL string
				}
			} `json:"tool_info"`
		} `json:"step_update"`
		Result struct {
			ID       string `json:"conversation_id"`
			Status   string `json:"status"`
			Response string `json:"response"`
			Error    string `json:"error"`
		} `json:"result"`
	}
	if json.Unmarshal(line, &e) != nil {
		return
	}
	switch {
	case e.Event == "result":
		out.answer, out.session = e.Result.Response, e.Result.ID
		if e.Result.Status != "SUCCESS" {
			out.problem = e.Result.Error
			if out.problem == "" {
				out.problem = "it ended with " + strings.ToLower(e.Result.Status)
			}
		}
	case e.Step.Thinking != "":
		on(Event{"thinking", e.Step.Thinking})
	case e.Step.Type == "agent_response" && e.Step.Text != "":
		on(Event{"text", e.Step.Text})
	case e.Step.Tool != "" && e.Step.Tool != "search_web" && e.Step.State == "DONE":
		p := e.Step.Info.Parameters
		on(doing("Used "+strings.ReplaceAll(e.Step.Tool, "_", " "), cmp.Or(p.CommandLine, p.Path, p.URL, p.Query)))
	case e.Step.Tool == "search_web" && e.Step.State == "DONE" && e.Step.Info.Parameters.Query != "":
		on(Event{"search", e.Step.Info.Parameters.Query})
	}
}

func antigravityModels(ctx context.Context) ([]ModelInfo, error) {
	out, err := proc.CommandContext(ctx, "agy", "models").Output()
	if err != nil {
		return nil, fmt.Errorf("Antigravity did not list its models: sign in first")
	}
	var all []ModelInfo
	for _, line := range strings.Split(string(out), "\n") {
		if id, name, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok {
			all = append(all, ModelInfo{ID: id, Name: strings.TrimSpace(name), Pictures: true})
		}
	}
	remember("antigravity", all)
	return all, nil
}

// antigravityAccount: only somebody signed in gets a list of models.
func antigravityAccount(context.Context) (bool, string) {
	return len(listed("antigravity", antigravityModels)) > 0, ""
}

// antigravityForget keeps Mascut's questions out of the person's history.
func antigravityForget(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = proc.CommandContext(ctx, "agy", "conversations", "clean", "--yes", id).Run()
}
