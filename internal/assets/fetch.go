package assets

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/run"
)

// UserSuppliedLicense tags media from URLs the human pasted.
const UserSuppliedLicense = "unverified, user-supplied"

// AddOptions control how an item is stored.
type AddOptions struct {
	ID   string    // asset id; generated from the title if empty
	Tags []string  // extra search tags
	Trim []float64 // [from, to] seconds, for video (cached trimmed)
	Own  bool      // the human's own recording (source "own", license "own work")
}

// AddResult downloads a provider result into the library.
func (l *Library) AddResult(r Result, o AddOptions) (Entry, error) {
	if r.DownloadURL == "" {
		return Entry{}, fmt.Errorf("%s has no downloadable file", r.Ref())
	}
	id := o.ID
	if id == "" {
		id = l.MakeID(firstNonEmpty(r.Title, r.ID))
	}
	if r.Provider == webProvider.Name {
		return l.addWeb(r, id, o)
	}
	ext := extFromURL(r.DownloadURL, r.Kind)
	rel := filepath.Join("files", id+ext)
	if err := download(r.DownloadURL, filepath.Join(l.Dir, rel)); err != nil {
		return Entry{}, err
	}
	e := Entry{ID: id, Title: r.Title, Tags: o.Tags, Asset: plan.Asset{
		File: rel, Kind: r.Kind, Source: r.Provider, SourceURL: r.PageURL,
		License: r.License, Author: r.Author, Fetched: today(),
	}}
	if r.Clear {
		if err := l.clearGIF(&e); err != nil {
			return Entry{}, err
		}
		return e, l.Put(e)
	}
	if len(o.Trim) == 2 && (r.Kind == "video" || r.Kind == "gif") {
		if err := l.trim(&e, o.Trim); err != nil {
			return Entry{}, err
		}
	}
	return e, l.Put(e)
}

// AddURL stores media from a URL the human supplied. Direct media links are
// downloaded over HTTP; anything else (YouTube, Instagram, ...) goes through
// yt-dlp. The asset is tagged unverified unless Own is set.
func (l *Library) AddURL(raw string, o AddOptions) (Entry, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return Entry{}, fmt.Errorf("not an http(s) URL: %q", raw)
	}
	id := o.ID
	if id == "" {
		id = l.MakeID(strings.TrimSuffix(path.Base(u.Path), path.Ext(u.Path)))
	}
	e := Entry{ID: id, Title: raw, Tags: o.Tags, Asset: plan.Asset{
		Source: "user-url", SourceURL: raw, License: UserSuppliedLicense, Fetched: today(),
	}}
	if o.Own {
		e.Source, e.License = "own", "own work"
	}
	ext := strings.ToLower(path.Ext(u.Path))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg", ".mp4", ".webm", ".mov":
		e.File = filepath.Join("files", id+ext)
		if err := download(raw, filepath.Join(l.Dir, e.File)); err != nil {
			return Entry{}, err
		}
	default:
		if err := l.ytdlp(&e, raw, o.Trim); err != nil {
			return Entry{}, err
		}
	}
	e.Kind = kindFromExt(filepath.Ext(e.File))
	if len(o.Trim) == 2 && e.Kind == "video" && ext != "" {
		if err := l.trim(&e, o.Trim); err != nil {
			return Entry{}, err
		}
	}
	return e, l.Put(e)
}

// AddFile copies a local file (for example your own screen recording).
func (l *Library) AddFile(src string, o AddOptions) (Entry, error) {
	id := o.ID
	if id == "" {
		id = l.MakeID(strings.TrimSuffix(filepath.Base(src), filepath.Ext(src)))
	}
	ext := strings.ToLower(filepath.Ext(src))
	e := Entry{ID: id, Title: filepath.Base(src), Tags: o.Tags, Asset: plan.Asset{
		File: filepath.Join("files", id+ext), Kind: kindFromExt(ext), Source: "own", SourceURL: "file://" + src,
		License: "own work", Fetched: today(),
	}}
	if !o.Own {
		e.Source, e.License = "local-file", UserSuppliedLicense
	}
	if err := copyTo(src, filepath.Join(l.Dir, e.File)); err != nil {
		return Entry{}, err
	}
	if len(o.Trim) == 2 && e.Kind == "video" {
		if err := l.trim(&e, o.Trim); err != nil {
			return Entry{}, err
		}
	}
	return e, l.Put(e)
}

func (l *Library) ytdlp(e *Entry, raw string, trim []float64) error {
	if err := run.Need("yt-dlp"); err != nil {
		return err
	}
	out := filepath.Join(l.Dir, "files", e.ID+".%(ext)s")
	args := []string{"--no-playlist", "--quiet", "--no-warnings",
		"-f", "bv*[height<=1080][ext=mp4]+ba[ext=m4a]/b[height<=1080][ext=mp4]/b",
		"--merge-output-format", "mp4", "-o", out}
	if len(trim) == 2 {
		args = append(args, "--download-sections", fmt.Sprintf("*%g-%g", trim[0], trim[1]), "--force-keyframes-at-cuts")
	}
	cmd := proc.Command("yt-dlp", append(args, raw)...)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("yt-dlp: %w", err)
	}
	matches, _ := filepath.Glob(filepath.Join(l.Dir, "files", e.ID+".*"))
	if len(matches) == 0 {
		return fmt.Errorf("yt-dlp produced no file for %s", raw)
	}
	e.File, _ = filepath.Rel(l.Dir, matches[0])
	e.Duration = probeDuration(matches[0])
	return nil
}

// clearGIF turns a transparent GIF into a transparent WebM, which is smaller
// and can be shown at any time.
func (l *Library) clearGIF(e *Entry) error {
	src := l.Path(*e)
	dst := strings.TrimSuffix(src, filepath.Ext(src)) + ".webm"
	cmd := proc.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-t", "8", "-i", src, "-an",
		"-vf", "format=rgba,scale=trunc(iw/2)*2:trunc(ih/2)*2", "-c:v", "libvpx-vp9", "-pix_fmt", "yuva420p",
		"-b:v", "0", "-crf", "26", "-auto-alt-ref", "0", "-row-mt", "1", dst)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("convert the GIF: %v: %s", err, out)
	}
	_ = os.Remove(src)
	e.File, _ = filepath.Rel(l.Dir, dst)
	e.Kind, e.Duration = "video", probeDuration(dst)
	return nil
}

// trim cuts a cached video to [from, to] and re-encodes it so cuts are exact.
func (l *Library) trim(e *Entry, t []float64) error {
	src := l.Path(*e)
	ext := filepath.Ext(src)
	if ext == ".gif" {
		ext = ".mp4"
	}
	dst := strings.TrimSuffix(src, filepath.Ext(src)) + fmt.Sprintf(".trim-%g-%g", t[0], t[1]) + ext
	cmd := proc.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-ss", fmt.Sprint(t[0]), "-to", fmt.Sprint(t[1]),
		"-i", src, "-movflags", "+faststart", "-pix_fmt", "yuv420p", "-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2", dst)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("trim: %v: %s", err, out)
	}
	_ = os.Remove(src)
	e.File, _ = filepath.Rel(l.Dir, dst)
	e.Kind = "video"
	e.Duration = t[1] - t[0]
	return nil
}

func download(rawURL, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := polite(&http.Client{Timeout: 5 * time.Minute}, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("download %s: HTTP %d", rawURL, resp.StatusCode)
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, io.LimitReader(resp.Body, 500<<20)); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func copyTo(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func probeDuration(p string) float64 {
	out, err := proc.Command("ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", p).Output()
	if err != nil {
		return 0
	}
	var d float64
	fmt.Sscanf(strings.TrimSpace(string(out)), "%g", &d)
	return d
}

func extFromURL(raw, kind string) string {
	if u, err := url.Parse(raw); err == nil {
		if ext := strings.ToLower(path.Ext(u.Path)); ext != "" && len(ext) <= 5 {
			return ext
		}
	}
	switch kind {
	case "video":
		return ".mp4"
	case "gif":
		return ".gif"
	case "audio":
		return ".mp3"
	}
	return ".jpg"
}

func kindFromExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".mp4", ".webm", ".mov", ".mkv", ".m4v":
		return "video"
	case ".gif":
		return "gif"
	case ".mp3", ".wav", ".m4a", ".ogg", ".flac":
		return "audio"
	}
	return "image"
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func today() string { return time.Now().Format("2006-01-02") }
