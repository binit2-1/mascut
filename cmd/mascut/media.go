package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/media"
)

func init() {
	register("media", "list [dir] [--json] | add <files or folders>... [--dir D] | look [dir] [--with ENGINE] | note <file> [--shows T] [--use T] [--must] [--private] [--dir D]  your own pictures and clips: what each shows and when to use it", cmdMedia)
}

func cmdMedia(args []string) error {
	fs := flags("media")
	dir := fs.String("dir", ".", "the video project")
	asJSON := fs.Bool("json", false, "list: everything known, as JSON")
	with := fs.String("with", "claude", "look: the AI that looks at the files: "+agent.IDs())
	shows := fs.String("shows", "", "note: what it shows, in your words")
	use := fs.String("use", "", "add, note: when it should be seen (\"when I talk about the budget\")")
	must := fs.Bool("must", false, "add, note: the video has to show it (--must=false: not any more)")
	private := fs.Bool("private", false, "add, note: no AI may see it (--private=false: it may)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 {
		pos = []string{"list"}
	}
	sub, pos := pos[0], pos[1:]
	if (sub == "list" || sub == "look") && len(pos) == 1 {
		*dir = pos[0]
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	mark := func(f *media.File) {
		if set["use"] {
			f.Use = *use
			f.Must = f.Must || *use != ""
		}
		if set["must"] {
			f.Must = *must
		}
		if set["private"] {
			f.Hidden = *private
		}
	}
	pr, pl, err := open(*dir)
	if err != nil {
		return err
	}
	switch sub {
	case "list":
		l, err := media.Load(pr.Dir)
		if err != nil {
			return err
		}
		if *asJSON {
			data, _ := json.MarshalIndent(l, "", "  ")
			fmt.Println(string(data))
			return nil
		}
		if len(l) == 0 {
			fmt.Println("no files of your own yet: mascut media add <files or folders>")
			return nil
		}
		fmt.Print(l.Text())
	case "add":
		if len(pos) == 0 {
			return errors.New("usage: mascut media add <files or folders>... [--dir project]")
		}
		// Agents add several at once: one after the other, on the newest plan.
		if err := pr.WithPlanLock(func() error {
			if pl, err = pr.Plan(); err != nil {
				return err
			}
			added, skipped, err := media.Add(pr.Dir, pl, pos, media.Options{Own: true, Hidden: *private})
			if err != nil {
				return err
			}
			for _, s := range skipped {
				fmt.Println("left out", s)
			}
			if len(added) == 0 {
				return errors.New("nothing was added")
			}
			l, err := media.Load(pr.Dir)
			if err != nil {
				return err
			}
			for _, a := range added {
				f := l.Find(a.ID)
				mark(f)
				fmt.Printf("ok %s  (%s)\n", f.ID, f.Name)
			}
			if err := l.Save(pr.Dir); err != nil {
				return err
			}
			return pr.Save(pl)
		}); err != nil {
			return err
		}
		fmt.Println("next: look at them yourself and write mascut media note <file> --shows \"...\", or let an AI do it: mascut media look")
	case "look":
		l, err := media.Load(pr.Dir)
		if err != nil {
			return err
		}
		if len(l.Unseen()) > 0 {
			fmt.Println("•", draft.Private(*with).Text)
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		if err := media.Look(ctx, *with, pr.Dir, pl, func(e agent.Event) {
			if e.Kind == "step" {
				fmt.Println("•", e.Text)
			}
		}); err != nil {
			return err
		}
		l, err = media.Load(pr.Dir)
		fmt.Print(l.Text())
		return err
	case "note":
		if len(pos) != 1 {
			return errors.New("usage: mascut media note <file> --shows \"...\" --use \"when ...\"")
		}
		l, err := media.Load(pr.Dir)
		if err != nil {
			return err
		}
		f := l.Find(pos[0])
		if f == nil {
			return fmt.Errorf("%q is not one of your files: see mascut media list", pos[0])
		}
		mark(f)
		if set["shows"] {
			f.Describe(*shows)
		}
		if err := l.Save(pr.Dir); err != nil {
			return err
		}
		fmt.Print(media.List{f}.Text())
	default:
		return fmt.Errorf("unknown: mascut media %s", sub)
	}
	return nil
}
