package gui

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/compile/studio"
	"github.com/wrenlyte/mascut/internal/proc"
)

// Frame strips and small photos make scrubbing cheap: while the playhead is
// dragged the preview draws from one picture per clip and never touches a
// video decoder. They live beside the preview proxies; exports ignore them.

const (
	stripFrames = 100     // most frames in one strip
	stripFPS    = 12      // short clips: this many per second
	stripPixels = 3000000 // 12 MB unpacked
	stripCols   = 10
	photoWidth  = 1280
)

func previewKey(kind, source string) (string, bool) {
	info, err := os.Stat(source)
	if err != nil {
		return "", false
	}
	h := sha256.Sum256(fmt.Appendf(nil, "%s-v1:%s:%d:%d", kind, source, info.Size(), info.ModTime().UnixNano()))
	return fmt.Sprintf("%x", h[:12]), true
}

// strip returns the clip's frame strip, or nil while it is being made.
func (s *Service) strip(projectDir, source string) (*studio.Strip, string) {
	// Clips that can be transparent (WebM) would lose that in a JPEG.
	ext := ".jpg"
	if strings.EqualFold(filepath.Ext(source), ".webm") {
		ext = ".webp"
	}
	key, ok := previewKey("strip2", source)
	if !ok {
		return nil, ""
	}
	file := filepath.Join(projectDir, ".mascut", "preview", key+".strip"+ext)
	if data, err := os.ReadFile(file + ".json"); err == nil {
		var st studio.Strip
		if json.Unmarshal(data, &st) == nil && st.Count > 0 {
			st.URL = "assets/strip/" + key + ext
			return &st, file
		}
	}
	s.previewJob(jobStrip, projectDir, file, func() error { return makeStrip(source, file) })
	return nil, ""
}

// photo returns a smaller copy of a large picture for the preview, or "".
func (s *Service) photo(projectDir, source string) (key, file string) {
	ext := strings.ToLower(filepath.Ext(source))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		return "", ""
	}
	if info, err := os.Stat(source); err != nil || info.Size() < 150_000 {
		return "", "" // already light
	}
	key, ok := previewKey("photo", source)
	if !ok {
		return "", ""
	}
	if ext == ".webp" {
		ext = ".png"
	}
	key += ext
	file = filepath.Join(projectDir, ".mascut", "preview", key)
	if st, err := os.Stat(file); err == nil && st.Size() > 0 {
		return key, file
	}
	target := file // the job outlives this call, whose results are reset on return
	s.previewJob(jobPhoto, projectDir, target, func() error {
		return ffmpegTo(target, "-i", source, "-frames:v", "1",
			"-vf", fmt.Sprintf("scale='min(%d,iw)':-1", photoWidth), "-q:v", "3")
	})
	return "", ""
}

// Kinds of preview files, in the order they are made: strips help scrubbing
// most and are quick, whole clips take longest.
const (
	jobStrip = iota
	jobPhoto
	jobProxy
	jobKinds
)

type previewTask struct {
	dir  string
	work func() error
}

// backdrop returns a tiny blurred copy of a picture for the space around it.
// It matches .bgblur in renderer/css.ts, which blurs at full size and is far
// too slow to redo for every shot the playhead passes.
func (s *Service) backdrop(projectDir, source string) (key, file string) {
	switch strings.ToLower(filepath.Ext(source)) {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		return "", ""
	}
	key, ok := previewKey("blur", source)
	if !ok {
		return "", ""
	}
	target := filepath.Join(projectDir, ".mascut", "preview", key+".blur.png")
	if st, err := os.Stat(target); err == nil && st.Size() > 0 {
		return key, target
	}
	s.previewJob(jobPhoto, projectDir, target, func() error {
		return ffmpegTo(target, "-i", source, "-frames:v", "1", "-vf",
			"scale=96:-2,format=rgba,gblur=sigma=2,eq=saturation=1.2,format=rgba,colorchannelmixer=rr=0.45:gg=0.45:bb=0.45")
	})
	return "", ""
}

// thumb returns a small picture for the media panel, or "" while it is made.
// Showing the originals there would decode every photo at full size.
func (s *Service) thumb(projectDir, source string) (key, file string) {
	switch strings.ToLower(filepath.Ext(source)) {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		return "", ""
	}
	key, ok := previewKey("thumb", source)
	if !ok {
		return "", ""
	}
	target := filepath.Join(projectDir, ".mascut", "preview", key+".thumb.png")
	if st, err := os.Stat(target); err == nil && st.Size() > 0 {
		return key, target
	}
	s.previewJob(jobPhoto, projectDir, target, func() error {
		return ffmpegTo(target, "-i", source, "-frames:v", "1", "-vf", "scale='min(240,iw)':-1")
	})
	return "", ""
}

// previewJob makes one derived file in the background and tells the editor
// when the last file of its kind is there: one refresh per batch, not per file.
func (s *Service) previewJob(kind int, projectDir, file string, work func() error) {
	q := &s.proxies
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.jobs == nil {
		q.jobs = map[string]bool{}
	}
	if q.jobs[file] {
		return
	}
	q.jobs[file] = true
	q.queue[kind] = append(q.queue[kind], previewTask{projectDir, work})
	// Leave weak machines to the editor: one conversion at a time there.
	if limit := min(2, max(1, runtime.NumCPU()/6)); q.workers < limit {
		q.workers++
		go s.previewWorker()
	}
}

func (s *Service) previewWorker() {
	q := &s.proxies
	for {
		q.mu.Lock()
		kind := 0
		for kind < jobKinds && len(q.queue[kind]) == 0 {
			kind++
		}
		if kind == jobKinds {
			q.workers--
			q.mu.Unlock()
			return
		}
		task := q.queue[kind][0]
		q.queue[kind] = q.queue[kind][1:]
		q.busy[kind]++
		q.mu.Unlock()

		if err := task.work(); err != nil {
			fmt.Fprintf(os.Stderr, "mascut: preview file for %s: %v\n", task.dir, err)
		}

		q.mu.Lock()
		q.busy[kind]--
		done := q.busy[kind] == 0 && len(q.queue[kind]) == 0
		q.mu.Unlock()
		if done {
			s.watch.notify(task.dir)
		}
	}
}

// quietly runs a converter at the lowest priority where the system has nice,
// so it only uses time the editor does not need.
func quietly(ctx context.Context, name string, args ...string) *exec.Cmd {
	if nice, err := exec.LookPath("nice"); err == nil {
		return proc.CommandContext(ctx, nice, append([]string{"-n", "19", name}, args...)...)
	}
	return proc.CommandContext(ctx, name, args...)
}

func makeStrip(source, file string) error {
	out, err := proc.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=width,height:format=duration", "-of", "json", source).Output()
	if err != nil {
		return err
	}
	var p struct {
		Streams []struct{ Width, Height int }
		Format  struct{ Duration string }
	}
	if err := json.Unmarshal(out, &p); err != nil || len(p.Streams) == 0 || p.Streams[0].Height == 0 {
		return fmt.Errorf("no video in %s", source)
	}
	dur, _ := strconv.ParseFloat(p.Format.Duration, 64)
	if dur <= 0 {
		return fmt.Errorf("no duration for %s", source)
	}
	fps := math.Min(stripFPS, stripFrames/dur)
	count := max(1, int(math.Floor(dur*fps)))
	ar := float64(p.Streams[0].Width) / float64(p.Streams[0].Height)
	w := int(math.Min(480, math.Min(float64(p.Streams[0].Width), math.Sqrt(stripPixels/float64(count)*ar))))
	w -= w % 2
	h := int(math.Round(float64(w)/ar/2)) * 2
	rows := (count + stripCols - 1) / stripCols
	in := []string{"-i", source}
	if filepath.Ext(file) == ".webp" {
		in = []string{"-c:v", "libvpx-vp9", "-i", source} // the usual decoder drops transparency
	}
	if err := ffmpegTo(file, append(in, "-an", "-frames:v", "1",
		"-vf", fmt.Sprintf("fps=%f,scale=%d:%d,tile=%dx%d", fps, w, h, stripCols, rows), "-q:v", map[bool]string{true: "80", false: "5"}[filepath.Ext(file) == ".webp"])...); err != nil {
		return err
	}
	meta, _ := json.Marshal(studio.Strip{Cols: stripCols, Count: count, FPS: fps, W: w, H: h, Dur: dur})
	return os.WriteFile(file+".json", meta, 0o644)
}

// ffmpegTo writes file through a temporary name, so nobody reads half of it.
func ffmpegTo(file string, args ...string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	tmp := strings.TrimSuffix(file, filepath.Ext(file)) + ".tmp" + filepath.Ext(file)
	defer os.Remove(tmp)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	args = append([]string{"-hide_banner", "-loglevel", "error", "-y", "-threads", "2"}, append(args, tmp)...)
	if err := quietly(ctx, "ffmpeg", args...).Run(); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
