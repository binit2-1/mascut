package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// A Description lets Mascut use an agent it does not know, from a file
// ~/.config/mascut/agents/<id>.json:
//
//	{"name": "My Agent", "command": ["myagent", "run", "--quiet"], "prompt": "stdin",
//	 "model": ["--model"], "image": ["--image"], "answer": "result.text"}
//
// The program itself has to keep the agent away from files and commands: put
// the options for that into "command".
type Description struct {
	Name    string   `json:"name"`
	Command []string `json:"command"`
	Prompt  string   `json:"prompt"` // stdin (default) | argument (last on the command line)
	Model   []string `json:"model"`  // what stands before the model's name
	Image   []string `json:"image"`  // what stands before a picture; empty: it cannot see
	Answer  string   `json:"answer"` // where the answer is in its JSON lines, "a.b"; empty: all it prints
	Main    string   `json:"main"`
	Quick   string   `json:"quick"`
}

var plainID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func described() []*Engine {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(dir, "mascut", "agents", "*.json"))
	var out []*Engine
	for _, f := range files {
		id := strings.TrimSuffix(filepath.Base(f), ".json")
		data, err := os.ReadFile(f)
		var d Description
		if err != nil || json.Unmarshal(data, &d) != nil || len(d.Command) == 0 || !plainID.MatchString(id) {
			continue
		}
		taken := false
		for _, e := range known {
			taken = taken || e.ID == id
		}
		if !taken {
			out = append(out, d.engine(id))
		}
	}
	return out
}

func (d Description) engine(id string) *Engine {
	if d.Name == "" {
		d.Name = id
	}
	return &Engine{ID: id, Name: d.Name, Program: d.Command[0], Main: d.Main, Quick: d.Quick,
		sees: func(string) bool { return len(d.Image) > 0 },
		call: func(r Request, model, _ string) (call, error) {
			c := call{args: append([]string{}, d.Command[1:]...)}
			if model != "" && len(d.Model) > 0 {
				c.args = append(append(c.args, d.Model...), model)
			}
			for _, f := range r.Images {
				c.args = append(append(c.args, d.Image...), f)
			}
			prompt := system + "\n\n" + r.Prompt
			if d.Prompt == "argument" {
				c.args = append(c.args, prompt)
			} else {
				c.stdin = prompt
			}
			return c, nil
		},
		read: func(line []byte, out *reply, on func(Event)) {
			if d.Answer == "" {
				out.answer += string(line) + "\n"
				return
			}
			var v any
			if json.Unmarshal(line, &v) != nil {
				return
			}
			for _, key := range strings.Split(d.Answer, ".") {
				m, _ := v.(map[string]any)
				v = m[key]
			}
			if s, ok := v.(string); ok && s != "" {
				out.answer = s
			}
		}}
}
