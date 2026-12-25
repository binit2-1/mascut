// Package media knows the person's own pictures and clips: what each of them
// shows and when they want it seen. The list is media.json in the project,
// readable and editable by people and agents.
package media

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/run"
)

// File is one picture or clip.
type File struct {
	ID       string  `json:"id"`   // in the plan's assets
	Name     string  `json:"name"` // as the person knows it
	Kind     string  `json:"kind"` // image | gif | video
	Width    int     `json:"width,omitempty"`
	Height   int     `json:"height,omitempty"`
	Duration float64 `json:"duration,omitempty"`
	Clear    bool    `json:"clear,omitempty"` // it has no background
	Sum      string  `json:"sum,omitempty"`   // tells the same file again

	Note

	Use    string `json:"use,omitempty"`    // when to show it, in the person's words
	Must   bool   `json:"must,omitempty"`   // the video has to show it
	Hidden bool   `json:"hidden,omitempty"` // never shown to an AI
}

// Note is what is known about a file. An AI writes it once, or the person.
type Note struct {
	Shows   string   `json:"shows,omitempty"`
	Words   string   `json:"words,omitempty"`   // written in it
	Parts   []Part   `json:"parts,omitempty"`   // of a picture, worth a close-up
	Moments []Moment `json:"moments,omitempty"` // of a clip, worth showing
	Poor    string   `json:"poor,omitempty"`    // why it is hard to use
	ByHand  bool     `json:"byHand,omitempty"`  // the person wrote it
}

// Part is something in a picture: its middle in %, and how close to go.
type Part struct {
	Shows  string  `json:"shows"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Closer float64 `json:"closer,omitempty"`
}

// Moment is a stretch of a clip, in seconds.
type Moment struct {
	From  float64 `json:"from"`
	To    float64 `json:"to"`
	Shows string  `json:"shows"`
}

// Skipped is a file that cannot be used, and why.
type Skipped struct {
	Name string `json:"name"`
	Why  string `json:"why"`
}

func (s Skipped) String() string { return s.Name + ": " + s.Why }

// Most is how many files one video takes. More would drown the planner.
const Most = 60

const biggest = 4 << 30 // of a file, in bytes

const widest = 3840 // of a picture, in pixels; more only makes everything slow

func file(dir string) string { return filepath.Join(dir, "media.json") }

// List is every file of a project.
type List []*File

// Load reads the list. A project without one has no files.
func Load(dir string) (List, error) {
	data, err := os.ReadFile(file(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var l List
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("media.json: %w", err)
	}
	return slices.DeleteFunc(l, func(f *File) bool { return f == nil || f.ID == "" }), nil
}

// Save writes the list.
func (l List) Save(dir string) error {
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file(dir), append(data, '\n'), 0o644)
}

// Find returns a file by its id or its name.
func (l List) Find(name string) *File {
	name = strings.TrimPrefix(name, "@")
	for _, f := range l {
		if f.ID == name || strings.EqualFold(f.Name, name) || strings.EqualFold(f.Name, filepath.Base(name)) {
			return f
		}
	}
	return nil
}

var (
	pictures = []string{".png", ".jpg", ".jpeg", ".webp", ".svg"}
	foreign  = []string{".heic", ".heif", ".avif", ".bmp", ".tif", ".tiff"} // turned into a JPEG or PNG
	clips    = []string{".mp4", ".mov", ".m4v", ".webm", ".mkv", ".gif"}
)

// Is reports whether a file is a picture or clip by its name.
func Is(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return slices.Contains(pictures, ext) || slices.Contains(foreign, ext) || slices.Contains(clips, ext)
}

// Expand turns files and folders into files. What is not a picture or clip is
// left out of folders without a word, and named when it was given itself.
func Expand(paths []string) (files []string, skipped []Skipped) {
	add := func(p string) {
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
		if slices.Contains(files, p) {
			return
		}
		if len(files) >= Most {
			skipped = append(skipped, Skipped{filepath.Base(p), fmt.Sprintf("a video takes at most %d files", Most)})
			return
		}
		files = append(files, p)
	}
	for _, p := range paths {
		info, err := os.Stat(p)
		switch {
		case err != nil:
			skipped = append(skipped, Skipped{filepath.Base(p), "there is no such file"})
		case info.IsDir():
			_ = filepath.WalkDir(p, func(q string, e fs.DirEntry, err error) error {
				if err != nil {
					return nil // a folder nobody may read
				}
				if strings.HasPrefix(e.Name(), ".") && q != p {
					if e.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
				if e.Type().IsRegular() && Is(q) {
					add(q)
				}
				return nil
			})
		case !info.Mode().IsRegular() || !Is(p):
			skipped = append(skipped, Skipped{filepath.Base(p), "not a picture or video"})
		default:
			add(p)
		}
	}
	return files, skipped
}

// Options say how files are added.
type Options struct {
	Own    bool // the person gave them for this video, so they may be exported
	Hidden bool
	Page   string // the public website it was filmed from
}

// Add copies files into the project and lists them. The plan is changed, not
// saved. A file that is there already is not added twice; it is returned again.
func Add(dir string, pl *plan.Plan, paths []string, o Options) (added List, skipped []Skipped, err error) {
	l, err := Load(dir)
	if err != nil {
		return nil, nil, err
	}
	lib, err := assets.ForProject(dir, pl)
	if err != nil {
		return nil, nil, err
	}
	files, skipped := Expand(paths)
	work, err := os.MkdirTemp("", "mascut-media-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(work)
	for _, src := range files {
		f, err := add(lib, pl, l, src, work, o)
		if err != nil {
			skipped = append(skipped, Skipped{filepath.Base(src), err.Error()})
			continue
		}
		if l.Find(f.ID) == nil {
			l = append(l, f)
		}
		if o.Hidden {
			f.Hidden = true
		}
		if !slices.Contains(added, f) {
			added = append(added, f)
		}
	}
	return added, skipped, l.Save(dir)
}

func add(lib *assets.Library, pl *plan.Plan, l List, src, work string, o Options) (*File, error) {
	info, err := os.Stat(src)
	if err != nil {
		return nil, errors.New("it cannot be read")
	}
	if info.Size() == 0 {
		return nil, errors.New("the file is empty")
	}
	if info.Size() > biggest {
		return nil, errors.New("it is over 4 GB: cut out the part you want first")
	}
	sum, err := checksum(src, info.Size())
	if err != nil {
		return nil, errors.New("it cannot be read")
	}
	for _, f := range l {
		if _, there := pl.Assets[f.ID]; there && f.Sum == sum {
			return f, nil
		}
	}
	ext := strings.ToLower(filepath.Ext(src))
	f := &File{Name: filepath.Base(src), Sum: sum, Kind: "image"}
	use := src
	if ext != ".svg" {
		w, h, d, err := measure(src)
		if err != nil {
			return nil, errors.New("it is damaged, or in a format Mascut cannot read")
		}
		if slices.Contains(clips, ext) && ext != ".gif" {
			if f.Kind = "video"; d < 0.2 {
				return nil, errors.New("it has no moving pictures")
			}
			f.Duration = round(d)
		} else if ext == ".gif" {
			f.Kind, f.Duration = "gif", round(d)
		} else {
			f.Clear = clear(src)
			if slices.Contains(foreign, ext) || max(w, h) > widest {
				use = filepath.Join(work, sum[:12]+map[bool]string{true: ".png", false: ".jpg"}[f.Clear])
				fit := fmt.Sprintf("scale='min(%d,iw)':'min(%[1]d,ih)':force_original_aspect_ratio=decrease", widest)
				if err := run.FFmpeg("-i", src, "-vf", fit, "-frames:v", "1", "-q:v", "2", use); err != nil {
					return nil, errors.New("it is in a format Mascut cannot read: save it as JPEG or PNG")
				}
				if w, h, _, err = measure(use); err != nil {
					return nil, err
				}
			}
		}
		f.Width, f.Height = w, h
	} else if !whole(src) {
		return nil, errors.New("it is damaged, or not an SVG drawing")
	}
	f.ID = lib.MakeID("my " + strings.TrimSuffix(f.Name, filepath.Ext(f.Name)))
	e, err := lib.AddFile(use, assets.AddOptions{ID: f.ID, Own: o.Own})
	if err != nil {
		return nil, err
	}
	e.Title, e.SourceURL, e.Duration = f.Name, "file://"+src, f.Duration
	if o.Own {
		e.License = "supplied by the maker of this video"
	}
	if o.Page == "" {
		o.Page = filmed(sum)
	}
	if o.Page != "" { // credited like a screenshot of the page
		e.Source, e.SourceURL, e.License = "screenshot", o.Page, "recording of a public page (unverified)"
	}
	if f.Kind == "video" {
		e.Spots = Spots(src)
	}
	lib.Entries[e.ID] = e
	if err := lib.Save(); err != nil {
		return nil, err
	}
	assets.Keep(pl, e)
	f.Note = remembered(sum)
	return f, nil
}

// whole reports whether an SVG file can be read to its end.
func whole(path string) bool {
	in, err := os.Open(path)
	if err != nil {
		return false
	}
	defer in.Close()
	d, svg := xml.NewDecoder(in), false
	d.Strict = true
	d.Entity = xml.HTMLEntity
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	for {
		t, err := d.Token()
		if err == io.EOF {
			return svg
		}
		if err != nil {
			return false
		}
		if e, ok := t.(xml.StartElement); ok && !svg {
			if svg = e.Name.Local == "svg"; !svg {
				return false
			}
		}
	}
}

// measure reads the size of a picture or clip as it is seen: phones store
// upright recordings lying down. A picture has no length.
func measure(path string) (w, h int, d float64, err error) {
	if w, h, d, err = run.Probe(path); err != nil && w > 0 && h > 0 {
		err = nil
	}
	if err == nil && (w == 0 || h == 0) {
		err = errors.New("no size")
	}
	if err != nil {
		return 0, 0, 0, err
	}
	// This name means the side data of streams and frames, and every FFmpeg knows it.
	turned, _ := run.Output("ffprobe", "-v", "error", "-select_streams", "v:0", "-read_intervals", "%+#1", "-show_entries", "side_data=rotation", "-of", "csv=p=0", path)
	if t := strings.TrimSpace(turned); strings.Contains(t, "90") || strings.Contains(t, "270") {
		w, h = h, w
	}
	return w, h, d, nil
}

var level = regexp.MustCompile(`Y(MIN|AVG)=([\d.]+)`)

// clear reports whether a picture has no background: a good part of it is
// see-through, not only rounded corners.
func clear(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".webp", ".avif":
	default:
		return false
	}
	out, err := run.Output("ffmpeg", "-hide_banner", "-nostats", "-i", path, "-frames:v", "1",
		"-vf", "format=yuva444p,alphaextract,signalstats,metadata=print:file=-", "-f", "null", "-")
	low, mean := 255.0, 255.0
	for _, m := range level.FindAllStringSubmatch(out, -1) {
		v, _ := strconv.ParseFloat(m[2], 64)
		if m[1] == "MIN" {
			low = v
		} else {
			mean = v
		}
	}
	return err == nil && low < 40 && mean < 235
}

// checksum reads small files whole and big ones at both ends.
func checksum(path string, size int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	fmt.Fprintln(h, size)
	const end = 16 << 20
	if size <= 2*end {
		_, err = io.Copy(h, f)
	} else if _, err = io.CopyN(h, f, end); err == nil {
		if _, err = f.Seek(-end, io.SeekEnd); err == nil {
			_, err = io.Copy(h, f)
		}
	}
	return hex.EncodeToString(h.Sum(nil)), err
}

// The notes of every file are kept, so nothing is looked at twice.
func notes(sum string) string {
	return filepath.Join(assets.DefaultDir(), "notes", sum+".json")
}

func remembered(sum string) (n Note) {
	if data, err := os.ReadFile(notes(sum)); err == nil {
		_ = json.Unmarshal(data, &n)
	}
	return n
}

// Remember keeps the note of a file for other videos.
func (f *File) Remember() {
	if f.Sum == "" {
		return
	}
	data, _ := json.MarshalIndent(f.Note, "", "  ")
	if os.MkdirAll(filepath.Dir(notes(f.Sum)), 0o755) == nil {
		_ = os.WriteFile(notes(f.Sum), data, 0o600)
	}
}

// Filmed remembers which public page a recording shows, so it is credited
// wherever the file is used.
func Filmed(path, page string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	sum, err := checksum(path, info.Size())
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(notes(sum)), 0o755); err != nil {
		return err
	}
	return os.WriteFile(strings.TrimSuffix(notes(sum), ".json")+".page", []byte(page), 0o600)
}

func filmed(sum string) string {
	data, _ := os.ReadFile(strings.TrimSuffix(notes(sum), ".json") + ".page")
	return string(data)
}

func round(x float64) float64 { return float64(int(x*100+0.5)) / 100 }

// Describe takes over what the person says it shows.
func (f *File) Describe(shows string) {
	f.Shows, f.ByHand = strings.TrimSpace(shows), true
	if !f.Hidden { // a secret file leaves nothing behind outside its project
		f.Remember()
	}
}
