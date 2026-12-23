package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/capture"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
)

func init() {
	register("capture", `web <url> | project <folder> [--run "npm run dev"] [--open URL] | app "<command>" | screen [--window T]  [--do "click \"Sign in\"; wait 1"]... [--shot] [--seconds N] [--phone] [--name N] [--dir PROJECT | -o FILE]  film a website, your own project, a program or the screen for a video`, cmdCapture)
}

func cmdCapture(args []string) error {
	fs := flags("capture")
	var do []string
	fs.Func("do", "what happens while it is filmed: "+capture.Help, func(s string) error { do = append(do, s); return nil })
	shot := fs.Bool("shot", false, "a picture instead of a clip")
	seconds := fs.Float64("seconds", 0, "app, screen: how long to film, at most 40")
	phone := fs.Bool("phone", false, "upright, as on a phone (the default for upright videos)")
	dark := fs.Bool("dark", false, "web, project: ask the page for its dark design")
	mine := fs.Bool("mine", false, "web: this is your own website")
	start := fs.String("run", "", "project: how it is started")
	at := fs.String("open", "", "project: the address to open")
	window := fs.String("window", "", "screen: part of a window's title")
	name := fs.String("name", "", "what to call it (default: the title of the page)")
	dir := fs.String("dir", "", "the video project it goes into (default: this folder, if it is one)")
	out := fs.String("o", "", "write the file here instead of into a project")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 || pos[0] != "screen" && len(pos) != 2 {
		return errors.New("usage: mascut capture web <url> | project <folder> | app \"<command>\" | screen   (see mascut capture -h)")
	}
	steps, err := capture.Parse(do...)
	if err != nil {
		return err
	}
	var pr *project.Project
	size := plan.FormatSpec{Width: 1920, Height: 1080}
	if *out == "" {
		where := *dir
		if where == "" {
			where = "."
		}
		var pl *plan.Plan
		if pr, pl, err = open(where); err != nil {
			return fmt.Errorf("say where it goes: --dir <video project> or -o <file> (%w)", err)
		}
		if size, err = plan.LookupFormat(pl.Format); err != nil {
			return err
		}
	}
	if *phone {
		size.Width, size.Height = 1080, 1920
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	work, err := os.MkdirTemp("", "mascut-capture-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	say := func(s string) { fmt.Println("•", s) }
	web := capture.Web{Width: size.Width, Height: size.Height, Steps: steps, Still: *shot, Dark: *dark, On: say}
	var film *capture.Film
	page := ""
	switch pos[0] {
	case "web":
		web.URL, web.Local = pos[1], capture.OnThisComputer(pos[1])
		if film, err = web.Film(ctx, work); err == nil && !*mine && !web.Local {
			page = web.URL
			if !strings.Contains(page, "://") {
				page = "https://" + page
			}
		}
	case "project":
		folder, e := filepath.Abs(pos[1])
		if e != nil {
			return e
		}
		url, end, e := capture.Project{Dir: folder, Run: *start, Open: *at, On: say}.Start(ctx)
		if e != nil {
			return e
		}
		defer end()
		web.URL, web.Local = url, true
		film, err = web.Film(ctx, work)
	case "app":
		film, err = capture.Program{Run: pos[1], Width: size.Width, Height: size.Height, Steps: steps, Seconds: *seconds, Still: *shot, On: say}.Film(ctx, work)
	case "screen":
		if len(steps) > 0 {
			return errors.New("--do does not work on your own screen: do it yourself while it is filmed")
		}
		if !capture.Asks() {
			say("Capturing your screen. Everything on it will be in the picture")
		}
		film, err = capture.Screen{Window: *window, Seconds: *seconds, Still: *shot, On: say}.Film(ctx, work)
	default:
		return fmt.Errorf("unknown: mascut capture %s", pos[0])
	}
	if err != nil {
		return err
	}
	title := *name
	if title == "" {
		title = film.Title
	}
	if pr == nil {
		if *name == "" {
			title = strings.TrimSuffix(filepath.Base(*out), filepath.Ext(*out))
		}
		files, err := film.Keep(filepath.Dir(*out), title)
		for _, f := range files {
			fmt.Println("ok", f)
		}
		return err
	}
	var added media.List
	if err := pr.WithPlanLock(func() error {
		pl, err := pr.Plan()
		if err != nil {
			return err
		}
		if added, err = film.Add(pr.Dir, pl, title, page); err != nil {
			return err
		}
		return pr.Save(pl)
	}); err != nil {
		return err
	}
	for _, f := range added {
		fmt.Printf("ok %s  (%s, %s)\n", f.ID, f.Name, map[bool]string{true: fmt.Sprintf("%.1f s", f.Duration), false: "picture"}[f.Kind == "video"])
	}
	fmt.Println("next: look at it (mascut frame shows a moment of the video) and say what it shows: mascut media note <file> --shows \"...\"")
	return nil
}
