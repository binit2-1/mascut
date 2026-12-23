package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/agent"
)

func init() {
	register("agents", "[list | models <agent> | use <agent> [--main MODEL] [--quick MODEL] | login <agent>]  the AI agents on this computer, and which of their models Mascut uses", cmdAgents)
}

func cmdAgents(args []string) error {
	fs := flags("agents")
	main := fs.String("main", "", "use: the model that plans videos (empty: Mascut's own choice)")
	quick := fs.String("quick", "", "use: the model for simple, frequent checks (empty: Mascut's own choice)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 {
		pos = []string{"list"}
	}
	if pos[0] != "list" && len(pos) != 2 {
		return errors.New("usage: mascut agents list | models <agent> | use <agent> [--main MODEL] [--quick MODEL] | login <agent>")
	}
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Minute)
	defer stop()
	switch pos[0] {
	case "list":
		for _, a := range agent.Accounts(ctx) {
			state := "not installed"
			if a.Installed && a.SignedIn {
				state = "ready"
				if a.Plan != "" {
					state += ", " + a.Plan
				}
				if m, q := agent.Model(a.Engine, ""), agent.Model(a.Engine, agent.Fast); m != "" || q != "" {
					or := func(s string) string {
						if s == "" {
							return "its own default"
						}
						return s
					}
					state += fmt.Sprintf(", plans with %s, checks with %s", or(m), or(q))
				}
			} else if a.Installed {
				state = "not signed in: mascut agents login " + a.Engine
			}
			fmt.Printf("%-12s %-12s %s\n", a.Engine, a.Name, state)
			if a.Installed && a.Note != "" {
				fmt.Printf("%25s %s\n", "", a.Note)
			}
		}
		return nil
	case "models":
		all, err := agent.Models(ctx, pos[1])
		if err != nil {
			return err
		}
		if len(all) == 0 {
			fmt.Println(agent.Name(pos[1]), "does not list its models. Set one by its name with: mascut agents use", pos[1], "--main MODEL")
		}
		for _, m := range all {
			var has []string
			if m.Free {
				has = append(has, "free")
			}
			if !m.Pictures {
				has = append(has, "cannot look at pictures")
			}
			fmt.Printf("%-44s %s  %s\n", m.ID, m.Name, strings.Join(has, ", "))
		}
		return nil
	case "use":
		if err := agent.Choose(pos[1], agent.Choice{Main: *main, Quick: *quick}); err != nil {
			return err
		}
		fmt.Printf("%s plans with %q and checks with %q\n", agent.Name(pos[1]), agent.Model(pos[1], ""), agent.Model(pos[1], agent.Fast))
		return nil
	case "login":
		return agent.SignIn(ctx, pos[1])
	}
	return fmt.Errorf("unknown: mascut agents %s", pos[0])
}
