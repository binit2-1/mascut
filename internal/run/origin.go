package run

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/proc"
)

// projectTag starts the MP4 comment that leads back to a video's project. A
// random number follows. Only a list on this computer says which folder that
// is, because people publish these videos and a folder has their name in it.
const projectTag = "mascut-project:"

func originsFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "mascut", "exports.json")
}

func origins() map[string]string {
	all := map[string]string{}
	if data, err := os.ReadFile(originsFile()); err == nil {
		_ = json.Unmarshal(data, &all)
	}
	if all == nil {
		all = map[string]string{}
	}
	return all
}

// videoID is the number of a project folder, a new one the first time. It is
// empty when it cannot be kept: the video is then only not linked.
func videoID(dir string) string {
	file := originsFile()
	if dir == "" || file == "" {
		return ""
	}
	if full, err := filepath.Abs(dir); err == nil {
		dir = full
	}
	all := origins()
	for id, d := range all {
		if d == dir {
			return id
		}
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	id := hex.EncodeToString(b)
	all[id] = dir
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil || os.MkdirAll(filepath.Dir(file), 0o755) != nil {
		return ""
	}
	tmp := file + "." + id
	if os.WriteFile(tmp, data, 0o600) != nil || proc.Rename(tmp, file) != nil {
		_ = os.Remove(tmp)
		return ""
	}
	return id
}

// ProjectOf returns the project folder of a video Mascut exported. made says
// whether Mascut made it at all; dir is empty when that was on another computer.
func ProjectOf(video string) (dir string, made bool) {
	out, err := proc.Command("ffprobe", "-v", "error", "-show_entries", "format_tags=comment",
		"-of", "default=noprint_wrappers=1:nokey=1", video).Output()
	if err != nil {
		return "", false
	}
	id, made := strings.CutPrefix(strings.TrimSpace(string(out)), projectTag)
	if !made {
		return "", false
	}
	if filepath.IsAbs(id) { // up to version 0.5.0 the folder itself
		return id, true
	}
	return origins()[id], true
}
