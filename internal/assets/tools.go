package assets

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/run"
)

// ---- Logos -----------------------------------------------------------------

// Logo fetches a brand logo by name: svgl (full-colour logos, MIT catalogue)
// first, then Simple Icons (CC0, one colour). Logos stay their owners'
// trademarks; the entry records where the file came from.
func (l *Library) Logo(name string, o AddOptions) (Entry, error) {
	id := o.ID
	if id == "" {
		id = l.MakeID(name + "-logo")
	}
	svg, src, page, err := findLogo(name)
	if err != nil {
		return Entry{}, err
	}
	svg = sizedSVG(svg, 1024)
	rel := filepath.Join("files", id+".svg")
	if err := writeFile(filepath.Join(l.Dir, rel), svg); err != nil {
		return Entry{}, err
	}
	e := Entry{ID: id, Title: name + " logo", Tags: append(o.Tags, "logo", strings.ToLower(name)), Asset: plan.Asset{
		File: rel, Kind: "image", Source: src, SourceURL: page,
		License: "trademark of its owner (logo)", Fetched: today(),
	}}
	return e, l.Put(e)
}

// findLogo looks for the exact name in both collections, then for the same
// name written longer. A logo that is only similar is worse than none: a search
// for "intel" answers with IntelliJ, and one for "go" with Google Classroom.
func findLogo(name string) (svg []byte, src, page string, err error) {
	if full := logoNames[plainLogo(name)]; full != "" {
		name = full
	}
	svg, src, page, err = svglLogo(name, func(title string) bool { return plainLogo(title) == plainLogo(name) })
	if err == nil {
		return svg, src, page, nil
	}
	svg, src, page, err2 := simpleIcon(name)
	if err2 == nil {
		return svg, src, page, nil
	}
	svg, src, page, err3 := svglLogo(name, func(title string) bool { return sameBrand(title, name) })
	if err3 == nil {
		return svg, src, page, nil
	}
	return nil, "", "", fmt.Errorf("no logo for %q (svgl: %v; simple icons: %v)", name, err, err2)
}

// logoNames are short forms people say, with the name the collections use.
var logoNames = map[string]string{
	"js": "JavaScript", "ts": "TypeScript", "golang": "Go", "node": "Node.js", "nodejs": "Node.js", "next": "Next.js", "nextjs": "Next.js",
	"vuejs": "Vue", "reactjs": "React", "postgres": "PostgreSQL", "k8s": "Kubernetes", "aws": "Amazon Web Services", "gcp": "Google Cloud",
	"vscode": "Visual Studio Code", "chatgpt": "OpenAI", "gpt": "OpenAI", "claude": "Claude AI", "mongo": "MongoDB", "tailwind": "Tailwind CSS",
	"twitter": "X", "cpp": "C++", "csharp": "C#",
}

func plainLogo(name string) string {
	return strings.TrimSuffix(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '#' {
			return unicode.ToLower(r)
		}
		return -1
	}, name), "logo")
}

// sameBrand reports whether a title is the name with only its maker in front
// or a word like "AI" or ".js" behind it.
func sameBrand(title, name string) bool {
	t, n := plainLogo(title), plainLogo(name)
	if n == "" || t == n {
		return n != ""
	}
	if rest, ok := strings.CutPrefix(t, n); ok {
		return slices.Contains([]string{"js", "ai", "sql", "db", "lang", "css", "icon", "app", "language"}, rest)
	}
	rest, ok := strings.CutSuffix(t, n)
	return ok && slices.Contains([]string{"google", "microsoft", "apple", "adobe", "amazon", "aws", "jetbrains", "apache", "meta"}, rest)
}

func svglLogo(name string, fits func(title string) bool) ([]byte, string, string, error) {
	type item struct {
		Title string          `json:"title"`
		Route json.RawMessage `json:"route"`
		URL   string          `json:"url"`
	}
	var items []item
	if err := getJSON("https://api.svgl.app?search="+url.QueryEscape(name), &items); err != nil {
		return nil, "", "", err
	}
	k := slices.IndexFunc(items, func(it item) bool { return fits(it.Title) })
	if k < 0 {
		return nil, "", "", errors.New("not found")
	}
	pick := items[k]
	// route is a URL, or {light, dark}; the dark variant is drawn for dark backgrounds.
	var route string
	if json.Unmarshal(pick.Route, &route) != nil {
		var both struct{ Light, Dark string }
		if err := json.Unmarshal(pick.Route, &both); err != nil {
			return nil, "", "", err
		}
		route = both.Dark
	}
	data, err := get(route)
	return data, "svgl", firstNonEmpty(pick.URL, route), err
}

var slugRepl = strings.NewReplacer("+", "plus", ".", "dot", "&", "and", " ", "", "-", "", "_", "", "/", "")

func simpleIcon(name string) ([]byte, string, string, error) {
	slug := slugRepl.Replace(strings.ToLower(name))
	page := "https://simpleicons.org/?q=" + url.QueryEscape(name)
	data, err := get("https://cdn.jsdelivr.net/npm/simple-icons@latest/icons/" + slug + ".svg")
	if err != nil {
		return nil, "", "", err
	}
	hex := "ffffff"
	var meta []struct {
		Title string `json:"title"`
		Hex   string `json:"hex"`
		Slug  string `json:"slug"`
	}
	if getJSON("https://cdn.jsdelivr.net/npm/simple-icons@latest/data/simple-icons.json", &meta) == nil {
		for _, m := range meta {
			if m.Slug == slug || slugRepl.Replace(strings.ToLower(m.Title)) == slug {
				if luminance(m.Hex) > 0.18 { // dark brand colours vanish on a dark video
					hex = m.Hex
				}
				break
			}
		}
	}
	data = bytes.Replace(data, []byte("<svg "), []byte(`<svg fill="#`+hex+`" `), 1)
	return data, "simple-icons", page, nil
}

var viewBoxRe = regexp.MustCompile(`viewBox="\s*([-\d.]+)[\s,]+([-\d.]+)[\s,]+([\d.]+)[\s,]+([\d.]+)\s*"`)
var sizeAttrRe = regexp.MustCompile(`\s(width|height)="[^"]*"`)

// sizedSVG gives the root <svg> explicit width/height (longest side = px) so
// an <img> knows its natural size.
func sizedSVG(svg []byte, px float64) []byte {
	m := viewBoxRe.FindSubmatch(svg)
	if m == nil {
		return svg
	}
	w, _ := strconv.ParseFloat(string(m[3]), 64)
	h, _ := strconv.ParseFloat(string(m[4]), 64)
	if w <= 0 || h <= 0 {
		return svg
	}
	k := px / math.Max(w, h)
	i := bytes.Index(svg, []byte("<svg"))
	j := bytes.IndexByte(svg[i:], '>') + i
	head := sizeAttrRe.ReplaceAll(svg[i:j], nil)
	head = append(head, []byte(fmt.Sprintf(` width="%.0f" height="%.0f"`, w*k, h*k))...)
	return append(append(append([]byte{}, svg[:i]...), head...), svg[j:]...)
}

func luminance(hex string) float64 {
	v, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil {
		return 0
	}
	r, g, b := float64(v>>16&255)/255, float64(v>>8&255)/255, float64(v&255)/255
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// ---- Footage clips ---------------------------------------------------------

// ClipOptions pick the part of a video to keep.
type ClipOptions struct {
	At, Dur float64
	AddOptions
}

// Clip downloads part of an online video (a URL, or "ytsearch:<query>" for the
// first YouTube result) with yt-dlp, re-encoded to at most 1080p with exact cuts.
func (l *Library) Clip(ref string, o ClipOptions) (Entry, error) {
	if err := run.Need("yt-dlp"); err != nil {
		return Entry{}, err
	}
	if o.Dur <= 0 {
		o.Dur = 3
	}
	src := ytRef(ref)
	info, err := ytInfo(src)
	if err != nil {
		return Entry{}, err
	}
	id := o.ID
	if id == "" {
		id = l.MakeID(info.Title)
	}
	tmp := filepath.Join(l.Dir, "files", id+".src.%(ext)s")
	base := []string{"--no-playlist", "--quiet", "--no-warnings", "-f", "bv*[height<=1080]+ba/b[height<=1080]", "--merge-output-format", "mp4", "-o", tmp}
	section := append(append([]string{}, base...), "--download-sections", fmt.Sprintf("*%g-%g", o.At, o.At+o.Dur), "--force-keyframes-at-cuts", info.URL)
	seek := 0.0 // where the clip starts inside the downloaded file
	var out []byte
	for range 2 { // YouTube section downloads fail now and then; a retry usually works
		if _, out, err = proc.Within(clipTime, "yt-dlp", section...); err == nil {
			break
		}
		if errors.Is(err, proc.ErrSlow) {
			cleanGlob(filepath.Join(l.Dir, "files", id+".src.*"))
			return Entry{}, err
		}
		cleanGlob(filepath.Join(l.Dir, "files", id+".src.*"))
	}
	if err != nil {
		if info.Duration > 1200 {
			return Entry{}, fmt.Errorf("yt-dlp: %v: %s", err, lastLines(out))
		}
		// Fall back to the whole video, cut locally.
		if _, out, err = proc.Within(clipTime, "yt-dlp", append(base, info.URL)...); err != nil {
			return Entry{}, fmt.Errorf("yt-dlp: %v: %s", err, lastLines(out))
		}
		seek = o.At
	}
	got, _ := filepath.Glob(filepath.Join(l.Dir, "files", id+".src.*"))
	if len(got) == 0 {
		return Entry{}, fmt.Errorf("yt-dlp produced no file for %s", info.URL)
	}
	defer os.Remove(got[0])
	rel := filepath.Join("files", id+".mp4")
	if err := run.FFmpeg("-ss", strconv.FormatFloat(seek, 'f', 3, 64), "-i", got[0], "-t", strconv.FormatFloat(o.Dur, 'f', 3, 64),
		"-vf", "scale='min(1920,iw)':-2,fps=30", "-c:v", "libx264", "-crf", "18", "-preset", "veryfast",
		"-pix_fmt", "yuv420p", "-c:a", "aac", "-movflags", "+faststart", filepath.Join(l.Dir, rel)); err != nil {
		return Entry{}, err
	}
	e := Entry{ID: id, Title: info.Title, Tags: o.Tags, Asset: plan.Asset{
		File: rel, Kind: "video", Source: info.Extractor, SourceURL: info.URL,
		License: "third-party footage (unverified)", Author: info.Uploader, Fetched: today(), Duration: o.Dur,
	}}
	return e, l.Put(e)
}

// ClipSheet downloads a low-resolution copy and writes a contact sheet (one
// frame every `every` seconds, timestamps burned in) so the agent can pick At.
//
// With dur > 0 only [at, at+dur] is fetched and sampled twice a second, to
// find the exact moment after a first look at the whole video.
func ClipSheet(ref, out string, every, at, dur float64) (string, error) {
	if err := run.Need("yt-dlp"); err != nil {
		return "", err
	}
	info, err := ytInfo(ytRef(ref))
	if err != nil {
		return "", err
	}
	if info.Duration > 1500 {
		return "", fmt.Errorf("%s is %.0f min long: pick a shorter video or a URL with a timestamp", info.URL, info.Duration/60)
	}
	// The low-resolution copy is cached so the zoomed-in sheet reuses it.
	cache, _ := os.UserCacheDir()
	low := filepath.Join(cache, "mascut", "sheets", fmt.Sprintf("%x.mp4", sha1.Sum([]byte(info.URL))))
	if _, err := os.Stat(low); err != nil {
		_ = os.MkdirAll(filepath.Dir(low), 0o755)
		if _, o, err := proc.Within(clipTime, "yt-dlp", "--no-playlist", "--quiet", "--no-warnings", "-f", "bv*[height<=360]/b[height<=360]/worst", "-o", low+".part.mp4", info.URL); err != nil {
			return "", fmt.Errorf("yt-dlp: %v: %s", err, lastLines(o))
		}
		if err := os.Rename(low+".part.mp4", low); err != nil {
			return "", err
		}
	}
	if every <= 0 {
		every = 2
	}
	span, label := info.Duration, "%{pts\\:hms}"
	if dur > 0 {
		span, every = dur, 0.5
		label = fmt.Sprintf("%%{eif\\:t+%g\\:d}.%%{eif\\:mod(t*10\\,10)\\:d}s", at)
	}
	every = math.Max(every, math.Ceil(span/36)) // at most 36 tiles stay readable
	if dur > 0 {
		every = math.Max(0.5, dur/36)
	}
	n := int(math.Ceil(span/every)) + 1
	cols := 6
	rows := max(1, (n+cols-1)/cols)
	in := []string{"-i", low}
	if dur > 0 {
		in = []string{"-ss", strconv.FormatFloat(at, 'f', 3, 64), "-t", strconv.FormatFloat(dur, 'f', 3, 64), "-i", low}
	}
	if err := run.FFmpeg(append(in, "-frames:v", "1", "-vf",
		fmt.Sprintf("fps=1/%g,scale=480:-2,drawtext=text='%s':x=6:y=6:fontsize=30:fontcolor=yellow:box=1:boxcolor=black@0.7,tile=%dx%d", every, label, cols, rows),
		out)...); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s (%s, %.0fs, by %s)", info.Title, info.URL, info.Duration, info.Uploader), nil
}

// Video is one hit of an online video search.
type Video struct {
	URL, Title, Uploader string
	Duration             float64
}

// SearchVideos lists the first n YouTube results for a query.
func SearchVideos(ctx context.Context, q string, n int) ([]Video, error) {
	ctx, stop := context.WithTimeout(ctx, lookTime)
	defer stop()
	if err := run.Need("yt-dlp"); err != nil {
		return nil, err
	}
	cmd := proc.CommandContext(ctx, "yt-dlp", "--flat-playlist", "--no-warnings", "--print",
		"%(id)s\t%(title)s\t%(uploader)s\t%(duration)s", fmt.Sprintf("ytsearch%d:%s", n, q))
	proc.Stoppable(cmd)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("video search for %q: %v", q, err)
	}
	var vs []Video
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if f := strings.Split(line, "\t"); len(f) == 4 {
			d, _ := strconv.ParseFloat(f[3], 64)
			vs = append(vs, Video{"https://www.youtube.com/watch?v=" + f[0], f[1], f[2], d})
		}
	}
	return vs, nil
}

// FrameSheet tiles up to 24 frames of a video file, each with its second.
func FrameSheet(file, out string) error {
	d := probeDuration(file)
	if d <= 0 {
		return fmt.Errorf("%s has no pictures", filepath.Base(file))
	}
	every := math.Max(0.5, math.Ceil(d/24*2)/2)
	n := max(1, int(d/every))
	return run.FFmpeg("-i", file, "-frames:v", "1", "-vf", fmt.Sprintf(
		"fps=1/%g,scale=400:300:force_original_aspect_ratio=decrease,pad=400:300:(ow-iw)/2:(oh-ih)/2,drawtext=text='%%{pts\\:hms}':x=6:y=6:fontsize=26:fontcolor=yellow:box=1:boxcolor=black@0.7,tile=%dx%d",
		every, min(6, n), max(1, (n+5)/6)), out)
}

// Download saves a search result's small copy, to choose between results.
func (r Result) Download(dst string) error {
	return download(firstNonEmpty(r.ThumbURL, r.DownloadURL), dst)
}

// Ext is the file extension of the small copy.
func (r Result) Ext() string { return extFromURL(firstNonEmpty(r.ThumbURL, r.DownloadURL), r.Kind) }

type ytMeta struct {
	Title, URL, Uploader, Extractor string
	Duration                        float64
}

func ytRef(ref string) string {
	if q, ok := strings.CutPrefix(ref, "ytsearch:"); ok {
		return "ytsearch1:" + q
	}
	return ref
}

// How long YouTube may take to answer, and to send a clip.
var lookTime, clipTime = time.Minute, 3 * time.Minute

func ytInfo(ref string) (ytMeta, error) {
	out, _, err := proc.Within(lookTime, "yt-dlp", "--no-playlist", "--no-warnings", "--skip-download", "--print",
		"%(title)s\t%(webpage_url)s\t%(uploader)s\t%(extractor_key)s\t%(duration)s", ref)
	if err != nil {
		return ytMeta{}, fmt.Errorf("yt-dlp could not read %s: %w", ref, err)
	}
	f := strings.Split(strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0]), "\t")
	if len(f) < 5 {
		return ytMeta{}, fmt.Errorf("yt-dlp found nothing for %s", ref)
	}
	d, _ := strconv.ParseFloat(f[4], 64)
	return ytMeta{Title: f[0], URL: f[1], Uploader: f[2], Extractor: strings.ToLower(f[3]), Duration: d}, nil
}

// ---- Page screenshots ------------------------------------------------------

// Shot screenshots a web page (an article, changelog, tweet, docs) in
// headless Chrome. With selector, only that element is kept.
func (l *Library) Shot(page, selector string, o AddOptions) (Entry, error) {
	u, err := publicPage(context.Background(), page)
	if err != nil {
		return Entry{}, err
	}
	id := o.ID
	if id == "" {
		id = l.MakeID(u.Host + strings.ReplaceAll(u.Path, "/", "-"))
	}
	// A page that is gone, or a robot check, is not a picture of the page.
	c, info, err := openPage(context.Background(), page, 1440, 1200, 1)
	if err != nil {
		return Entry{}, err
	}
	defer c.Close()
	if selector == "" {
		_, _ = c.Eval(clearPage)
		time.Sleep(300 * time.Millisecond)
	}
	var clip *run.Rect
	if selector != "" {
		v, err := c.Eval(fmt.Sprintf(`(() => { const e = document.querySelector(%q); if (!e) return null;
			e.scrollIntoView({block: "center"}); const r = e.getBoundingClientRect();
			return [r.left + scrollX, r.top + scrollY, r.width, r.height]; })()`, selector))
		var r []float64
		if err != nil || json.Unmarshal(v, &r) != nil || len(r) != 4 || r[2] < 2 || r[3] < 2 {
			return Entry{}, fmt.Errorf("selector %q matched nothing visible on %s", selector, page)
		}
		clip = &run.Rect{X: r[0], Y: r[1], W: r[2], H: r[3]}
	}
	var buf bytes.Buffer
	if err := c.ScreenshotPNG(&buf, clip); err != nil {
		return Entry{}, err
	}
	rel := filepath.Join("files", id+".png")
	if err := writeFile(filepath.Join(l.Dir, rel), buf.Bytes()); err != nil {
		return Entry{}, err
	}
	e := Entry{ID: id, Title: firstNonEmpty(info.Title, page), Tags: o.Tags, Asset: plan.Asset{
		File: rel, Kind: "image", Source: "screenshot", SourceURL: page,
		License: "screenshot of a public page (unverified)", Author: u.Host, Fetched: today(),
	}}
	return e, l.Put(e)
}

// ---- Cutouts and chroma key ------------------------------------------------

// Key makes a green-screen (or any solid backdrop) image or video
// transparent. color is "auto" (sampled from the top-left corner), "green",
// "blue" or a hex value.
func (l *Library) Key(srcID, color string, o AddOptions) (Entry, error) {
	src, ok := l.Get(srcID)
	if !ok {
		return Entry{}, fmt.Errorf("no asset %q in the library", srcID)
	}
	in := l.Path(src)
	hex, err := keyColor(in, color)
	if err != nil {
		return Entry{}, err
	}
	video := src.Kind == "video" || src.Kind == "gif"
	id := firstNonEmpty(o.ID, l.MakeID(srcID+"-keyed"))
	vf := KeyFilter(hex)
	var rel string
	if video {
		rel = filepath.Join("files", id+".webm")
		err = run.FFmpeg("-i", in, "-vf", vf, "-c:v", "libvpx-vp9", "-pix_fmt", "yuva420p", "-b:v", "0", "-crf", "28",
			"-auto-alt-ref", "0", "-row-mt", "1", "-c:a", "libopus", filepath.Join(l.Dir, rel))
	} else {
		rel = filepath.Join("files", id+".png")
		err = run.FFmpeg("-i", in, "-vf", vf, "-frames:v", "1", filepath.Join(l.Dir, rel))
	}
	if err != nil {
		return Entry{}, err
	}
	return l.derived(src, id, rel, "keyed", o.Tags)
}

// KeyFilter is the ffmpeg filter chain that keys out hex (0xRRGGBB).
func KeyFilter(hex string) string {
	spill := "green"
	if v, err := strconv.ParseUint(strings.TrimPrefix(hex, "0x"), 16, 32); err == nil && v&255 > v>>8&255 {
		spill = "blue"
	}
	return fmt.Sprintf("chromakey=%s:0.16:0.08,despill=type=%s,format=yuva420p", hex, spill)
}

// flatBackdrop reports whether the four corners of an image share one colour
// (within a small tolerance), and which.
func flatBackdrop(in string) (string, bool) {
	out, err := proc.Command("ffmpeg", "-v", "error", "-i", in, "-frames:v", "1",
		"-vf", "scale=64:64,format=rgb24", "-f", "rawvideo", "-").Output()
	if err != nil || len(out) < 64*64*3 {
		return "", false
	}
	px := func(x, y int) [3]int {
		i := (y*64 + x) * 3
		return [3]int{int(out[i]), int(out[i+1]), int(out[i+2])}
	}
	c := [][3]int{px(1, 1), px(62, 1), px(1, 62), px(62, 62)}
	for _, p := range c[1:] {
		for k := range 3 {
			if d := p[k] - c[0][k]; d > 12 || d < -12 {
				return "", false
			}
		}
	}
	return fmt.Sprintf("0x%02X%02X%02X", c[0][0], c[0][1], c[0][2]), true
}

func keyColor(in, color string) (string, error) {
	switch strings.ToLower(color) {
	case "green":
		return "0x00FF00", nil
	case "blue":
		return "0x0000FF", nil
	case "", "auto":
		// Average of the top-left 24x24 pixels of the first frame.
		out, err := proc.Command("ffmpeg", "-v", "error", "-i", in, "-frames:v", "1",
			"-vf", "crop=24:24:0:0,scale=1:1", "-f", "rawvideo", "-pix_fmt", "rgb24", "-").Output()
		if err != nil || len(out) < 3 {
			return "", fmt.Errorf("could not sample the backdrop colour of %s: %v", in, err)
		}
		return fmt.Sprintf("0x%02X%02X%02X", out[0], out[1], out[2]), nil
	}
	h := strings.TrimPrefix(strings.TrimPrefix(color, "#"), "0x")
	if _, err := strconv.ParseUint(h, 16, 32); err != nil || len(h) != 6 {
		return "", fmt.Errorf("--color wants auto, green, blue or a hex colour, got %q", color)
	}
	return "0x" + strings.ToUpper(h), nil
}

func (l *Library) derived(src Entry, id, rel, what string, tags []string) (Entry, error) {
	e := Entry{ID: id, Title: what + " of " + firstNonEmpty(src.Title, src.ID), Tags: append(tags, what), Asset: src.Asset}
	e.File = rel
	e.Kind = kindFromExt(filepath.Ext(rel))
	e.Fetched = today()
	return e, l.Put(e)
}

// ---- helpers ---------------------------------------------------------------

func cleanGlob(pattern string) {
	m, _ := filepath.Glob(pattern)
	for _, f := range m {
		_ = os.Remove(f)
	}
}

func get(u string) ([]byte, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%s: HTTP %d", u, resp.StatusCode)
	}
	var b bytes.Buffer
	_, err = b.ReadFrom(resp.Body)
	return b.Bytes(), err
}

func getJSON(u string, v any) error {
	data, err := get(u)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func writeFile(p string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

func lastLines(b []byte) string {
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	return strings.Join(lines[max(0, len(lines)-3):], " | ")
}
