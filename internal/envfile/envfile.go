// Package envfile loads KEY=value lines from .env files into the process
// environment, so API keys can live in a file instead of the shell profile.
// Variables already set in the environment win.
package envfile

import (
	"bufio"
	"errors"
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

// Set writes one key to a file, keeps every other line, and applies it to
// this process at once. An empty value removes the key.
func Set(path, name, value string) error {
	value = strings.TrimSpace(value)
	if strings.ContainsAny(value, "\r\n\"'") {
		return errors.New("that does not look like a key: it has quotes or line breaks in it")
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var lines []string
	done := value == ""
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		k, _, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "export "), "=")
		if !ok || strings.TrimSpace(k) != name {
			lines = append(lines, line)
			continue
		}
		if !done {
			lines, done = append(lines, name+"="+value), true
		}
	}
	if !done {
		lines = append(lines, name+"="+value)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// Written next to it and swapped in, so a full disk cannot lose the keys.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".env-*") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(strings.TrimLeft(strings.Join(lines, "\n")+"\n", "\n"))
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	if value == "" {
		return os.Unsetenv(name)
	}
	return os.Setenv(name, value)
}
