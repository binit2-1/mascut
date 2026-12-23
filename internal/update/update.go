// Package update tells people that a newer Mascut is out. It asks GitHub at
// most once a day, sends nothing about the person or their projects, and never
// installs anything.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Page is where every version can be downloaded.
const Page = "https://github.com/binit2-1/mascut/releases"

// source is GitHub's answer to "which is the newest version?".
var source = "https://api.github.com/repos/binit2-1/mascut/releases/latest"

// every is how long an answer counts.
const every = 24 * time.Hour

// Release is a version that can be downloaded.
type Release struct {
	Version string   `json:"version"` // 0.4.0
	URL     string   `json:"url"`     // its page
	News    []string `json:"news"`    // what is new, a few short lines
}

// State is what Mascut remembers between two looks.
type State struct {
	Off     bool      `json:"off,omitempty"`    // the person does not want to be told
	Skip    string    `json:"skip,omitempty"`   // a version they do not want
	Checked time.Time `json:"checked,omitzero"` // when GitHub was asked last, also without an answer
	Latest  *Release  `json:"latest,omitempty"`
}

func file() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "mascut", "update.json"), err
}

// Load reads the state. Without one, or with a broken one, it starts fresh.
func Load() (s State) {
	if f, err := file(); err == nil {
		if data, err := os.ReadFile(f); err == nil && json.Unmarshal(data, &s) != nil {
			return State{}
		}
	}
	return s
}

func (s State) save() error {
	f, err := file()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(s, "", "  ")
	return os.WriteFile(f, data, 0o644)
}

// Turn switches the notice on or off.
func Turn(on bool) error {
	s := Load()
	s.Off = !on
	return s.save()
}

// Skip hides one version. The one after it is shown again.
func Skip(version string) error {
	s := Load()
	s.Skip = version
	return s.save()
}

// Newer returns the newest version if it is newer than current, or nil. A
// failure is no reason to bother anyone: nil then, too. Builds without a
// version number are never told.
func Newer(ctx context.Context, current string) *Release {
	s := Load()
	if _, ok := parts(current); !ok || s.Off || os.Getenv("MASCUT_NO_UPDATE_CHECK") != "" {
		return nil
	}
	if ago := time.Since(s.Checked); ago > every || ago < 0 {
		s.Checked = time.Now()
		if r, err := ask(ctx); err == nil {
			s.Latest = r
		}
		_ = s.save()
	}
	if s.Latest == nil || s.Latest.Version == s.Skip || !after(s.Latest.Version, current) {
		return nil
	}
	return s.Latest
}

func ask(ctx context.Context) (*Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mascut")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var a struct {
		Tag  string `json:"tag_name"`
		Body string `json:"body"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&a); err != nil {
		return nil, err
	}
	v := strings.TrimPrefix(a.Tag, "v")
	if _, ok := parts(v); !ok {
		return nil, errors.New("GitHub named no version")
	}
	return &Release{Version: v, URL: Page + "/tag/v" + v, News: news(a.Body)}, nil
}

var (
	heading = regexp.MustCompile(`(?m)^##\s+(.+?)\s*$`)
	bold    = regexp.MustCompile(`(?m)^[-*]\s+\*\*(.+?)[.:]?\*\*`)
)

// news are the bold starts of the points under "New" in the notes, at most four.
func news(notes string) (out []string) {
	notes = strings.ReplaceAll(notes, "\r", "")
	for _, h := range heading.FindAllStringSubmatchIndex(notes, -1) {
		if !strings.EqualFold(notes[h[2]:h[3]], "new") {
			continue
		}
		part := notes[h[1]:]
		if next := strings.Index(part, "\n## "); next >= 0 {
			part = part[:next]
		}
		for _, m := range bold.FindAllStringSubmatch(part, 4) {
			out = append(out, m[1])
		}
		break
	}
	return out
}

// parts reads 1.2.3 as numbers.
func parts(v string) (n [3]int, ok bool) {
	p := strings.Split(v, ".")
	if len(p) != 3 {
		return n, false
	}
	for i := range p {
		x, err := strconv.Atoi(p[i])
		if err != nil || x < 0 {
			return n, false
		}
		n[i] = x
	}
	return n, true
}

// after reports whether version a comes after b.
func after(a, b string) bool {
	x, ok1 := parts(a)
	y, ok2 := parts(b)
	if !ok1 || !ok2 {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
