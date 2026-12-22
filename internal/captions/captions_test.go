package captions

import (
	"testing"

	"github.com/wrenlyte/mascut/internal/transcript"
)

func TestGroupBreaksOnCountPunctuationAndPause(t *testing.T) {
	ws := []transcript.Word{
		{Text: "one", Start: 0, End: .2}, {Text: "two", Start: .2, End: .4}, {Text: "three", Start: .4, End: .6},
		{Text: "four.", Start: .6, End: .8}, {Text: "five", Start: .8, End: 1},
		{Text: "six", Start: 3, End: 3.2}, // long pause before
	}
	lines := Group(ws, 3, 0.7)
	sizes := []int{}
	for _, l := range lines {
		sizes = append(sizes, len(l.Words))
	}
	if len(lines) != 4 || sizes[0] != 3 || sizes[1] != 1 || sizes[2] != 1 || sizes[3] != 1 {
		t.Fatalf("line sizes %v", sizes)
	}
	if lines[0].End != lines[1].Start {
		t.Errorf("adjacent lines should hand over without a gap")
	}
	if lines[2].End != 1.3 {
		t.Errorf("line before a pause should linger 0.3s, got end %v", lines[2].End)
	}
}

func TestGroupBreaksAtHindiSentences(t *testing.T) {
	lines := Group([]transcript.Word{{Text: "यह", Start: 0, End: 0.2}, {Text: "है।", Start: 0.2, End: 0.4}, {Text: "और", Start: 0.4, End: 0.6}}, 3, 0)
	if len(lines) != 2 {
		t.Fatalf("%d lines, want a break after the danda", len(lines))
	}
}
