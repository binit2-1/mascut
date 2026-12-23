// Charactertry makes the moods of one SVG or PNG and leaves character.json and
// a sheet of all moods in a folder, for looking at.
//
//	go run ./scripts/charactertry drawing.svg out/ [claude|codex] [redraw]
//	go run ./scripts/charactertry assets/characters/milo mouths.png  # only draw its sheets again
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/character"
)

func main() {
	engine := "claude"
	if len(os.Args) > 3 {
		engine = os.Args[3]
	}
	if st, err := os.Stat(os.Args[1]); err == nil && st.IsDir() {
		check(character.Draw(context.Background(), os.Args[1], os.Args[2]))
		return
	}
	out, err := filepath.Abs(os.Args[2])
	check(err)
	check(os.Setenv("XDG_DATA_HOME", out))
	t := time.Now()
	c, err := character.New(context.Background(), os.Args[1], "", engine, len(os.Args) > 4, func(e agent.Event) {
		if e.Kind == "step" {
			fmt.Printf("%4.0fs %s\n", time.Since(t).Seconds(), e.Text)
		}
	})
	check(err)
	fmt.Printf("%4.0fs done: %s\n", time.Since(t).Seconds(), filepath.Join(character.Home(), c.ID))
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
