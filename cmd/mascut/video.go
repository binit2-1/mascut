package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/theme"
	"github.com/wrenlyte/mascut/internal/validate"
)

func init() {
	register("new", "<dir> [--title T] [--format vertical|landscape] [--script file]  create a video project", cmdNew)
	register("make", "<narration> <script.txt> [-o out.mp4] [--title T] [--format F]  one command: audio + script → MP4", cmdMake)
	register("transcribe", "[dir] [--model base.en]  word timings with local whisper.cpp", cmdTranscribe)
	register("plan", "init|sync|freeze|validate|credits [dir]  work with plan.json", cmdPlan)
	register("build", "[dir] [--force]  compile plan.json into build/ (HyperFrames project)", cmdBuild)
	register("preview", "[dir]  open the build in HyperFrames Studio", cmdPreview)
	register("render", "[dir] [--quality draft|final] [-o out.mp4] [--allow-unverified]  validate, build, render, check", cmdRender)
	register("check", "[dir] [video.mp4]  frames contact sheet + loudness/size report", cmdCheck)
	register("themes", "list colour themes and caption styles", cmdThemes)
}

func cmdNew(args []string) error {
	fs := flags("new")
	title := fs.String("title", "", "video title")
	format := fs.String("format", "vertical", "vertical (1080x1920) or landscape (1920x1080)")
	script := fs.String("script", "", "script file to copy in and split into beats")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) == 0 {
		return errors.New("need a directory name")
	}
	dir := pos[0]
	if _, err := os.Stat(filepath.Join(dir, "plan.json")); err == nil {
		return fmt.Errorf("%s already has a plan.json", dir)
	}
	for _, d := range []string{"audio", "fonts"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			return err
		}
	}
	if *title == "" {
		*title = filepath.Base(dir)
	}
	text := ""
	if *script != "" {
		b, err := os.ReadFile(*script)
		if err != nil {
			return err
		}
		text = string(b)
	}
	pl := plan.FromScript(*title, *format, text)
	if err := os.WriteFile(filepath.Join(dir, "script.txt"), []byte(text), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(project.Gitignore), 0o644); err != nil {
		return err
	}
	if err := plan.Save(filepath.Join(dir, "plan.json"), pl); err != nil {
		return err
	}
	fmt.Printf("created %s (%s, %s)\nnext: put narration in %s/audio/narration.wav, then `mascut transcribe %s && mascut plan sync %s`\n",
		dir, *format, plural(len(pl.Beats), "beat"), dir, dir, dir)
	return nil
}

func cmdMake(args []string) error {
	fs := flags("make")
	out := fs.String("o", "", "output MP4 (default: <project>/renders/<title>.mp4)")
	title := fs.String("title", "", "video title (default: first words of the script)")
	format := fs.String("format", "vertical", "vertical or landscape")
	dir := fs.String("dir", "", "project folder to create (default: ./<title>)")
	quality := fs.String("quality", "draft", "draft or final")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return errors.New("need <narration audio> <script.txt>")
	}
	audioIn, scriptIn := pos[0], pos[1]
	scriptBytes, err := os.ReadFile(scriptIn)
	if err != nil {
		return err
	}
	if *title == "" {
		if s := plan.SplitSentences(string(scriptBytes)); len(s) > 0 {
			*title = plan.Headline(s[0])
		}
	}
	if *dir == "" {
		*dir = strings.ToLower(strings.ReplaceAll(*title, " ", "-"))
	}
	if err := cmdNew([]string{*dir, "--title", *title, "--format", *format, "--script", scriptIn}); err != nil {
		return err
	}
	pr, err := project.Open(*dir)
	if err != nil {
		return err
	}
	pl, err := pr.Plan()
	if err != nil {
		return err
	}
	pl.Audio.Narration = "audio/narration" + strings.ToLower(filepath.Ext(audioIn))
	if err := copyFile(audioIn, pr.Abs(pl.Audio.Narration)); err != nil {
		return err
	}
	step("transcribing (local whisper.cpp)")
	if err := pipeline.Transcribe(pr, pl, ""); err != nil {
		return err
	}
	step("syncing beats to the narration")
	if err := pipeline.Sync(pr, pl); err != nil {
		return err
	}
	if err := report(pipeline.Validate(pl, *quality == "final", false)); err != nil {
		return err
	}
	step("rendering")
	video, err := pipeline.Render(pr, pl, *quality, *out, false)
	if err != nil {
		return err
	}
	step("checking the render")
	rep, err := pipeline.Check(pl, video, pr.RendersDir())
	if err != nil {
		return err
	}
	fmt.Print(rep)
	return nil
}

func cmdTranscribe(args []string) error {
	fs := flags("transcribe")
	model := fs.String("model", pipeline.WhisperModel, "whisper model: tiny.en, base.en, small.en, medium.en, ...")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	if err := pipeline.Transcribe(pr, pl, *model); err != nil {
		return err
	}
	fmt.Println("wrote", pl.Audio.Transcript, "\nnext: mascut plan sync")
	return nil
}

func cmdPlan(args []string) error {
	if len(args) == 0 {
		return errors.New("need a subcommand: init, sync, freeze, validate or credits")
	}
	sub, rest := args[0], args[1:]
	fs := flags("plan")
	final := fs.Bool("final", false, "validate with final-render rules (unverified assets are errors)")
	allow := fs.Bool("allow-unverified", false, "your explicit decision to allow unverified assets")
	pos, err := parse(fs, rest)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	switch sub {
	case "init":
		text, err := os.ReadFile(pr.ScriptPath())
		if err != nil {
			return err
		}
		fresh := plan.FromScript(pl.Title, pl.Format, string(text))
		pl.Beats = fresh.Beats
		if err := pr.Save(pl); err != nil {
			return err
		}
		fmt.Printf("plan.json now has %s from script.txt\n", plural(len(pl.Beats), "beat"))
	case "sync":
		if err := pipeline.Sync(pr, pl); err != nil {
			return err
		}
		fmt.Printf("synced %s, total %.2fs\n", plural(len(pl.Beats), "beat"), pl.Duration())
	case "freeze":
		if err := plan.Save(pr.DraftPath(), pl); err != nil {
			return err
		}
		fmt.Println("saved the agent's draft to plan.draft.json; edit plan.json, then run `mascut learn`")
	case "validate":
		if err := pipeline.ResolveAssets(pr, pl); err != nil {
			return err
		}
		return report(pipeline.Validate(pl, *final, *allow))
	case "credits":
		fmt.Print(validate.Credits(pl))
	default:
		return fmt.Errorf("unknown plan subcommand %q", sub)
	}
	return nil
}

func cmdBuild(args []string) error {
	fs := flags("build")
	force := fs.Bool("force", false, "overwrite hand edits in build/ (backed up to build.bak/)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	if err := pipeline.ResolveAssets(pr, pl); err != nil {
		return err
	}
	if err := report(pipeline.Validate(pl, false, false)); err != nil {
		return err
	}
	if err := pipeline.Build(pr, pl, *force); err != nil {
		return err
	}
	fmt.Println("built", pr.BuildDir())
	return nil
}

func cmdPreview(args []string) error {
	fs := flags("preview")
	force := fs.Bool("force", false, "overwrite hand edits in build/")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	return pipeline.Preview(pr, pl, *force)
}

func cmdRender(args []string) error {
	fs := flags("render")
	quality := fs.String("quality", "draft", "draft (fast) or final (delivery quality, stricter checks)")
	out := fs.String("o", "", "output MP4")
	allow := fs.Bool("allow-unverified", false, "your explicit decision to render unverified assets in a final render")
	force := fs.Bool("force", false, "overwrite hand edits in build/")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	if err := pipeline.ResolveAssets(pr, pl); err != nil {
		return err
	}
	if err := report(pipeline.Validate(pl, *quality == "final", *allow)); err != nil {
		return err
	}
	video, err := pipeline.Render(pr, pl, *quality, *out, *force)
	if err != nil {
		return err
	}
	rep, err := pipeline.Check(pl, video, pr.RendersDir())
	if err != nil {
		return err
	}
	fmt.Print(rep)
	fmt.Println("credits  ", filepath.Join(pr.RendersDir(), "credits.md"))
	return nil
}

func cmdCheck(args []string) error {
	fs := flags("check")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	pr, pl, err := open(dirArg(pos))
	if err != nil {
		return err
	}
	video := filepath.Join(pr.RendersDir(), "video.mp4")
	if len(pos) > 1 {
		video = pos[1]
	} else if m, _ := filepath.Glob(filepath.Join(pr.RendersDir(), "*.mp4")); len(m) > 0 {
		video = m[0]
	}
	rep, err := pipeline.Check(pl, video, pr.RendersDir())
	if err != nil {
		return err
	}
	fmt.Print(rep)
	return nil
}

func cmdThemes(args []string) error {
	fmt.Println("themes:  ", strings.Join(theme.List(), ", "))
	fmt.Println("captions:", strings.Join(theme.ListCaptions(), ", "))
	return nil
}

// --- helpers -------------------------------------------------------------

func open(dir string) (*project.Project, *plan.Plan, error) {
	pr, err := project.Open(dir)
	if err != nil {
		return nil, nil, err
	}
	pl, err := pr.Plan()
	return pr, pl, err
}

// report prints validation issues and returns an error if any is an error.
func report(issues []validate.Issue) error {
	for _, i := range issues {
		fmt.Println(i)
	}
	if validate.HasErrors(issues) {
		return errors.New("plan has errors (see above)")
	}
	if len(issues) == 0 {
		fmt.Println("plan ok")
	}
	return nil
}

func step(s string) { fmt.Println("==>", s) }

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}
