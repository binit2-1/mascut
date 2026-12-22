package gui

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type previewCache struct {
	mu      sync.Mutex
	jobs    map[string]bool
	workers int
	queue   [jobKinds][]previewTask
	busy    [jobKinds]int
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
	target := file // the job outlives this call, whose results are reset on return
	s.previewJob(jobProxy, projectDir, target, func() error {
		if err := makeProxy(source, target); err != nil {
			return err
		}
		return quietly(context.Background(), "ffmpeg", "-hide_banner", "-loglevel", "error", "-y",
			"-i", target, "-frames:v", "1", "-vf", "scale=160:-2", target+".jpg").Run()
	})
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
	if err := quietly(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-y",
		"-i", source, "-map", "0:v:0", "-map", "0:a:0?",
		"-vf", "scale=w='min(640,iw)':h='min(640,ih)':force_original_aspect_ratio=decrease:force_divisible_by=2",
		"-c:v", "libx264", "-preset", "ultrafast", "-threads", "2", "-crf", "23", "-pix_fmt", "yuv420p",
		"-g", "12", "-c:a", "aac", "-movflags", "+faststart", temp.Name()).Run(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), target)
}
