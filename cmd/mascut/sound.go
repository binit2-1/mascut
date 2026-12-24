package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/sound"
)

func init() {
	register("sound", "list|search|add|clicks|keep|forget ...  sound effects: the library, your own files, free ones from the web", cmdSound)
	register("music", "search|add|none ...  background music that any video may use, quiet enough for a voice", cmdMusic)
}

const soundHelp = `usage:
  mascut sound list [joke|fail|surprise|reveal|good|point|typing]   the library
  mascut sound search <what for> [--web]            e.g. "wrong answer"; --web also asks free sources online
  mascut sound add <sound> [dir] --word "panic"     put it right after the voice says these words
  mascut sound add <sound> [dir] --at 12.4          or at a time in seconds
       <sound> is a name from the list, an audio file, or a result of a search
       --beat b03     with --word: only in this sentence
       --gain 0.35    loudness, 0 to 1
       --dur 0.8      play only so many seconds
       --hush 1.5     the music stops for so many seconds from there
  mascut sound clicks [dir]                         a mouse click on every click you see in a recording
  mascut sound pause [dir] --at 12.4 --hush 1.5     only stop the music for a moment
  mascut sound keep <file> --name "Vine boom" --for surprise [--words "boom meme"]   add to your own library
  mascut sound forget <name>                        remove from your own library
move, trim or delete one: mascut timeline, then mascut edit move|trim|delete b03:sound:0
how many and where: at most 4 a minute, never two at once, see references/sound-study.md`

func cmdSound(args []string) error {
	if len(args) == 0 {
		fmt.Println(soundHelp)
		return nil
	}
	sub, rest := args[0], args[1:]
	fs := flags("sound")
	at := fs.Float64("at", -1, "time in seconds")
	word := fs.String("word", "", "right after these spoken words")
	beat := fs.String("beat", "", "with --word: the sentence they are in")
	gain := fs.Float64("gain", plan.DefaultSoundGain, "loudness, 0 to 1")
	dur := fs.Float64("dur", 0, "play only so many seconds")
	hush := fs.Float64("hush", 0, "stop the music for so many seconds")
	web := fs.Bool("web", false, "also ask free sources online")
	name := fs.String("name", "", "keep: what to call it")
	use := fs.String("for", "", "keep: joke, fail, surprise, reveal, good, point or typing")
	words := fs.String("words", "", "keep: other words to find it by")
	pos, err := parse(fs, rest)
	if err != nil {
		return err
	}
	switch sub {
	case "list":
		show := sound.All()
		if len(pos) > 0 {
			show = nil
			for _, e := range sound.All() {
				if e.Use == pos[0] {
					show = append(show, e)
				}
			}
		}
		for _, u := range sound.Uses {
			first := true
			for _, e := range show {
				if e.Use != u.ID {
					continue
				}
				if first {
					fmt.Printf("%s: %s\n", u.Name, u.When)
					first = false
				}
				printSound(e)
			}
		}
	case "search":
		if len(pos) == 0 {
			return errors.New("usage: mascut sound search <what for> [--web]")
		}
		q := strings.Join(pos, " ")
		es := sound.Find(q)
		for _, e := range es[:min(8, len(es))] {
			printSound(e)
		}
		if *web {
			online(q, "sound")
		} else if len(es) == 0 {
			fmt.Println("nothing in the library: try other words, or add --web")
		}
	case "add", "pause":
		what := ""
		if sub == "add" {
			if len(pos) == 0 {
				return errors.New("usage: mascut sound add <sound> [dir] --word \"...\" or --at 12.4")
			}
			what, pos = pos[0], pos[1:]
		}
		if *at < 0 && *word == "" {
			return errors.New("say where: --word \"the words it comes after\" or --at <seconds>")
		}
		pr, err := project.Open(dirArg(pos))
		if err != nil {
			return err
		}
		if *beat != "" {
			pl, err := pr.Plan()
			if err != nil {
				return err
			}
			if *at, err = pipeline.AfterWords(pr, pl, *word, *beat, 0); err != nil {
				return err
			}
			*word = ""
		}
		s := plan.Sound{Dur: *dur, Hush: *hush}
		if *gain != plan.DefaultSoundGain && what != "" {
			s.Gain = gain
		}
		ref, pl, err := pipeline.AddSound(pr, what, s, max(*at, 0), *word)
		if err != nil {
			return err
		}
		it, _ := findItem(pl, ref)
		fmt.Printf("ok %s: %s from %.2f to %.2fs\n", ref, it.Label, it.Start, it.End)
		for _, i := range pipeline.SoundIssues(pr, pl) {
			fmt.Println(" ", i)
		}
		fmt.Println("undo: mascut edit undo")
	case "clicks":
		pr, err := project.Open(dirArg(pos))
		if err != nil {
			return err
		}
		n, err := pipeline.ClickSounds(pr)
		if err != nil {
			return err
		}
		fmt.Printf("ok %d click sounds added\nundo: mascut edit undo\n", n)
	case "keep":
		if len(pos) != 1 {
			return errors.New("usage: mascut sound keep <file> --name \"Vine boom\" --for surprise")
		}
		e, err := sound.Add(pos[0], *name, *use, strings.Fields(*words))
		if err != nil {
			return err
		}
		fmt.Printf("kept %q in your library, for every video: mascut sound add %s --word \"...\"\n", e.Name, e.ID)
	case "forget":
		if len(pos) != 1 {
			return errors.New("usage: mascut sound forget <name>")
		}
		return sound.Remove(pos[0])
	default:
		fmt.Println(soundHelp)
		return fmt.Errorf("unknown: mascut sound %s", sub)
	}
	return nil
}

func printSound(e sound.Entry) {
	own := ""
	if e.Own {
		own = "  (yours)"
	}
	fmt.Printf("  %-16s %-28s %4.1f s%s\n", e.ID, e.Name, e.Len, own)
}

// online prints what free sources have.
func online(q, kind string) {
	rs, failed := assets.SearchAudio(q, kind, 12)
	for _, r := range rs {
		fmt.Printf("  %s\n      %s, %.1f s, by %s, %s\n", r.Ref(), truncate(r.Title, 60), r.Seconds, truncate(r.Author, 30), r.License)
	}
	for _, err := range failed {
		fmt.Println("  no answer from", err)
	}
	if len(rs) == 0 {
		fmt.Println("  nothing found online")
	}
}

const musicHelp = `usage:
  mascut music search <mood or words> [--web]   moods: fun, upbeat, groovy, chill, warm, adventure, tense, sad
  mascut music add <song> [dir] [--gain 0.07]   <song> is an id from the search, or an audio file
  mascut music none [dir]                       no music
Every song in the list may be used in any video, also on a channel that earns money. It is
set about 30 dB under the voice and moves out of its way. Credits go into credits.md.`

func cmdMusic(args []string) error {
	if len(args) == 0 {
		fmt.Println(musicHelp)
		return nil
	}
	sub, rest := args[0], args[1:]
	fs := flags("music")
	gain := fs.Float64("gain", 0, "loudness, 0 to 1 (default: quiet enough for a voice)")
	web := fs.Bool("web", false, "also ask free sources online")
	pos, err := parse(fs, rest)
	if err != nil {
		return err
	}
	switch sub {
	case "search", "list":
		q := strings.Join(pos, " ")
		songs := sound.Songs(q)
		n := 12
		if q == "" {
			n = len(songs)
		}
		for _, s := range songs[:min(n, len(songs))] {
			steady := ""
			if s.Steady {
				steady = ", steady"
			}
			fmt.Printf("  %-34s %s: %s, %d bpm, %d:%02d%s\n", s.ID, s.Artist, strings.Join(s.Moods, "+"), s.BPM, int(s.Len)/60, int(s.Len)%60, steady)
		}
		if *web {
			online(q, "music")
		} else if len(songs) == 0 {
			fmt.Println("nothing in the list: try a mood (mascut music), or add --web")
		}
	case "add", "none":
		what := ""
		if sub == "add" {
			if len(pos) == 0 {
				return errors.New("usage: mascut music add <song> [dir]")
			}
			what, pos = pos[0], pos[1:]
		}
		pr, err := project.Open(dirArg(pos))
		if err != nil {
			return err
		}
		pl, g, err := pipeline.SetMusic(pr, what, *gain)
		if err != nil {
			return err
		}
		if what == "" {
			fmt.Println("ok, no music")
			return nil
		}
		a := pl.Assets[pl.Audio.Music]
		fmt.Printf("ok, music: %s (%s, %s), loudness %.2f\nundo: mascut edit undo\n", pl.Audio.Music, a.Author, a.License, g)
	default:
		fmt.Println(musicHelp)
		return fmt.Errorf("unknown: mascut music %s", sub)
	}
	return nil
}
