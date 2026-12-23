package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Account says whether an agent on this computer is ready to use. Mascut has
// no sign-in of its own: it uses the one the agent already has.
type Account struct {
	Engine    string `json:"engine"`
	Installed bool   `json:"installed"`
	SignedIn  bool   `json:"signedIn"`
	Plan      string `json:"plan"` // for example "pro"; empty if not told
}

// Accounts checks Claude and Codex. Email addresses are never read out.
func Accounts(ctx context.Context) []Account {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	claude := Account{Engine: "claude", Installed: installed("claude")}
	if claude.Installed {
		out, _ := proc.CommandContext(ctx, "claude", "auth", "status").Output()
		var s struct {
			LoggedIn bool   `json:"loggedIn"`
			Plan     string `json:"subscriptionType"`
		}
		if json.Unmarshal(out, &s) == nil {
			claude.SignedIn, claude.Plan = s.LoggedIn, s.Plan
		}
	}
	codex := Account{Engine: "codex", Installed: installed("codex")}
	if codex.Installed {
		out, err := proc.CommandContext(ctx, "codex", "login", "status").CombinedOutput()
		codex.SignedIn = err == nil && strings.Contains(string(out), "Logged in")
	}
	return []Account{claude, codex}
}

// SignIn opens the agent's own sign-in page in the browser and waits for it.
func SignIn(ctx context.Context, engine string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	args := map[string][]string{"claude": {"claude", "auth", "login"}, "codex": {"codex", "login"}}[engine]
	if args == nil {
		return fmt.Errorf("choose Claude or Codex")
	}
	if err := proc.CommandContext(ctx, args[0], args[1:]...).Run(); err != nil {
		return fmt.Errorf("sign-in did not finish. You can also run `%s` in a terminal", strings.Join(args, " "))
	}
	return nil
}

func installed(program string) bool {
	_, err := exec.LookPath(program)
	return err == nil
}
