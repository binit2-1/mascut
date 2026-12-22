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
	"strconv"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/compile/studio"
)

// Frame strips and small photos make scrubbing cheap: while the playhead is
// dragged the preview draws from one picture per clip and never touches a
// video decoder. They live beside the preview proxies; exports ignore them.

const (
	stripFrames = 100     // most frames in one strip
	stripFPS    = 12      // short clips: this many per second
	stripPixels = 6000000 // about the size of a 6 MP photo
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
	// Transparent clips (WebM) would lose their transparency in a JPEG.
	if strings.EqualFold(filepath.Ext(source), ".webm") {
		return nil, ""
	}
	key, ok := previewKey("strip", source)
	if !ok {
		return nil, ""
	}
	file := filepath.Join(projectDir, ".mascut", "preview", key+".strip.jpg")
	if data, err := os.ReadFile(file + ".json"); err == nil {
		var st studio.Strip
		if json.Unmarshal(data, &st) == nil && st.Count > 0 {
			st.URL = "assets/strip/" + key + ".jpg"
			return &st, file
		}
	}
	s.previewJob(projectDir, file, func() error { return makeStrip(source, file) })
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
	s.previewJob(projectDir, file, func() error {
		return ffmpegTo(file, "-i", source, "-frames:v", "1",
			"-vf", fmt.Sprintf("scale='min(%d,iw)':-1", photoWidth), "-q:v", "3")
	})
	return "", ""
}

// previewJob makes one derived file in the background, two at a time, and
// tells the editor when it is there.
func (s *Service) previewJob(projectDir, file string, work func() error) {
	q := &s.proxies
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.jobs == nil {
		q.jobs = map[string]bool{}
		q.slot = make(chan struct{}, 2)
	}
	if q.jobs[file] {
		return
	}
	q.jobs[file] = true
	q.waiting++
	go func() {
		q.slot <- struct{}{}
		_ = work()
		<-q.slot
		q.mu.Lock()
		q.waiting--
		last := q.waiting == 0
		q.mu.Unlock()
		if last { // one refresh for the whole batch, not one per file
			s.watch.notify(projectDir)
		}
	}()
}

func makeStrip(source, file string) error {
	out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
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
	if err := ffmpegTo(file, "-i", source, "-an", "-frames:v", "1",
		"-vf", fmt.Sprintf("fps=%f,scale=%d:%d,tile=%dx%d", fps, w, h, stripCols, rows), "-q:v", "5"); err != nil {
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
	if err := exec.CommandContext(ctx, "ffmpeg", args...).Run(); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
