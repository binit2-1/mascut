package gui

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type previewCache struct {
	mu   sync.Mutex
	jobs map[string]bool
	slot chan struct{}
}

// proxy queues a bounded, short-GOP preview transcode. Exports never use it.
func (s *Service) proxy(projectDir, source string) (key, file string) {
	switch strings.ToLower(filepath.Ext(source)) {
	case ".mp4", ".m4v", ".mov", ".webm", ".mkv":
	default:
		return "", ""
	}
	info, err := os.Stat(source)
	if err != nil {
		return "", ""
	}
	hash := sha256.Sum256(fmt.Appendf(nil, "preview-v1:%s:%d:%d", source, info.Size(), info.ModTime().UnixNano()))
	key = fmt.Sprintf("%x", hash[:12])
	cache := filepath.Join(projectDir, ".mascut", "preview")
	file = filepath.Join(cache, key+".mp4")
	if cached, err := os.Stat(file); err == nil && cached.Size() > 0 {
		return key, file
	}
	q := &s.proxies
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.jobs == nil {
		q.jobs = map[string]bool{}
		q.slot = make(chan struct{}, 2)
	}
	if q.jobs[file] {
		return "", ""
	}
	q.jobs[file] = true
	go func(target string) {
		q.slot <- struct{}{}
		defer func() { <-q.slot }()
		if makeProxy(source, target) == nil {
			_ = exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y",
				"-i", target, "-frames:v", "1", "-vf", "scale=160:-2", target+".jpg").Run()
			s.watch.notify(projectDir)
		}
	}(file)
	return "", ""
}

func makeProxy(source, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(target), "proxy-*.mp4")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if err := temp.Close(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-y",
		"-i", source, "-map", "0:v:0", "-map", "0:a:0?",
		"-vf", "scale=w='min(640,iw)':h='min(640,ih)':force_original_aspect_ratio=decrease:force_divisible_by=2",
		"-c:v", "libx264", "-preset", "ultrafast", "-threads", "2", "-crf", "23", "-pix_fmt", "yuv420p",
		"-g", "12", "-c:a", "aac", "-movflags", "+faststart", temp.Name()).Run(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), target)
}
