package assets

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// Result is one search hit from a provider. Ref ("provider:id") is what you
// pass to `mascut assets add`.
type Result struct {
	Provider    string
	ID          string
	Title       string
	Kind        string // image | gif | video
	DownloadURL string
	Size        int64   // bytes, when the provider says
	Clear       bool    // moving picture with a transparent background
	Seconds     float64 // length of audio, when the provider says
	ThumbURL    string  // a smaller copy for choosing between results
	PreviewURL  string  // for showing it in a list; ThumbURL is what drafts judge
	PageURL     string
	Author      string
	License     string
	// trackURL is pinged before downloading (Unsplash requires this).
	trackURL string
}

func (r Result) Ref() string { return r.Provider + ":" + r.ID }

// Provider searches one licensed source and fetches items by id.
type Provider struct {
	Name    string
	EnvKey  string // environment variable holding the API key ("" = keyless)
	Terms   string // where the license/attribution terms live
	search  func(c *client, q, kind string, n int) ([]Result, error)
	get     func(c *client, id string) (Result, error)
	apiKey  string
	baseURL string // overridable in tests
}

// Providers lists the licensed sources, most permissive first.
var Providers = []*Provider{
	{Name: "openverse", Terms: "https://openverse.org/terms (per-item Creative Commons license)", search: openverseSearch, get: openverseGet, baseURL: "https://api.openverse.org"},
	{Name: "wikipedia", Terms: "https://commons.wikimedia.org/wiki/Commons:Reusing_content_outside_Wikimedia (per-file license)", search: wikipediaSearch, get: wikimediaFile, baseURL: "https://en.wikipedia.org"},
	{Name: "wikimedia", Terms: "https://commons.wikimedia.org/wiki/Commons:Reusing_content_outside_Wikimedia (per-file license)", search: wikimediaSearch, get: wikimediaGet, baseURL: "https://commons.wikimedia.org"},
	{Name: "pexels", EnvKey: "PEXELS_API_KEY", Terms: "https://www.pexels.com/license/ (free use; credit appreciated; no selling unaltered copies)", search: pexelsSearch, get: pexelsGet, baseURL: "https://api.pexels.com"},
	{Name: "pixabay", EnvKey: "PIXABAY_API_KEY", Terms: "https://pixabay.com/service/license-summary/ (free use; no selling unaltered copies)", search: pixabaySearch, get: pixabayGet, baseURL: "https://pixabay.com"},
	{Name: "unsplash", EnvKey: "UNSPLASH_ACCESS_KEY", Terms: "https://unsplash.com/license and API guidelines (credit photographer + Unsplash)", search: unsplashSearch, get: unsplashGet, baseURL: "https://api.unsplash.com"},
	webProvider,
	{Name: "giphy", EnvKey: "GIPHY_API_KEY", Terms: "https://support.giphy.com/hc/en-us/articles/360020027752-GIPHY-Terms-of-Service (show 'Powered by GIPHY'; content may be third-party IP)", search: giphySearch, get: giphyGet, baseURL: "https://api.giphy.com"},
}

// ProviderByName returns a provider with its API key loaded from the
// environment, or an error explaining which variable to set.
func ProviderByName(name string) (*Provider, error) {
	for _, p := range Providers {
		if p.Name == name {
			cp := *p
			if cp.EnvKey != "" {
				cp.apiKey = os.Getenv(cp.EnvKey)
				if cp.apiKey == "" {
					return nil, &NoKey{name, cp.EnvKey}
				}
			}
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("unknown provider %q (openverse, wikipedia, wikimedia, pexels, pixabay, unsplash, giphy, web)", name)
}

// Search runs a query. kind is "image", "gif" or "video" ("" = provider default).
func (p *Provider) Search(q, kind string, n int) ([]Result, error) {
	return p.search(p.client(), q, kind, n)
}

// Get fetches one item by id (as returned in a Result).
func (p *Provider) Get(id string) (Result, error) {
	return p.get(p.client(), id)
}

func (p *Provider) client() *client {
	return &client{base: p.baseURL, key: p.apiKey, http: &http.Client{Timeout: 30 * time.Second}}
}

// --- HTTP helper ---------------------------------------------------------

type client struct {
	base, key string
	http      *http.Client
}

// userAgent is deliberately generic: no personal details leave the machine.
const userAgent = "mascut/0.1 (local asset library)"

func (c *client) getJSON(at string, q url.Values, header map[string]string, v any) error {
	u := c.base + at
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	for k, val := range header {
		req.Header.Set(k, val)
	}
	resp, err := polite(c.http, req)
	if busy := (*Busy)(nil); errors.As(err, &busy) {
		return busy
	}
	if busy := (*Busy)(nil); errors.As(err, &busy) {
		return busy
	}
	if err != nil {
		return errors.New(redact(err.Error(), c.key)) // the address can hold the key
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s: HTTP %d: %.200s", at, resp.StatusCode, redact(string(body), c.key))
	}
	return json.Unmarshal(body, v)
}

func redact(s, secret string) string {
	if secret == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, "***")
}

// --- Openverse (CC-licensed images, keyless) ------------------------------

type ovImage struct {
	ID                string `json:"id"`
	Title             string `json:"title"`
	URL               string `json:"url"`
	Creator           string `json:"creator"`
	License           string `json:"license"`
	LicenseVersion    string `json:"license_version"`
	ForeignLandingURL string `json:"foreign_landing_url"`
	Thumbnail         string `json:"thumbnail"`
}

func (o ovImage) result() Result {
	lic := "CC " + strings.ToUpper(o.License) + " " + o.LicenseVersion
	if o.License == "cc0" || o.License == "pdm" {
		lic = strings.ToUpper(o.License)
	}
	return Result{Provider: "openverse", ID: o.ID, Title: o.Title, Kind: "image", DownloadURL: o.URL, PreviewURL: o.Thumbnail,
		PageURL: o.ForeignLandingURL, Author: o.Creator, License: strings.TrimSpace(lic)}
}

func openverseSearch(c *client, q, kind string, n int) ([]Result, error) {
	if kind == "sound" || kind == "music" {
		return openverseAudio(c, q, kind, n)
	}
	var r struct{ Results []ovImage }
	// Only licenses that allow commercial use and modification (videos are edits).
	err := c.getJSON("/v1/images/", url.Values{"q": {q}, "page_size": {fmt.Sprint(n)},
		"license_type": {"commercial,modification"}}, nil, &r)
	var out []Result
	for _, o := range r.Results {
		out = append(out, o.result())
	}
	return out, err
}

func openverseGet(c *client, id string) (Result, error) {
	if of, ok := strings.CutPrefix(id, "audio/"); ok {
		var o ovAudio
		err := c.getJSON("/v1/audio/"+url.PathEscape(of)+"/", nil, nil, &o)
		return o.audio(), err
	}
	var o ovImage
	err := c.getJSON("/v1/images/"+url.PathEscape(id)+"/", nil, nil, &o)
	return o.result(), err
}

// --- Wikimedia Commons (keyless, per-file license) -------------------------

type wmResponse struct {
	Query struct {
		Pages map[string]struct {
			Title     string
			ImageInfo []struct {
				URL            string  `json:"url"`
				ThumbURL       string  `json:"thumburl"`
				DescriptionURL string  `json:"descriptionurl"`
				Mime           string  `json:"mime"`
				Size           int64   `json:"size"`
				Duration       float64 `json:"duration"`
				ExtMetadata    map[string]struct {
					Value string `json:"value"`
				} `json:"extmetadata"`
			} `json:"imageinfo"`
		}
	}
	Error *struct{ Info string }
}

var tags = regexp.MustCompile(`<[^>]+>`)

func (w wmResponse) results() ([]Result, error) {
	if w.Error != nil {
		return nil, fmt.Errorf("wikimedia: %s", w.Error.Info)
	}
	var out []Result
	for _, p := range w.Query.Pages {
		if len(p.ImageInfo) == 0 {
			continue
		}
		ii := p.ImageInfo[0]
		sound := strings.HasPrefix(ii.Mime, "audio/") || ii.Mime == "application/ogg"
		if !strings.HasPrefix(ii.Mime, "image/") && !strings.HasPrefix(ii.Mime, "video/") && !sound {
			continue // PDFs and office files
		}
		kind, thumb := "image", ""
		if ii.ThumbURL != "" && ii.Mime != "image/gif" && strings.HasPrefix(ii.Mime, "image/") {
			thumb = ii.ThumbURL
		}
		switch {
		case ii.Mime == "image/gif":
			kind = "gif"
		case strings.HasPrefix(ii.Mime, "video/"):
			kind = "video"
		case sound:
			kind, ii.ThumbURL = "audio", ii.URL // to listen to
		}
		out = append(out, Result{Provider: "wikimedia", Seconds: ii.Duration, Size: ii.Size, ID: p.Title, Title: strings.TrimPrefix(p.Title, "File:"),
			Kind: kind, DownloadURL: ii.URL, ThumbURL: thumb, PreviewURL: ii.ThumbURL, PageURL: ii.DescriptionURL,
			Author:  strings.TrimSpace(tags.ReplaceAllString(ii.ExtMetadata["Artist"].Value, "")),
			License: ii.ExtMetadata["LicenseShortName"].Value})
	}
	return out, nil
}

// The widths are ones Wikimedia keeps ready: small to choose, large to use.
// Originals can be 100 MP scans, and fetching them is what it limits first.
func wikimediaParams(width string) url.Values {
	return url.Values{"action": {"query"}, "format": {"json"}, "prop": {"imageinfo"},
		"iiprop": {"url|mime|size|extmetadata"}, "iiurlwidth": {width}, "iiextmetadatafilter": {"LicenseShortName|Artist"}}
}

func wikimediaSearch(c *client, q, kind string, n int) ([]Result, error) {
	v := wikimediaParams("500")
	v.Set("generator", "search")
	v.Set("gsrsearch", q)
	v.Set("gsrnamespace", "6")
	v.Set("gsrlimit", fmt.Sprint(n))
	switch kind {
	case "video":
		v.Set("gsrsearch", q+" filetype:video")
	case "sound":
		v.Set("gsrsearch", q+" filetype:audio -intitle:LL -intitle:\"en us\"")
	case "music":
		v.Set("gsrsearch", q+" music filetype:audio")
	}
	if until := busyUntil.Load(); until != nil && time.Now().Before(*until) {
		return nil, &Busy{"the search of Wikimedia Commons", *until}
	}
	var r wmResponse
	if err := c.getJSON("/w/api.php", v, nil, &r); err != nil {
		return nil, err
	}
	if r.Error != nil && strings.Contains(r.Error.Info, "busy") {
		// This lasts for minutes, so waiting for it only holds everyone up.
		t := time.Now().Add(time.Minute)
		busyUntil.Store(&t)
		return nil, &Busy{"the search of Wikimedia Commons", t}
	}
	rs, err := r.results()
	heard := kind == "sound" || kind == "music"
	return slices.DeleteFunc(rs, func(r Result) bool { return (r.Kind == "audio") != heard }), err
}

// busyUntil is when Wikimedia's search is worth another try.
var busyUntil atomic.Pointer[time.Time]

// wikipediaSearch finds the pictures of the article a name belongs to: quick,
// and nearly always the right person, company or product. It does not use the
// search machines of Wikimedia Commons, which are often too busy.
func wikipediaSearch(c *client, q, kind string, n int) ([]Result, error) {
	if kind == "video" || kind == "gif" {
		return nil, nil
	}
	var r struct {
		Query struct {
			Pages map[string]struct {
				Title     string
				Index     int
				PageImage string `json:"pageimage"`
				Thumbnail struct{ Source string }
			}
		}
	}
	if err := c.getJSON("/w/api.php", url.Values{"action": {"query"}, "format": {"json"}, "redirects": {"1"}, "generator": {"prefixsearch"},
		"gpssearch": {q}, "gpslimit": {"3"}, "prop": {"pageimages"}, "piprop": {"name|thumbnail"}, "pithumbsize": {"500"}}, nil, &r); err != nil {
		return nil, err
	}
	var out []Result
	article, first := "", math.MaxInt
	for _, p := range r.Query.Pages {
		if p.Index < first {
			article, first = p.Title, p.Index
		}
		if p.PageImage == "" || !strings.Contains(p.Thumbnail.Source, "/commons/") || strings.HasSuffix(strings.ToLower(p.PageImage), ".svg") {
			continue // a logo, or a file that is not free to use
		}
		out = append(out, Result{Provider: "wikipedia", ID: "File:" + p.PageImage, Title: p.Title + ": " + strings.ReplaceAll(p.PageImage, "_", " "),
			Kind: "image", ThumbURL: p.Thumbnail.Source, PreviewURL: p.Thumbnail.Source, DownloadURL: p.Thumbnail.Source, PageURL: "https://commons.wikimedia.org/wiki/File:" + url.PathEscape(p.PageImage)})
	}
	if article == "" {
		return nil, nil
	}
	v := wikimediaParams("500") // the other pictures in the article
	v.Set("generator", "images")
	v.Set("titles", article)
	v.Set("gimlimit", "30")
	var more wmResponse
	if err := c.getJSON("/w/api.php", v, nil, &more); err != nil {
		return out, nil
	}
	rest, _ := more.results()
	for _, m := range rest {
		same := slices.ContainsFunc(out, func(o Result) bool {
			return strings.ReplaceAll(o.ID, "_", " ") == strings.ReplaceAll(m.ID, "_", " ")
		})
		if same || len(out) >= n || m.Kind != "image" || m.Size < 30_000 || strings.HasSuffix(strings.ToLower(m.ID), ".svg") || !strings.Contains(m.DownloadURL, "/commons/") {
			continue
		}
		m.Provider = "wikipedia"
		out = append(out, m)
	}
	return out, nil
}

// wikimediaFile fetches a file found through Wikipedia from Commons, with its
// author and license.
func wikimediaFile(c *client, id string) (Result, error) {
	return wikimediaGet(&client{base: strings.Replace(c.base, "en.wikipedia", "commons.wikimedia", 1), http: c.http}, id)
}

func wikimediaGet(c *client, id string) (Result, error) {
	v := wikimediaParams("1920")
	v.Set("titles", id)
	var r wmResponse
	if err := c.getJSON("/w/api.php", v, nil, &r); err != nil {
		return Result{}, err
	}
	res, err := r.results()
	if err != nil || len(res) == 0 {
		return Result{}, fmt.Errorf("wikimedia: %q not found (%v)", id, err)
	}
	if res[0].ThumbURL != "" && res[0].Kind != "audio" {
		res[0].DownloadURL = res[0].ThumbURL
	}
	return res[0], nil
}

// --- Pexels (photos + videos) ----------------------------------------------

type pxPhoto struct {
	ID           int    `json:"id"`
	URL          string `json:"url"`
	Alt          string `json:"alt"`
	Photographer string `json:"photographer"`
	Src          struct {
		Large2x string `json:"large2x"`
		Medium  string `json:"medium"`
	} `json:"src"`
}

type pxVideo struct {
	ID    int    `json:"id"`
	URL   string `json:"url"`
	Image string `json:"image"`
	User  struct {
		Name string `json:"name"`
	} `json:"user"`
	VideoFiles []struct {
		Link   string `json:"link"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	} `json:"video_files"`
}

const pexelsLicense = "Pexels License"

func (p pxPhoto) result() Result {
	return Result{Provider: "pexels", ID: fmt.Sprintf("photo-%d", p.ID), Title: p.Alt, Kind: "image",
		DownloadURL: p.Src.Large2x, PreviewURL: p.Src.Medium, PageURL: p.URL, Author: p.Photographer, License: pexelsLicense}
}

func (v pxVideo) result() Result {
	best := ""
	bestW := 0
	for _, f := range v.VideoFiles { // largest file up to 1920 wide
		if f.Width <= 1920 && f.Width > bestW {
			best, bestW = f.Link, f.Width
		}
	}
	return Result{Provider: "pexels", ID: fmt.Sprintf("video-%d", v.ID), Title: strings.ReplaceAll(path.Base(strings.TrimSuffix(v.URL, "/")), "-", " "), Kind: "video",
		DownloadURL: best, PreviewURL: v.Image, PageURL: v.URL, Author: v.User.Name, License: pexelsLicense}
}

func pexelsSearch(c *client, q, kind string, n int) ([]Result, error) {
	h := map[string]string{"Authorization": c.key}
	var out []Result
	if kind == "video" {
		var r struct{ Videos []pxVideo }
		err := c.getJSON("/videos/search", url.Values{"query": {q}, "per_page": {fmt.Sprint(n)}}, h, &r)
		for _, v := range r.Videos {
			out = append(out, v.result())
		}
		return out, err
	}
	var r struct{ Photos []pxPhoto }
	err := c.getJSON("/v1/search", url.Values{"query": {q}, "per_page": {fmt.Sprint(n)}}, h, &r)
	for _, p := range r.Photos {
		out = append(out, p.result())
	}
	return out, err
}

func pexelsGet(c *client, id string) (Result, error) {
	h := map[string]string{"Authorization": c.key}
	if num, ok := strings.CutPrefix(id, "video-"); ok {
		var v pxVideo
		err := c.getJSON("/videos/videos/"+num, nil, h, &v)
		return v.result(), err
	}
	var p pxPhoto
	err := c.getJSON("/v1/photos/"+strings.TrimPrefix(id, "photo-"), nil, h, &p)
	return p.result(), err
}

// --- Pixabay (images + videos) -------------------------------------------

type pbHit struct {
	ID            int    `json:"id"`
	PageURL       string `json:"pageURL"`
	Tags          string `json:"tags"`
	User          string `json:"user"`
	LargeImageURL string `json:"largeImageURL"`
	WebformatURL  string `json:"webformatURL"`
	Videos        map[string]struct {
		URL       string `json:"url"`
		Thumbnail string `json:"thumbnail"`
	} `json:"videos"`
}

const pixabayLicense = "Pixabay Content License"

func (h pbHit) result(kind string) Result {
	r := Result{Provider: "pixabay", ID: fmt.Sprintf("%s-%d", kind, h.ID), Title: h.Tags, Kind: kind,
		PageURL: h.PageURL, Author: h.User, License: pixabayLicense, DownloadURL: h.LargeImageURL, PreviewURL: h.WebformatURL}
	if kind == "video" {
		r.PreviewURL = h.Videos["tiny"].Thumbnail
		for _, size := range []string{"large", "medium", "small"} {
			if v, ok := h.Videos[size]; ok && v.URL != "" {
				r.DownloadURL = v.URL
				break
			}
		}
	}
	return r
}

func pixabaySearch(c *client, q, kind string, n int) ([]Result, error) {
	path, k := "/api/", "image"
	if kind == "video" {
		path, k = "/api/videos/", "video"
	}
	var r struct{ Hits []pbHit }
	err := c.getJSON(path, url.Values{"key": {c.key}, "q": {q}, "per_page": {fmt.Sprint(max(n, 3))}, "safesearch": {"true"}}, nil, &r)
	var out []Result
	for _, h := range r.Hits {
		out = append(out, h.result(k))
	}
	return out, err
}

func pixabayGet(c *client, id string) (Result, error) {
	kind, num, _ := strings.Cut(id, "-")
	path := "/api/"
	if kind == "video" {
		path = "/api/videos/"
	}
	var r struct{ Hits []pbHit }
	if err := c.getJSON(path, url.Values{"key": {c.key}, "id": {num}}, nil, &r); err != nil {
		return Result{}, err
	}
	if len(r.Hits) == 0 {
		return Result{}, fmt.Errorf("pixabay: %s not found", id)
	}
	return r.Hits[0].result(kind), nil
}

// --- Unsplash (photos) ---------------------------------------------------

type usPhoto struct {
	ID             string `json:"id"`
	AltDescription string `json:"alt_description"`
	URLs           struct {
		Regular string `json:"regular"`
		Full    string `json:"full"`
		Small   string `json:"small"`
	} `json:"urls"`
	Links struct {
		HTML             string `json:"html"`
		DownloadLocation string `json:"download_location"`
	} `json:"links"`
	User struct {
		Name string `json:"name"`
	} `json:"user"`
}

func (p usPhoto) result() Result {
	return Result{Provider: "unsplash", ID: p.ID, Title: p.AltDescription, Kind: "image",
		DownloadURL: p.URLs.Full, ThumbURL: p.URLs.Regular, PreviewURL: p.URLs.Small, PageURL: p.Links.HTML, Author: p.User.Name + " on Unsplash",
		License: "Unsplash License", trackURL: p.Links.DownloadLocation}
}

func unsplashSearch(c *client, q, kind string, n int) ([]Result, error) {
	h := map[string]string{"Authorization": "Client-ID " + c.key, "Accept-Version": "v1"}
	var r struct{ Results []usPhoto }
	err := c.getJSON("/search/photos", url.Values{"query": {q}, "per_page": {fmt.Sprint(n)}}, h, &r)
	var out []Result
	for _, p := range r.Results {
		out = append(out, p.result())
	}
	return out, err
}

func unsplashGet(c *client, id string) (Result, error) {
	h := map[string]string{"Authorization": "Client-ID " + c.key, "Accept-Version": "v1"}
	var p usPhoto
	if err := c.getJSON("/photos/"+url.PathEscape(id), nil, h, &p); err != nil {
		return Result{}, err
	}
	res := p.result()
	// Unsplash API guidelines: trigger the download endpoint when a photo is used.
	if res.trackURL != "" {
		var ignore map[string]any
		if u, err := url.Parse(res.trackURL); err == nil {
			_ = (&client{base: u.Scheme + "://" + u.Host, key: c.key, http: c.http}).getJSON(u.Path, u.Query(), h, &ignore)
		}
	}
	return res, nil
}

// --- Giphy (GIFs and stickers for memes) ----------------------------------

type gpGIF struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Username string `json:"username"`
	Sticker  int    `json:"is_sticker"` // 1: transparent background
	Images   struct {
		Original struct {
			MP4 string `json:"mp4"`
			URL string `json:"url"`
		} `json:"original"`
		Small struct {
			URL string `json:"url"`
		} `json:"fixed_height"`
		Light struct {
			URL string `json:"url"`
		} `json:"fixed_width_downsampled"`
	} `json:"images"`
}

// GiphyLicense marks Giphy content as unverified: GIPHY's terms do not clear
// the underlying (often film/TV) content for reuse in your videos.
const GiphyLicense = "GIPHY API Terms; underlying content unverified"

func (g gpGIF) result() Result {
	dl := g.Images.Original.MP4 // MP4 renders smaller and smoother than GIF
	kind := "video"
	if dl == "" {
		dl, kind = g.Images.Original.URL, "gif"
	}
	thumb := ""
	if g.Sticker == 1 { // only the GIF keeps the transparency
		dl, thumb, kind = g.Images.Original.URL, g.Images.Small.URL, "gif"
	}
	author := g.Username
	if author == "" {
		author = "GIPHY"
	}
	return Result{Provider: "giphy", ID: g.ID, Title: g.Title, Kind: kind, DownloadURL: dl, ThumbURL: thumb, Clear: g.Sticker == 1,
		PreviewURL: firstNonEmpty(g.Images.Light.URL, g.Images.Small.URL),
		PageURL:    g.URL, Author: author, License: GiphyLicense}
}

func giphySearch(c *client, q, kind string, n int) ([]Result, error) {
	path := "/v1/gifs/search"
	if kind == "sticker" {
		path = "/v1/stickers/search"
	}
	var r struct{ Data []gpGIF }
	var err error
	// Giphy finds nothing for a phrase with one word too many: drop the last.
	for words := strings.Fields(q); len(words) > 0; words = words[:len(words)-1] {
		err = c.getJSON(path, url.Values{"api_key": {c.key}, "q": {strings.Join(words, " ")}, "limit": {fmt.Sprint(n)}, "rating": {"pg-13"}}, nil, &r)
		if err != nil || len(r.Data) > 0 || len(words) < 3 {
			break
		}
	}
	var out []Result
	for _, g := range r.Data {
		out = append(out, g.result())
	}
	return out, err
}

func giphyGet(c *client, id string) (Result, error) {
	var r struct{ Data gpGIF }
	err := c.getJSON("/v1/gifs/"+url.PathEscape(id), url.Values{"api_key": {c.key}}, nil, &r)
	return r.Data.result(), err
}

// NoKey is a source that is not connected yet.
type NoKey struct{ Name, Env string }

func (e *NoKey) Error() string {
	return fmt.Sprintf("%s needs an API key: set %s in your environment or .env (never paste it into chat)", e.Name, e.Env)
}
