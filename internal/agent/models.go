package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Asking an agent for its models takes seconds, so the answer is kept.

func modelFile(engine string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "mascut", engine+"-models.json")
}

func remember(engine string, all []ModelInfo) {
	file := modelFile(engine)
	if file == "" || len(all) == 0 {
		return
	}
	if data, err := json.Marshal(all); err == nil && os.MkdirAll(filepath.Dir(file), 0o755) == nil {
		_ = os.WriteFile(file, data, 0o644)
	}
}

// listed is the kept list, or a new one after a day.
func listed(engine string, ask func(context.Context) ([]ModelInfo, error)) (all []ModelInfo) {
	if info, err := os.Stat(modelFile(engine)); err == nil && time.Since(info.ModTime()) < 24*time.Hour {
		if data, err := os.ReadFile(modelFile(engine)); err == nil && json.Unmarshal(data, &all) == nil && len(all) > 0 {
			return all
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	all, _ = ask(ctx)
	return all
}
