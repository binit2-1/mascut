// Package news lists what was published in the last hours, from two sources
// that are free and open to programs: GDELT, which reads news sites all over
// the world every 15 minutes, and Hacker News.
package news

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Item is one article somebody published.
type Item struct {
	Title  string
	URL    string
	Outlet string // the site's address
	Seen   time.Time
}

// Age says how old it is, the way a person would.
func (i Item) Age(now time.Time) string {
	d := now.Sub(i.Seen)
	switch {
	case d < 90*time.Minute:
		return fmt.Sprintf("%d minutes ago", max(1, int(d.Minutes())))
	case d < 36*time.Hour:
		return fmt.Sprintf("%d hours ago", int(d.Hours()+0.5))
	}
	return fmt.Sprintf("%d days ago", int(d.Hours()/24+0.5))
}

var (
	gdelt      = "https://api.gdeltproject.org/api/v2/doc/doc"
	hackerNews = "https://hn.algolia.com/api/v1/search_by_date"
	client     = &http.Client{Timeout: 15 * time.Second} // GDELT is often busy: do not wait long
)

// Latest lists articles about query from the last hours, newest first. An
// error says which source did not answer; what the other found still counts.
func Latest(ctx context.Context, query string, hours int) ([]Item, error) {
	query = plain(query)
	if query == "" {
		return nil, errors.New("no words to search the news for")
	}
	var out [2][]Item
	var errs [2]error
	var wg sync.WaitGroup
	for i, from := range []func(context.Context, string, int) ([]Item, error){fromGDELT, fromHackerNews} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i], errs[i] = from(ctx, query, hours)
		}()
	}
	wg.Wait()
	all := unique(append(out[0], out[1]...))
	return all, errors.Join(errs[0], errs[1])
}

func unique(items []Item) []Item {
	sort.SliceStable(items, func(i, j int) bool { return items[i].Seen.After(items[j].Seen) })
	seen := map[string]bool{}
	var out []Item
	for _, it := range items {
		// The same agency story runs on dozens of sites.
		if t := strings.Join(words(it.Title), " "); t != "" && !seen[t] {
			seen[t] = true
			out = append(out, it)
		}
	}
	return out
}

func get(ctx context.Context, address string, q url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", address+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mascut/0.1")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err == nil && resp.StatusCode != 200 {
		err = fmt.Errorf("%s: HTTP %d", req.URL.Host, resp.StatusCode)
	}
	return data, err
}

func fromGDELT(ctx context.Context, query string, hours int) ([]Item, error) {
	q := url.Values{"query": {query + " sourcelang:english"}, "mode": {"artlist"}, "format": {"json"},
		"timespan": {fmt.Sprintf("%dh", hours)}, "sort": {"datedesc"}, "maxrecords": {"60"}}
	data, err := get(ctx, gdelt, q)
	if err != nil {
		return nil, err
	}
	var r struct {
		Articles []struct{ URL, Title, Domain, SeenDate string }
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(data, &r); err != nil {
		// Problems with the words come back as a sentence, not as JSON.
		return nil, fmt.Errorf("GDELT: %s", strings.TrimSpace(string(data[:min(160, len(data))])))
	}
	var out []Item
	for _, a := range r.Articles {
		t, _ := time.Parse("20060102T150405Z", a.SeenDate)
		out = append(out, Item{Title: tidy(a.Title), URL: a.URL, Outlet: a.Domain, Seen: t})
	}
	return out, nil
}

func fromHackerNews(ctx context.Context, query string, hours int) ([]Item, error) {
	since := time.Now().Add(-time.Duration(hours) * time.Hour).Unix()
	data, err := get(ctx, hackerNews, url.Values{"query": {query}, "tags": {"story"}, "hitsPerPage": {"30"},
		"numericFilters": {fmt.Sprintf("created_at_i>%d", since)}})
	if err != nil {
		return nil, err
	}
	var r struct {
		Hits []struct {
			Title, URL string
			At         int64 `json:"created_at_i"`
		}
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("Hacker News: %w", err)
	}
	var out []Item
	for _, h := range r.Hits {
		u, err := url.Parse(h.URL)
		if err != nil || u.Host == "" {
			continue
		}
		out = append(out, Item{Title: h.Title, URL: h.URL, Outlet: strings.TrimPrefix(u.Host, "www."), Seen: time.Unix(h.At, 0)})
	}
	return out, nil
}

var (
	// GDELT puts spaces around punctuation: "4 - day streak , says Reuters".
	before = regexp.MustCompile(`\s+([,.;:!?%'’)])`)
	hyphen = regexp.MustCompile(`(\w) - (\w)`)
	odd    = regexp.MustCompile(`[^\p{L}\p{M}\p{N} .-]+`)
)

func tidy(s string) string {
	return hyphen.ReplaceAllString(before.ReplaceAllString(strings.TrimSpace(s), "$1"), "$1-$2")
}

// plain leaves only words, so nothing is read as a search command.
func plain(s string) string {
	var out []string
	for _, w := range strings.Fields(odd.ReplaceAllString(s, " ")) {
		w = strings.Trim(w, ".-")
		if len([]rune(w)) > 1 && len(out) < 6 { // GDELT refuses very short words
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	})
}

// Same reports whether two headlines are the same one, give or take the
// outlet's name, a shortened end or a word changed later.
func Same(a, b string) bool { return Overlap(a, b) >= 0.8 }

// Overlap is how much of the shorter headline's words are in the other one.
func Overlap(a, b string) float64 {
	x, y := words(a), words(b)
	if len(x) > len(y) {
		x, y = y, x
	}
	if len(x) < 3 {
		if len(x) > 0 && strings.Join(x, " ") == strings.Join(y, " ") {
			return 1
		}
		return 0
	}
	left := map[string]int{}
	for _, w := range y {
		left[w]++
	}
	hit := 0
	for _, w := range x {
		if left[w] > 0 {
			left[w]--
			hit++
		}
	}
	return float64(hit) / float64(len(x))
}
