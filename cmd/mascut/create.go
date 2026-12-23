package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/voice"
)

func init() {
	register("create", "<audio> <dir> | --idea \"a video on Go in 30 seconds\" <dir> | --script text.txt <dir>  [--title T] [--format landscape|vertical|portrait|square] [--engine local|elevenlabs|sarvam] [--voice-id ID] [--lang en|hi] [--with claude|codex] [--looks 2] [--source URL]... [--background black|#rrggbb|file] [--character NAME] [--media FILE|FOLDER]... [--use \"file=when\"]... [--own-media] [--sounds] [--music fun|song.mp3] [--plan-only] [--yes]  a whole first draft from only a recording or an idea", cmdCreate)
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
			if r.Moods != "" {
				fmt.Print("\nThe character's moods and their words:\n", strings.ReplaceAll(r.Moods, "**", ""))
			}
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

var errPlanned = errors.New("the plan is ready")

// planning stops at the plan of shots, after one change if there is one.
func planning(change string) func(context.Context, draft.Review) (draft.Decision, error) {
	return func(_ context.Context, r draft.Review) (draft.Decision, error) {
		switch {
		case r.Stage != "shots":
			return draft.Decision{}, nil
		case r.Note != "":
			fmt.Println(r.Note)
		case change != "":
			d := draft.Decision{Change: change}
			change = ""
			return d, nil
		}
		return draft.Decision{}, errPlanned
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
	words := fs.String("script", "", "a text file with your finished script; Mascut reads it aloud as it is")
	own := fs.Bool("own-media", false, "nothing from the internet: no memes, GIFs, photos, logos or clips, only text, code, diagrams, your character and your --media")
	sounds := fs.Bool("sounds", false, "add a few sound effects at the strongest jokes and reveals")
	music := fs.String("music", "", "quiet background music: a mood (fun, upbeat, groovy, chill, warm, adventure, tense, sad) or an audio file")
	planOnly := fs.Bool("plan-only", false, "stop when the plan of shots is ready: read storyboard.md, then --resume to make it")
	change := fs.String("change", "", "with --resume: change the plan first, in plain words, and stop again")
	var sources []string
	fs.Func("source", "link to an article the video must be built on (may be given more than once)", func(s string) error {
		sources = append(sources, s)
		return nil
	})
	var mine []string
	fs.Func("media", "your own picture, clip or folder of them to use in the video (may be given more than once)", func(s string) error {
		mine = append(mine, s)
		return nil
	})
	uses := map[string]string{}
	fs.Func("use", "when one of them must be seen: --use \"login.png=when I talk about signing in\"", func(s string) error {
		name, when, ok := strings.Cut(s, "=")
		if !ok || strings.TrimSpace(when) == "" {
			return errors.New(`write it as "file name=when to show it"`)
		}
		uses[strings.TrimSpace(name)] = strings.TrimSpace(when)
		return nil
	})
	private := fs.Bool("private", false, "with --media: no AI may see these files; they are placed by --use and their names")
	c := voiceFlags(fs)
	yes := fs.Bool("yes", false, "do not stop: no approval of the script and the plan, and no question before spending voice credit")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	text := ""
	if *words != "" {
		data, err := os.ReadFile(*words)
		if err != nil {
			return err
		}
		if text = strings.TrimSpace(string(data)); text == "" {
			return errors.New("the script is empty")
		}
	}
	if *change != "" && !*resume {
		return errors.New("--change goes with --resume <folder>")
	}
	if (*resume || *idea != "" || text != "") && len(pos) == 1 {
		pos = []string{"", pos[0]}
	}
	if len(pos) != 2 {
		return errors.New("usage: mascut create <audio> <new project folder>")
	}
	if *own && len(sources) > 0 {
		return errors.New("--source shows a page from the internet, so it does not go with --own-media")
	}
	files, err := given(mine, uses, *private)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	from := draft.FromAudio
	if (*idea != "" || text != "") && !*resume {
		from = draft.FromIdea
		if err := voice.Ready(*c); err != nil {
			return err
		}
		letters := len([]rune(text))
		if text == "" {
			letters = draft.IdeaLetters(*idea, c.Language)
		}
		if err := spend(*c, letters, *yes); err != nil {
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
	o := draft.Options{Character: *figure, Background: bg, BackgroundFile: bgFile, Idea: *idea, Script: text, Voice: *c, Language: c.Language, Audio: pos[0], Dir: pos[1], Title: *title, Format: *format, Engine: *with, Looks: *looks, Resume: *resume, OwnOnly: *own, Sounds: *sounds, Music: *music, Sources: sources, Mine: files,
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
	if len(files) > 0 && !*private {
		o.On(draft.Private(*with))
	}
	questions(&o, !*yes)
	if *planOnly || *change != "" {
		o.Review = planning(*change)
	}
	r, err := from(ctx, o)
	if errors.Is(err, errPlanned) {
		fmt.Printf("\nThe plan is ready and nothing was downloaded yet. Read %s\nchange it: mascut create --resume %s --change \"...\"\nmake it:   mascut create --resume %[2]s --yes\n",
			filepath.Join(o.Dir, "storyboard.md"), o.Dir)
		return nil
	}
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

// given turns --media and --use into the files of the video.
func given(paths []string, uses map[string]string, private bool) ([]draft.Mine, error) {
	files, skipped := media.Expand(paths)
	for _, s := range skipped {
		fmt.Println("left out", s)
	}
	if len(paths) > 0 && len(files) == 0 {
		return nil, errors.New("--media: there is no picture or video in what you gave")
	}
	var out []draft.Mine
	for _, f := range files {
		m := draft.Mine{Path: f, Hidden: private}
		for name, when := range uses {
			if strings.EqualFold(filepath.Base(name), filepath.Base(f)) {
				m.Use, m.Must = when, true
				delete(uses, name)
			}
		}
		out = append(out, m)
	}
	for name := range uses {
		return nil, fmt.Errorf("--use: %q is not among the --media files", name)
	}
	return out, nil
}
