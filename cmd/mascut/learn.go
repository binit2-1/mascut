package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/learn"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/skill"
	"github.com/wrenlyte/mascut/internal/validate"
)

func init() {
	register("learn", "[dir] [--propose --json | --apply k1,k2]  turn your corrections into lessons you approve", cmdLearn)
}

func cmdLearn(args []string) error {
	fs := flags("learn")
	propose := fs.Bool("propose", false, "only print proposed lessons (no changes)")
	asJSON := fs.Bool("json", false, "with --propose: machine-readable output (for agents/GUI)")
	apply := fs.String("apply", "", "apply these lesson keys (only ones the human approved), comma-separated")
	again := fs.Bool("again", false, "learn again from a draft/final pair already learned")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	dir, _ := filepath.Abs(dirArg(pos))
	skillDir, err := skill.Dir(dir)
	if err != nil {
		return err
	}
	s, err := learn.Open(dir, skillDir)
	if err != nil {
		return err
	}
	if s.AlreadyLearned() && !*again && !*propose {
		fmt.Println("already learned from this draft/final pair (use --again to repeat)")
		return nil
	}

	if *propose {
		return printProposals(s, *asJSON)
	}
	if *apply != "" {
		want := map[string]bool{}
		for k := range strings.SplitSeq(*apply, ",") {
			want[strings.TrimSpace(k)] = true
		}
		n := 0
		for _, l := range s.Lessons {
			if want[l.Key] {
				s.Approve(l)
				n++
			}
		}
		if n != len(want) {
			return fmt.Errorf("only %d of %d keys match proposed lessons (see --propose)", n, len(want))
		}
		ok, err := s.Save()
		if err == nil {
			fmt.Printf("applied %s; committed: %v\n", plural(n, "lesson"), ok)
		}
		return err
	}

	// Interactive review.
	if st, _ := os.Stdin.Stat(); st.Mode()&os.ModeCharDevice == 0 {
		return errors.New("interactive approval needs a terminal: run `mascut learn --propose`, then `--apply <keys>` with the keys the human approved")
	}
	in := bufio.NewReader(os.Stdin)
	if len(s.Changes) == 0 {
		fmt.Println("no differences between plan.draft.json and plan.json: nothing to learn")
	} else {
		fmt.Printf("%s between the agent's draft and your final plan:\n", plural(len(s.Changes), "change"))
		for _, c := range s.Changes {
			fmt.Println("  ", c)
		}
	}
	for i, l := range s.Lessons {
		fmt.Printf("\nLesson %d/%d: %s\n", i+1, len(s.Lessons), l.Text)
		for _, e := range l.Evidence {
			fmt.Println("  because", e)
		}
		fmt.Print(s.Hunk(l))
		if ask(in, "Approve this lesson?") {
			s.Approve(l)
		}
	}
	for _, e := range s.Promotable() {
		fmt.Printf("\n%q was approved %d times. Promote it into SKILL.md?\n", e.Text, e.Seen)
		fmt.Printf("--- a/SKILL.md\n+++ b/SKILL.md\n+%s\n", learn.PromoteLine(e))
		if ask(in, "Promote?") {
			s.Promote(e)
		}
	}
	if ask(in, "\nSave your final plan.json as a golden example (regression test)?") {
		name := filepath.Base(dir)
		if err := s.SaveGolden(name); err != nil {
			return err
		}
		res, err := pipeline.Golden(skillDir)
		if err != nil {
			return err
		}
		for _, r := range res {
			if r.Err != nil || validate.HasErrors(r.Issues) {
				fmt.Printf("warning: golden %s does not pass (%v): fix it or remove it\n", r.Name, r.Err)
			}
		}
	}
	ok, err := s.Save()
	if err != nil {
		return err
	}
	if ok {
		fmt.Println("saved and committed to the workspace git (git log / git revert to undo)")
	} else {
		fmt.Println("nothing approved; no changes written")
	}
	return nil
}

func printProposals(s *learn.Session, asJSON bool) error {
	type prop struct {
		Key      string   `json:"key"`
		Text     string   `json:"text"`
		Evidence []string `json:"evidence"`
		Diff     string   `json:"diff"`
	}
	var props []prop
	for _, l := range s.Lessons {
		props = append(props, prop{l.Key, l.Text, l.Evidence, s.Hunk(l).String()})
	}
	if asJSON {
		var changes []string
		for _, c := range s.Changes {
			changes = append(changes, c.String())
		}
		b, _ := json.MarshalIndent(map[string]any{"changes": changes, "lessons": props, "promotable": s.Promotable()}, "", "  ")
		fmt.Println(string(b))
		return nil
	}
	for _, p := range props {
		fmt.Printf("[%s] %s\n%s\n", p.Key, p.Text, p.Diff)
	}
	if len(props) == 0 {
		fmt.Println("no lessons to propose")
	}
	return nil
}

func ask(in *bufio.Reader, q string) bool {
	fmt.Print(q + " [y/N] ")
	line, _ := in.ReadString('\n')
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "y")
}
