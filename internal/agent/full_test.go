//go:build unix

package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Full access is only there when the person switched it on, and never brings
// the services they connected.
func TestFullAccessIsOnlyThereWhenAsked(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	for engine, marks := range map[string][2]string{
		"claude":      {"--allowedTools Bash", "--restricted"},
		"codex":       {"--dangerously-bypass-approvals-and-sandbox", "features.shell_tool=false"},
		"antigravity": {"--dangerously-skip-permissions", "command(*)"},
		"opencode":    {`"bash":"allow"`, `"permission":{"*":"deny"}`},
	} {
		for _, full := range []bool{false, true} {
			work := t.TempDir()
			e, err := find(engine)
			if err != nil {
				t.Fatal(err)
			}
			c, err := e.call(Request{Prompt: "hi", Web: true, Full: full}, "", work)
			if err != nil {
				t.Fatal(err)
			}
			files := ""
			for _, f := range []string{"rules.json", "system.txt"} {
				data, _ := os.ReadFile(filepath.Join(work, f))
				files += string(data)
			}
			all := strings.Join(c.args, " ") + strings.Join(c.env, " ") + c.stdin + files
			if strings.Contains(all, marks[0]) != full || strings.Contains(all, marks[1]) == full {
				t.Errorf("%s, full %v: %s", engine, full, all)
			}
			if strings.Contains(all, "You have no files or commands") == full && engine != "codex" {
				t.Errorf("%s, full %v is told the wrong thing", engine, full)
			}
			closed := map[string]string{"claude": `{"mcpServers":{}}`, "codex": "--ignore-user-config", "antigravity": "mcp(*)", "opencode": `"*":"deny"`}[engine]
			if !strings.Contains(all, closed) {
				t.Errorf("%s, full %v: connected services are open", engine, full)
			}
		}
	}
}

func TestFullAccessWorksInItsFolderAndSaysWhatItDoes(t *testing.T) {
	fake(t, "claude", `
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"ls   -la","description":"List"}}]}}'
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{"file_path":"/a/b.txt"}}]}}'
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"motion-design"}}]}}'
printf '{"type":"result","result":"%s"}\n' "$PWD"
`)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	on := func(e Event) { got = append(got, e.Kind+":"+e.Text) }
	a, err := Ask(context.Background(), Request{Engine: "claude", Prompt: "x", Full: true, Dir: dir}, on)
	if err != nil || a != dir || strings.Join(got, "|") != "tool:Ran ls -la|tool:Read /a/b.txt|tool:Used the skill motion-design" {
		t.Errorf("%q %q %v", a, got, err)
	}
	if a, err = Ask(context.Background(), Request{Engine: "claude", Prompt: "x", Dir: dir}, nil); err != nil || a == dir {
		t.Errorf("without full access it worked in %q %v", a, err)
	}
}
