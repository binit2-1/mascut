package run

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wrenlyte/mascut/internal/proc"
)

// AudioClip is a stretch of a media file's audio placed on the timeline.
type AudioClip struct {
	File   string
	At     float64 // seconds into the video
	From   float64 // seconds into the file
	Len    float64
	Volume float64
}

// ExportJob describes one render: a page that exposes window.__mascut (the
// renderer) and the audio to mix under it.
// ProjectTag prefixes the MP4 "comment" metadata that names the project folder.
const ProjectTag = "comment=mascut-project:"

// ProjectOf returns the project folder recorded in a video Mascut exported,
// or "" when there is none.
func ProjectOf(video string) string {
	out, err := proc.Command("ffprobe", "-v", "error", "-show_entries", "format_tags=comment",
		"-of", "default=noprint_wrappers=1:nokey=1", video).Output()
	if err != nil {
		return ""
	}
	dir, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "mascut-project:")
	if !ok {
		return ""
	}
	return dir
}

type ExportJob struct {
	URL           string
	Width, Height int
	FPS           int
	Duration      float64
	Narration     string
	Clips         []AudioClip
	Music         string // optional bed: looped, -17 dB, ducked under the narration
	Out           string
	Project       string // project folder, stored in the MP4 so opening the video finds its project
	NarrationGain *float64
	MusicGain     *float64
	Hushes        [][2]float64          // when the music is silent, from and to
	Final         bool                  // slower, higher-quality encode
	Workers       int                   // parallel browsers; 0 = automatic
	Progress      func(done, total int) // optional
}

// Export loads the page in headless Chrome, seeks the renderer to each frame
// time, takes a screenshot and pipes it to ffmpeg, which encodes H.264 and
// mixes the audio.
func Export(j ExportJob) error {
	return ExportContext(context.Background(), j)
}

func ExportContext(ctx context.Context, j ExportJob) error {
	if err := Need("ffmpeg"); err != nil {
		return err
	}
	defer proc.StayAwake("Exporting a video")()
	total := int(math.Ceil(j.Duration * float64(j.FPS)))
	workers := j.Workers
	if workers <= 0 {
		workers = min(4, max(1, runtime.NumCPU()/2))
	}
	workers = min(workers, max(total, 1))
	quality := 88
	if j.Final {
		quality = 95
	}

	// Each worker is its own headless Chrome and renders every workers-th
	// frame; the writer below puts them back in order.
	chans := make([]chan []byte, workers)
	errs := make(chan error, workers)
	stop := make(chan struct{})
	var once sync.Once
	abort := func() { once.Do(func() { close(stop) }) }
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(ctx, abort)()
	var wg sync.WaitGroup
	for w := range workers {
		chans[w] = make(chan []byte, 4)
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			defer close(chans[w])
			if err := exportWorker(ctx, j, w, workers, total, quality, chans[w], stop); err != nil {
				errs <- err
				abort()
			}
		}(w)
	}

	cmd := proc.CommandContext(ctx, "ffmpeg", ffmpegArgs(j)...)
	if Verbose {
		fmt.Fprintln(os.Stderr, "$", cmd.String())
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		abort()
		wg.Wait()
		return err
	}
	if err := cmd.Start(); err != nil {
		abort()
		wg.Wait()
		return err
	}
	var werr error
	for f := range total {
		frame, ok := <-chans[f%workers]
		if !ok {
			werr = fmt.Errorf("frame %d was not rendered", f)
			break
		}
		if _, err := stdin.Write(frame); err != nil {
			werr = fmt.Errorf("write frame %d: %w", f, err)
			break
		}
		if j.Progress != nil {
			j.Progress(f+1, total)
		}
	}
	if werr != nil {
		abort()
	}
	stdin.Close()
	wg.Wait()
	ferr := cmd.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case err := <-errs:
		return err
	default:
	}
	if werr != nil {
		return werr
	}
	if ferr != nil {
		return fmt.Errorf("ffmpeg: %v: %s", ferr, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// exportWorker renders frames w, w+n, w+2n, ... into out.
func exportWorker(ctx context.Context, j ExportJob, w, n, total, quality int, out chan<- []byte, stop <-chan struct{}) error {
	c, err := exportPage(ctx, j)
	if err != nil {
		return err
	}
	defer func() { c.Close() }()
	frame := func(f int) ([]byte, error) {
		if _, err := c.Eval(fmt.Sprintf("window.__mascut.seek(%.6f)", float64(f)/float64(j.FPS))); err != nil {
			return nil, fmt.Errorf("frame %d: %w", f, err)
		}
		var buf bytes.Buffer
		if err := c.Screenshot(&buf, quality); err != nil {
			return nil, fmt.Errorf("frame %d: %w", f, err)
		}
		return buf.Bytes(), nil
	}
	lost := 0
	for f := w; f < total; f += n {
		data, err := frame(f)
		for errors.Is(err, ErrLost) && ctx.Err() == nil && lost < 5 {
			lost++
			c.Close()
			next, again := exportPage(ctx, j)
			if again != nil {
				return again
			}
			c = next
			data, err = frame(f)
		}
		if err != nil {
			return err
		}
		select {
		case out <- data:
		case <-stop:
			return nil
		}
	}
	return nil
}

// exportPage opens the render page in a Chrome of its own.
func exportPage(ctx context.Context, j ExportJob) (*Chrome, error) {
	c, err := StartChromeContext(ctx, j.Width, j.Height)
	if err != nil {
		return nil, err
	}
	context.AfterFunc(ctx, func() { _ = c.conn.Close() })
	if err = c.Navigate(j.URL); err == nil {
		err = WaitReadyContext(ctx, c, 60*time.Second)
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// WaitReady waits until the render page has mounted its document.
func WaitReady(c *Chrome, limit time.Duration) error {
	return WaitReadyContext(context.Background(), c, limit)
}

func WaitReadyContext(ctx context.Context, c *Chrome, limit time.Duration) error {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		v, err := c.Eval(`window.__mascut ? "ok" : (window.__mascutError || "")`)
		if err == nil {
			var s string
			_ = json.Unmarshal(v, &s)
			if s == "ok" {
				return nil
			}
			if s != "" {
				return fmt.Errorf("render page: %s", s)
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return fmt.Errorf("render page was not ready after %s", limit)
}

// ffmpegArgs builds the encoder command: JPEG frames on stdin, narration and
// clip audio mixed with adelay + amix.
func ffmpegArgs(j ExportJob) []string {
	a := []string{"-hide_banner", "-loglevel", "error", "-y",
		"-f", "image2pipe", "-framerate", fmt.Sprint(j.FPS), "-c:v", "mjpeg", "-i", "-"}
	type src struct {
		at, vol float64
	}
	var srcs []src
	if j.Narration != "" {
		a = append(a, "-i", j.Narration)
		gain := 1.0
		if j.NarrationGain != nil {
			gain = *j.NarrationGain
		}
		srcs = append(srcs, src{0, gain})
	}
	for _, cl := range j.Clips {
		// Going to 0 is not the same as starting there: in a sound of one
		// block, like a mouse click, FFmpeg then finds nothing.
		if cl.From > 0 {
			a = append(a, "-ss", num(cl.From))
		}
		a = append(a, "-t", num(cl.Len), "-i", cl.File)
		srcs = append(srcs, src{cl.At, cl.Volume})
	}
	preset, crf := "veryfast", "23"
	if j.Final {
		preset, crf = "slow", "18"
	}
	music := -1
	if j.Music != "" {
		a = append(a, "-stream_loop", "-1", "-i", j.Music)
		music = len(srcs) + 1
	}
	a = append(a, "-map", "0:v")
	if len(srcs) > 0 || music > 0 {
		var f []string
		var labels string
		n := 0
		for i, s := range srcs {
			ms := int(math.Round(s.at * 1000))
			in := fmt.Sprintf("[%d:a]", i+1)
			if i == 0 && j.Narration != "" && music > 0 && s.vol > 0 {
				// The voice feeds the mix and the ducking side-chain.
				if s.vol != 1 {
					f = append(f, fmt.Sprintf("%svolume=%s[voicegain]", in, num(s.vol)))
					in = "[voicegain]"
				}
				f = append(f, fmt.Sprintf("%sasplit=2[voice][key]", in))
				in = "[voice]"
				s.vol = 1
			}
			f = append(f, fmt.Sprintf("%sadelay=delays=%d:all=1,volume=%s[a%d]", in, ms, num(s.vol), i))
			labels += fmt.Sprintf("[a%d]", i)
			n++
		}
		if music > 0 {
			bed := fmt.Sprintf("[%d:a]volume=-17dB", music)
			if j.MusicGain != nil {
				bed = fmt.Sprintf("[%d:a]volume=%s", music, num(*j.MusicGain))
			}
			if len(j.Hushes) > 0 {
				bed += "," + hush(j.Hushes)
			}
			if j.Narration != "" && srcs[0].vol > 0 {
				f = append(f, bed+"[bed]", "[bed][key]sidechaincompress=threshold=0.05:ratio=6:attack=15:release=250[mus]")
			} else {
				f = append(f, bed+"[mus]")
			}
			labels += "[mus]"
			n++
		}
		mixed := len(j.Clips) > 0 || music > 0
		switch {
		case n == 1 && !mixed:
			f[len(f)-1] = strings.Replace(f[len(f)-1], "[a0]", "[aout]", 1)
		default:
			// Voice, clips, effects and music together: normalise the result
			// to the -14 LUFS delivery target.
			f = append(f, fmt.Sprintf("%samix=inputs=%d:normalize=0:duration=longest,loudnorm=I=-14:TP=-1.5:LRA=11[aout]", labels, n))
		}
		a = append(a, "-filter_complex", strings.Join(f, ";"), "-map", "[aout]", "-c:a", "aac", "-b:a", "192k", "-ar", "48000")
	}
	if j.Project != "" {
		a = append(a, "-metadata", ProjectTag+j.Project)
	}
	a = append(a, "-c:v", "libx264", "-preset", preset, "-crf", crf, "-pix_fmt", "yuv420p",
		"-r", fmt.Sprint(j.FPS), "-t", num(j.Duration), "-movflags", "+faststart", j.Out)
	return a
}

// hush fades the music out just before each stretch and in again after it.
// Small frames make the fade smooth.
func hush(spans [][2]float64) string {
	const out, in = 0.06, 0.4
	var b strings.Builder
	for i, s := range spans {
		if i > 0 {
			b.WriteString("*")
		}
		fmt.Fprintf(&b, "(1-clip(min((t-%s)/%s,(%s-t)/%s),0,1))", num(s[0]-out), num(out), num(s[1]+in), num(in))
	}
	return "asetnsamples=n=128:p=0,volume='" + b.String() + "':eval=frame"
}

func num(f float64) string {
	s := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", f), "0"), ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}
