package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/voice"
)

func init() {
	register("create", "<audio> <dir> | --idea \"a video on Go in 30 seconds\" <dir>  [--title T] [--format landscape|vertical|portrait|square] [--engine local|elevenlabs|sarvam] [--voice-id ID] [--lang en|hi] [--with claude|codex] [--looks 2] [--source URL]... [--background black|#rrggbb|file] [--character NAME] [--yes]  a whole first draft from only a recording or an idea", cmdCreate)
}

// keyboard reads the lines typed by the person at the terminal, or is nil when
// there is none.
func keyboard() func(ctx context.Context, prompt string) (string, error) {
	if st, err := os.Stdin.Stat(); err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return nil
	}
	lines := make(chan string)
	var once sync.Once
	return func(ctx context.Context, prompt string) (string, error) {
		once.Do(func() {
			go func() {
				in := bufio.NewScanner(os.Stdin)
				for in.Scan() {
					lines <- in.Text()
				}
				close(lines)
			}()
		})
		fmt.Print(prompt)
		select {
		case s, open := <-lines:
			if !open {
				return "", errors.New("the terminal was closed")
			}
			return s, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

// questions puts the draft's questions and approvals to the person.
func questions(o *draft.Options, approve bool) {
	read := keyboard()
	if read == nil {
		return
	}
	o.Ask = func(ctx context.Context, q string) (string, error) {
		s, err := read(ctx, fmt.Sprintf("\n%s\n(link, or Enter to skip) > ", q))
		if err != nil {
			fmt.Println("\nno answer, going on without it")
		}
		return s, err
	}
	if !approve {
		return
	}
	o.Review = func(ctx context.Context, r draft.Review) (draft.Decision, error) {
		if r.Note != "" {
			fmt.Println("\n" + r.Note)
		}
		if r.Stage == "shots" {
			fmt.Printf("\nThe plan: %s.\nEvery shot is in %s\n", r.Shots, filepath.Join(o.Dir, "storyboard.md"))
			change, err := read(ctx, "Enter to make it, or say what to change > ")
			return draft.Decision{Change: change}, err
		}
		file := filepath.Join(o.Dir, "script.txt")
		cost := ""
		if r.Cost != "" {
			cost = " Reading it aloud costs " + r.Cost + "."
		}
		fmt.Printf("\n%d words.%s You can also edit %s first.\n", r.Words, cost, file)
		change, err := read(ctx, "Enter to use this script, or say what to change > ")
		text, _ := os.ReadFile(file)
		return draft.Decision{Script: string(text), Change: change}, err
	}
}

func cmdCreate(args []string) error {
	fs := flags("create")
	title := fs.String("title", "", "video title (default: chosen for you)")
	format := fs.String("format", "landscape", "landscape 16:9, vertical 9:16, portrait 4:5 or square 1:1")
	with := fs.String("with", "claude", "the AI that plans it: claude or codex, as installed and signed in here")
	looks := fs.Int("looks", 2, "how often it looks at the finished frames and improves them")
	resume := fs.Bool("resume", false, "carry on with a draft that was stopped: mascut create --resume <folder>")
	back := fs.String("background", "", "behind everything: black, white, #rrggbb, or a picture or video file (default: a faint grid)")
	dim := fs.Float64("dim", 0, "how much darker a background picture is, 0 to 0.9")
	figure := fs.String("character", "", "the saved character that tells the story: see mascut character")
	idea := fs.String("idea", "", "what the video is about; Mascut writes the script and reads it aloud")
	var sources []string
	fs.Func("source", "link to an article the video must be built on (may be given more than once)", func(s string) error {
		sources = append(sources, s)
		return nil
	})
	c := voiceFlags(fs)
	yes := fs.Bool("yes", false, "do not stop: no approval of the script and the plan, and no question before spending voice credit")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if (*resume || *idea != "") && len(pos) == 1 {
		pos = []string{"", pos[0]}
	}
	if len(pos) != 2 {
		return errors.New("usage: mascut create <audio> <new project folder>")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	from := draft.FromAudio
	if *idea != "" && !*resume {
		from = draft.FromIdea
		if err := voice.Ready(*c); err != nil {
			return err
		}
		if err := spend(*c, draft.IdeaLetters(*idea, c.Language), *yes); err != nil {
			return err
		}
	}
	bg, bgFile := plan.Background{Dim: *dim}, ""
	if _, err := os.Stat(*back); *back != "" && err == nil {
		bgFile = *back
	} else {
		bg.Color = *back
	}
	if *figure != "" {
		c, err := findCharacter(*figure)
		if err != nil {
			return err
		}
		*figure = c.ID
	}
	o := draft.Options{Character: *figure, Background: bg, BackgroundFile: bgFile, Idea: *idea, Voice: *c, Language: c.Language, Audio: pos[0], Dir: pos[1], Title: *title, Format: *format, Engine: *with, Looks: *looks, Resume: *resume, Sources: sources,
		On: func(e agent.Event) {
			switch e.Kind {
			case "step":
				fmt.Println("•", e.Text)
			case "search":
				fmt.Println("  searched:", e.Text)
			case "script":
				fmt.Printf("\n%s\n\n", e.Text)
			}
		}}
	questions(&o, !*yes)
	r, err := from(ctx, o)
	if err != nil {
		return err
	}
	fmt.Printf("\n%s\n%s\n%d shots, a cut every %.1fs, a change every %.1fs\n", r.Title, r.Dir, r.Pace.Shots, r.Pace.Cut, r.Pace.Change)
	for _, i := range r.Issues {
		fmt.Println(i)
	}
	fmt.Printf("next: open it in the Mascut app, or `mascut render %s`\n", r.Dir)
	return nil
}
