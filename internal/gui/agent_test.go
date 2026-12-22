//go:build unix

package gui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	proposal, err := s.Propose(context.Background(), dir, "codex", "Mark the opening", 0, nil, false, []AgentTurn{{Role: "user", Text: "Hi"}})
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
printf '%s\n' '{"type":"result","result":"The video is 20 seconds long."}'
`
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(program), 0o700); err != nil {
		t.Fatal(err)
	}
	p, err := s.Propose(context.Background(), dir, "claude", "How long is it?", 0, nil, false, nil)
	if err != nil || p.Summary != "The video is 20 seconds long." || len(p.Edits) != 0 {
		t.Fatalf("reply %+v: %v", p, err)
	}
}
