package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/publish"
)

func init() {
	register("publish-kit", "[dir] [--with AGENT] [--change \"...\"] [--refresh] [--json]  what goes next to the video: 3 titles, description with chapters and credits, tags, subtitles. Posts nothing", cmdPublishKit)
	register("thumbnail", "[dir] [--words \"NO MORE PIZZA\"] [--picture FILE|ASSET] [--character NAME|none] [--with AGENT] [--change \"...\"] [--refresh] [--json] | [dir] --at 1.5 [-o FILE]  three thumbnails, each a small project that can be edited; or one frame of the exported video", cmdThumbnail)
}

func say(e agent.Event) {
	if e.Kind == "step" {
		fmt.Fprintln(os.Stderr, "•", e.Text)
	}
}

func cmdPublishKit(args []string) error {
	fs := flags("publish-kit")
	with := fs.String("with", "claude", "the AI that writes it: "+agent.IDs())
	change := fs.String("change", "", "what should be different from the last kit")
	refresh := fs.Bool("refresh", false, "no AI: write the files again from publish/kit.json, after changing it or the video")
	asJSON := fs.Bool("json", false, "print the kit as JSON")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var k publish.Kit
	if *refresh {
		if k, err = publish.Load(pr); err != nil {
			return fmt.Errorf("there is no kit yet: leave out --refresh to have one written")
		}
	} else if k, err = publish.Make(ctx, pr, pl, agent.Resolve(*with), *change, say); err != nil {
		return err
	}
	r, err := publish.Write(pr, pl, k)
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(r)
	}
	fmt.Printf("Titles\n  %s\n\nDescription\n%s\n\nTags\n  %s\n", strings.Join(r.Titles, "\n  "), r.Full, strings.Join(r.Tags, ", "))
	for _, n := range r.Notes {
		fmt.Println("\nnote:", n)
	}
	fmt.Printf("\nfiles: %s\n", r.Dir)
	return nil
}

func cmdThumbnail(args []string) error {
	fs := flags("thumbnail")
	var o publish.ThumbOptions
	with := fs.String("with", "claude", "the AI that thinks of them: "+agent.IDs())
	fs.StringVar(&o.Words, "words", "", "your own 2 to 4 words; then no AI is used")
	fs.StringVar(&o.Picture, "picture", "", "a file of yours, or the id of a picture in the video")
	fs.StringVar(&o.Character, "character", "", "a saved character, or none (default: the one in the video)")
	fs.StringVar(&o.Change, "change", "", "what should be different from the last ones")
	refresh := fs.Bool("refresh", false, "no AI: draw the pictures again after editing one of the small projects")
	asJSON := fs.Bool("json", false, "print them as JSON")
	at := fs.Float64("at", 0, "instead: this second of the exported video, as it is")
	frame := fs.String("o", "", "with --at: the picture to write (default renders/thumbnail.png)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	if *at > 0 || *frame != "" {
		return frameOf(pr, pl, *at, *frame)
	}
	if o.Engine = agent.Resolve(*with); o.Picture != "" && pl.Assets[o.Picture].File == "" {
		if o.Picture, err = filepath.Abs(o.Picture); err != nil {
			return err
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var made []publish.Thumb
	if *refresh {
		made, err = publish.Made(ctx, pr)
	} else {
		made, err = publish.Thumbnails(ctx, pr, pl, o, say)
	}
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(os.Stdout).Encode(made)
	}
	for _, t := range made {
		fmt.Printf("%s  %q  edit: mascut edit %s ..., then mascut thumbnail %s --refresh\n", t.Picture, t.Words, t.Dir, pr.Dir)
	}
	return nil
}
