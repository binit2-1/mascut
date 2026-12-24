package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/audio"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/voice"
)

func init() {
	register("audio", "<in> -o <out.wav> [--clean natural|strong] [--denoise] [--tighten 0.6] [--no-deess]  clean narration to -14 LUFS", cmdAudio)
	register("voice", "[dir] [--engine local|elevenlabs|sarvam|espeak] [--voice-id ID] [--lang en|hi] [--yes] | --list | --from recording.mp4 [--line b08 [--text \"new words\"]] [--clean natural|strong|off] | --shorten-pauses | --line b08 --shout 3  narration from script.txt, or your own recording; shorter pauses; one sentence shouted", cmdVoice)
}

func cmdAudio(args []string) error {
	fs := flags("audio")
	out := fs.String("o", "", "output WAV (may be the same as the input)")
	clean := fs.String("clean", "off", "for a person's recording: natural (echo, noise, boxy sound), strong, or off")
	denoise := fs.Bool("denoise", false, "reduce steady background noise (fans, hum)")
	tighten := fs.Float64("tighten", 0, "shorten pauses longer than this many seconds, e.g. 0.6 (do it before transcribing)")
	noDeess := fs.Bool("no-deess", false, "skip the de-esser")
	target := fs.Float64("lufs", -14, "integrated loudness target")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 || *out == "" {
		return errors.New("usage: mascut audio <in> -o <out.wav>")
	}
	o := audio.Defaults()
	o.Denoise, o.Tighten, o.DeEss, o.Target = *denoise, *tighten, !*noDeess, *target
	if *clean != "off" {
		o.Clean = *clean
	}
	before, _ := run.Duration(pos[0])
	if err := audio.Process(pos[0], *out, o); err != nil {
		return err
	}
	lufs, peak, err := run.Loudness(*out)
	if err != nil {
		return err
	}
	after, _ := run.Duration(*out)
	fmt.Printf("wrote %s: %.1f LUFS, %.1f dBTP, %.2fs", *out, lufs, peak, after)
	if *tighten > 0 {
		fmt.Printf(" (was %.2fs; re-run transcribe + plan sync)", before)
	}
	fmt.Println()
	return nil
}

// voiceFlags adds the flags that choose a voice.
func voiceFlags(fs *flag.FlagSet) *voice.Choice {
	c := &voice.Choice{}
	fs.StringVar(&c.Engine, "engine", "local", "local (free, on this computer), elevenlabs or sarvam (paid, with your key), or espeak (free, robotic)")
	fs.StringVar(&c.Voice, "voice-id", "", "the service's voice id (see `mascut voice --list --engine NAME`)")
	fs.StringVar(&c.Language, "lang", "en", "language of the script: en or hi")
	return c
}

// spend asks before a paid service reads n characters.
func spend(c voice.Choice, n int, yes bool) error {
	cost := voice.Cost(c.Engine, n)
	if cost == "" || yes {
		return nil
	}
	fmt.Printf("%s will read about %d characters: %s of your credit.\nSpend it? [y/N] ", c.Engine, n, cost)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "y") {
		return errors.New("cancelled: nothing was spent")
	}
	return nil
}

func cmdVoice(args []string) error {
	fs := flags("voice")
	c := voiceFlags(fs)
	list := fs.Bool("list", false, "list the voices of --engine")
	yes := fs.Bool("yes", false, "confirm spending credit without a prompt")
	from := fs.String("from", "", "use this recording of a person (audio or video) and move the pictures with its words")
	line := fs.String("line", "", "with --from: replace only this sentence, e.g. b08")
	text := fs.String("text", "", "with --line: what the sentence says now, if the words changed")
	clean := fs.String("clean", audio.Natural, "with --from: natural, strong or off")
	pauses := fs.Bool("shorten-pauses", false, "take too long pauses out of the voice, alone or with --from; the pictures move along")
	shout := fs.Int("shout", 0, "with --line: how many copies of the voice are heard together, 2 to 4; 1 is normal")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *list {
		vs, err := voice.List(ctx, c.Engine, c.Language)
		for _, v := range vs {
			fmt.Printf("%-24s %-28s %s\n", v.ID, v.Name, v.About)
		}
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	if *shout != 0 {
		if *line == "" || *from != "" {
			return errors.New("--shout needs --line b08, and a voice that is in the video already")
		}
		if err := pipeline.Shout(pr, *line, *shout); err != nil {
			return err
		}
		fmt.Printf("%s: %d voice(s) together\nnext: mascut render (undo: mascut edit undo)\n", *line, *shout)
		return nil
	}
	if *pauses {
		if *from != "" {
			if err := ownVoice(ctx, pr, *from, *line, *text, *clean); err != nil {
				return err
			}
		}
		saved, err := pipeline.ShortenPauses(pr)
		if err != nil {
			return err
		}
		fmt.Printf("pauses: %.1f s shorter\nnext: mascut render (undo: mascut edit undo)\n", saved)
		return nil
	}
	if *from != "" {
		return ownVoice(ctx, pr, *from, *line, *text, *clean)
	}
	if *line != "" || *text != "" {
		return errors.New("--line and --text need --from <recording>")
	}
	words, err := os.ReadFile(pr.ScriptPath())
	if err != nil || strings.TrimSpace(string(words)) == "" {
		return errors.New("script.txt is empty: write the narration first")
	}
	if err := voice.Ready(*c); err != nil {
		return err
	}
	if err := spend(*c, len([]rune(string(words))), *yes); err != nil {
		return err
	}
	out := pr.Abs(pl.Audio.Narration)
	raw := out + ".voice.wav"
	defer os.Remove(raw)
	if err := voice.Say(ctx, *c, string(words), raw, 0); err != nil {
		return err
	}
	if err := audio.Process(raw, out, audio.Defaults()); err != nil {
		return err
	}
	pl.Audio.Language = c.Language // for the word times
	for i := range pl.Beats {
		pl.Beats[i].Voices = 0 // shouts were in the old voice
	}
	pl.Audio.Voice = &plan.Reader{Engine: c.Engine, Voice: c.Voice}
	if err := pr.Save(pl); err != nil {
		return err
	}
	fmt.Println("wrote", pl.Audio.Narration, "(normalised to -14 LUFS)\nnext: mascut transcribe && mascut plan sync")
	return nil
}

// ownVoice puts a person's recording into the video and says what changed.
func ownVoice(ctx context.Context, pr *project.Project, file, line, text, clean string) error {
	if clean == "off" {
		clean = ""
	}
	if line != "" {
		if err := pipeline.NewLine(ctx, pr, line, text, file, clean); err != nil {
			return err
		}
		fmt.Printf("Only %s was replaced. What comes after it moved along.\nnext: mascut render (undo: mascut edit undo)\n", line)
		return nil
	}
	if text != "" {
		return errors.New("--text needs --line")
	}
	rep, err := pipeline.NewRecording(pr, file, clean)
	if err != nil {
		return err
	}
	fmt.Printf("%s\nnext: mascut render (undo: mascut edit undo)\n", rep)
	return nil
}

// frameOf saves one moment of the exported video as a picture.
func frameOf(pr *project.Project, pl *plan.Plan, at float64, out string) error {
	videos, _ := filepath.Glob(filepath.Join(pr.RendersDir(), "*.mp4"))
	if len(videos) == 0 {
		return errors.New("no render yet: run `mascut render` first")
	}
	t := at
	if t == 0 && len(pl.Beats) > 0 {
		t = (pl.Beats[0].Start + pl.Beats[0].End) * 0.6
	}
	if out == "" {
		out = filepath.Join(pr.RendersDir(), "thumbnail.png")
	}
	if err := run.FFmpeg("-ss", fmt.Sprintf("%.3f", t), "-i", videos[0], "-frames:v", "1", out); err != nil {
		return err
	}
	fmt.Println("wrote", out)
	return nil
}
