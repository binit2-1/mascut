// Package plan defines the engine-neutral edit plan: an ordered list of
// narration beats, each with one visual. plan.json is the single source of
// truth for a video; everything else is an input or derived from it.
package plan

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// Version is the current schema version.
const Version = 1

type Plan struct {
	Version  int              `json:"version"`
	Title    string           `json:"title"`
	Format   string           `json:"format"`          // a preset id from Formats: vertical, landscape, portrait, square
	Theme    string           `json:"theme,omitempty"` // theme id, e.g. "catppuccin-mocha"
	Fonts    Fonts            `json:"fonts,omitempty"`
	Captions Captions         `json:"captions"`
	Audio    Audio            `json:"audio"`
	Beats    []Beat           `json:"beats"`
	Assets   map[string]Asset `json:"assets,omitempty"`  // provenance of every third-party file used
	Markers  []Marker         `json:"markers,omitempty"` // notes pinned to a time, by the human or an agent

	Background *Background `json:"background,omitempty"` // nil: the built-in stage

	// OwnOnly: nothing from the internet. The checks refuse such media.
	OwnOnly bool `json:"ownOnly,omitempty"`
}

// Outside reports whether the file came from the internet. The sound effects
// of Mascut's own library did not.
func (a Asset) Outside() bool {
	return a.Kind != "character" && a.Source != "own" && a.Source != "local-file" && a.Source != "mascut"
}

// Marker is a note at a time in the video ("make this punchier"). Markers
// never render; they are how the human and an agent point at a moment.
type Marker struct {
	T    float64 `json:"t"`
	Note string  `json:"note,omitempty"`
}

// Fonts picks the typefaces for the video. Each role is a family name; if
// File is set it is a font file in the project (e.g. fonts/Inter.woff2).
// Empty roles fall back to the bundled Geist / Geist Mono.
type Fonts struct {
	Library map[string]Font `json:"library,omitempty"`
	Display *Font           `json:"display,omitempty"` // headlines, keyword cards
	Body    *Font           `json:"body,omitempty"`    // captions, labels
	Mono    *Font           `json:"mono,omitempty"`    // code scenes
}

type Font struct {
	Family string `json:"family"`
	File   string `json:"file,omitempty"`
}

type Captions struct {
	Typeface     string            `json:"typeface,omitempty"`
	Words        []transcript.Word `json:"words,omitempty"` // optional hand-edited text and timing
	Enabled      bool              `json:"enabled"`
	Style        string            `json:"style,omitempty"`        // caption style id, e.g. "pop"
	WordsPerLine int               `json:"wordsPerLine,omitempty"` // default 3
}

// Reader is the machine voice a narration was made with.
type Reader struct {
	Engine string `json:"engine"`
	Voice  string `json:"voice,omitempty"`
}

type Audio struct {
	Narration     string   `json:"narration"`            // path relative to the project
	Transcript    string   `json:"transcript,omitempty"` // word timings (HyperFrames/whisper format)
	Language      string   `json:"language,omitempty"`   // of the narration: en (or empty) or hi
	Music         string   `json:"music,omitempty"`      // optional background music asset id, ducked under the voice
	NarrationGain *float64 `json:"narrationGain,omitempty"`
	MusicGain     *float64 `json:"musicGain,omitempty"`
	// Voice read the script; nil for a recording of a person.
	Voice *Reader `json:"voice,omitempty"`
	// Sound effects were removed on 2026-12-22. These stay so older plans open.
	EffectsGain *float64 `json:"effectsGain,omitempty"`
	AutoSfx     *bool    `json:"autoSfx,omitempty"`
}

// Gain returns the saved linear gain, or the historical default.
func Gain(value *float64, fallback float64) float64 {
	if value == nil {
		return fallback
	}
	return max(0, min(1, *value))
}

type Beat struct {
	ID         string    `json:"id"`
	Text       string    `json:"text"`             // what the narrator says in this beat
	Start      float64   `json:"start"`            // seconds, filled by `mascut plan sync`
	End        float64   `json:"end"`              // seconds, filled by `mascut plan sync`
	Locked     bool      `json:"locked,omitempty"` // hand-timed in the editor: sync keeps Start/End
	Visual     Visual    `json:"visual"`           // what is on screen first
	Shots      []Shot    `json:"shots,omitempty"`  // more cuts inside the beat
	Overlays   []Overlay `json:"overlays,omitempty"`
	Sounds     []Sound   `json:"sounds,omitempty"`     // sound effects, see sound.go
	Sfx        []Sfx     `json:"sfx,omitempty"`        // no longer played; kept so older plans open
	Voices     int       `json:"voices,omitempty"`     // copies of the voice on top of each other: a shout (pipeline.Shout)
	Commentary bool      `json:"commentary,omitempty"` // narrator comments over a third-party clip
	Notes      string    `json:"notes,omitempty"`      // free text for the human/agent, ignored by render
}

// Shot is an extra cut inside a beat, At seconds after the beat starts.
type Shot struct {
	At     float64 `json:"at"`
	Visual Visual  `json:"visual"`
}

// Sfx is a sound effect from an older plan. Mascut no longer plays them.
type Sfx struct {
	At    float64 `json:"at"`
	Sound string  `json:"sound"`
}

// Visuals returns every visual of the beat with its start time (seconds
// into the beat), in order: the main visual, then the shots.
func (b Beat) Visuals() []Shot {
	out := []Shot{{At: 0, Visual: b.Visual}}
	return append(out, b.Shots...)
}

// Card is one tweet, headline or document card in a "cards" visual.
type Card struct {
	Style  string   `json:"style"` // tweet | headline | doc
	Name   string   `json:"name,omitempty"`
	Handle string   `json:"handle,omitempty"`
	Avatar string   `json:"avatar,omitempty"` // asset id
	Outlet string   `json:"outlet,omitempty"`
	Title  string   `json:"title,omitempty"`
	Text   string   `json:"text,omitempty"`
	Mark   []string `json:"mark,omitempty"` // phrases to highlight
	Stats  bool     `json:"stats,omitempty"`
	At     float64  `json:"at,omitempty"`
}

// DiagramItem is a box, grid or label in a "diagram" visual. Positions and
// sizes are % of the frame; X/Y is the centre.
type DiagramItem struct {
	ID    string  `json:"id"`
	Text  string  `json:"text,omitempty"`
	Kind  string  `json:"kind,omitempty"` // box (default) | grid | label
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w,omitempty"`
	H     float64 `json:"h,omitempty"`
	Color string  `json:"color,omitempty"`
	At    float64 `json:"at,omitempty"`
}

// DiagramArrow joins two diagram items.
type DiagramArrow struct {
	From  string  `json:"from"`
	To    string  `json:"to"`
	At    float64 `json:"at,omitempty"`
	Color string  `json:"color,omitempty"`
}

// Visual is one scene. Type decides which fields matter:
//
//	title:   Text (+ Subtitle)
//	keyword: Text (+ Emoji)
//	emoji:   Emoji (+ Text as label)
//	code:    Code, Lang, Reveal ("lines" | "all"), Highlight (1-based lines)
//	image:   Asset
//	clip:    Asset, Trim [from, to] seconds, Muted
//	screen:  Asset (a screen recording), Trim
//	footage: Asset (video), Trim, Muted
//	kinetic: Text, Font (comic | condensed | pixel)
//	cutout:  Asset (transparent), Bg (asset behind), Enter
//	cards:   Cards
//	diagram: Title, Items, Arrows
//	counter: Text (label), From, To, Decimals, Prefix, Suffix
//	logo:    Asset, Text (name), Vs (second logo asset)
//
// Every visual also takes Zoom, ZoomAt and Transition (see plan-schema.md).
type Visual struct {
	Type      string    `json:"type"`
	Text      string    `json:"text,omitempty"`
	Subtitle  string    `json:"subtitle,omitempty"`
	Title     string    `json:"title,omitempty"`
	Emoji     string    `json:"emoji,omitempty"`
	Code      string    `json:"code,omitempty"`
	Lang      string    `json:"lang,omitempty"`
	Reveal    string    `json:"reveal,omitempty"`
	Highlight []int     `json:"highlight,omitempty"`
	Asset     string    `json:"asset,omitempty"`
	Trim      []float64 `json:"trim,omitempty"`
	Muted     *bool     `json:"muted,omitempty"`
	Typeface  string    `json:"typeface,omitempty"`
	Font      string    `json:"font,omitempty"`
	Fit       string    `json:"fit,omitempty"` // cover | contain (default depends on type and format)
	// FocusX and FocusY are the point of the picture that matters, in % of it,
	// and Closer how many times bigger it is shown (1 to 6). With any of them
	// the picture fills the frame.
	FocusX   *float64       `json:"focusX,omitempty"`
	FocusY   *float64       `json:"focusY,omitempty"`
	Closer   float64        `json:"closer,omitempty"`
	Bg       string         `json:"bg,omitempty"`
	Enter    string         `json:"enter,omitempty"`
	Vs       string         `json:"vs,omitempty"`
	Cards    []Card         `json:"cards,omitempty"`
	Items    []DiagramItem  `json:"items,omitempty"`
	Arrows   []DiagramArrow `json:"arrows,omitempty"`
	From     *float64       `json:"from,omitempty"`
	To       *float64       `json:"to,omitempty"`
	Decimals int            `json:"decimals,omitempty"`
	Prefix   string         `json:"prefix,omitempty"`
	Suffix   string         `json:"suffix,omitempty"`
	Zoom     string         `json:"zoom,omitempty"`   // push | punch | out | none | clicks
	ZoomAt   float64        `json:"zoomAt,omitempty"` // seconds into the shot, for punch
	// Camera is a way through the picture instead of one zoom, see camera.go.
	Camera     []CameraPoint `json:"camera,omitempty"`
	Transition string        `json:"transition,omitempty"`
	// Backdrop is this shot's own background instead of the video's.
	Backdrop *Background `json:"backdrop,omitempty"`
	// Where text shots sit: an offset from the centre in % of the frame, a
	// size in % (100 = normal) and a rotation in degrees.
	DX    float64 `json:"dx,omitempty"`
	DY    float64 `json:"dy,omitempty"`
	Scale float64 `json:"scale,omitempty"`
	Rot   float64 `json:"rot,omitempty"`
}

// Assets lists every asset id the visual uses.
func (v Visual) Assets() []string {
	var out []string
	for _, id := range []string{v.Asset, v.Bg, v.Vs} {
		if id != "" {
			out = append(out, id)
		}
	}
	if v.Backdrop != nil && v.Backdrop.Asset != "" {
		out = append(out, v.Backdrop.Asset)
	}
	for _, c := range v.Cards {
		if c.Avatar != "" {
			out = append(out, c.Avatar)
		}
	}
	return out
}

// Assets lists every asset id the beat uses (visuals and overlays).
func (b Beat) Assets() []string {
	var out []string
	for _, s := range b.Visuals() {
		out = append(out, s.Visual.Assets()...)
	}
	for _, o := range b.Overlays {
		if o.Asset != "" {
			out = append(out, o.Asset)
		}
	}
	for _, s := range b.Sounds {
		if s.Asset != "" {
			out = append(out, s.Asset)
		}
	}
	return out
}

// Moods are what a character overlay can look like.
var Moods = []string{"explaining", "open", "pointing", "idea", "happy", "excited", "thinking", "unsure", "worried", "surprised", "sad", "angry", "neutral", "proud", "disappointed", "crying", "tired"}

// Face changes how a character looks for one moment, on top of its mood. Every
// field may be empty: then the mood decides. Left and right are the sides of
// the picture before it is mirrored.
type Face struct {
	Brows string `json:"brows,omitempty"`
	Eyes  string `json:"eyes,omitempty"`
	Gaze  string `json:"gaze,omitempty"`
	Mouth string `json:"mouth,omitempty"`
	Mark  string `json:"mark,omitempty"` // a sign of the feeling, on top of the mood's own
}

// FaceWords are what each field of a Face can be. renderer/face.ts draws them.
var FaceWords = map[string][]string{
	"brows": {"up", "down", "left-up", "right-up", "worried", "angry"},
	"eyes":  {"wide", "squint", "half", "closed", "happy", "blank"},
	"gaze":  {"viewer", "content", "up", "down", "away"},
	"mouth": {"smile", "smirk", "flat", "frown"},
	"mark":  {"anger", "gloom", "bags", "tears", "tear", "blush", "sparkle", "weary", "tongue", "none"},
}

// Check names the first word it does not know.
func (f *Face) Check() error {
	if f == nil {
		return nil
	}
	for _, x := range [][2]string{{"brows", f.Brows}, {"eyes", f.Eyes}, {"gaze", f.Gaze}, {"mouth", f.Mouth}, {"mark", f.Mark}} {
		if x[1] != "" && !slices.Contains(FaceWords[x[0]], x[1]) {
			return fmt.Errorf("a face's %s are %s, not %q", x[0], strings.Join(FaceWords[x[0]], ", "), x[1])
		}
	}
	return nil
}

// Overlay is an element on top of whatever shot is showing. X/Y are % of the
// frame (the element's centre); 0 means "the type's default place".
type Overlay struct {
	Typeface string  `json:"typeface,omitempty"`
	Type     string  `json:"type"` // text | sticker | nametag | arrow | pointer | image | emoji | label | character
	Text     string  `json:"text,omitempty"`
	At       float64 `json:"at,omitempty"`  // seconds into the beat
	Dur      float64 `json:"dur,omitempty"` // seconds; 0 = until the beat ends
	Style    string  `json:"style,omitempty"`
	X        float64 `json:"x,omitempty"`
	Y        float64 `json:"y,omitempty"`
	TX       float64 `json:"tx,omitempty"` // arrow head
	TY       float64 `json:"ty,omitempty"`
	Rot      float64 `json:"rot,omitempty"`
	Scale    float64 `json:"scale,omitempty"` // image: width as % of the frame; text overlays: size in % (100 = normal)
	Asset    string  `json:"asset,omitempty"`
	Enter    string  `json:"enter,omitempty"`
	Exit     string  `json:"exit,omitempty"` // how it leaves; empty = cut away
	Move     string  `json:"move,omitempty"` // what it keeps doing: float | bob | wiggle | shake | spin | grow
	Color    string  `json:"color,omitempty"`
	Mood     string  `json:"mood,omitempty"` // character: explaining, happy, sad, ...
	Flip     bool    `json:"flip,omitempty"` // character: mirrored, to face the other way
	Face     *Face   `json:"face,omitempty"` // character: a change to the mood's face
	// Free text (type "text"): size in px on a 1080-wide frame, wrap width in %
	// of the frame (0 = one line per typed line), and its look.
	Size    float64 `json:"size,omitempty"`
	W       float64 `json:"w,omitempty"`
	Weight  int     `json:"weight,omitempty"`
	Align   string  `json:"align,omitempty"`   // left | center | right
	Outline string  `json:"outline,omitempty"` // colour of the letter outline
	Fill    string  `json:"fill,omitempty"`    // colour of the box behind the text
}

// Asset records where a third-party file came from. Seconds used is derived
// from the beats that reference it (see Plan.SecondsUsed).
type Asset struct {
	File      string  `json:"file"`             // local cached path (absolute or relative to library)
	Kind      string  `json:"kind"`             // image | gif | video | audio | character
	Source    string  `json:"source"`           // provider id: pexels, giphy, wikimedia, user-url, ...
	SourceURL string  `json:"sourceUrl"`        // page the file came from
	License   string  `json:"license"`          // e.g. "Pexels License", "CC BY-SA 4.0", "unverified, user-supplied"
	Author    string  `json:"author,omitempty"` // credit line
	Fetched   string  `json:"fetched"`          // YYYY-MM-DD
	Duration  float64 `json:"duration,omitempty"`
	Spots     []Spot  `json:"spots,omitempty"` // a recording: where the pointer clicked and pointed
}

// Verified reports whether the asset has a known license.
func (a Asset) Verified() bool {
	return a.License != "" && !strings.Contains(strings.ToLower(a.License), "unverified")
}

// Size returns the pixel dimensions for the plan's format. Unknown formats
// fall back to vertical (the validator reports them).
func (p *Plan) Size() (w, h int) {
	if f, err := LookupFormat(p.Format); err == nil {
		return f.Width, f.Height
	}
	return 1080, 1920
}

// Duration is the end of the last beat.
func (p *Plan) Duration() float64 {
	if len(p.Beats) == 0 {
		return 0
	}
	return p.Beats[len(p.Beats)-1].End
}

// SecondsUsed sums how long each asset is on screen across all beats.
func (p *Plan) SecondsUsed() map[string]float64 {
	out := map[string]float64{}
	for _, b := range p.Beats {
		shots := b.Visuals()
		for i, s := range shots {
			v := s.Visual
			if v.Asset == "" {
				continue
			}
			end := b.End - b.Start
			if i+1 < len(shots) {
				end = shots[i+1].At
			}
			d := max(end-s.At, 0)
			if len(v.Trim) == 2 && v.Trim[1] > v.Trim[0] {
				d = min(d, v.Trim[1]-v.Trim[0])
			}
			out[v.Asset] += d
		}
	}
	return out
}

// New returns a plan with defaults filled in.
func New(title, format string) *Plan {
	if format == "" {
		format = "vertical"
	}
	return &Plan{
		Version:  Version,
		Title:    title,
		Format:   format,
		Theme:    "newsroom",
		Captions: Captions{Enabled: DefaultCaptions(format), Style: "pop", WordsPerLine: 3},
		Audio:    Audio{Narration: "audio/narration.wav", Transcript: "audio/transcript.json"},
	}
}

// DefaultCaptions: no burned-in captions on 16:9 YouTube videos (as in the
// format we copy), word-chunk captions on vertical and feed formats.
func DefaultCaptions(format string) bool {
	f, err := LookupFormat(format)
	return err != nil || f.Width <= f.Height
}

// Load reads and parses a plan file.
func Load(path string) (*Plan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Plan
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if p.Captions.WordsPerLine == 0 {
		p.Captions.WordsPerLine = 3
	}
	return &p, nil
}

// Save writes the plan as indented JSON.
func Save(path string, p *Plan) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	// Write then rename, so a reader (the editor's watcher, an agent) never
	// sees half a file.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return proc.Rename(tmp, path)
}

var sentenceEnd = regexp.MustCompile(`([.!?।])\s+`)

// SplitSentences splits a script into sentence-sized beats. Blank lines also
// split, so a human can force a beat boundary.
func SplitSentences(script string) []string {
	var out []string
	for _, para := range regexp.MustCompile(`\n\s*\n`).Split(script, -1) {
		para = strings.Join(strings.Fields(para), " ")
		if para == "" {
			continue
		}
		marked := sentenceEnd.ReplaceAllString(para, "$1\x00")
		for s := range strings.SplitSeq(marked, "\x00") {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

// FromScript builds a first draft plan: one beat per sentence, the first beat
// as a keyword hook and the rest as keyword cards. The agent (or human) then
// replaces visuals with better ones.
func FromScript(title, format, script string) *Plan {
	p := New(title, format)
	for i, s := range SplitSentences(script) {
		v := Visual{Type: "keyword", Text: Headline(s)}
		if i == 0 {
			v = Visual{Type: "title", Text: title}
			if title == "" {
				v.Text = Headline(s)
			}
		}
		p.Beats = append(p.Beats, Beat{ID: fmt.Sprintf("b%02d", i+1), Text: s, Visual: v})
	}
	return p
}

var stop = map[string]bool{"the": true, "a": true, "an": true, "is": true, "are": true, "and": true, "or": true,
	"but": true, "of": true, "to": true, "in": true, "it": true, "that": true, "this": true, "with": true,
	"for": true, "on": true, "you": true, "your": true, "has": true, "have": true, "does": true, "do": true,
	"how": true, "what": true, "when": true, "every": true, "just": true, "so": true, "be": true, "as": true}

// Headline picks up to three content words from a sentence as a placeholder
// keyword card. It is deliberately dumb; the agent is expected to improve it.
func Headline(sentence string) string {
	var words []string
	for w := range strings.FieldsSeq(sentence) {
		clean := strings.Trim(w, ".,!?;:\"'()")
		if clean == "" || stop[strings.ToLower(clean)] {
			continue
		}
		words = append(words, clean)
		if len(words) == 3 {
			break
		}
	}
	return strings.ToUpper(strings.Join(words, " "))
}
