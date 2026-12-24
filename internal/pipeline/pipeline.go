// Package pipeline runs the steps that turn a project into a video. The CLI
// and the GUI both call these functions, so they behave the same.
package pipeline

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/align"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/audio"
	"github.com/wrenlyte/mascut/internal/compile"
	"github.com/wrenlyte/mascut/internal/compile/hyperframes"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/theme"
	"github.com/wrenlyte/mascut/internal/transcript"
	"github.com/wrenlyte/mascut/internal/validate"
)

// whisperModels are the usual local models. English has one that is small and
// fast; Hindi needs a bigger one to hear words at all.
var whisperModels = map[string]string{"en": "base.en", "hi": "small"}

// Transcribe runs local whisper.cpp on the narration (HyperFrames installs it
// when it did not come with Mascut) and writes audio/transcript.json.
func Transcribe(pr *project.Project, pl *plan.Plan, model string) error {
	language := cmp.Or(pl.Audio.Language, "en")
	if model == "" {
		model = cmp.Or(whisperModels[language], "small")
	}
	narr := pr.Abs(pl.Audio.Narration)
	if _, err := os.Stat(narr); err != nil {
		return fmt.Errorf("narration %s not found: %w", narr, err)
	}
	want := pr.Abs(pl.Audio.Transcript)
	KeepTimes(pr, pl)
	if err := transcribeExact(narr, want, model, language); !errors.Is(err, errNoWhisper) {
		return err
	}
	if err := run.Need("npx"); err != nil {
		return err
	}
	if err := run.Hyperframes(filepath.Dir(narr), "transcribe", filepath.Base(narr),
		"--engine", "whisper", "--model", model, "--language", language); err != nil {
		if language != "en" {
			return fmt.Errorf("could not write down the words. The first video in a new language downloads a 500 MB listening model; on a slow connection, try again and it carries on where it stopped: %w", err)
		}
		return fmt.Errorf("transcribe: %w", err)
	}
	// HyperFrames writes transcript.json next to the audio file.
	got := filepath.Join(filepath.Dir(narr), "transcript.json")
	if got != want {
		if err := os.Rename(got, want); err != nil {
			return err
		}
	}
	// The first run installs whisper; from then on the exact times work.
	_ = transcribeExact(narr, want, model, language)
	return nil
}

// ImportNarration turns any audio or video file into clean narration at the
// usual loudness. clean is audio.Natural, audio.Strong or "" for off.
func ImportNarration(file, out, clean string) error {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	tmp := out + ".import.wav"
	defer os.Remove(tmp)
	if err := run.FFmpeg("-i", file, "-vn", "-ar", "48000", tmp); err != nil {
		return fmt.Errorf("could not read %s: %w", filepath.Base(file), err)
	}
	o := audio.Defaults()
	o.Clean = clean
	return audio.Process(tmp, out, o)
}

// Words returns caption words: the script's spelling with Whisper's timing.
func Words(pr *project.Project, pl *plan.Plan) ([]transcript.Word, error) {
	heard, err := transcript.Load(pr.Abs(pl.Audio.Transcript))
	if err != nil {
		return nil, fmt.Errorf("%w (run `mascut transcribe` first)", err)
	}
	words := align.Words(align.ScriptOf(pl), heard)
	if len(words) == 0 {
		return heard, nil
	}
	return words, nil
}

// Sync sets beat timings from the transcript and saves the plan. After a new
// recording, pictures and faces move with the words they were placed on.
func Sync(pr *project.Project, pl *plan.Plan) error {
	words, err := Words(pr, pl)
	if err != nil {
		return err
	}
	if before, err := transcript.Load(beforePath(pr)); err == nil {
		follow(pl, before, words)
	}
	fit(pr, pl, words)
	if err := pr.Save(pl); err != nil {
		return err
	}
	_ = os.Remove(beforePath(pr))
	return nil
}

// fit sets the sentences to the words and the last one to the recording's end.
func fit(pr *project.Project, pl *plan.Plan, words []transcript.Word) {
	align.Beats(pl, words, 0.6)
	if narr := pr.Abs(pl.Audio.Narration); fileExists(narr) {
		if d, err := run.Duration(narr); err == nil && len(pl.Beats) > 0 {
			last := &pl.Beats[len(pl.Beats)-1]
			last.End = max(last.End, float64(int(d*1000))/1000)
		}
	}
}

// Build compiles the plan into build/. It refuses to overwrite hand edits
// in build/ unless force is set.
func Build(pr *project.Project, pl *plan.Plan, force bool) error {
	th, err := theme.Load(orDefault(pl.Theme, "catppuccin-mocha"))
	if err != nil {
		return err
	}
	cs, err := theme.LoadCaption(orDefault(pl.Captions.Style, "pop"))
	if err != nil {
		return err
	}
	var words []transcript.Word
	if pl.Captions.Enabled {
		if len(pl.Captions.Words) > 0 {
			words = pl.Captions.Words
		} else if words, err = Words(pr, pl); err != nil {
			return err
		}
	}
	out, err := hyperframes.Compile(hyperframes.Input{
		Plan: pl, ProjectDir: pr.Dir, Words: words, Theme: th, Caption: cs,
		AssetFile: func(id string) (string, error) { return assetFile(pr, pl, id) },
	})
	if err != nil {
		return err
	}
	return compile.Write(pr.BuildDir(), out, force)
}

// ResolveAssets fills plan.assets from the library for every asset id the
// beats reference, saving the plan if anything was added. Unknown ids are left
// for the validator to report.
func ResolveAssets(pr *project.Project, pl *plan.Plan) error {
	lib, err := assets.Open(assets.DefaultDir())
	if err != nil {
		return err
	}
	if added, _ := lib.Resolve(pl); len(added) > 0 {
		fmt.Println("added provenance from the library for:", strings.Join(added, ", "))
		return pr.Save(pl)
	}
	return nil
}

// Validate runs the validator with default rules.
func Validate(pr *project.Project, pl *plan.Plan, final, allowUnverified bool) []validate.Issue {
	r := validate.Defaults()
	r.Final, r.AllowUnverified = final, allowUnverified
	return append(validate.Check(pl, r), SoundIssues(pr, pl)...)
}

// Render builds and renders to renders/<name>.mp4 and writes credits.
// quality is "draft" or "final". Progress goes to stderr. When ctx ends, it
// stops and leaves nothing behind.
func Render(ctx context.Context, pr *project.Project, pl *plan.Plan, quality, outPath string, force bool) (string, error) {
	return RenderContext(ctx, pr, pl, quality, outPath, force, progressBar())
}

// RenderWith is Render with a progress callback (frames done, total), used
// by the desktop app. Credits are written next to the video.
func RenderWith(pr *project.Project, pl *plan.Plan, quality, outPath string, force bool, progress func(done, total int)) (string, error) {
	return RenderContext(context.Background(), pr, pl, quality, outPath, force, progress)
}

func RenderContext(ctx context.Context, pr *project.Project, pl *plan.Plan, quality, outPath string, force bool, progress func(done, total int)) (string, error) {
	done, err := run.Turn(ctx, func() {
		fmt.Fprintln(os.Stderr, "waiting for another export on this computer to finish")
	})
	if err != nil {
		return "", err
	}
	defer done()
	if Engine == "hyperframes" {
		if err := Build(pr, pl, force); err != nil {
			return "", err
		}
	}
	if outPath == "" {
		outPath = filepath.Join(pr.RendersDir(), slug(pl.Title)+".mp4")
	}
	outPath, _ = filepath.Abs(outPath)
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(filepath.Dir(outPath), ".mascut-export-*.mp4")
	if err != nil {
		return "", err
	}
	tempPath := tmp.Name()
	defer os.Remove(tempPath)
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if Engine == "hyperframes" {
		q := "draft"
		if quality == "final" {
			q = "delivery"
		}
		if err := run.HyperframesContext(ctx, pr.BuildDir(), "render", "--quality", q, "-o", tempPath); err != nil {
			return "", fmt.Errorf("render: %w", err)
		}
	} else if err := renderStudio(ctx, pr, pl, quality == "final", tempPath, progress); err != nil {
		return "", fmt.Errorf("render: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := os.Rename(tempPath, outPath); err != nil {
		return "", err
	}
	if err := os.WriteFile(CreditsPath(pr, outPath), []byte(validate.Credits(pl)), 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

// CreditsPath is where the credits of a video are written: next to it, or
// renders/credits.md for a video in renders/.
func CreditsPath(pr *project.Project, video string) string {
	if filepath.Dir(video) == pr.RendersDir() {
		return filepath.Join(pr.RendersDir(), "credits.md")
	}
	return strings.TrimSuffix(video, filepath.Ext(video)) + ".credits.md"
}

// Preview opens HyperFrames Studio on build/.
func Preview(pr *project.Project, pl *plan.Plan, force bool) error {
	if err := Build(pr, pl, force); err != nil {
		return err
	}
	return run.Hyperframes(pr.BuildDir(), "preview")
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "video"
	}
	return out
}
