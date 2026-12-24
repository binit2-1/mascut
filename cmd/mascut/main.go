// Command mascut makes Fireship-style explainer videos from a script and a
// narration, driven by a JSON edit plan. Run `mascut help` for commands.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/wrenlyte/mascut/internal/envfile"
	"github.com/wrenlyte/mascut/internal/run"
	"os"
	"sort"
	"strings"
)

// command is one subcommand. Run receives the arguments after its name.
type command struct {
	usage string // one line: arguments and what it does
	run   func(args []string) error
}

var commands = map[string]command{}

func register(name, usage string, run func([]string) error) {
	commands[name] = command{usage: usage, run: run}
}

func main() {
	envfile.LoadDefaults() // API keys from ./.env and ~/.config/mascut/.env
	run.Scratch()
	if len(os.Args) < 2 || os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help" {
		help()
		return
	}
	name := os.Args[1]
	cmd, ok := commands[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "mascut: unknown command %q\n\n", name)
		help()
		os.Exit(2)
	}
	if err := cmd.run(os.Args[2:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		if errors.Is(err, context.Canceled) {
			fmt.Fprintln(os.Stderr, "\nmascut "+name+": stopped")
			os.Exit(130)
		}
		fmt.Fprintln(os.Stderr, "mascut "+name+": "+err.Error())
		os.Exit(1)
	}
}

func help() {
	fmt.Println("mascut: make Fireship-style explainer videos from a plan.json\n\nCommands:")
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Printf("  %-11s %s\n", n, commands[n].usage)
	}
	fmt.Println("\nRun `mascut <command> -h` for flags. Docs: README.md")
}

// flags creates a FlagSet whose -h prints the command's usage line.
func flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "usage: mascut %s %s\n", name, commands[name].usage)
		fs.PrintDefaults()
	}
	return fs
}

// parse parses flags that may appear before or after positional arguments
// (Go's flag package stops at the first positional one).
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return pos, nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

// dirArg returns the first positional argument or ".".
func dirArg(pos []string) string {
	if len(pos) > 0 {
		return pos[0]
	}
	return "."
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, word)
	}
	return fmt.Sprintf("%d %ss", n, strings.TrimSuffix(word, "s"))
}
