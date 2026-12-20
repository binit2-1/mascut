package theme

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Contrast returns the WCAG 2.x contrast ratio of two hex colours (1..21).
func Contrast(a, b string) (float64, error) {
	la, err := luminance(a)
	if err != nil {
		return 0, err
	}
	lb, err := luminance(b)
	if err != nil {
		return 0, err
	}
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05), nil
}

func luminance(hex string) (float64, error) {
	h := strings.TrimPrefix(hex, "#")
	if len(h) != 6 {
		return 0, fmt.Errorf("bad colour %q", hex)
	}
	var ch [3]float64
	for i := range 3 {
		v, err := strconv.ParseUint(h[i*2:i*2+2], 16, 8)
		if err != nil {
			return 0, fmt.Errorf("bad colour %q", hex)
		}
		c := float64(v) / 255
		if c <= 0.03928 {
			ch[i] = c / 12.92
		} else {
			ch[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*ch[0] + 0.7152*ch[1] + 0.0722*ch[2], nil
}

// Pair is a foreground/background pair that must meet a minimum ratio.
type Pair struct {
	Fg, Bg string
	Min    float64
	Why    string
}

// AAPairs are the WCAG AA checks every theme must pass: 4.5:1 for body
// text, 3:1 for large text and UI elements.
var AAPairs = []Pair{
	{"fg", "bg", 4.5, "body text"},
	{"fg", "surface", 4.5, "text on panels"},
	{"fg", "bgElevated", 4.5, "text in the sidebar"},
	{"fgMuted", "bg", 4.5, "secondary text"},
	{"accent", "bg", 3, "accent text and focus rings (large/UI)"},
	{"onAccent", "accent", 4.5, "text on accent buttons"},
	{"danger", "bg", 3, "error text (large/UI)"},
	{"success", "bg", 3, "success text (large/UI)"},
	{"highlight", "bg", 3, "highlighted words (large)"},
}

// CheckAA returns every pair in t that fails WCAG AA.
func CheckAA(t *Theme) []string {
	var fails []string
	for _, p := range AAPairs {
		r, err := Contrast(t.Colors[p.Fg], t.Colors[p.Bg])
		if err != nil {
			fails = append(fails, err.Error())
			continue
		}
		if r < p.Min {
			fails = append(fails, fmt.Sprintf("%s on %s = %.2f:1 (< %.1f, %s)", p.Fg, p.Bg, r, p.Min, p.Why))
		}
	}
	return fails
}
