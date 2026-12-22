package plan

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Background is what shows wherever a shot leaves the stage empty. A picture
// or video wins over the colour. Nothing set, or the colour "grid", is the
// tinted stage with a faint grid.
type Background struct {
	Color string  `json:"color,omitempty"` // #rrggbb, or "grid"
	Asset string  `json:"asset,omitempty"` // image, GIF or video; it loops
	Dim   float64 `json:"dim,omitempty"`   // 0 to 0.9: how much darker the picture is
}

// Grid is the colour that means the built-in stage.
const Grid = "grid"

var hexColour = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Problem says what is wrong with a background, or "".
func (b *Background) Problem(assets map[string]Asset) string {
	switch {
	case b == nil:
		return ""
	case b.Color != "" && b.Color != Grid && !hexColour.MatchString(b.Color):
		return fmt.Sprintf("background colour %q: write it as #rrggbb, or \"grid\"", b.Color)
	case b.Dim < 0 || b.Dim > 0.9:
		return "background dim must be between 0 and 0.9"
	case b.Asset != "" && assets[b.Asset].Kind == "audio":
		return fmt.Sprintf("background %q is a sound, not a picture or video", b.Asset)
	}
	return ""
}

// NamedColour turns the plain names people use into hex.
func NamedColour(s string) string {
	switch s = strings.ToLower(strings.TrimSpace(s)); s {
	case "black":
		return "#000000"
	case "white":
		return "#ffffff"
	}
	return s
}

func (p *Plan) setBackground(value json.RawMessage) error {
	var b *Background
	if len(value) > 0 {
		if err := strictDecode(value, &b); err != nil {
			return fmt.Errorf("background: %w", err)
		}
	}
	if b != nil {
		b.Color = NamedColour(b.Color)
		if msg := b.Problem(p.Assets); msg != "" {
			return fmt.Errorf("%s", msg)
		}
		if b.Asset == "" && (b.Color == "" || b.Color == Grid) {
			b = nil
		}
	}
	p.Background = b
	return nil
}
