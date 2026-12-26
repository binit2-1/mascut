package validate

import (
	"strings"
	"unicode"

	"github.com/wrenlyte/mascut/internal/plan"
)

// How much of the narration may also be written on the screen. In finished
// drafts it is 3 to 25 % of a video and at most 46 % of a sentence. More looks
// like captions made by hand.
const (
	fsWritten     = 0.4
	fsWrittenBeat = 0.7
)

func wordsOf(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) && r != '\''
	})
}

// written counts the spoken words of a sentence, and how many of them its text
// cards, texts and stickers repeat.
func written(b plan.Beat) (repeated, said int) {
	shown := map[string]int{}
	add := func(s string) {
		for _, w := range wordsOf(s) {
			shown[w]++
		}
	}
	for _, s := range b.Visuals() {
		if textTypes[s.Visual.Type] {
			add(s.Visual.Text + " " + s.Visual.Subtitle)
		}
	}
	for _, o := range b.Overlays {
		if o.Type == "text" || o.Type == "sticker" || o.Type == "label" {
			add(o.Text)
		}
	}
	words := wordsOf(b.Text)
	for _, w := range words {
		if shown[w] > 0 {
			shown[w]--
			repeated++
		}
	}
	return repeated, len(words)
}

// writtenOut finds narration that is written on the screen word for word.
func writtenOut(p *plan.Plan, add func(beat, f string, a ...any)) {
	var repeated, said int
	for _, b := range p.Beats {
		r, n := written(b)
		repeated, said = repeated+r, said+n
		if n >= 6 && float64(r)/float64(n) >= fsWrittenBeat {
			add(b.ID, "%d of the %d spoken words are also written on the screen: keep the one to four that matter and show a picture for the rest", r, n)
		}
	}
	if said >= 20 && float64(repeated)/float64(said) > fsWritten {
		add("", "%d of %d spoken words are also written on the screen, like captions: show what the words mean instead", repeated, said)
	}
}
