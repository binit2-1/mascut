// Package captions groups timed words into short caption lines and defines
// caption styles.
package captions

import (
	"strings"

	"github.com/wrenlyte/mascut/internal/transcript"
)

// Line is one caption shown on screen, with its words for per-word highlight.
type Line struct {
	Words []transcript.Word
	Start float64
	End   float64
}

// Group splits words into lines of at most perLine words. A line also breaks
// after sentence punctuation or a pause longer than maxGap seconds. Each line
// stays on screen until the next one starts (or 0.3 s after its last word).
func Group(words []transcript.Word, perLine int, maxGap float64) []Line {
	if perLine <= 0 {
		perLine = 3
	}
	var lines []Line
	var cur []transcript.Word
	flush := func() {
		if len(cur) > 0 {
			lines = append(lines, Line{Words: cur, Start: cur[0].Start, End: cur[len(cur)-1].End})
			cur = nil
		}
	}
	for i, w := range words {
		if len(cur) > 0 && maxGap > 0 && w.Start-words[i-1].End > maxGap {
			flush()
		}
		cur = append(cur, w)
		if len(cur) >= perLine || strings.ContainsAny(w.Text[len(w.Text)-1:], ".!?") {
			flush()
		}
	}
	flush()
	for i := range lines {
		if i+1 < len(lines) && lines[i+1].Start-lines[i].End < 0.6 {
			lines[i].End = lines[i+1].Start
		} else {
			lines[i].End += 0.3
		}
	}
	return lines
}
