package draft

import (
	"fmt"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/transcript"
)

const (
	maxBeat = 6.5 // seconds; longer sentences are split at a comma or a pause
	minBeat = 1.2
)

// Beats cuts a transcript into sentences with their times. They follow each
// other without gaps, from 0 to the end of the audio.
func Beats(words []transcript.Word, total float64) []plan.Beat {
	var groups [][]transcript.Word
	var cur []transcript.Word
	for i, w := range words {
		cur = append(cur, w)
		last := i == len(words)-1
		gap := 0.0
		if !last {
			gap = words[i+1].Start - w.End
		}
		long := w.End - cur[0].Start
		sentence := strings.ContainsAny(lastRune(w.Text), ".!?") && !strings.Contains(strings.TrimRight(w.Text, "."), ".")
		if last || (sentence && long >= minBeat) || gap > 0.7 && long >= minBeat {
			groups = append(groups, splitLong(cur)...)
			cur = nil
		}
	}
	var out []plan.Beat
	for i, g := range groups {
		text := make([]string, len(g))
		for j, w := range g {
			text[j] = w.Text
		}
		b := plan.Beat{ID: fmt.Sprintf("b%02d", i+1), Text: strings.Join(text, " "), Start: round(g[0].Start), End: total}
		if i == 0 {
			b.Start = 0
		} else {
			out[i-1].End = b.Start
		}
		out = append(out, b)
	}
	return out
}

func lastRune(s string) string {
	s = strings.TrimRight(s, `"')”’`)
	if s == "" {
		return ""
	}
	return s[len(s)-1:]
}

// splitLong halves a sentence at the comma or pause nearest its middle until
// every part is short enough.
func splitLong(g []transcript.Word) [][]transcript.Word {
	from, to := g[0].Start, g[len(g)-1].End
	if to-from <= maxBeat || len(g) < 6 {
		return [][]transcript.Word{g}
	}
	best, score := 0, 1e9
	for i := 2; i < len(g)-2; i++ {
		t := g[i].Start
		s := abs(t - (from+to)/2)
		if !strings.HasSuffix(g[i-1].Text, ",") {
			s += 2.5
		}
		s -= 4 * min(0.5, t-g[i-1].End)
		if s < score {
			best, score = i, s
		}
	}
	if best == 0 {
		return [][]transcript.Word{g}
	}
	return append(splitLong(g[:best]), splitLong(g[best:])...)
}

func abs(f float64) float64 { return max(f, -f) }

func round(f float64) float64 { return float64(int(f*1000+0.5)) / 1000 }
