// Package theme loads colour themes and caption styles. Both the video
// compiler and the GUI read the same JSON files in themes/.
package theme

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/wrenlyte/mascut"
)

// Theme is a named palette of semantic colours.
type Theme struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Dark   bool              `json:"dark"`
	Source string            `json:"source,omitempty"`
	Colors map[string]string `json:"colors"`
}

// Required lists the semantic colour keys every theme must define.
var Required = []string{"bg", "bgElevated", "surface", "border", "fg", "fgMuted",
	"accent", "accent2", "highlight", "success", "warning", "danger", "onAccent"}

// CaptionStyle describes how captions look. Colour fields may be a hex value
// or a semantic key from the theme (e.g. "highlight").
type CaptionStyle struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	FontSize    int     `json:"fontSize"`
	FontWeight  int     `json:"fontWeight"`
	Stroke      int     `json:"stroke"`
	Uppercase   bool    `json:"uppercase"`
	Fill        string  `json:"fill"`
	StrokeColor string  `json:"strokeColor"`
	Active      string  `json:"active"`
	ActiveScale float64 `json:"activeScale"`
	Box         bool    `json:"box"`
	Typeface    string  `json:"typeface,omitempty"` // the style's own face, unless the video picks another
	Words       int     `json:"words,omitempty"`    // words shown at once; 0 leaves it to the video
}

// Face is the typeface of the captions: the one chosen for the video, or the style's own.
func (c *CaptionStyle) Face(chosen string) string {
	if chosen != "" {
		return chosen
	}
	return c.Typeface
}

// PerLine is how many words are shown at once.
func (c *CaptionStyle) PerLine(chosen int) int {
	if c.Words > 0 {
		return c.Words
	}
	return chosen
}

// Color resolves a hex value or semantic key against the theme.
func (t *Theme) Color(v string) string {
	if strings.HasPrefix(v, "#") || v == "" {
		return v
	}
	if c, ok := t.Colors[v]; ok {
		return c
	}
	return "#ff00ff" // loud on purpose: a missing key should be noticed
}

// Load returns the theme with the given id.
func Load(id string) (*Theme, error) {
	var t Theme
	if err := readJSON(path.Join("themes", id+".json"), &t); err != nil {
		return nil, fmt.Errorf("unknown theme %q (see `mascut themes`): %w", id, err)
	}
	return &t, nil
}

// LoadCaption returns the caption style with the given id.
func LoadCaption(id string) (*CaptionStyle, error) {
	var c CaptionStyle
	if err := readJSON(path.Join("themes/captions", id+".json"), &c); err != nil {
		return nil, fmt.Errorf("unknown caption style %q: %w", id, err)
	}
	return &c, nil
}

// List returns all theme ids, sorted.
func List() []string { return ids("themes") }

// ListCaptions returns all caption style ids, sorted.
func ListCaptions() []string { return ids("themes/captions") }

func ids(dir string) []string {
	entries, _ := fs.ReadDir(mascut.Files, dir)
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			out = append(out, strings.TrimSuffix(e.Name(), ".json"))
		}
	}
	sort.Strings(out)
	return out
}

func readJSON(p string, v any) error {
	data, err := fs.ReadFile(mascut.Files, p)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
