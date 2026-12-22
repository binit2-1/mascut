package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/voice"
)

func init() {
	register("create", "<audio> <dir> | --idea \"a video on Go in 30 seconds\" <dir>  [--title T] [--format landscape|vertical|portrait|square] [--engine local|elevenlabs|sarvam] [--voice-id ID] [--lang en|hi] [--with claude|codex] [--looks 2] [--source URL]... [--background black|#rrggbb|file]  a whole first draft from only a recording or an idea", cmdCreate)
}

// asker puts the draft's questions to the person at the keyboard, or is nil
// when there is none.
func asker() func(context.Context, string) (string, error) {
	if st, err := os.Stdin.Stat(); err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return nil
	}
	lines := make(chan string)
	var once sync.Once
	return func(ctx context.Context, q string) (string, error) {
		once.Do(func() {
			go func() {
				in := bufio.NewScanner(os.Stdin)
				for in.Scan() {
					lines <- in.Text()
				}
				close(lines)
			}()
		})
		fmt.Printf("\n%s\n(link, or Enter to skip) > ", q)
		select {
		case s := <-lines:
			return s, nil
		case <-ctx.Done():
			fmt.Println("\nno answer, going on without it")
			return "", ctx.Err()
		}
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
	idea := fs.String("idea", "", "what the video is about; Mascut writes the script and reads it aloud")
	var sources []string
	fs.Func("source", "link to an article the video must be built on (may be given more than once)", func(s string) error {
		sources = append(sources, s)
		return nil
	})
	c := voiceFlags(fs)
	yes := fs.Bool("yes", false, "confirm spending voice credit without a prompt")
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
	r, err := from(ctx, draft.Options{Background: bg, BackgroundFile: bgFile, Idea: *idea, Voice: *c, Language: c.Language, Audio: pos[0], Dir: pos[1], Title: *title, Format: *format, Engine: *with, Looks: *looks, Resume: *resume, Sources: sources, Ask: asker(),
		On: func(e agent.Event) {
			switch e.Kind {
			case "step":
				fmt.Println("•", e.Text)
			case "search":
				fmt.Println("  searched:", e.Text)
			case "script":
				fmt.Printf("\n%s\n\n", e.Text)
			}
		}})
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
