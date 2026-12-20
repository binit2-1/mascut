package learn

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Lesson is a proposed rule for the agent, with the evidence behind it.
// Key identifies the rule so repeats across videos can be counted.
type Lesson struct {
	Key      string
	Text     string
	Evidence []string
}

// PromoteAt is how many approvals a lesson needs before it is proposed for
// promotion into SKILL.md.
const PromoteAt = 3

// Propose turns changes into lessons, merging changes that share a key.
func Propose(changes []Change) []Lesson {
	byKey := map[string]*Lesson{}
	var order []string
	add := func(key, text, evidence string) {
		l, ok := byKey[key]
		if !ok {
			l = &Lesson{Key: key, Text: text}
			byKey[key] = l
			order = append(order, key)
		}
		l.Evidence = append(l.Evidence, evidence)
	}
	for _, c := range changes {
		ev := c.String()
		switch c.Kind {
		case VisualType:
			if c.Index == 0 {
				add("hook-visual:"+c.To, fmt.Sprintf("Open the hook with a `%s` visual (not `%s`).", c.To, c.From), ev)
			} else {
				add("visual:"+c.From+"->"+c.To, fmt.Sprintf("Prefer `%s` over `%s` visuals for beats like this.", c.To, c.From), ev)
			}
		case VisualText:
			from, to := len(strings.Fields(c.From)), len(strings.Fields(c.To))
			if c.Detail == "keyword" && to < from {
				add("keyword-words", "Keep keyword cards shorter: at most %d words.", ev)
			}
		case TextChanged:
			from, to := len(strings.Fields(c.From)), len(strings.Fields(c.To))
			if to > 0 && float64(to) <= float64(from)*0.8 {
				add("narration:shorter", "Write shorter, punchier narration sentences.", ev)
			}
		case BeatRemoved:
			add("cut-filler", "Cut filler: drop beats that do not add a new idea.", ev)
		case BeatAdded:
			add("add-beat:"+c.To, fmt.Sprintf("Use more `%s` beats; the human added some.", c.To), ev)
		case EmojiChanged:
			if c.To == "" {
				add("emoji:fewer", "Use emoji on cards sparingly.", ev)
			} else if c.From == "" {
				add("emoji:more", "Add an emoji to keyword cards for emphasis.", ev)
			}
		case CodeChanged:
			from, _ := strconv.Atoi(c.From)
			to, _ := strconv.Atoi(c.To)
			if to < from {
				add("code-lines", "Keep code snippets short: at most %d lines.", ev)
			}
		case OverlayAdded:
			add("overlays:more", "Add a label or emoji overlay on punchlines and asides.", ev)
		case OverlayRemoved:
			add("overlays:fewer", "Use fewer overlays; keep the frame clean.", ev)
		case ThemeChanged:
			add("default-theme:"+c.To, fmt.Sprintf("Use the `%s` theme by default.", c.To), ev)
		case CaptionChanged:
			add("default-captions:"+c.To, fmt.Sprintf("Use the `%s` caption style by default.", c.To), ev)
		case FormatChanged:
			add("default-format:"+c.To, fmt.Sprintf("Default to the `%s` format.", c.To), ev)
		}
	}
	// Fill in numeric limits from the evidence ("at most %d").
	var out []Lesson
	for _, k := range order {
		l := *byKey[k]
		if strings.Contains(l.Text, "%d") {
			l.Text = fmt.Sprintf(l.Text, limitFrom(changes, k))
			l.Text = strings.NewReplacer(" 1 words", " 1 word", " 1 lines", " 1 line").Replace(l.Text)
		}
		out = append(out, l)
	}
	return out
}

// limitFrom finds the largest value the human chose for a limit-type lesson.
func limitFrom(changes []Change, key string) int {
	n := 0
	for _, c := range changes {
		switch {
		case key == "keyword-words" && c.Kind == VisualText && c.Detail == "keyword":
			n = max(n, len(strings.Fields(c.To)))
		case key == "code-lines" && c.Kind == CodeChanged:
			v, _ := strconv.Atoi(c.To)
			n = max(n, v)
		}
	}
	return max(n, 1)
}

// --- lessons.md ----------------------------------------------------------

// Marker is the line in lessons.md after which lessons are listed.
const Marker = "<!-- mascut:lessons -->"

var lineRe = regexp.MustCompile(`^- (.*) <!-- key=(\S+) seen=(\d+) -->$`)

// Entry is a lesson already in lessons.md.
type Entry struct {
	Text string
	Key  string
	Seen int
}

func (e Entry) line() string {
	return fmt.Sprintf("- %s <!-- key=%s seen=%d -->", e.Text, e.Key, e.Seen)
}

// Parse reads the lessons listed in lessons.md.
func Parse(md string) []Entry {
	var out []Entry
	for ln := range strings.SplitSeq(md, "\n") {
		if m := lineRe.FindStringSubmatch(strings.TrimSpace(ln)); m != nil {
			n, _ := strconv.Atoi(m[3])
			out = append(out, Entry{Text: m[1], Key: m[2], Seen: n})
		}
	}
	return out
}

// Hunk is the change one approved lesson makes to lessons.md, shown to the
// human as a diff before they approve it.
type Hunk struct {
	Old, New string // Old is "" for a new lesson
}

func (h Hunk) String() string {
	var b strings.Builder
	b.WriteString("--- a/references/lessons.md\n+++ b/references/lessons.md\n")
	if h.Old != "" {
		b.WriteString("-" + h.Old + "\n")
	}
	b.WriteString("+" + h.New + "\n")
	return b.String()
}

// HunkFor returns the diff that applying l to md would make.
func HunkFor(md string, l Lesson) Hunk {
	for _, e := range Parse(md) {
		if e.Key == l.Key {
			n := e
			n.Seen++
			return Hunk{Old: e.line(), New: n.line()}
		}
	}
	return Hunk{New: Entry{Text: l.Text, Key: l.Key, Seen: 1}.line()}
}

// Apply returns lessons.md with the lesson added (or its count raised).
func Apply(md string, l Lesson) string {
	h := HunkFor(md, l)
	if h.Old != "" {
		return strings.Replace(md, h.Old, h.New, 1)
	}
	if !strings.Contains(md, Marker) {
		md = strings.TrimRight(md, "\n") + "\n\n" + Marker + "\n"
	}
	idx := strings.Index(md, Marker) + len(Marker)
	rest := md[idx:]
	// Append after the last existing lesson line, keeping the list together.
	lines := strings.Split(strings.TrimLeft(rest, "\n"), "\n")
	var kept []string
	for _, ln := range lines {
		if strings.TrimSpace(ln) != "" {
			kept = append(kept, ln)
		}
	}
	kept = append(kept, h.New)
	return md[:idx] + "\n" + strings.Join(kept, "\n") + "\n"
}

// --- promotion into SKILL.md ------------------------------------------------

// LearnedHeading is the SKILL.md section promoted lessons go into.
const LearnedHeading = "## Learned rules (approved by the human)"

// Promotable lists lessons seen PromoteAt+ times that SKILL.md lacks.
func Promotable(lessonsMD, skillMD string) []Entry {
	var out []Entry
	for _, e := range Parse(lessonsMD) {
		if e.Seen >= PromoteAt && !strings.Contains(skillMD, "key="+e.Key+" ") && !strings.Contains(skillMD, "key="+e.Key+" -->") {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seen > out[j].Seen })
	return out
}

// PromoteLine is the line added to SKILL.md for a promoted lesson.
func PromoteLine(e Entry) string { return fmt.Sprintf("- %s <!-- key=%s -->", e.Text, e.Key) }

// Promote adds a lesson to the learned-rules section of SKILL.md.
func Promote(skillMD string, e Entry) string {
	line := PromoteLine(e)
	if !strings.Contains(skillMD, LearnedHeading) {
		return strings.TrimRight(skillMD, "\n") + "\n\n" + LearnedHeading + "\n\n" + line + "\n"
	}
	idx := strings.Index(skillMD, LearnedHeading) + len(LearnedHeading)
	rest := skillMD[idx:]
	// Insert at the end of this section (before the next heading, if any).
	end := len(rest)
	if j := strings.Index(rest, "\n## "); j >= 0 {
		end = j
	}
	section := strings.TrimRight(rest[:end], "\n")
	return skillMD[:idx] + section + "\n" + line + "\n" + rest[end:]
}
