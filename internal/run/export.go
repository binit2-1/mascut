package run

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strings"
	"time"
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
type ExportJob struct {
	URL           string
	Width, Height int
	FPS           int
	Duration      float64
	Narration     string
	Clips         []AudioClip
	Out           string
	Final         bool                  // slower, higher-quality encode
	Progress      func(done, total int) // optional
}

// Export loads the page in headless Chrome, seeks the renderer to each frame
// time, takes a screenshot and pipes it to ffmpeg, which encodes H.264 and
// mixes the audio.
func Export(j ExportJob) error {
	if err := Need("ffmpeg", "install ffmpeg (dnf install ffmpeg)"); err != nil {
		return err
	}
	c, err := StartChrome(j.Width, j.Height)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Navigate(j.URL); err != nil {
		return err
	}
	if err := waitReady(c, 60*time.Second); err != nil {
		return err
	}

	args := ffmpegArgs(j)
	cmd := exec.Command("ffmpeg", args...)
	if Verbose {
		fmt.Fprintln(os.Stderr, "$", cmd.String())
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	total := int(math.Ceil(j.Duration * float64(j.FPS)))
	quality := 88
	if j.Final {
		quality = 95
	}
	for f := range total {
		t := float64(f) / float64(j.FPS)
		if _, err := c.Eval(fmt.Sprintf("window.__mascut.seek(%.6f)", t)); err != nil {
			stdin.Close()
			_ = cmd.Wait()
			return fmt.Errorf("frame %d: %w", f, err)
		}
		if err := c.Screenshot(stdin, quality); err != nil {
			stdin.Close()
			_ = cmd.Wait()
			return fmt.Errorf("frame %d: %w (ffmpeg: %s)", f, err, strings.TrimSpace(stderr.String()))
		}
		if j.Progress != nil {
			j.Progress(f+1, total)
		}
	}
	stdin.Close()
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("ffmpeg: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func waitReady(c *Chrome, limit time.Duration) error {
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
		time.Sleep(100 * time.Millisecond)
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
		srcs = append(srcs, src{0, 1})
	}
	for _, cl := range j.Clips {
		a = append(a, "-ss", num(cl.From), "-t", num(cl.Len), "-i", cl.File)
		srcs = append(srcs, src{cl.At, cl.Volume})
	}
	preset, crf := "veryfast", "23"
	if j.Final {
		preset, crf = "slow", "18"
	}
	a = append(a, "-map", "0:v")
	if len(srcs) > 0 {
		var f []string
		var labels string
		for i, s := range srcs {
			ms := int(math.Round(s.at * 1000))
			f = append(f, fmt.Sprintf("[%d:a]adelay=delays=%d:all=1,volume=%s[a%d]", i+1, ms, num(s.vol), i))
			labels += fmt.Sprintf("[a%d]", i)
		}
		if len(srcs) == 1 {
			f[0] = strings.Replace(f[0], "[a0]", "[aout]", 1)
		} else {
			f = append(f, fmt.Sprintf("%samix=inputs=%d:normalize=0:duration=longest[aout]", labels, len(srcs)))
		}
		a = append(a, "-filter_complex", strings.Join(f, ";"), "-map", "[aout]", "-c:a", "aac", "-b:a", "192k", "-ar", "48000")
	}
	a = append(a, "-c:v", "libx264", "-preset", preset, "-crf", crf, "-pix_fmt", "yuv420p",
		"-r", fmt.Sprint(j.FPS), "-t", num(j.Duration), "-movflags", "+faststart", j.Out)
	return a
}

func num(f float64) string {
	s := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", f), "0"), ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}
