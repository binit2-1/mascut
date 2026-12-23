package agent

import (
	"strings"
	"testing"
)

func TestASandboxIsNamed(t *testing.T) {
	var said tail
	said.Write([]byte(strings.Repeat("x", 9000)))
	said.Write([]byte("Error: failed to open state: Read-only file system (os error 30)"))
	if len(said.String()) != 4096 || !strings.Contains(why(said.String()), "outside of the sandbox") {
		t.Error(why(said.String()))
	}
	if !strings.Contains(why("401 Unauthorized"), "signed in") {
		t.Error("anything else is about the sign-in")
	}
}
