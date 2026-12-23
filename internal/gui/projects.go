package gui

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wrenlyte/mascut/internal/compile"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/validate"
)

// remember puts dir first in the recent list, without duplicates.
func remember(recent []string, dir string) []string {
	out := []string{dir}
	for _, d := range recent {
		if d != dir && len(out) < maxRecent {
			out = append(out, d)
		}
	}
	return out
}

// RecentProjects lists remembered projects that still exist, newest first.
func (s *Service) RecentProjects() []ProjectInfo {
	out := []ProjectInfo{}
	for _, d := range s.Settings().Recent {
		if info, err := describe(d); err == nil {
			out = append(out, info)
		}
	}
	return out
}

// ForgetProject removes a folder from the recent list (the files stay).
func (s *Service) ForgetProject(dir string) error {
	st := s.Settings()
	var keep []string
	for _, d := range st.Recent {
		if d != dir {
			keep = append(keep, d)
		}
	}
	st.Recent = keep
	if st.LastProject == dir {
		st.LastProject = ""
	}
	return s.SaveSettings(st)
}

// SetSaveFolder sets where exports go. Empty means "ask every time".
func (s *Service) SetSaveFolder(dir string) error {
	if dir != "" {
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			return fmt.Errorf("%s is not a folder", dir)
		}
	}
	st := s.Settings()
	st.SaveFolder = dir
	return s.SaveSettings(st)
}

// Formats lists the size presets for the format picker.
func (s *Service) Formats() []plan.FormatSpec { return plan.Formats }

// NewProject creates a project folder named after the title inside parent
// and opens it.
func (s *Service) NewProject(parent, title, format string) (ProjectInfo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return ProjectInfo{}, fmt.Errorf("give the video a title")
	}
	dir := filepath.Join(parent, Slug(title))
	if _, err := os.Stat(dir); err == nil {
		return ProjectInfo{}, fmt.Errorf("%s already exists: pick another title or open it", dir)
	}
	if _, _, err := project.Create(dir, title, format, ""); err != nil {
		return ProjectInfo{}, err
	}
	return s.OpenProject(dir)
}

// SetFormat changes the video's size preset in plan.json.
func (s *Service) SetFormat(dir, format string) error {
	f, err := plan.LookupFormat(format)
	if err != nil {
		return err
	}
	return s.edit(dir, func(pl *plan.Plan) { pl.Format = f.ID })
}

func (s *Service) edit(dir string, fn func(*plan.Plan)) error {
	pr, err := project.Open(dir)
	if err != nil {
		return err
	}
	pl, err := pr.Plan()
	if err != nil {
		return err
	}
	fn(pl)
	return pr.Save(pl)
}

// preview holds the bundle the editor's player is showing, served under
// /studio/ by Handler.
type preview struct {
	mu  sync.RWMutex
	out *compile.Output
}

// PreviewDoc compiles the project for the editor's player and returns the
// render document as JSON. Its URLs are relative to /studio/.
func (s *Service) PreviewDoc(dir string) (string, error) {
	pr, err := project.Open(dir)
	if err != nil {
		return "", err
	}
	pl, err := pr.Plan()
	if err != nil {
		return "", err
	}
	if pl.Duration() <= 0 {
		return "", fmt.Errorf("this video has no timed beats yet: add narration and a script, then sync (the agent does this with `mascut plan sync`)")
	}
	doc, _, err := s.docFor(pr, pl)
	return doc, err
}

// docFor compiles pl into the preview bundle and returns its doc as JSON.
func (s *Service) docFor(pr *project.Project, pl *plan.Plan) (string, map[string]string, error) {
	out, doc, err := pipeline.PreviewBundle(pr, pl)
	if err != nil {
		return "", nil, err
	}
	for id, media := range doc.Media {
		source := out.Copies[media.URL]
		if media.Kind == "image" {
			if key, file := s.backdrop(pr.Dir, source); file != "" {
				media.Blur = "assets/photo/" + key + ".blur.png"
				out.Copies[media.Blur] = file
				doc.Media[id] = media
			}
			if key, file := s.photo(pr.Dir, source); file != "" {
				media.URL = "assets/photo/" + key
				out.Copies[media.URL] = file
				doc.Media[id] = media
			}
			continue
		}
		if media.Kind == "audio" {
			continue
		}
		if st, file := s.strip(pr.Dir, source); st != nil {
			media.Strip = st
			out.Copies[st.URL] = file
			doc.Media[id] = media
		}
		// GIF-derived MP4s need their original frame timing. Apply proxies only
		// to source footage and keep the original for every export.
		if media.Kind != "video" || media.Loop || media.Clear {
			continue
		}
		if key, file := s.proxy(pr.Dir, source); file != "" {
			media.URL = "assets/proxy/" + key + ".mp4"
			out.Copies[media.URL] = file
			doc.Media[id] = media
		}
	}
	thumbs := map[string]string{}
	for id, asset := range pl.Assets {
		src := asset.File
		if !filepath.IsAbs(src) {
			src = pr.Abs(src)
		}
		ext := strings.ToLower(filepath.Ext(src))
		key := sha256.Sum256([]byte(id))
		url := fmt.Sprintf("assets/bin/%x%s", key[:12], ext)
		switch ext {
		case ".svg", ".gif":
			out.Copies[url] = src
			thumbs[id] = url
		case ".png", ".jpg", ".jpeg", ".webp":
			if key, file := s.thumb(pr.Dir, src); file != "" {
				url := "assets/bin/" + key + ".png"
				out.Copies[url] = file
				thumbs[id] = url
			} // until it is ready the panel shows an icon
		case ".mp4", ".mov", ".webm", ".m4v", ".mkv":
			if _, file := s.proxy(pr.Dir, src); file != "" {
				if _, err := os.Stat(file + ".jpg"); err == nil {
					url := fmt.Sprintf("assets/bin/%x.jpg", key[:12])
					out.Copies[url] = file + ".jpg"
					thumbs[id] = url
				}
			}
		}
	}

	s.preview.mu.Lock()
	s.preview.out = out
	s.preview.mu.Unlock()
	b, err := json.Marshal(doc)
	return string(b), thumbs, err
}

// Handler serves the current preview bundle at /studio/... to the web view.
func (s *Service) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest, ok := strings.CutPrefix(r.URL.Path, "/studio/")
		s.preview.mu.RLock()
		out := s.preview.out
		s.preview.mu.RUnlock()
		if !ok || out == nil {
			http.NotFound(w, r)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/" + rest
		out.Handler().ServeHTTP(w, r2)
	})
}

// ExportPath is where an export goes when a save folder is set: the folder,
// then "<title>-<format>.mp4". Empty when the app must ask.
func (s *Service) ExportPath(dir string) (string, error) {
	folder := s.Settings().SaveFolder
	if folder == "" {
		return "", nil
	}
	pr, err := project.Open(dir)
	if err != nil {
		return "", err
	}
	pl, err := pr.Plan()
	if err != nil {
		return "", err
	}
	return filepath.Join(folder, Slug(pl.Title)+"-"+pl.Format+".mp4"), nil
}

// Export validates the plan and renders it to out. Validation errors stop
// it; unverified media (e.g. Giphy) is allowed, as in a draft render.
func (s *Service) Export(dir, out string, progress func(done, total int)) (string, error) {
	return s.ExportContext(context.Background(), dir, out, "final", progress)
}

func (s *Service) ExportContext(ctx context.Context, dir, out, quality string, progress func(done, total int)) (string, error) {
	if quality != "draft" && quality != "final" {
		return "", fmt.Errorf("choose Draft or Final quality")
	}
	pr, err := project.Open(dir)
	if err != nil {
		return "", err
	}
	pl, err := pr.Plan()
	if err != nil {
		return "", err
	}
	if d := project.DraftingOf(dir); d != nil {
		return "", fmt.Errorf("this video is still being made (%s). Export it when it is done, or pictures will be missing", d.Step)
	}
	var errs []string
	for _, is := range pipeline.Validate(pr, pl, false, true) {
		if is.Level == validate.Error {
			errs = append(errs, is.String())
		}
	}
	if len(errs) > 0 {
		return "", fmt.Errorf("fix these first:\n%s", strings.Join(errs, "\n"))
	}
	return pipeline.RenderContext(ctx, pr, pl, quality, out, false, progress)
}

// Slug turns a title into a folder or file name.
func Slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	if out := strings.Trim(b.String(), "-"); out != "" {
		return out
	}
	return "video"
}
