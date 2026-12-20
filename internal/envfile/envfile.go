// Package envfile loads KEY=value lines from .env files into the process
// environment, so API keys can live in a file instead of the shell profile.
// Variables already set in the environment win.
package envfile

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// UserPath is ~/.config/mascut/.env, read by the CLI and the desktop app
// from any folder.
func UserPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "mascut", ".env")
}

// LoadDefaults reads ./.env, then the user file.
func LoadDefaults() {
	Load(".env")
	if p := UserPath(); p != "" {
		Load(p)
	}
}

// Load reads one file; a missing file is not an error.
func Load(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok || k == "" || v == "" {
			continue
		}
		v = strings.Trim(v, `"'`)
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, v)
		}
	}
}
