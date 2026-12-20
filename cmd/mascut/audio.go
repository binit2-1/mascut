package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/audio"
	"github.com/wrenlyte/mascut/internal/run"
)

func init() {
	register("audio", "<in> -o <out.wav> [--denoise] [--tighten 0.6] [--no-deess]  clean narration to -14 LUFS", cmdAudio)
	register("voice", "[dir] [--engine espeak|elevenlabs] [--voice-id ID] [--yes]  narration from script.txt", cmdVoice)
	register("thumbnail", "[dir] [--at 1.5] [-o thumb.png]  export a frame of the render as a thumbnail", cmdThumbnail)
}

func cmdAudio(args []string) error {
	fs := flags("audio")
	out := fs.String("o", "", "output WAV (may be the same as the input)")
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

func cmdVoice(args []string) error {
	fs := flags("voice")
	engine := fs.String("engine", "espeak", "espeak (free, local, robotic) or elevenlabs (paid)")
	voiceID := fs.String("voice-id", "", "ElevenLabs voice id (or ELEVENLABS_VOICE_ID)")
	yes := fs.Bool("yes", false, "confirm spending ElevenLabs credits without a prompt")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	text, err := os.ReadFile(pr.ScriptPath())
	if err != nil || strings.TrimSpace(string(text)) == "" {
		return errors.New("script.txt is empty: write the narration first")
	}
	out := pr.Abs(pl.Audio.Narration)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	switch *engine {
	case "espeak":
		err = audio.Espeak(string(text), out)
	case "elevenlabs":
		n := len([]rune(string(text)))
		fmt.Printf("ElevenLabs will use about %d characters of your credits.\n", n)
		if !*yes {
			fmt.Print("Spend them? [y/N] ")
			line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "y") {
				return errors.New("cancelled: no credits spent")
			}
		}
		err = audio.ElevenLabs{VoiceID: *voiceID}.Render(string(text), out)
	default:
		return fmt.Errorf("unknown engine %q", *engine)
	}
	if err != nil {
		return err
	}
	if err := audio.Process(out, out, audio.Defaults()); err != nil {
		return err
	}
	fmt.Println("wrote", pl.Audio.Narration, "(normalised to -14 LUFS)\nnext: mascut transcribe && mascut plan sync")
	return nil
}

func cmdThumbnail(args []string) error {
	fs := flags("thumbnail")
	at := fs.Float64("at", 0, "time in seconds (default: middle of the first beat)")
	out := fs.String("o", "", "output PNG (default renders/thumbnail.png)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	videos, _ := filepath.Glob(filepath.Join(pr.RendersDir(), "*.mp4"))
	if len(videos) == 0 {
		return errors.New("no render yet: run `mascut render` first")
	}
	t := *at
	if t == 0 && len(pl.Beats) > 0 {
		t = (pl.Beats[0].Start + pl.Beats[0].End) * 0.6
	}
	if *out == "" {
		*out = filepath.Join(pr.RendersDir(), "thumbnail.png")
	}
	if err := run.FFmpeg("-ss", fmt.Sprintf("%.3f", t), "-i", videos[0], "-frames:v", "1", *out); err != nil {
		return err
	}
	fmt.Println("wrote", *out)
	return nil
}
