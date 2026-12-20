// Package learn turns the human's corrections into lessons for the skill
// pack. It diffs the agent's draft plan against the human's final plan by beat
// id, proposes generalised lessons with evidence, and applies only the ones
// the human approves. Nothing here writes without an explicit approval.
package learn

import (
	"fmt"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
)

// Change is one difference between the draft and the final plan.
type Change struct {
	Kind   string // see the constants below
	Beat   string // beat id ("" for plan-level changes)
	Index  int    // position of the beat in the final plan (or draft for removals)
	From   string
	To     string
	Detail string
}

const (
	BeatRemoved    = "beat-removed"
	BeatAdded      = "beat-added"
	TextChanged    = "text-changed"
	VisualType     = "visual-type"
	VisualText     = "visual-text"
	EmojiChanged   = "emoji-changed"
	CodeChanged    = "code-changed"
	OverlayAdded   = "overlay-added"
	OverlayRemoved = "overlay-removed"
	ThemeChanged   = "theme-changed"
	CaptionChanged = "caption-style-changed"
	FormatChanged  = "format-changed"
)

func (c Change) String() string {
	where := ""
	if c.Beat != "" {
		where = fmt.Sprintf(" [%s]", c.Beat)
	}
	switch {
	case c.Kind == BeatRemoved:
		return fmt.Sprintf("%s%s: %q (%s visual)", c.Kind, where, c.Detail, c.From)
	case c.Kind == BeatAdded:
		return fmt.Sprintf("%s%s: %q (%s visual)", c.Kind, where, c.Detail, c.To)
	case c.From != "" || c.To != "":
		return fmt.Sprintf("%s%s: %q → %q", c.Kind, where, c.From, c.To)
	default:
		return fmt.Sprintf("%s%s: %s", c.Kind, where, c.Detail)
	}
}

// Diff compares the agent's draft with the human's final plan.
func Diff(draft, final *plan.Plan) []Change {
	var out []Change
	if draft.Theme != final.Theme {
		out = append(out, Change{Kind: ThemeChanged, From: draft.Theme, To: final.Theme})
	}
	if draft.Captions.Style != final.Captions.Style {
		out = append(out, Change{Kind: CaptionChanged, From: draft.Captions.Style, To: final.Captions.Style})
	}
	if draft.Format != final.Format {
		out = append(out, Change{Kind: FormatChanged, From: draft.Format, To: final.Format})
	}

	inFinal := map[string]int{}
	for i, b := range final.Beats {
		inFinal[b.ID] = i
	}
	inDraft := map[string]plan.Beat{}
	for i, b := range draft.Beats {
		inDraft[b.ID] = b
		if _, ok := inFinal[b.ID]; !ok {
			out = append(out, Change{Kind: BeatRemoved, Beat: b.ID, Index: i, Detail: b.Text, From: b.Visual.Type})
		}
	}
	for i, f := range final.Beats {
		d, ok := inDraft[f.ID]
		if !ok {
			out = append(out, Change{Kind: BeatAdded, Beat: f.ID, Index: i, Detail: f.Text, To: f.Visual.Type})
			continue
		}
		if norm(d.Text) != norm(f.Text) {
			out = append(out, Change{Kind: TextChanged, Beat: f.ID, Index: i, From: d.Text, To: f.Text})
		}
		dv, fv := d.Visual, f.Visual
		if dv.Type != fv.Type {
			out = append(out, Change{Kind: VisualType, Beat: f.ID, Index: i, From: dv.Type, To: fv.Type})
		} else {
			if dv.Text != fv.Text {
				out = append(out, Change{Kind: VisualText, Beat: f.ID, Index: i, From: dv.Text, To: fv.Text, Detail: dv.Type})
			}
			if dv.Emoji != fv.Emoji {
				out = append(out, Change{Kind: EmojiChanged, Beat: f.ID, Index: i, From: dv.Emoji, To: fv.Emoji, Detail: dv.Type})
			}
			if dv.Type == "code" && dv.Code != fv.Code {
				out = append(out, Change{Kind: CodeChanged, Beat: f.ID, Index: i,
					From: fmt.Sprint(lines(dv.Code)), To: fmt.Sprint(lines(fv.Code))})
			}
		}
		switch {
		case len(f.Overlays) > len(d.Overlays):
			out = append(out, Change{Kind: OverlayAdded, Beat: f.ID, Index: i, Detail: overlayTypes(f.Overlays)})
		case len(f.Overlays) < len(d.Overlays):
			out = append(out, Change{Kind: OverlayRemoved, Beat: f.ID, Index: i, Detail: overlayTypes(d.Overlays)})
		}
	}
	return out
}

func norm(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }

func lines(code string) int {
	if strings.TrimSpace(code) == "" {
		return 0
	}
	return len(strings.Split(strings.TrimRight(code, "\n"), "\n"))
}

func overlayTypes(os []plan.Overlay) string {
	var t []string
	for _, o := range os {
		t = append(t, o.Type+" "+fmt.Sprintf("%q", o.Text))
	}
	return strings.Join(t, ", ")
}
