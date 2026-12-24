package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/character"
	"github.com/wrenlyte/mascut/internal/project"
)

func init() {
	register("character", "[list | sample | new <drawing.svg|picture.png> [--name N] [--redraw] | new --describe \"a tired robot in a hoodie\" | draw \"description\" | draw <drawing.svg|picture.png> [\"what to change\"] | build <folder> | use <name> <project> | redo <name> <mood> \"what to change\" | remove <name>] [--with AGENT]  drawn figures that speak the narration, with a mood for every feeling", cmdCharacter)
}

func findCharacter(name string) (*character.Character, error) {
	list, err := character.List()
	if err != nil {
		return nil, err
	}
	for _, c := range list {
		if c.ID == name || strings.EqualFold(c.Name, name) {
			return c, nil
		}
	}
	return nil, fmt.Errorf("there is no character %q. See `mascut character`", name)
}

func cmdCharacter(args []string) error {
	fs := flags("character")
	with := fs.String("with", "claude", "the AI that draws the moods: "+agent.IDs())
	name := fs.String("name", "", "what to call it (default: the file's name)")
	redraw := fs.Bool("redraw", false, "have a picture drawn again as shapes, so its head and arms can move")
	describe := fs.String("describe", "", "make one without a drawing: what it looks like")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	on := func(e agent.Event) {
		if e.Kind == "step" {
			fmt.Println("•", e.Text)
		}
	}
	show := func(c *character.Character, err error) error {
		if err != nil {
			return err
		}
		dir, err := character.Dir(c.ID)
		fmt.Printf("%s: look at %s\n", c.Name, filepath.Join(dir, character.Sheet))
		return err
	}
	switch {
	case len(pos) == 0 || pos[0] == "list":
		list, err := character.List()
		if len(list) == 0 && err == nil {
			fmt.Println("no characters yet: mascut character new <drawing.svg>, mascut character new --describe \"a tired robot in a hoodie\", or mascut character sample")
		}
		for _, c := range list {
			if err := show(c, nil); err != nil {
				return err
			}
		}
		return err
	case pos[0] == "sample":
		return show(character.Sample())
	case pos[0] == "new" && len(pos) == 1 && *describe != "":
		d, err := character.Sketch(ctx, *describe, "", *with, on)
		if err != nil {
			return err
		}
		if *name == "" {
			*name = d.Name
		}
		return show(character.New(ctx, d.File, *name, *with, false, on))
	case pos[0] == "draw" && (len(pos) == 2 || len(pos) == 3):
		about, old := pos[len(pos)-1], ""
		if len(pos) == 3 {
			old = pos[1]
		} else if _, err := os.Stat(about); err == nil { // only a file: draw it again
			about, old = "", about
		}
		d, err := character.Sketch(ctx, about, old, *with, on)
		if err != nil {
			return err
		}
		fmt.Printf("%s: %s\nchange it: mascut character draw %s \"what to change\"\ngive it its moods: mascut character new %s --name %q\n", d.Name, d.File, d.File, d.File, d.Name)
		return nil
	case pos[0] == "new" && len(pos) == 2:
		return show(character.New(ctx, pos[1], *name, *with, *redraw, on))
	case pos[0] == "build" && len(pos) == 2:
		return show(character.Build(ctx, pos[1], *name))
	case pos[0] == "use" && len(pos) == 3:
		c, err := findCharacter(pos[1])
		if err != nil {
			return err
		}
		pr, err := project.Open(pos[2])
		if err != nil {
			return err
		}
		pl, err := pr.Plan()
		if err != nil {
			return err
		}
		id, err := character.Use(c.ID, pr.Dir, pl)
		if err != nil {
			return err
		}
		fmt.Printf("%s is in the project: use {\"type\":\"character\",\"asset\":%q}\n", c.Name, id)
		return pr.Save(pl)
	case pos[0] == "redo" && len(pos) == 4:
		c, err := findCharacter(pos[1])
		if err != nil {
			return err
		}
		return show(character.Change(ctx, c.ID, pos[2], pos[3], *with, on))
	case pos[0] == "remove" && len(pos) == 2:
		c, err := findCharacter(pos[1])
		if err != nil {
			return err
		}
		return character.Remove(c.ID)
	}
	return errors.New("usage: mascut character [list | sample | new <file> | new --describe <what it looks like> | draw <what it looks like> | build <folder> | use <name> <project> | redo <name> <mood> <change> | remove <name>]")
}
