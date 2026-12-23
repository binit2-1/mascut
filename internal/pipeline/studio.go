package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/compile"
	"github.com/wrenlyte/mascut/internal/compile/studio"
	"github.com/wrenlyte/mascut/internal/lipsync"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/theme"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// Engine picks the renderer: "studio" (Mascut's own, the default) or
// "hyperframes" (the previous engine, kept as a fallback). Set with
// MASCUT_ENGINE or the CLI's --engine flag.
var Engine = orDefault(os.Getenv("MASCUT_ENGINE"), "studio")

func hasCharacter(pl *plan.Plan) bool {
	for _, b := range pl.Beats {
		for _, o := range b.Overlays {
			if o.Type == "character" {
				return true
			}
		}
	}
	return false
}

// StudioBundle compiles the plan for Mascut's renderer. The output is not
// written anywhere: serve it with Output.Handler (preview and export).
func StudioBundle(pr *project.Project, pl *plan.Plan) (*compile.Output, *studio.Doc, error) {
	return bundle(pr, pl, true)
}

// PreviewBundle is StudioBundle without waiting for slow work: the mouth of a
// character is roughly in time until the exact one has been worked out.
func PreviewBundle(pr *project.Project, pl *plan.Plan) (*compile.Output, *studio.Doc, error) {
	return bundle(pr, pl, false)
}

func bundle(pr *project.Project, pl *plan.Plan, wait bool) (*compile.Output, *studio.Doc, error) {
	th, err := theme.Load(orDefault(pl.Theme, "catppuccin-mocha"))
	if err != nil {
		return nil, nil, err
	}
	cs, err := theme.LoadCaption(orDefault(pl.Captions.Style, "pop"))
	if err != nil {
		return nil, nil, err
	}
	var words []transcript.Word
	if pl.Captions.Enabled {
		if len(pl.Captions.Words) > 0 {
			words = pl.Captions.Words
		} else if pl.Audio.Transcript == "" || !fileExists(pr.Abs(pl.Audio.Transcript)) {
			words = SyntheticWords(pl) // not transcribed yet: spread the script over the beats
		} else if words, err = Words(pr, pl); err != nil {
			return nil, nil, err
		}
	}
	var spoken []transcript.Word
	var sounds []lipsync.Sound
	if hasCharacter(pl) {
		if spoken, err = transcript.Load(pr.Abs(pl.Audio.Transcript)); err != nil {
			spoken = SyntheticWords(pl)
		}
		sounds = Sounds(pr, pl, wait)
	}
	return studio.Compile(studio.Input{
		Plan: pl, ProjectDir: pr.Dir, Words: words, Spoken: spoken, Sounds: sounds, Theme: th, Caption: cs,
		AssetFile: func(id string) (string, error) {
			p, err := assetFile(pr, pl, id)
			if err != nil {
				return "", err
			}
			if strings.EqualFold(filepath.Ext(p), ".gif") {
				return GifToMP4(p)
			}
			return p, nil
		},
	})
}

// assetFile resolves an asset id to its cached file.
func assetFile(pr *project.Project, pl *plan.Plan, id string) (string, error) {
	a, ok := pl.Assets[id]
	if !ok {
		return "", fmt.Errorf("asset %q not in plan.assets", id)
	}
	p := a.File
	if !filepath.IsAbs(p) {
		p = pr.Abs(p)
	}
	if !fileExists(p) {
		return "", fmt.Errorf("asset %q file %s is missing from the local cache", id, p)
	}
	return p, nil
}

// GifToMP4 converts an animated GIF to an MP4 once and caches it, because the
// renderer needs a <video> it can seek frame by frame.
func GifToMP4(gif string) (string, error) {
	st, err := os.Stat(gif)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(fmt.Appendf(nil, "%s|%d|%d", gif, st.Size(), st.ModTime().UnixNano()))
	dir, _ := os.UserCacheDir()
	out := filepath.Join(dir, "mascut", "gif-mp4", hex.EncodeToString(h[:8])+".mp4")
	if fileExists(out) {
		return out, nil
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	tmp := out + ".tmp.mp4"
	if err := run.FFmpeg("-i", gif, "-movflags", "+faststart", "-pix_fmt", "yuv420p",
		"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2", "-c:v", "libx264", "-crf", "18", "-an", tmp); err != nil {
		return "", fmt.Errorf("convert %s: %w", gif, err)
	}
	return out, os.Rename(tmp, out)
}

// Serve starts a local HTTP server for out on a random port and returns its
// base URL and a stop function.
func Serve(out *compile.Output) (string, func(), error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{Handler: out.Handler()}
	go func() { _ = srv.Serve(ln) }()
	return "http://" + ln.Addr().String() + "/", func() { _ = srv.Close() }, nil
}

// renderStudio exports the plan with Mascut's renderer.
func renderStudio(ctx context.Context, pr *project.Project, pl *plan.Plan, final bool, outPath string, progress func(done, total int)) error {
	out, doc, err := StudioBundle(pr, pl)
	if err != nil {
		return err
	}
	base, stop, err := Serve(out)
	if err != nil {
		return err
	}
	defer stop()
	job := run.ExportJob{
		URL: base + "index.html", Width: doc.Width, Height: doc.Height, FPS: doc.FPS,
		NarrationGain: &doc.NarrationGain, MusicGain: &doc.MusicGain,
		Duration: doc.Duration, Out: outPath, Final: final, Progress: progress, Project: pr.Dir,
	}
	if pl.Audio.Narration != "" {
		job.Narration = pr.Abs(pl.Audio.Narration)
	}
	job.Clips = clipAudio(out, doc, pl)
	for _, s := range doc.Sounds {
		if s.URL != "" {
			job.Clips = append(job.Clips, run.AudioClip{File: out.Copies[s.URL], At: s.At, From: s.From, Len: min(s.Len, doc.Duration-s.At), Volume: s.Gain})
		}
		if s.Hush > 0 {
			job.Hushes = append(job.Hushes, [2]float64{s.At, s.At + s.Hush})
		}
	}
	if m := pl.Audio.Music; m != "" {
		if job.Music, err = assetFile(pr, pl, m); err != nil {
			return fmt.Errorf("music: %w", err)
		}
	}
	return run.ExportContext(ctx, job)
}

// clipAudio lists the unmuted clips whose audio goes into the mix.
func clipAudio(out *compile.Output, doc *studio.Doc, pl *plan.Plan) []run.AudioClip {
	var clips []run.AudioClip
	for _, b := range pl.Beats {
		shots := b.Visuals()
		for i, sh := range shots {
			v := sh.Visual
			if (v.Type != "clip" && v.Type != "screen" && v.Type != "footage") || v.Muted == nil || *v.Muted {
				continue
			}
			m, ok := doc.Media[v.Asset]
			if !ok || m.Kind != "video" {
				continue
			}
			from := 0.0
			if len(v.Trim) >= 1 {
				from = v.Trim[0]
			}
			file := out.Copies[m.URL]
			if !run.HasAudio(file) {
				continue
			}
			end := b.End
			if i+1 < len(shots) {
				end = b.Start + shots[i+1].At
			}
			at := b.Start + sh.At
			clips = append(clips, run.AudioClip{File: file, At: at, From: from, Len: end - at, Volume: 0.6})
		}
	}
	return clips
}

func progressBar() func(done, total int) {
	last := -1
	return func(done, total int) {
		pct := done * 100 / max(total, 1)
		if pct == last {
			return
		}
		last = pct
		fmt.Fprintf(os.Stderr, "\rrendering frames %3d%% (%d/%d)", pct, done, total)
		if done == total {
			fmt.Fprintln(os.Stderr)
		}
	}
}
