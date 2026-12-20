package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/skill"
	"github.com/wrenlyte/mascut/internal/validate"
)

func init() {
	register("skill", "install [workspace] [--upgrade]  write the mascut-video skill pack, CLAUDE.md and AGENTS.md", cmdSkill)
	register("golden", "[workspace]  validate + compile every approved example plan (regression check)", cmdGolden)
}

func cmdSkill(args []string) error {
	if len(args) == 0 || args[0] != "install" {
		return errors.New("usage: mascut skill install [workspace] [--upgrade]")
	}
	fs := flags("skill")
	upgrade := fs.Bool("upgrade", false, "refresh Mascut-owned references (style guide, schema); never touches SKILL.md, lessons or examples")
	pos, err := parse(fs, args[1:])
	if err != nil {
		return err
	}
	ws := dirArg(pos)
	r, err := skill.Install(ws, *upgrade)
	if err != nil {
		return err
	}
	if len(r.Written) > 0 {
		fmt.Println("wrote:", strings.Join(r.Written, ", "))
	}
	if len(r.Kept) > 0 {
		fmt.Println("kept (already there):", strings.Join(r.Kept, ", "))
	}
	if r.Committed {
		fmt.Println("committed to git in", ws)
	}
	fmt.Println("skill pack:", ws+"/"+skill.Rel)
	return nil
}

func cmdGolden(args []string) error {
	fs := flags("golden")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	dir, err := skill.Dir(dirArg(pos))
	if err != nil {
		return err
	}
	res, err := pipeline.Golden(dir)
	if err != nil {
		return err
	}
	failed := 0
	for _, r := range res {
		switch {
		case r.Err != nil:
			failed++
			fmt.Printf("FAIL %s: %v\n", r.Name, r.Err)
		case validate.HasErrors(r.Issues):
			failed++
			fmt.Printf("FAIL %s\n", r.Name)
		default:
			fmt.Printf("ok   %s (%s)\n", r.Name, plural(len(r.Issues), "warning"))
		}
		for _, i := range r.Issues {
			fmt.Println("     ", i)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d examples failed", failed, len(res))
	}
	return nil
}
