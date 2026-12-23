package assets

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/run"
)

// Article is what a page says about itself once it is really open.
type Article struct {
	URL       string // where it ended up
	Title     string // the headline
	Outlet    string
	Published string // as the page gives it, usually ISO 8601
	Text      string // the first paragraphs
	Body      string // all words on the page, to look quotes up in
	Shot      string // library id of its screenshot, or ""
}

// Blocked means a site answered, but not with its page: a robot check, a
// login, or a refusal. The article may well be real.
type Blocked struct{ Host, Why string }

func (b *Blocked) Error() string { return b.Host + " does not show this page to programs: " + b.Why }

type pageInfo struct {
	Host, URL, Title, H1, OG, Site, Published, Text, Body string
	Status, Length                                        int
	Styled                                                bool // its style sheets and fonts are there
	Rect                                                  []float64
}

const readPage = `(() => {
  const meta = (...ks) => { for (const k of ks) { const e = document.querySelector('meta[property="'+k+'"],meta[name="'+k+'"]'); if (e && e.content) return e.content.trim(); } return ""; };
  const seen = e => { const r = e.getBoundingClientRect(); return r.width > 40 && r.height > 10; };
  // Some pages have several big titles; the one the page calls itself is meant.
  const hs = [...document.querySelectorAll("article h1, main h1, h1")].filter(e => seen(e) && e.innerText.trim());
  const flat = s => s.toLowerCase().replace(/\s+/g, " ").trim(), own = flat(meta("citation_title", "og:title"));
  const h = hs.find(e => { const t = flat(e.innerText); return own && t.length > 5 && (own.includes(t) || t.includes(own)); }) || hs[0];
  // A link such as docs/page#channels points at a part of the page: show that part.
  let part = null;
  try { part = location.hash.length > 1 ? document.getElementById(decodeURIComponent(location.hash.slice(1))) || document.querySelector('a[name="' + CSS.escape(location.hash.slice(1)) + '"]') : null; } catch {}
  if (part && !seen(part)) part = part.closest("h1,h2,h3,h4,section,dt,div");
  let text = "";
  for (const p of document.querySelectorAll("article p, main p, p")) {
    const t = p.innerText.trim(); if (t.length > 60 && !text.includes(t)) text += t + "\n"; if (text.length > 3000) break;
  }
  const ld = [...document.querySelectorAll('script[type="application/ld+json"]')].map(s => (s.textContent.match(/"datePublished"\s*:\s*"([^"]+)"/) || [])[1]).find(Boolean);
  const time = document.querySelector("article time[datetime], time[datetime]");
  const at = part && seen(part) ? part : h, r = at && at.getBoundingClientRect(), nav = performance.getEntriesByType("navigation")[0];
  return {Host: location.hostname, URL: (document.querySelector('link[rel=canonical]') || {}).href || location.href, Title: document.title,
    H1: h ? h.innerText.trim().replace(/\s+/g, " ") : "", OG: meta("og:title", "twitter:title"), Site: meta("og:site_name"),
    Published: meta("article:published_time", "datePublished", "date") || ld || (time ? time.getAttribute("datetime") : ""), Text: text.slice(0, 3000), Body: (document.body ? document.body.innerText : "").replace(/\s+/g, " ").slice(0, 60000),
    Styled: document.fonts.status === "loaded" && [...document.querySelectorAll('link[rel~="stylesheet"]')].every(l => l.sheet || l.disabled || (l.media && !matchMedia(l.media).matches)),
    Status: (nav && nav.responseStatus) || 0, Length: document.body ? document.body.innerText.trim().length : 0,
    Rect: r ? [r.left + scrollX, r.top + scrollY, r.width, r.height, parseFloat(getComputedStyle(at).fontSize)] : null};
})()`

// clearPage takes away what lies over a page (cookie questions, sign-up
// boxes, sticky bars) without agreeing to anything.
const clearPage = `(() => {
  const h = [...document.querySelectorAll("article h1, main h1, h1")].filter(e => e.innerText.trim());
  for (const e of document.querySelectorAll("body *")) {
    const p = getComputedStyle(e).position;
    if ((p === "fixed" || p === "sticky") && !h.some(x => e.contains(x))) e.style.setProperty("display", "none", "important");
  }
  for (const e of document.querySelectorAll("dialog[open]")) e.close();
  for (const e of [document.documentElement, document.body]) { e.style.setProperty("overflow", "visible", "important"); e.style.setProperty("filter", "none", "important"); }
})()`

var wall = regexp.MustCompile(`(?i)captcha|are you (a )?(human|robot)|verify(ing)? (that )?you are (a )?human|not a robot|just a moment|access (to this page has been )?denied|attention required|unusual traffic|pardon our interruption|enable javascript and cookies|security check|request blocked`)

// problem says why an open page is not the page that was asked for.
func (p pageInfo) problem() error {
	switch {
	case p.Status == 404 || p.Status == 410:
		return fmt.Errorf("%s has no such page (HTTP %d)", p.Host, p.Status)
	case p.Status == 401 || p.Status == 403 || p.Status == 429 || p.Status == 451:
		return &Blocked{p.Host, fmt.Sprintf("HTTP %d", p.Status)}
	case p.Status >= 400:
		return fmt.Errorf("%s could not show the page (HTTP %d)", p.Host, p.Status)
	case wall.MatchString(p.Title), p.Length < 2500 && wall.MatchString(p.H1+" "+p.Text):
		return &Blocked{p.Host, "it asks for a robot check"}
	case p.Length < 80:
		return &Blocked{p.Host, "the page stays empty"}
	case regexp.MustCompile(`(?i)\b(404|page not found|page (isn.t|is not) available)\b`).MatchString(p.Title + " " + p.H1):
		return fmt.Errorf("%s has no such page", p.Host)
	}
	return nil
}

// headline is the article's own title, without the site's name behind it.
func (p pageInfo) headline() string {
	t := firstNonEmpty(p.H1, p.OG, p.Title)
	// A short h1 is often the section or the logo.
	if p.OG != "" && len(strings.Fields(p.H1)) < 4 {
		t = p.OG
	}
	for _, sep := range []string{" | ", " - ", " – ", " — "} {
		if i := strings.LastIndex(t, sep); i > 0 && p.Site != "" && strings.EqualFold(strings.TrimSpace(t[i+len(sep):]), p.Site) {
			t = t[:i]
		}
	}
	return strings.TrimSpace(t)
}

// publicPage refuses addresses on this computer or its network.
func publicPage(ctx context.Context, page string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(page))
	if err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return nil, fmt.Errorf("not an http(s) URL: %q", page)
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", u.Hostname())
	if err != nil {
		return nil, fmt.Errorf("%s could not be found: check the link and the internet connection", u.Hostname())
	}
	for _, ip := range ips {
		if !public(ip.Unmap()) {
			return nil, fmt.Errorf("%s is not on the public internet", u.Hostname())
		}
	}
	return u, nil
}

// PublicPage refuses addresses on this computer or its network.
func PublicPage(ctx context.Context, page string) error {
	_, err := publicPage(ctx, page)
	return err
}

// openPage loads a page and waits until it has something to show.
func openPage(ctx context.Context, page string, w, h int, scale float64) (*run.Chrome, pageInfo, error) {
	return loadPage(ctx, page, w, h, scale, "", false)
}

// OpenPage opens a page to record it. first runs in every page before its own
// scripts. local allows addresses on this computer, for a person's own project.
func OpenPage(ctx context.Context, page string, w, h int, scale float64, first string, local bool) (c *run.Chrome, title string, err error) {
	if !local {
		if _, err := publicPage(ctx, page); err != nil {
			return nil, "", err
		}
	}
	c, p, err := loadPage(ctx, page, w, h, scale, first, local)
	return c, firstNonEmpty(p.Title, p.H1, p.Host), err
}

func loadPage(ctx context.Context, page string, w, h int, scale float64, first string, local bool) (*run.Chrome, pageInfo, error) {
	var p pageInfo
	c, err := run.StartChromeContext(ctx, w, h)
	if err != nil {
		return nil, p, err
	}
	fail := func(err error) (*run.Chrome, pageInfo, error) { c.Close(); return nil, p, err }
	if err := c.Call("Emulation.setDeviceMetricsOverride", map[string]any{
		"width": w, "height": h, "deviceScaleFactor": scale, "mobile": false}, nil); err != nil {
		return fail(err)
	}
	if first != "" {
		if err := c.Call("Page.enable", nil, nil); err != nil {
			return fail(err)
		}
		if err := c.Call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": first}, nil); err != nil {
			return fail(err)
		}
	}
	if err := c.Navigate(page); err != nil {
		return fail(err)
	}
	read := func() bool {
		v, err := c.Eval(readPage)
		var q pageInfo
		if err != nil || json.Unmarshal(v, &q) != nil || q.Host == "" { // still on its way
			return false
		}
		p = q
		return true
	}
	// Ads can keep a page loading for ever, so its words decide.
	deadline, ready := time.Now().Add(25*time.Second), time.Time{}
	for time.Now().Before(deadline) && ctx.Err() == nil {
		time.Sleep(400 * time.Millisecond)
		if !read() {
			continue
		}
		v, _ := c.Eval(`document.readyState`)
		late := time.Until(deadline) < 11*time.Second // a style that never comes
		if ready.IsZero() && (p.Styled || late) && (p.H1 != "" && p.Text != "" || strings.Contains(string(v), "complete")) {
			ready = time.Now()
		}
		if !ready.IsZero() && time.Since(ready) > 2500*time.Millisecond && (local || p.Length >= 80 || time.Since(ready) > 8*time.Second) {
			break
		}
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	if p.Host == "" {
		return fail(errors.New("the page did not load"))
	}
	if p.Host == "chromewebdata" { // Chrome's own page about an error
		return fail(fmt.Errorf("%s could not be reached: check the link and the internet connection", page))
	}
	if local {
		return c, p, nil
	}
	if _, err := publicPage(ctx, "https://"+p.Host); err != nil { // it may have been sent elsewhere
		return fail(err)
	}
	if err := p.problem(); err != nil {
		return fail(err)
	}
	return c, p, nil
}

// Article opens a page (news, documentation, a repository, a paper), reads its headline, outlet and date from the
// page itself, and keeps a screenshot of the headline in the frame's shape.
// It returns an error when the page is not there or not shown to programs.
func (l *Library) Article(ctx context.Context, page string, width, height int, o AddOptions) (Article, error) {
	u, err := publicPage(ctx, page)
	if err != nil {
		return Article{}, err
	}
	// About 1200 points wide, or like a phone for upright videos: pages
	// arrange themselves for that, and the headline stays large.
	w := 1200
	if height > width {
		w = 620
	}
	h := w * height / width
	c, p, err := openPage(ctx, page, w, h, float64(width)/float64(w))
	if err != nil {
		return Article{}, err
	}
	defer c.Close()
	a := Article{URL: p.URL, Title: p.headline(), Outlet: firstNonEmpty(p.Site, strings.TrimPrefix(p.Host, "www.")), Published: p.Published, Text: p.Text, Body: p.Body}
	if a.Title == "" {
		return Article{}, fmt.Errorf("%s has no headline to show", page)
	}
	if v, err := url.Parse(a.URL); err != nil || strings.TrimPrefix(v.Hostname(), "www.") != strings.TrimPrefix(p.Host, "www.") {
		a.URL = page
	}
	if len(p.Rect) != 5 { // nothing to point the camera at
		return a, nil
	}
	// Documentation is often set small. A narrower page makes it large enough
	// to read in a video.
	if near := max(760, int(p.Rect[4]/0.026)); near < w {
		w, h = near, near*height/width
		_ = c.Call("Emulation.setDeviceMetricsOverride", map[string]any{
			"width": w, "height": h, "deviceScaleFactor": float64(width) / float64(w), "mobile": false}, nil)
		time.Sleep(700 * time.Millisecond)
	}
	_, _ = c.Eval(clearPage)
	// The video zooms in slowly, so words may not start at the very edge.
	_, _ = c.Eval(`(() => { const ps = [...document.querySelectorAll("p, h1, h2, h3, pre")].filter(e => e.getBoundingClientRect().width > innerWidth * 0.3);
		if (ps.some(e => e.getBoundingClientRect().left < innerWidth * 0.05)) {
			const s = document.documentElement.style;
			s.setProperty("box-sizing", "border-box", "important"); s.setProperty("padding", "0 6%", "important");
		} })()`)
	time.Sleep(500 * time.Millisecond)
	var after pageInfo
	if v, err := c.Eval(readPage); err != nil || json.Unmarshal(v, &after) != nil || len(after.Rect) != 5 {
		return a, nil
	}
	top := max(0, after.Rect[1]-float64(h)*0.16)
	_, _ = c.Eval(fmt.Sprintf(`scrollTo(0, %f)`, top)) // pictures below load when they are near
	time.Sleep(1200 * time.Millisecond)
	var buf bytes.Buffer
	if err := c.ScreenshotPNG(&buf, nil); err != nil {
		return a, nil
	}
	id := firstNonEmpty(o.ID, l.MakeID(u.Host+strings.ReplaceAll(u.Path, "/", "-")))
	rel := filepath.Join("files", id+".png")
	if err := writeFile(filepath.Join(l.Dir, rel), buf.Bytes()); err != nil {
		return a, err
	}
	a.Shot = id
	return a, l.Put(Entry{ID: id, Title: a.Title, Tags: o.Tags, Asset: plan.Asset{File: rel, Kind: "image", Source: "screenshot",
		SourceURL: page, License: "screenshot of a public page (unverified)", Author: a.Outlet, Fetched: today()}})
}

var markup = regexp.MustCompile(`<[^>]*>`)

// Post reads a post on X through the site's own embed service, which is open
// to programs. It returns who wrote it and what it says.
func Post(ctx context.Context, link string) (author, text string, err error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://publish.twitter.com/oembed?omit_script=1&url="+url.QueryEscape(link), nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := webClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("the post could not be found (HTTP %d)", resp.StatusCode)
	}
	var r struct {
		Author string `json:"author_name"`
		HTML   string `json:"html"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil {
		return "", "", err
	}
	body, _, _ := strings.Cut(r.HTML, "</p>")
	return r.Author, strings.TrimSpace(html.UnescapeString(markup.ReplaceAllString(strings.ReplaceAll(body, "<br>", "\n"), ""))), nil
}

// IsPost reports whether a link leads to a post on X.
func IsPost(link string) bool {
	u, err := url.Parse(link)
	if err != nil {
		return false
	}
	h := strings.TrimPrefix(strings.TrimPrefix(u.Hostname(), "www."), "mobile.")
	return (h == "x.com" || h == "twitter.com") && strings.Contains(u.Path, "/status/")
}
