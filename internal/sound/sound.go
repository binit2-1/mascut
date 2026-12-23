// Package sound is the library of sound effects: the ones that come with
// Mascut and the person's own. All of them start at once and are equally
// loud, so one gain fits every file.
package sound

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/wrenlyte/mascut"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
)

// Entry is one sound effect.
type Entry struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Use     string   `json:"use"`             // one of Uses
	Words   []string `json:"words,omitempty"` // what people may call it or need it for
	Len     float64  `json:"len"`
	Author  string   `json:"author,omitempty"`
	License string   `json:"license"`
	Source  string   `json:"source,omitempty"` // the page it comes from
	Own     bool     `json:"own,omitempty"`    // from the person's own library
}

// Use is what a sound is for.
type Use struct{ ID, Name, When string }

// Uses lists the groups of the library in the order they are shown.
var Uses = []Use{
	{"joke", "Joke", "right after a punchline, or while something silly is on screen"},
	{"fail", "Fail", "something breaks, is wrong or goes badly"},
	{"surprise", "Surprise", "a shock, a twist, a bad surprise"},
	{"reveal", "Reveal", "the answer, the logo or the big thing appears"},
	{"good", "Good", "it works, solved, a check mark, money"},
	{"point", "Small things", "an arrow, a label or one item of a list appears"},
	{"typing", "Typing", "typing, clicking, taking a screenshot"},
}

// Prefix marks a sound of the library in an edit: "sfx:boing".
const Prefix = "sfx:"

const builtin = "assets/sounds"

// Dir is where the person's own sounds are.
func Dir() string { return filepath.Join(filepath.Dir(assets.DefaultDir()), "sounds") }

func read(data []byte, err error) []Entry {
	var es []Entry
	if err != nil || json.Unmarshal(data, &es) != nil {
		return nil
	}
	return es
}

// All lists the library: the person's own sounds first in each group.
func All() []Entry {
	own := read(os.ReadFile(filepath.Join(Dir(), "sounds.json")))
	for i := range own {
		own[i].Own = true
	}
	es := append(own, read(fs.ReadFile(mascut.Files, builtin+"/sounds.json"))...)
	at := func(use string) int { return slices.IndexFunc(Uses, func(u Use) bool { return u.ID == use }) }
	slices.SortStableFunc(es, func(a, b Entry) int { return at(a.Use) - at(b.Use) })
	return es
}

// Get finds a sound by its id, with or without Prefix.
func Get(id string) (Entry, error) {
	id = strings.TrimPrefix(id, Prefix)
	for _, e := range All() {
		if e.ID == id {
			return e, nil
		}
	}
	return Entry{}, fmt.Errorf("no sound %q in the library: `mascut sound list` shows all of them", id)
}

// Bytes is the sound's FLAC file.
func (e Entry) Bytes() ([]byte, error) {
	if e.Own {
		return os.ReadFile(filepath.Join(Dir(), e.ID+".flac"))
	}
	return fs.ReadFile(mascut.Files, builtin+"/"+e.ID+".flac")
}

var word = regexp.MustCompile(`[\p{L}\p{N}]+`)

// Find returns what fits the words best first. No words: everything.
func Find(query string) []Entry {
	want := word.FindAllString(strings.ToLower(query), -1)
	if len(want) == 0 {
		return All()
	}
	type hit struct {
		e Entry
		n int
	}
	var hits []hit
	for _, e := range All() {
		n := 0
		name, more := strings.ToLower(e.Name+" "+e.ID+" "+e.Use), strings.ToLower(strings.Join(e.Words, " "))
		for _, w := range want {
			stem := w
			if len(w) > 4 { // "surprised", "surprising"
				stem = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(w, "ing"), "ed"), "s")
			}
			switch {
			case slices.Contains(word.FindAllString(name, -1), w):
				n += 4
			case strings.Contains(name, stem):
				n += 3
			case slices.Contains(word.FindAllString(more, -1), w):
				n += 2
			case len(stem) > 2 && strings.Contains(more, stem):
				n++
			}
		}
		if n > 0 {
			hits = append(hits, hit{e, n})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return b.n - a.n })
	out := make([]Entry, len(hits))
	for i, h := range hits {
		out[i] = h.e
	}
	return out
}

// Into copies a sound of the library into a project, once, and returns the id
// of its asset.
func Into(dir string, p *plan.Plan, id string) (string, error) {
	e, err := Get(id)
	if err != nil {
		return "", err
	}
	as := "sfx-" + e.ID
	if a, ok := p.Assets[as]; ok && a.Kind == "audio" {
		return as, nil
	}
	data, err := e.Bytes()
	if err != nil {
		return "", err
	}
	source := "mascut"
	if e.Own {
		source = "own"
	}
	return as, keep(dir, p, as, data, plan.Asset{Kind: "audio", Source: source, SourceURL: e.Source, License: e.License, Author: e.Author, Duration: e.Len})
}

// File puts a file from this computer into a project as a sound effect:
// without the silence at its start and as loud as the library.
func File(dir string, p *plan.Plan, file string) (string, error) {
	return prepared(dir, p, file, strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)),
		plan.Asset{Source: "local-file", SourceURL: "file://" + file, License: assets.UserSuppliedLicense})
}

// Found does the same with the file of a search result, and keeps its author
// and licence.
func Found(dir string, p *plan.Plan, r assets.Result, file string) (string, error) {
	return prepared(dir, p, file, r.Title, plan.Asset{Source: r.Provider, SourceURL: r.PageURL, License: r.License, Author: r.Author})
}

// Credit writes where a downloaded song comes from into its asset.
func Credit(dir string, p *plan.Plan, id string, r assets.Result) {
	a := p.Assets[id]
	a.Source, a.SourceURL, a.License, a.Author = r.Provider, r.PageURL, r.License, r.Author
	p.Assets[id] = a
	if lib, err := assets.ForProject(dir, p); err == nil {
		if e, ok := lib.Entries[id]; ok {
			e.Source, e.SourceURL, e.License, e.Author, e.Title = r.Provider, r.PageURL, r.License, r.Author, r.Title
			lib.Entries[id] = e
			_ = lib.Save()
		}
	}
}

func prepared(dir string, p *plan.Plan, file, name string, a plan.Asset) (string, error) {
	tmp, err := os.CreateTemp("", "mascut-sound-*.flac")
	if err != nil {
		return "", err
	}
	tmp.Close()
	defer os.Remove(tmp.Name())
	length, err := Prepare(file, tmp.Name())
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(tmp.Name())
	if err != nil {
		return "", err
	}
	lib, err := assets.ForProject(dir, p)
	if err != nil {
		return "", err
	}
	id := lib.MakeID("sfx " + name)
	a.Kind, a.Duration = "audio", length
	return id, keep(dir, p, id, data, a)
}

func keep(dir string, p *plan.Plan, id string, data []byte, a plan.Asset) error {
	lib, err := assets.ForProject(dir, p)
	if err != nil {
		return err
	}
	a.File, a.Fetched = "files/"+id+".flac", time.Now().Format("2006-01-02")
	if err := os.WriteFile(filepath.Join(lib.Dir, filepath.FromSlash(a.File)), data, 0o644); err != nil {
		return err
	}
	e := assets.Entry{ID: id, Asset: a}
	lib.Entries[id] = e
	if err := lib.Save(); err != nil {
		return err
	}
	assets.Keep(p, e)
	return nil
}

// Resolve copies the library sounds that edits name ("sfx:boing") into the
// project and puts their asset ids in the edits.
func Resolve(dir string, p *plan.Plan, edits []plan.Edit) error {
	for i := range edits {
		if s := edits[i].Sound; s != nil && strings.HasPrefix(s.Asset, Prefix) {
			id, err := Into(dir, p, s.Asset)
			if err != nil {
				return err
			}
			c := *s
			c.Asset = id
			edits[i].Sound = &c
		}
	}
	return nil
}

var notID = regexp.MustCompile(`[^a-z0-9]+`)

// Add puts a file into the person's own library.
func Add(file, name, use string, words []string) (Entry, error) {
	if !slices.ContainsFunc(Uses, func(u Use) bool { return u.ID == use }) {
		var ids []string
		for _, u := range Uses {
			ids = append(ids, u.ID)
		}
		return Entry{}, fmt.Errorf("say what the sound is for: %s", strings.Join(ids, ", "))
	}
	if name = strings.TrimSpace(name); name == "" {
		name = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}
	base := strings.Trim(notID.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if base == "" {
		base = "sound"
	}
	id := base
	for n := 2; ; n++ {
		if _, err := Get(id); err != nil {
			break
		}
		id = fmt.Sprintf("%s-%d", base, n)
	}
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		return Entry{}, err
	}
	length, err := Prepare(file, filepath.Join(Dir(), id+".flac"))
	if err != nil {
		return Entry{}, err
	}
	e := Entry{ID: id, Name: name, Use: use, Words: words, Len: length, License: assets.UserSuppliedLicense, Own: true}
	return e, save(append(read(os.ReadFile(filepath.Join(Dir(), "sounds.json"))), e))
}

// Remove takes a sound out of the person's own library. Videos that use it
// have their own copy.
func Remove(id string) error {
	id = strings.TrimPrefix(id, Prefix)
	own := read(os.ReadFile(filepath.Join(Dir(), "sounds.json")))
	at := slices.IndexFunc(own, func(e Entry) bool { return e.ID == id })
	if at < 0 {
		return errors.New("only your own sounds can be removed")
	}
	if err := save(slices.Delete(own, at, at+1)); err != nil {
		return err
	}
	return os.Remove(filepath.Join(Dir(), id+".flac"))
}

func save(es []Entry) error {
	data, err := json.MarshalIndent(es, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(Dir(), "sounds.json"), append(data, '\n'), 0o644)
}

// Menu lists the library for an AI, one group per line.
func Menu() string {
	var s strings.Builder
	all := All()
	for _, u := range Uses {
		var in []string
		for _, e := range all {
			if e.Use == u.ID {
				in = append(in, fmt.Sprintf("%s%s (%s, %.1f s)", Prefix, e.ID, e.Name, e.Len))
			}
		}
		if len(in) > 0 {
			fmt.Fprintf(&s, "- %s: %s: %s\n", u.Name, u.When, strings.Join(in, ", "))
		}
	}
	return s.String()
}
