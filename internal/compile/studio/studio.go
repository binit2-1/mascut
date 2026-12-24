// Package studio compiles a plan into a render document for Mascut's own
// renderer (gui/frontend/src/renderer). The same document drives the live
// preview in the desktop app and the frame-by-frame export in headless
// Chrome, so what you see while editing is what gets rendered.
//
//	index.html         export page: loads gsap, the renderer and doc.json
//	doc.json           the render document (Doc)
//	assets/            gsap, renderer, fonts, narration, media
//
// Output is deterministic: the same inputs give the same bytes.
package studio

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/wrenlyte/mascut"
	"github.com/wrenlyte/mascut/internal/captions"
	"github.com/wrenlyte/mascut/internal/character"
	"github.com/wrenlyte/mascut/internal/compile"
	"github.com/wrenlyte/mascut/internal/lipsync"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/theme"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// DocVersion is bumped when the document shape changes in a way the
// renderer must know about.
const DocVersion = 2

// FPS is the export frame rate.
const FPS = 30

const DefaultMusicGain = 0.141254

// Input is everything the compiler needs. ProjectDir resolves relative paths.
type Input struct {
	Plan       *plan.Plan
	ProjectDir string
	Words      []transcript.Word // caption words (script text, Whisper timing)
	Spoken     []transcript.Word // every spoken word, for the mouth of a character
	Sounds     []lipsync.Sound   // what was heard in the narration; better than Spoken when there is any
	Theme      *theme.Theme
	Caption    *theme.CaptionStyle
	// AssetFile resolves an asset id to an absolute file path (library cache).
	AssetFile func(id string) (string, error)
}

// Sound is one sound effect in seconds of the whole video. Without a URL only
// the music pauses.
type Sound struct {
	URL  string  `json:"url,omitempty"`
	At   float64 `json:"at"`
	From float64 `json:"from,omitempty"`
	Len  float64 `json:"len"`
	Gain float64 `json:"gain"`
	Hush float64 `json:"hush,omitempty"`
}

// Doc is the render document. Field names match renderer/types.ts.
type Doc struct {
	Version       int               `json:"version"`
	Title         string            `json:"title"`
	Width         int               `json:"width"`
	Height        int               `json:"height"`
	FPS           int               `json:"fps"`
	Duration      float64           `json:"duration"`
	Colors        map[string]string `json:"colors"`
	Fonts         map[string]Font   `json:"fonts"` // display, body, mono
	Captions      *Captions         `json:"captions"`
	Beats         []plan.Beat       `json:"beats"`
	Media         map[string]Media  `json:"media"`
	Narration     string            `json:"narration"`
	Music         string            `json:"music,omitempty"`
	Sounds        []Sound           `json:"sounds,omitempty"`
	NarrationGain float64           `json:"narrationGain"`
	MusicGain     float64           `json:"musicGain"`
	Background    *plan.Background  `json:"background,omitempty"`
	// Characters are the talking figures by asset id, and Mouth is what their
	// mouth does over the whole video.
	Characters map[string]Figure `json:"characters,omitempty"`
	Mouth      []lipsync.Cue     `json:"mouth,omitempty"`
	Stress     []float64         `json:"stress,omitempty"` // when a face raises its brows
}

// Figure is a character with the addresses of its pictures.
type Figure struct {
	*character.Character
	URLs map[string]string `json:"urls,omitempty"` // of its pictures, by file name
	Rev  string            `json:"rev"`            // changes with its file
}

// Font is a family and, when it ships with the video, the file URL.
type Font struct {
	Family string `json:"family"`
	URL    string `json:"url,omitempty"`
}

// Captions holds the resolved caption style and the timed lines.
type Captions struct {
	Style CaptionStyle `json:"style"`
	Lines []Line       `json:"lines"`
}

// CaptionStyle is theme.CaptionStyle with colours resolved to hex values.
type CaptionStyle struct {
	Typeface    string  `json:"typeface,omitempty"`
	FontSize    int     `json:"fontSize"`
	FontWeight  int     `json:"fontWeight"`
	Stroke      int     `json:"stroke"`
	StrokeColor string  `json:"strokeColor"`
	Uppercase   bool    `json:"uppercase"`
	Fill        string  `json:"fill"`
	Active      string  `json:"active"`
	ActiveScale float64 `json:"activeScale"`
	Box         bool    `json:"box"`
}

// Line is one caption line with its words.
type Line struct {
	Start float64           `json:"start"`
	End   float64           `json:"end"`
	Words []transcript.Word `json:"words"`
}

// Media is a local file the renderer can load.
type Media struct {
	URL  string `json:"url"`
	Kind string `json:"kind"`           // image | video
	Loop bool   `json:"loop,omitempty"` // a converted GIF: repeats to fill its beat
	// Clear is a moving picture with a transparent background.
	Clear bool `json:"clear,omitempty"`
	// Luma is how bright a background picture is, 0 to 1, so the words on it
	// can be dark or light.
	Luma *float64 `json:"luma,omitempty"`
	// Strip is set only by the editor's preview: small frames for scrubbing.
	Strip *Strip `json:"strip,omitempty"`
	// Blur is set only by the preview: a tiny, already blurred backdrop.
	Blur string `json:"blur,omitempty"`
}

// Strip is one picture holding a clip's frames in a grid, left to right.
type Strip struct {
	URL   string  `json:"url"`
	Cols  int     `json:"cols"`
	Count int     `json:"count"`
	FPS   float64 `json:"fps"`
	W     int     `json:"w"` // one frame, in pixels
	H     int     `json:"h"`
	Dur   float64 `json:"dur"` // the clip's length in seconds
}

// Compile builds the render document and the files that go with it.
func Compile(in Input) (*compile.Output, *Doc, error) {
	p := in.Plan
	if p.Duration() <= 0 {
		return nil, nil, fmt.Errorf("plan has no timed beats: run `mascut plan sync` first")
	}
	out := compile.NewOutput()
	for src, dst := range map[string]string{
		"assets/vendor/gsap.min.js":        "assets/gsap.min.js",
		"assets/renderer/mascut-render.js": "assets/mascut-render.js",
	} {
		if err := addEmbedded(out, src, dst); err != nil {
			return nil, nil, err
		}
	}
	w, h := p.Size()
	doc := &Doc{
		Version: DocVersion, Title: p.Title, Width: w, Height: h, FPS: FPS,
		NarrationGain: plan.Gain(p.Audio.NarrationGain, 1),
		MusicGain:     plan.Gain(p.Audio.MusicGain, DefaultMusicGain),
		Duration:      p.Duration(), Colors: map[string]string{}, Beats: cameras(p), Media: map[string]Media{},
	}
	for _, k := range theme.Required {
		doc.Colors[k] = in.Theme.Colors[k]
	}
	fonts, err := fontsFor(in, out)
	if err != nil {
		return nil, nil, err
	}
	doc.Fonts = fonts
	if p.Audio.Narration != "" {
		doc.Narration = "assets/narration" + strings.ToLower(filepath.Ext(p.Audio.Narration))
		out.Copies[doc.Narration] = abs(in.ProjectDir, p.Audio.Narration)
	}
	doc.Background = p.Background
	use := func(where, id string, back bool) error {
		if p.Assets[id].Kind == "character" {
			return doc.figure(in, out, where, id)
		}
		m, done := doc.Media[id]
		if !done {
			if in.AssetFile == nil {
				return fmt.Errorf("%s: asset %q: no asset library available", where, id)
			}
			src, err := in.AssetFile(id)
			if err != nil {
				return fmt.Errorf("%s: %w", where, err)
			}
			ext := strings.ToLower(filepath.Ext(src))
			url := "assets/media/" + safeID(id) + ext
			out.Copies[url] = src
			a := p.Assets[id]
			// GIFs (converted) and Giphy MP4s are short loops meant to fill the beat.
			gif := a.Kind == "gif" || a.Source == "giphy" || strings.EqualFold(filepath.Ext(a.File), ".gif")
			m = Media{URL: url, Kind: KindOf(ext), Loop: gif && KindOf(ext) == "video",
				Clear: strings.EqualFold(filepath.Ext(a.File), ".webm") && transparent(src)}
		}
		if back && m.Luma == nil {
			v := luma(out.Copies[m.URL])
			m.Luma = &v
		}
		doc.Media[id] = m
		return nil
	}
	if b := p.Background; b != nil && b.Asset != "" {
		if err := use("background", b.Asset, true); err != nil {
			return nil, nil, err
		}
	}
	for _, b := range p.Beats {
		for _, id := range b.Assets() {
			if err := use("beat "+b.ID, id, false); err != nil {
				return nil, nil, err
			}
		}
		for _, sh := range b.Visuals() {
			if d := sh.Visual.Backdrop; d != nil && d.Asset != "" {
				if err := use("beat "+b.ID, d.Asset, true); err != nil {
					return nil, nil, err
				}
			}
		}
	}
	for _, b := range p.Beats {
		for _, s := range b.Sounds {
			doc.Sounds = append(doc.Sounds, Sound{URL: doc.Media[s.Asset].URL, At: b.Start + s.At, From: s.From,
				Len: p.SoundLen(s), Gain: plan.Gain(s.Gain, plan.DefaultSoundGain), Hush: s.Hush})
		}
	}
	if len(doc.Characters) > 0 {
		loud := loudness(out.Copies[doc.Narration])
		if len(in.Sounds) > 0 {
			doc.Mouth = lipsync.Mouths(in.Sounds, loud)
		} else {
			doc.Mouth = lipsync.Track(in.Spoken, loud)
		}
		for _, f := range doc.Characters {
			if f.Face != nil {
				doc.Stress = stressed(in.Spoken)
			}
		}
	}
	if p.Audio.Music != "" {
		if in.AssetFile == nil {
			return nil, nil, fmt.Errorf("music: no asset library available")
		}
		src, err := in.AssetFile(p.Audio.Music)
		if err != nil {
			return nil, nil, fmt.Errorf("music: %w", err)
		}
		doc.Music = "assets/music" + strings.ToLower(filepath.Ext(src))
		out.Copies[doc.Music] = src
	}
	if p.Captions.Enabled && len(in.Words) > 0 {
		cs, t := in.Caption, in.Theme
		c := &Captions{Style: CaptionStyle{
			Typeface: cs.Face(p.Captions.Typeface), FontSize: cs.FontSize, FontWeight: cs.FontWeight, Stroke: cs.Stroke, StrokeColor: t.Color(cs.StrokeColor),
			Uppercase: cs.Uppercase, Fill: t.Color(cs.Fill), Active: t.Color(cs.Active), ActiveScale: cs.ActiveScale, Box: cs.Box,
		}}
		for _, ln := range captions.Group(in.Words, cs.PerLine(p.Captions.WordsPerLine), 0.7) {
			c.Lines = append(c.Lines, Line{Start: ln.Start, End: ln.End, Words: ln.Words})
		}
		doc.Captions = c
	}
	data, err := json.MarshalIndent(doc, "", " ")
	if err != nil {
		return nil, nil, err
	}
	out.Files["doc.json"] = append(data, '\n')
	out.Files["index.html"] = []byte(indexHTML)
	return out, doc, nil
}

// cameras are the beats with the way of the camera worked out in every shot.
func cameras(p *plan.Plan) []plan.Beat {
	out := slices.Clone(p.Beats)
	for i := range out {
		b := &out[i]
		b.Shots = slices.Clone(b.Shots)
		for j := range len(b.Shots) + 1 {
			v, from, end := &b.Visual, 0.0, b.End-b.Start
			if j > 0 {
				v, from = &b.Shots[j-1].Visual, b.Shots[j-1].At
			}
			if j < len(b.Shots) {
				end = b.Shots[j].At
			}
			v.Camera = v.CameraFor(p.Assets[v.Asset], end-from)
		}
	}
	return out
}

// KindOf maps a file extension to the renderer's media kind. GIFs are
// expected to be converted to MP4 before they get here, because an animated
// <img> cannot be seeked frame by frame.
func KindOf(ext string) string {
	switch strings.ToLower(ext) {
	case ".mp4", ".webm", ".mov", ".m4v":
		return "video"
	case ".mp3", ".wav", ".ogg", ".oga", ".flac", ".m4a", ".aac", ".opus":
		return "audio"
	}
	return "image"
}

// indexHTML is the export page. The renderer reads doc.json, mounts into
// #stage and exposes window.__mascut for the frame grabber.
const indexHTML = `<!doctype html>
<!-- Generated by mascut from plan.json. Edit the plan, not this file. -->
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <title>mascut render</title>
    <style>html, body { margin: 0; padding: 0; overflow: hidden; background: #000; }</style>
    <script src="assets/gsap.min.js"></script>
    <script src="assets/mascut-render.js"></script>
  </head>
  <body>
    <div id="stage"></div>
    <script>
      fetch("doc.json").then((r) => r.json()).then(async (doc) => {
        const player = MascutRender.mount(document.getElementById("stage"), doc, { mode: "export" });
        await player.ready();
        window.__mascut = player;
      }).catch((e) => { window.__mascutError = String(e); });
    </script>
  </body>
</html>
`

func fontsFor(in Input, out *compile.Output) (map[string]Font, error) {
	f := in.Plan.Fonts
	roles := []struct {
		name string
		font *plan.Font
		def  plan.Font
	}{
		{"display", f.Display, plan.Font{Family: "Geist"}},
		{"body", f.Body, plan.Font{Family: "Geist"}},
		{"mono", f.Mono, plan.Font{Family: "Geist Mono"}},
	}
	bundled := map[string]string{"Geist": "Geist-Variable.woff2", "Geist Mono": "GeistMono-Variable.woff2"}
	res := map[string]Font{}
	// Sticker, kinetic and label faces the built-in scenes use.
	for role, f := range Extras {
		url := "assets/fonts/" + f.File
		if err := addEmbedded(out, "assets/fonts/"+f.File, url); err != nil {
			return nil, err
		}
		res[role] = Font{Family: f.Family, URL: url}
	}
	for _, r := range roles {
		font := r.def
		if r.font != nil && r.font.Family != "" {
			font = *r.font
		}
		var url string
		switch {
		case font.File != "":
			url = "assets/fonts/" + filepath.Base(font.File)
			out.Copies[url] = abs(in.ProjectDir, font.File)
		case bundled[font.Family] != "":
			url = "assets/fonts/" + bundled[font.Family]
			if err := addEmbedded(out, "assets/fonts/"+bundled[font.Family], url); err != nil {
				return nil, err
			}
		}
		res[r.name] = Font{Family: font.Family, URL: url}
	}
	for role, name := range map[string]string{"geist": "Geist", "geist-mono": "Geist Mono"} {
		url := "assets/fonts/" + bundled[name]
		if err := addEmbedded(out, url, url); err != nil {
			return nil, err
		}
		res[role] = Font{Family: name, URL: url}
	}
	if devanagari(in.Plan) {
		for role, font := range map[string]Font{
			"devanagari":      {Family: "Noto Sans Devanagari", URL: "assets/fonts/NotoSansDevanagari-Variable.ttf"},
			"devanagariHeavy": {Family: "Noto Sans Devanagari Heavy", URL: "assets/fonts/NotoSansDevanagari-Heavy.ttf"},
		} {
			if err := addEmbedded(out, font.URL, font.URL); err != nil {
				return nil, err
			}
			res[role] = font
		}
	}
	for key, font := range f.Library {
		if _, reserved := res[key]; reserved || font.File == "" {
			continue
		}
		src := abs(in.ProjectDir, font.File)
		if info, err := os.Stat(src); err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("font %q is missing: %s", font.Family, font.File)
		}
		url := "assets/fonts/" + filepath.Base(font.File)
		out.Copies[url] = src
		// Distinct browser names keep imported faces separate from system fonts
		// and from other weights imported as standalone font files.
		res[key] = Font{Family: "Mascut " + safeID(key), URL: url}
	}
	return res, nil
}

// devanagari reports whether the video shows Hindi letters, which none of the
// other faces have.
func devanagari(p *plan.Plan) bool {
	text, _ := json.Marshal(p)
	return p.Audio.Language == "hi" || strings.ContainsFunc(string(text), func(r rune) bool { return unicode.Is(unicode.Devanagari, r) && r != '।' })
}

// Extras are the display faces every video ships with, by role.
var Extras = map[string]plan.Font{
	"condensed": {Family: "Anton", File: "Anton-Regular.ttf"},                 // stickers, name tags (OFL)
	"comic":     {Family: "Bangers", File: "Bangers-Regular.ttf"},             // kinetic words (OFL)
	"comic2":    {Family: "Luckiest Guy", File: "LuckiestGuy-Regular.ttf"},    // captions on shorts (Apache 2.0)
	"chunky":    {Family: "Mascut Chunky", File: "MascutChunky-Regular.ttf"},  // one-word captions, titles (OFL, a changed Coiny)
	"pixel":     {Family: "Press Start 2P", File: "PressStart2P-Regular.ttf"}, // labels, years, diagrams (OFL)
}

func addEmbedded(out *compile.Output, src, dst string) error {
	data, err := fs.ReadFile(mascut.Files, src)
	if err != nil {
		return fmt.Errorf("embedded %s: %w (run `make renderer`)", src, err)
	}
	out.Files[dst] = data
	return nil
}

func abs(dir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(dir, p)
}

func safeID(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return b.String()
}

// transparent reports whether a WebM carries an alpha channel.
func transparent(file string) bool {
	return remember("alpha", file, func() (bool, bool) {
		out, err := proc.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
			"-show_entries", "stream_tags=alpha_mode", "-of", "csv=p=0", file).Output()
		return strings.TrimSpace(string(out)) == "1", err == nil
	})
}

// luma is the average brightness of a picture, or of a video's first frame.
func luma(file string) float64 {
	return remember("luma", file, func() (float64, bool) {
		out, err := proc.Command("ffmpeg", "-v", "error", "-i", file, "-frames:v", "1", "-vf",
			"scale=32:32,format=gray,scale=1:1:flags=area", "-f", "rawvideo", "-").Output()
		if err != nil || len(out) == 0 {
			return 0, false
		}
		return float64(out[0]) / 255, true
	})
}

var known sync.Map

// remember keeps what was measured in a file for as long as the file stays the
// same: every edit compiles the video again, and measuring starts a program.
func remember[T any](what, file string, measure func() (T, bool)) T {
	st, err := os.Stat(file)
	if err != nil {
		v, _ := measure()
		return v
	}
	key := fmt.Sprint(what, "|", file, "|", st.Size(), "|", st.ModTime().UnixNano())
	if v, ok := known.Load(key); ok {
		return v.(T)
	}
	v, ok := measure()
	if ok {
		known.Store(key, v)
	}
	return v
}

// figure adds a character to the document.
func (doc *Doc) figure(in Input, out *compile.Output, where, id string) error {
	if _, done := doc.Characters[id]; done {
		return nil
	}
	if in.AssetFile == nil {
		return fmt.Errorf("%s: character %q: no asset library available", where, id)
	}
	file, err := in.AssetFile(id)
	if err != nil {
		return fmt.Errorf("%s: %w", where, err)
	}
	c, err := character.Load(file)
	if err != nil {
		return fmt.Errorf("%s: %w", where, err)
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	f := Figure{Character: c, Rev: fmt.Sprintf("%x", sha256.Sum256(raw))[:12]}
	for _, name := range c.Files() {
		if f.URLs == nil {
			f.URLs = map[string]string{}
		}
		f.URLs[name] = "assets/media/" + safeID(id) + "-" + f.Rev + "-" + name
		out.Copies[f.URLs[name]] = filepath.Join(filepath.Dir(file), name)
	}
	if doc.Characters == nil {
		doc.Characters = map[string]Figure{}
	}
	doc.Characters[id] = f
	return nil
}

// stressed finds the words a speaker leans on: long ones that take longer to
// say than most, and not two of them close together.
func stressed(words []transcript.Word) (out []float64) {
	last := -9.0
	for _, w := range words {
		letters := len([]rune(strings.Trim(w.Text, " .,!?;:'\"")))
		if letters < 4 || w.End-w.Start < 0.34 || w.Start-last < 1.7 {
			continue
		}
		last = w.Start
		out = append(out, math.Round(w.Start*1000)/1000)
	}
	return out
}

// loudness of the narration, for closing a character's mouth in pauses.
func loudness(file string) []float64 {
	if file == "" {
		return nil
	}
	const rate = 8000
	return remember("loudness", file, func() ([]float64, bool) {
		raw, err := proc.Command("ffmpeg", "-v", "error", "-i", file, "-f", "s16le", "-ac", "1", "-ar", fmt.Sprint(rate), "-").Output()
		if err != nil {
			return nil, false
		}
		pcm := make([]int16, len(raw)/2)
		for i := range pcm {
			pcm[i] = int16(uint16(raw[2*i]) | uint16(raw[2*i+1])<<8)
		}
		return lipsync.Loudness(pcm, rate), true
	})
}
