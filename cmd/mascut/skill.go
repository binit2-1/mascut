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
	register("skill", "install [workspace] [--upgrade] | --global  write the mascut-video skill pack, CLAUDE.md and AGENTS.md", cmdSkill)
	register("golden", "[workspace]  validate + compile every approved example plan (regression check)", cmdGolden)
}

func cmdSkill(args []string) error {
	if len(args) == 0 || args[0] != "install" {
		return errors.New("usage: mascut skill install [workspace] [--upgrade], or mascut skill install --global")
	}
	fs := flags("skill")
	upgrade := fs.Bool("upgrade", false, "refresh Mascut-owned references (style guide, schema) and SKILL.md unless it was changed; never touches lessons or examples")
	global := fs.Bool("global", false, "for every folder: into ~/.claude/skills, and ~/.agents/skills for Codex, Antigravity and others")
	pos, err := parse(fs, args[1:])
	if err != nil {
		return err
	}
	if *global {
		dirs, r, err := skill.Global()
		for _, d := range dirs {
			fmt.Println("skill pack:", d)
		}
		if r.Changed {
			fmt.Println("SKILL.md was changed there, so it was kept: compare it with the new one, or delete it and run this again")
		}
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
	if r.Changed {
		fmt.Println("SKILL.md was changed here, so it was not refreshed: compare it with the new one, or delete it and run this again")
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
