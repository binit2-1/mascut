package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/voice"
)

func init() {
	register("extend", "<dir> \"what comes next, in 30 seconds\" | <dir> --audio part.mp3 | <dir> --script part.txt | <dir> --resume  [--after b05|start] [--seconds N] [--with AGENT] [--looks 2] [--source URL]... [--media FILE|FOLDER]... [--use \"file=when\"]... [--engine E --voice-id ID] [--sounds] [--plan-only] [--yes]  add a part to a finished video: script, same voice and pictures; the rest stays as it is", cmdExtend)
}

func cmdExtend(args []string) error {
	fs := flags("extend")
	after := fs.String("after", "", "the sentence the part goes after, such as b05, or start (default: at the end)")
	seconds := fs.Float64("seconds", 0, "how long the new part is (default: from the text, or 30)")
	audio := fs.String("audio", "", "your own recording of the new part")
	words := fs.String("script", "", "a text file with the finished words of the new part")
	with := fs.String("with", "claude", "the AI that plans it, as installed and signed in here: "+agent.IDs())
	looks := fs.Int("looks", 2, "how often it looks at the finished frames and improves them")
	resume := fs.Bool("resume", false, "carry on with a part that was stopped")
	sounds := fs.Bool("sounds", false, "add a few sound effects to the part")
	planOnly := fs.Bool("plan-only", false, "stop when the plan of shots is ready; --resume makes it")
	change := fs.String("change", "", "with --resume: change the plan first, in plain words, and stop again")
	private := fs.Bool("private", false, "with --media: no AI may see these files")
	engine := fs.String("engine", "", "another voice for this part: local, elevenlabs, sarvam or espeak (default: the voice of the video)")
	voiceID := fs.String("voice-id", "", "with --engine: the service's voice id")
	yes := fs.Bool("yes", false, "do not stop for approval, and no question before spending voice credit")
	var sources, mine []string
	fs.Func("source", "link to an article the part must be built on (may be given more than once)", func(s string) error {
		sources = append(sources, s)
		return nil
	})
	fs.Func("media", "your own picture, clip or folder of them for this part (may be given more than once)", func(s string) error {
		mine = append(mine, s)
		return nil
	})
	uses := map[string]string{}
	fs.Func("use", "when one of them must be seen: \"file name=when\"", func(s string) error {
		name, when, ok := strings.Cut(s, "=")
		if !ok || strings.TrimSpace(when) == "" {
			return errors.New(`write it as "file name=when to show it"`)
		}
		uses[strings.TrimSpace(name)] = strings.TrimSpace(when)
		return nil
	})
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) < 1 || len(pos) > 2 || !*resume && len(pos) == 1 && *audio == "" && *words == "" {
		return errors.New(`usage: mascut extend <project folder> "what the new part is about"`)
	}
	if *change != "" && !*resume {
		return errors.New("--change goes with --resume")
	}
	o := draft.Options{Dir: pos[0], Audio: *audio, Seconds: *seconds, Engine: *with, Looks: *looks, Sounds: *sounds, Sources: sources,
		Voice: voice.Choice{Engine: *engine, Voice: *voiceID}, On: printing}
	if len(pos) == 2 {
		o.Idea = pos[1]
	}
	if *words != "" {
		data, err := os.ReadFile(*words)
		if err != nil {
			return err
		}
		if o.Script = strings.TrimSpace(string(data)); o.Script == "" {
			return errors.New("the script is empty")
		}
	}
	if o.Mine, err = given(mine, uses, *private); err != nil {
		return err
	}
	if len(o.Mine) > 0 && !*private {
		o.On(draft.Private(*with))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *resume {
		if u := draft.UnfinishedOf(o.Dir); u == nil || !u.Extend {
			return errors.New("there is no stopped part to carry on with")
		}
		o.Engine = chosen(fs, "with", *with)
	} else if *audio == "" {
		pr, err := project.Open(o.Dir)
		if err != nil {
			return err
		}
		pl, err := pr.Plan()
		if err != nil {
			return err
		}
		reader, err := draft.PartVoice(pl, o.Voice)
		if err != nil {
			return fmt.Errorf("%w: --audio FILE, or --engine local", err)
		}
		if err := spend(reader, draft.PartLetters(o, pl), *yes); err != nil {
			return err
		}
	}
	questions(&o, !*yes)
	if *planOnly || *change != "" {
		o.Review = planning(*change)
	}
	var r *draft.Result
	if *resume {
		r, err = draft.Resume(ctx, o)
	} else {
		r, err = draft.Extend(ctx, o, *after)
	}
	return ended(r, err, o.Dir, "extend")
}

// chosen is a flag's value only when the person gave it.
func chosen(fs *flag.FlagSet, name, value string) string {
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	if !set {
		return ""
	}
	return value
}

func printing(e agent.Event) {
	switch e.Kind {
	case "step":
		fmt.Println("•", e.Text)
	case "search":
		fmt.Println("  searched:", e.Text)
	case "script":
		fmt.Printf("\n%s\n\n", e.Text)
	}
}

// ended says how a draft or a new part ended.
func ended(r *draft.Result, err error, dir, command string) error {
	if errors.Is(err, errPlanned) {
		fmt.Printf("\nThe plan is ready and nothing was downloaded yet. Read %s\nchange it: mascut %s %s --resume --change \"...\"\nmake it:   mascut %[2]s %[3]s --resume --yes\n", planned, command, dir)
		return nil
	}
	if err != nil {
		if draft.UnfinishedOf(dir) != nil {
			return fmt.Errorf("%w\nWhat was done is kept. Carry on with: mascut %s %s --resume", err, command, dir)
		}
		return err
	}
	fmt.Printf("\n%s\n%s\n%d shots, a cut every %.1fs, a change every %.1fs\n", r.Title, r.Dir, r.Pace.Shots, r.Pace.Cut, r.Pace.Change)
	for _, i := range r.Issues {
		fmt.Println(i)
	}
	fmt.Printf("next: open it in the Mascut app, `mascut render %s`, or make it longer: mascut extend %[1]s \"what comes next\"\n", r.Dir)
	return nil
}
