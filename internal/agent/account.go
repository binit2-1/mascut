package agent

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Account says whether an agent on this computer is ready to use. Mascut has
// no sign-in of its own: it uses the one the agent already has.
type Account struct {
	Engine    string `json:"engine"`
	Name      string `json:"name"`
	Installed bool   `json:"installed"`
	SignedIn  bool   `json:"signedIn"`
	CanSignIn bool   `json:"canSignIn"` // Mascut can open its sign-in page
	Plan      string `json:"plan"`      // for example "pro"; empty if not told
	Note      string `json:"note"`
	Models    bool   `json:"models"` // it can list its models
	Full      bool   `json:"full"`   // it can get full access
}

// Accounts checks every agent. Email addresses are never read out.
func Accounts(ctx context.Context) []Account {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	all := Engines()
	out := make([]Account, len(all))
	var wg sync.WaitGroup
	for i, e := range all {
		out[i] = Account{Engine: e.ID, Name: e.Name, Installed: installed(e.Program), CanSignIn: len(e.Login) > 0, Note: e.Note, Models: e.models != nil, Full: e.Full}
		if !out[i].Installed {
			continue
		}
		if e.signed == nil {
			out[i].SignedIn = true // nobody can tell
			continue
		}
		wg.Go(func() { out[i].SignedIn, out[i].Plan = e.signed(ctx) })
	}
	wg.Wait()
	return out
}

// SignIn opens the agent's own sign-in page in the browser and waits for it.
func SignIn(ctx context.Context, engine string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	e, err := find(engine)
	if err != nil {
		return err
	}
	if len(e.Login) == 0 {
		return fmt.Errorf("sign in to %s in a terminal", e.Name)
	}
	if err := proc.CommandContext(ctx, e.Login[0], e.Login[1:]...).Run(); err != nil {
		return fmt.Errorf("sign-in did not finish. You can also run `%s` in a terminal", strings.Join(e.Login, " "))
	}
	return nil
}

func installed(program string) bool {
	_, err := exec.LookPath(program)
	return err == nil
}
