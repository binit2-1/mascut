//go:build unix

package gui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/plan"
)

func TestAgentProposesWithoutSaving(t *testing.T) {
	s, dir := setup(t)
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	const program = `#!/bin/sh
printf '%s\n' '{"type":"item.completed","item":{"type":"agent_message","text":"{\"summary\":\"Review the opening\",\"edits\":[{\"op\":\"mark\",\"t\":0,\"value\":\"Opening\"}]}"}}'
`
	if err := os.WriteFile(filepath.Join(bin, "codex"), []byte(program), 0o700); err != nil {
		t.Fatal(err)
	}
	before, err := s.LoadEditor(dir)
	if err != nil {
		t.Fatal(err)
	}
	proposal, err := s.Propose(context.Background(), dir, AgentRequest{Engine: "codex", Text: "Mark the opening", History: []AgentTurn{{Role: "user", Text: "Hi"}}}, nil)
	if err != nil || len(proposal.Edits) != 1 || proposal.Revision != before.Revision {
		t.Fatalf("proposal %+v: %v", proposal, err)
	}
	unchanged, err := s.LoadEditor(dir)
	if err != nil || unchanged.Revision != before.Revision {
		t.Fatalf("generating the proposal modified the project: %v", err)
	}
	saved, err := s.ApplyAtRevision(dir, proposal.Revision, proposal.Edits)
	if err != nil || !strings.Contains(saved.Plan, "Opening") {
		t.Fatalf("apply proposal: %v", err)
	}
}

func TestAgentPlainReply(t *testing.T) {
	s, dir := setup(t)
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	const program = `#!/bin/sh
printf '%s\n' '{"type":"stream_event","event":{"delta":{"type":"thinking_delta","thinking":"Counting."}}}'
printf '%s\n' '{"type":"result","result":"The video is 20 seconds long."}'
`
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(program), 0o700); err != nil {
		t.Fatal(err)
	}
	var seen []string
	p, err := s.Propose(context.Background(), dir, AgentRequest{Engine: "claude", Text: "How long is it?"}, func(e agent.Event) { seen = append(seen, e.Kind+":"+e.Text) })
	if err != nil || p.Summary != "The video is 20 seconds long." || len(p.Edits) != 0 {
		t.Fatalf("reply %+v: %v", p, err)
	}
	if len(seen) != 2 || seen[1] != "thinking:Counting." {
		t.Fatalf("events %q", seen)
	}
}

// answers makes `claude` give these answers one after the other.
func answers(t *testing.T, texts ...string) {
	t.Helper()
	bin := t.TempDir()
	for i, a := range texts {
		line, _ := json.Marshal(map[string]string{"type": "result", "result": a})
		if err := os.WriteFile(filepath.Join(bin, fmt.Sprint("answer", i)), append(line, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	program := "#!/bin/sh\ncd " + bin + "\nn=$(ls asked* 2>/dev/null | wc -l | tr -d ' ')\ncat >asked$n\ncat answer$n\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(program), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
}

func TestOnlyTheSelectionChanges(t *testing.T) {
	s, dir := setup(t)
	first := plan.Ref{Beat: "b01", Kind: "shot"}
	bad := `{"summary":"x","edits":[{"op":"set","ref":{"beat":"b02","kind":"shot","index":0},"field":"text","value":"X"}]}`
	good := `{"summary":"x","edits":[{"op":"set","ref":{"beat":"b01","kind":"shot","index":0},"value":{"type":"kinetic","text":"X"}}]}`
	q := AgentRequest{Engine: "claude", Text: "say X", Selected: []plan.Ref{first}, Only: true}

	answers(t, bad, good)
	r, err := s.Propose(context.Background(), dir, q, nil)
	if err != nil || len(r.Edits) != 1 || r.Edits[0].Ref != first {
		t.Fatalf("the second answer was right: %+v %v", r, err)
	}
	res, err := s.ApplyProposal(context.Background(), dir, r)
	if err != nil || !strings.Contains(res.Plan, `"X"`) {
		t.Fatal(err)
	}
	if _, err := s.ApplyProposal(context.Background(), dir, r); err == nil {
		t.Error("a suggestion for an older version was applied")
	}

	answers(t, bad, bad)
	if r, err := s.Propose(context.Background(), dir, q, nil); err == nil {
		t.Errorf("a change outside the selection got through: %+v", r)
	}
	q.Only = false
	answers(t, bad)
	if _, err := s.Propose(context.Background(), dir, q, nil); err != nil {
		t.Errorf("without the limit it is a normal edit: %v", err)
	}
}

func TestARecordedVoiceIsNotReadAgain(t *testing.T) {
	s, dir := setup(t)
	q := AgentRequest{Engine: "claude", Text: "other words", Selected: []plan.Ref{{Beat: "b01", Kind: "beat"}}, Only: true}
	say := `{"summary":"x","edits":[],"say":[{"beat":"b01","text":"Other words."}]}`
	answers(t, say, `{"summary":"That needs a new recording.","edits":[]}`)
	r, err := s.Propose(context.Background(), dir, q, nil)
	if err != nil || len(r.Say) != 0 || r.Summary != "That needs a new recording." {
		t.Fatalf("%+v %v", r, err)
	}
	pl, err := plan.Load(filepath.Join(dir, "plan.json"))
	if err != nil {
		t.Fatal(err)
	}
	pl.Audio.Voice = &plan.Reader{Engine: "sarvam"}
	if err := plan.Save(filepath.Join(dir, "plan.json"), pl); err != nil {
		t.Fatal(err)
	}
	answers(t, say)
	if r, err = s.Propose(context.Background(), dir, q, nil); err != nil || len(r.Say) != 1 || r.Cost == "" {
		t.Fatalf("a machine voice can read it again, and says what it costs: %+v %v", r, err)
	}
	q.Selected[0].Beat = "b02"
	answers(t, say, say)
	if _, err = s.Propose(context.Background(), dir, q, nil); err == nil {
		t.Error("the words of another sentence changed")
	}
}
