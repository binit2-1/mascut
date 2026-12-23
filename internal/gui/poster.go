package gui

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/project"
)

// ProjectPoster gives the home gallery a still without opening or remembering a project.
func (s *Service) ProjectPoster(ctx context.Context, dir string) (string, error) {
	pr, pl, err := load(dir)
	if err != nil || pl.Duration() <= 0 {
		return "", err
	}
	info, err := os.Stat(pr.PlanPath())
	if err != nil {
		return "", err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	key := sha256.Sum256([]byte(pr.Dir))
	folder := filepath.Join(cache, "mascut", "project-posters")
	poster := filepath.Join(folder, fmt.Sprintf("%x.jpg", key[:16]))

	s.posterMu.Lock()
	defer s.posterMu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	video, changed := latestProjectRender(pr, info.ModTime())
	if saved, err := os.Stat(poster); err == nil && !saved.ModTime().Before(changed) {
		if data, err := os.ReadFile(poster); err == nil && len(data) > 0 {
			return posterURL(data), nil
		}
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	work, err := os.MkdirTemp(folder, "poster-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	still := filepath.Join(work, "source.png")
	t := min(1.2, pl.Duration()/2)
	args := []string{"-hide_banner", "-loglevel", "error", "-threads", "1"}
	if video != "" {
		args = append(args, "-ss", fmt.Sprintf("%.3f", t), "-i", video)
	} else {
		if err := pipeline.StillsContext(ctx, pr, pl, []float64{t}, []string{still}); err != nil {
			return "", err
		}
		args = append(args, "-i", still)
	}
	target := filepath.Join(work, "poster.jpg")
	args = append(args, "-frames:v", "1", "-vf", "scale=520:320:force_original_aspect_ratio=decrease", "-q:v", "4", target)
	if err := proc.CommandContext(ctx, "ffmpeg", args...).Run(); err != nil {
		return "", err
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return "", err
	}
	if err := os.Rename(target, poster); err != nil {
		return "", err
	}
	return posterURL(data), nil
}

func posterURL(data []byte) string {
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(data)
}

func latestProjectRender(pr *project.Project, changed time.Time) (string, time.Time) {
	files, _ := os.ReadDir(pr.RendersDir())
	var best string
	var latest time.Time
	for _, file := range files {
		if strings.ToLower(filepath.Ext(file.Name())) != ".mp4" {
			continue
		}
		if st, err := file.Info(); err == nil && st.Mode().IsRegular() && st.ModTime().After(latest) {
			best = filepath.Join(pr.RendersDir(), file.Name())
			latest = st.ModTime()
		}
	}
	if latest.After(changed) {
		changed = latest
	}
	return best, changed
}
