// Package plan defines the engine-neutral edit plan: an ordered list of
// narration beats, each with one visual. plan.json is the single source of
// truth for a video; everything else is an input or derived from it.
package plan

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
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
	Assets   map[string]Asset `json:"assets,omitempty"` // provenance of every third-party file used
}

// Fonts picks the typefaces for the video. Each role is a family name; if
// File is set it is a font file in the project (e.g. fonts/Inter.woff2).
// Empty roles fall back to the bundled Geist / Geist Mono.
type Fonts struct {
	Display *Font `json:"display,omitempty"` // headlines, keyword cards
	Body    *Font `json:"body,omitempty"`    // captions, labels
	Mono    *Font `json:"mono,omitempty"`    // code scenes
}

type Font struct {
	Family string `json:"family"`
	File   string `json:"file,omitempty"`
}

type Captions struct {
	Enabled      bool   `json:"enabled"`
	Style        string `json:"style,omitempty"`        // caption style id, e.g. "pop"
	WordsPerLine int    `json:"wordsPerLine,omitempty"` // default 3
}

type Audio struct {
	Narration  string `json:"narration"`            // path relative to the project
	Transcript string `json:"transcript,omitempty"` // word timings (HyperFrames/whisper format)
	Music      string `json:"music,omitempty"`      // optional background music asset id
}

type Beat struct {
	ID         string    `json:"id"`
	Text       string    `json:"text"`   // what the narrator says in this beat
	Start      float64   `json:"start"`  // seconds, filled by `mascut plan sync`
	End        float64   `json:"end"`    // seconds, filled by `mascut plan sync`
	Visual     Visual    `json:"visual"` // what is on screen
	Overlays   []Overlay `json:"overlays,omitempty"`
	Commentary bool      `json:"commentary,omitempty"` // narrator comments over a third-party clip
	Notes      string    `json:"notes,omitempty"`      // free text for the human/agent, ignored by render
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
type Visual struct {
	Type      string    `json:"type"`
	Text      string    `json:"text,omitempty"`
	Subtitle  string    `json:"subtitle,omitempty"`
	Emoji     string    `json:"emoji,omitempty"`
	Code      string    `json:"code,omitempty"`
	Lang      string    `json:"lang,omitempty"`
	Reveal    string    `json:"reveal,omitempty"`
	Highlight []int     `json:"highlight,omitempty"`
	Asset     string    `json:"asset,omitempty"`
	Trim      []float64 `json:"trim,omitempty"`
	Muted     *bool     `json:"muted,omitempty"`
}

// Overlay is a small element on top of the visual (an emoji sticker or label).
type Overlay struct {
	Type string  `json:"type"` // "emoji" | "label"
	Text string  `json:"text"`
	At   float64 `json:"at,omitempty"` // seconds into the beat
}

// Asset records where a third-party file came from. Seconds used is derived
// from the beats that reference it (see Plan.SecondsUsed).
type Asset struct {
	File      string  `json:"file"`             // local cached path (absolute or relative to library)
	Kind      string  `json:"kind"`             // image | gif | video | audio
	Source    string  `json:"source"`           // provider id: pexels, giphy, wikimedia, user-url, ...
	SourceURL string  `json:"sourceUrl"`        // page the file came from
	License   string  `json:"license"`          // e.g. "Pexels License", "CC BY-SA 4.0", "unverified, user-supplied"
	Author    string  `json:"author,omitempty"` // credit line
	Fetched   string  `json:"fetched"`          // YYYY-MM-DD
	Duration  float64 `json:"duration,omitempty"`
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
		if b.Visual.Asset == "" {
			continue
		}
		d := b.End - b.Start
		if len(b.Visual.Trim) == 2 && b.Visual.Trim[1] > b.Visual.Trim[0] {
			if t := b.Visual.Trim[1] - b.Visual.Trim[0]; t < d {
				d = t
			}
		}
		out[b.Visual.Asset] += d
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
		Theme:    "catppuccin-mocha",
		Captions: Captions{Enabled: true, Style: "pop", WordsPerLine: 3},
		Audio:    Audio{Narration: "audio/narration.wav", Transcript: "audio/transcript.json"},
	}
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
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

var sentenceEnd = regexp.MustCompile(`([.!?])\s+`)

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
