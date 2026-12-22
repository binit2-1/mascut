// Package transcript reads word-level timings produced by
// `hyperframes transcribe` (local whisper.cpp).
package transcript

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Word is one spoken word with its timing in seconds.
type Word struct {
	Text  string  `json:"text"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// Load reads a transcript JSON file: an array of {text, start, end}.
func Load(path string) ([]Word, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var words []Word
	if err := json.Unmarshal(data, &words); err != nil {
		return nil, fmt.Errorf("%s: expected an array of {text,start,end}: %w", path, err)
	}
	out := words[:0]
	for _, w := range words {
		w.Text = strings.TrimSpace(w.Text)
		if w.Text != "" {
			out = append(out, w)
		}
	}
	return out, nil
}

// EndsSentence reports whether a word closes a sentence, in English or Hindi.
func EndsSentence(word string) bool {
	r, _ := utf8.DecodeLastRuneInString(strings.TrimRight(word, `"')”’`))
	return strings.ContainsRune(".!?।", r)
}

// Norm lowercases a word and strips punctuation, for comparing script words
// with recognised words.
func Norm(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) { // marks: the vowel signs of Hindi
			b.WriteRune(r)
		}
	}
	return b.String()
}
