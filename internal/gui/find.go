package gui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
)

// FoundItem is one search result as the page shows it.
type FoundItem struct {
	Ref     string  `json:"ref"`
	Title   string  `json:"title"`
	Kind    string  `json:"kind"`
	Preview string  `json:"preview"`
	Author  string  `json:"author"`
	Source  string  `json:"source"`
	License string  `json:"license"`
	Unknown bool    `json:"unknown"`           // nobody checked who owns it
	Seconds float64 `json:"seconds,omitempty"` // of a sound or song
}

// FoundMedia is the answer to a search.
type FoundMedia struct {
	Items  []FoundItem `json:"items"`
	NoKey  []string    `json:"noKey"`  // sources that need a key first
	Failed []string    `json:"failed"` // sources that did not answer, and why
}

// found remembers results, so the page only ever names one of them and never
// sends an address to download.
type found struct {
	sync.Mutex
	items  map[string]assets.Result
	adding sync.Mutex // two downloads at once would overwrite each other's manifest
}

// Where to look for each kind, best first.
var findIn = map[string][]string{
	"photo":   {"unsplash", "pexels", "wikipedia", "pixabay", "openverse", "wikimedia"},
	"video":   {"pexels", "pixabay", "wikimedia"},
	"gif":     {"giphy"},
	"sticker": {"giphy"},
}

const (
	findEach = 12               // results from each source
	findWait = 15 * time.Second // a slow source does not hold up the others
)

// FindMedia searches every free source for a kind at the same time, or only
// the named one. "web" is the whole internet and must be asked for by name.
func (s *Service) FindMedia(ctx context.Context, query, kind, source string) (FoundMedia, error) {
	out := FoundMedia{Items: []FoundItem{}, NoKey: []string{}, Failed: []string{}}
	query = strings.TrimSpace(query)
	names, ok := findIn[kind]
	switch {
	case query == "":
		return out, errors.New("type what to look for")
	case !ok:
		return out, fmt.Errorf("unknown kind of media %q", kind)
	case source == "web" && kind == "photo":
		names = []string{"web"}
	case source != "" && !slices.Contains(names, source):
		return out, fmt.Errorf("%s has no %ss", sourceName(source), kind)
	case source != "":
		names = []string{source}
	}
	want := map[string]string{"photo": "image"}[kind]
	if want == "" {
		want = kind
	}
	each := findEach
	if len(names) == 1 {
		each = 30
	}
	type answer struct {
		rs  []assets.Result
		err error
	}
	var waits []chan answer
	var asked []string
	for _, n := range names {
		p, err := assets.ProviderByName(n)
		if err != nil {
			out.NoKey = append(out.NoKey, sourceName(n))
			continue
		}
		ch := make(chan answer, 1)
		go func() {
			rs, err := p.Search(query, want, each)
			ch <- answer{rs, err}
		}()
		waits, asked = append(waits, ch), append(asked, n)
	}
	ctx, stop := context.WithTimeout(ctx, findWait)
	defer stop()
	var lists [][]assets.Result
	for i, ch := range waits {
		select {
		case a := <-ch:
			if a.err != nil {
				why := ": " + a.err.Error()
				if busy := (*assets.Busy)(nil); errors.As(a.err, &busy) {
					why = " is busy, try it again later"
				}
				out.Failed = append(out.Failed, sourceName(asked[i])+why)
			}
			lists = append(lists, a.rs)
		case <-ctx.Done():
			out.Failed = append(out.Failed, sourceName(asked[i])+" took too long")
		}
	}
	s.found.Lock()
	defer s.found.Unlock()
	if s.found.items == nil || len(s.found.items) > 2000 {
		s.found.items = map[string]assets.Result{}
	}
	for i, more := 0, true; more; i++ { // one from each source in turn
		more = false
		for _, l := range lists {
			if i >= len(l) {
				continue
			}
			more = true
			r := l[i]
			if r.DownloadURL == "" || !fits(kind, r.Kind) || slices.ContainsFunc(out.Items, func(f FoundItem) bool { return f.Ref == r.Ref() }) {
				continue
			}
			s.found.items[r.Ref()] = r
			out.Items = append(out.Items, FoundItem{Ref: r.Ref(), Title: r.Title, Kind: kind, Preview: r.PreviewURL, Author: r.Author,
				Source: sourceName(r.Provider), License: r.License, Unknown: r.License != "" && !plan.Asset{License: r.License}.Verified()})
		}
	}
	return out, nil
}

// fits leaves out what was not asked for: Wikimedia mixes kinds, and Giphy
// sends its GIFs as small videos.
func fits(kind, got string) bool {
	switch kind {
	case "photo":
		return got == "image"
	case "video":
		return got == "video"
	}
	return got == "gif" || got == "video"
}

func sourceName(id string) string {
	switch id {
	case "wikipedia":
		return "Wikipedia"
	case "wikimedia":
		return "Wikimedia"
	case "openverse":
		return "Openverse"
	case "archive.org":
		return "Internet Archive"
	case "web":
		return "The web"
	}
	if c, err := connection(id); err == nil {
		return c.Name
	}
	return id
}

func (s *Service) foundResult(ref string) (assets.Result, error) {
	s.found.Lock()
	defer s.found.Unlock()
	r, ok := s.found.items[ref]
	if !ok {
		return r, errors.New("search again: this result is no longer known")
	}
	return r, nil
}

// FoundPage is the page a result comes from.
func (s *Service) FoundPage(ref string) string {
	r, err := s.foundResult(ref)
	if err != nil || !strings.HasPrefix(r.PageURL, "https://") && !strings.HasPrefix(r.PageURL, "http://") {
		return ""
	}
	return r.PageURL
}

// AddFound downloads a result into the project and puts it on the video at a
// time: as its own shot, or over on top of what is there. One undo step.
func (s *Service) AddFound(dir, ref string, at float64, over bool) (EditResult, error) {
	r, err := s.foundResult(ref)
	if err != nil {
		return EditResult{}, err
	}
	if p, err := assets.ProviderByName(r.Provider); err == nil {
		if full, err := p.Get(r.ID); err == nil { // also tells Unsplash it is used
			r = full
		}
	}
	s.found.adding.Lock()
	defer s.found.adding.Unlock()
	_, pl, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	// The download can take a while, so the project stays free for other edits.
	library, err := assets.ForProject(dir, pl)
	if err != nil {
		return EditResult{}, err
	}
	e, err := library.AddResult(r, assets.AddOptions{})
	if err != nil {
		return EditResult{}, err
	}
	edit := plan.Edit{Op: "insert", Start: at, End: at + 1.5}
	if over {
		edit.Overlay = &plan.Overlay{Type: "image", Asset: e.ID, Scale: 30}
	} else {
		edit.Visual = &plan.Visual{Type: "image", Asset: e.ID}
		if e.Kind == "video" || e.Kind == "gif" {
			edit.Visual.Type = "footage"
		}
	}
	return s.changePlan(dir, "", func(pl *plan.Plan) (plan.Ref, error) {
		assets.Keep(pl, e)
		refs, err := pl.ApplyAll([]plan.Edit{edit})
		if err != nil || len(refs) == 0 {
			return plan.Ref{}, err
		}
		return refs[0], nil
	})
}
