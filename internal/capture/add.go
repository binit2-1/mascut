package capture

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/plan"
)

var unsafe = regexp.MustCompile(`[^\p{L}\p{N} ._-]+`)

// Keep gives the film's files a name people understand and moves them to dir.
func (f *Film) Keep(dir, name string) ([]string, error) {
	name = strings.TrimSpace(unsafe.ReplaceAllString(name, " "))
	if r := []rune(name); len(r) > 40 {
		name = strings.TrimSpace(string(r[:40]))
	}
	if name == "" {
		name = "recording"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var out []string
	keep := func(from, as string) error {
		ext := filepath.Ext(from)
		to := filepath.Join(dir, as+ext)
		for n := 2; ; n++ {
			if _, err := os.Stat(to); err != nil {
				break
			}
			to = filepath.Join(dir, fmt.Sprintf("%s %d%s", as, n, ext))
		}
		data, err := os.ReadFile(from)
		if err == nil {
			err = os.WriteFile(to, data, 0o644)
		}
		out = append(out, to)
		return err
	}
	if f.Clip != "" {
		if err := keep(f.Clip, name); err != nil {
			return nil, err
		}
	}
	for i, s := range f.Stills {
		as := name
		if len(f.Stills) > 1 {
			as = fmt.Sprintf("%s %d", name, i+1)
		}
		if err := keep(s, as); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Add puts the film into a project as files of the person. page is the
// website it shows, or empty for something of their own.
func (f *Film) Add(dir string, pl *plan.Plan, name, page string) (media.List, error) {
	work, err := os.MkdirTemp("", "mascut-film-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	files, err := f.Keep(work, name)
	if err != nil {
		return nil, err
	}
	added, skipped, err := media.Add(dir, pl, files, media.Options{Own: true, Page: page})
	if err == nil && len(skipped) > 0 {
		err = fmt.Errorf("%s", skipped[0])
	}
	return added, err
}
