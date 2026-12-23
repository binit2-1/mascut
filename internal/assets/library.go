// Package assets is Mascut's local media library. Every file in it has a
// manifest entry with its provenance (source, license, author, fetch date).
// Licensed providers come first; arbitrary URLs only ever come from the human
// and are tagged "unverified, user-supplied". Renders read only this cache.
package assets

import (
	"encoding/json"
	"fmt"
	"github.com/wrenlyte/mascut/internal/proc"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wrenlyte/mascut/internal/plan"
)

// Entry is one library item: plan.Asset provenance plus search metadata.
type Entry struct {
	plan.Asset
	ID    string   `json:"id"`
	Title string   `json:"title,omitempty"`
	Tags  []string `json:"tags,omitempty"`
}

// Library is a folder with files/ and manifest.json.
type Library struct {
	Dir     string
	Entries map[string]Entry
	was     map[string]Entry // as last read, to see what this process changed
	mu      sync.Mutex       // guards Entries: a draft fetches several files at once
}

// DefaultDir is $MASCUT_LIBRARY or ~/.local/share/mascut/library.
func DefaultDir() string {
	if d := os.Getenv("MASCUT_LIBRARY"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "mascut", "library")
}

// Open loads (or creates) a library.
func Open(dir string) (*Library, error) {
	if err := os.MkdirAll(filepath.Join(dir, "files"), 0o755); err != nil {
		return nil, err
	}
	l := &Library{Dir: dir}
	var err error
	if l.Entries, err = l.read(); err != nil {
		return nil, err
	}
	l.was = maps.Clone(l.Entries)
	return l, nil
}

func (l *Library) read() (map[string]Entry, error) {
	es := map[string]Entry{}
	data, err := os.ReadFile(l.manifest())
	if err == nil {
		if err := json.Unmarshal(data, &es); err != nil {
			return nil, fmt.Errorf("%s: %w", l.manifest(), err)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return es, nil
}

func (l *Library) manifest() string { return filepath.Join(l.Dir, "manifest.json") }

// Save writes what this process changed into the manifest. Others may have
// added files meanwhile, since agents fetch several at once: theirs stay.
func (l *Library) Save() error {
	lock, err := os.OpenFile(l.manifest()+".lock", os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer lock.Close() // also unlocks
	for t := time.Now(); ; time.Sleep(20 * time.Millisecond) {
		busy, err := proc.TryLock(lock)
		if !busy && err != nil {
			return err
		}
		if !busy {
			break
		}
		if time.Since(t) > 15*time.Second {
			return fmt.Errorf("the media library is in use by another program")
		}
	}
	now, err := l.read()
	if err != nil {
		return err
	}
	for id, e := range l.Entries {
		if old, had := l.was[id]; !had || !reflect.DeepEqual(old, e) {
			now[id] = e
		}
	}
	for id := range l.was {
		if _, kept := l.Entries[id]; !kept {
			delete(now, id)
		}
	}
	data, err := json.MarshalIndent(now, "", "  ")
	if err != nil {
		return err
	}
	tmp := l.manifest() + ".new"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, l.manifest()); err != nil {
		return err
	}
	l.Entries, l.was = now, maps.Clone(now)
	return nil
}

// Path returns the absolute path of an entry's file.
func (l *Library) Path(e Entry) string {
	if filepath.IsAbs(e.File) {
		return e.File
	}
	return filepath.Join(l.Dir, e.File)
}

// Get returns an entry by id.
func (l *Library) Get(id string) (Entry, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.Entries[id]
	return e, ok
}

// Put stores an entry; the id must be unused.
func (l *Library) Put(e Entry) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, dup := l.Entries[e.ID]; dup {
		return fmt.Errorf("asset id %q already exists (pick another with --id)", e.ID)
	}
	l.Entries[e.ID] = e
	return l.Save()
}

// Find returns entries whose id, title or tags contain every query word.
func (l *Library) Find(query string) []Entry {
	words := strings.Fields(strings.ToLower(query))
	var out []Entry
	for _, e := range l.Entries {
		hay := strings.ToLower(e.ID + " " + e.Title + " " + strings.Join(e.Tags, " "))
		ok := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Resolve copies provenance for every asset the plan references from the
// library into plan.Assets (with an absolute file path). It returns the ids it
// added and the ids it could not find.
func (l *Library) Resolve(p *plan.Plan) (added, missing []string) {
	refs := map[string]bool{}
	for _, b := range p.Beats {
		for _, id := range b.Assets() {
			refs[id] = true
		}
	}
	if p.Background != nil && p.Background.Asset != "" {
		refs[p.Background.Asset] = true
	}
	if p.Audio.Music != "" {
		refs[p.Audio.Music] = true
	}
	for id := range refs {
		if _, ok := p.Assets[id]; ok {
			continue
		}
		e, ok := l.Entries[id]
		if !ok {
			missing = append(missing, id)
			continue
		}
		if p.Assets == nil {
			p.Assets = map[string]plan.Asset{}
		}
		a := e.Asset
		a.File = l.Path(e)
		p.Assets[id] = a
		added = append(added, id)
	}
	sort.Strings(added)
	sort.Strings(missing)
	return added, missing
}

var nonID = regexp.MustCompile(`[^a-z0-9]+`)

// MakeID turns a title into a short, unique, readable asset id.
func (l *Library) MakeID(title string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	base := strings.Trim(nonID.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(base) > 32 {
		base = strings.Trim(base[:32], "-")
	}
	if base == "" {
		base = "asset"
	}
	id := base
	for n := 2; ; n++ {
		if _, dup := l.Entries[id]; !dup {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, n)
	}
}
