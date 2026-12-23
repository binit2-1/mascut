// Package lipsync decides which of eight mouths a talking figure shows when.
// Rhubarb Lip Sync hears the sounds (rhubarb.go), and the loudness of the
// voice closes the mouth in every pause. Until Rhubarb is there, Track guesses
// a rhythm from the letters of each word, which is only roughly in time.
package lipsync

import (
	"math"
	"unicode"

	"github.com/wrenlyte/mascut/internal/transcript"
)

// The shapes; renderer/character.ts draws them.
const (
	Closed = iota
	Slight
	Wide
	Round
	Teeth
	Open   // between slight and wide
	Pucker // "oo", "w"
	Bite   // "f", "v": teeth on the lower lip
)

// Cue holds a shape from T until the next cue.
type Cue struct {
	T float64 `json:"t"`
	S int     `json:"s"`
}

// hold is the shortest time a shape stays: two frames at 30 a second.
const hold = 0.0667

// Step is the time between two loudness values.
const Step = 0.02

var letters = map[rune]int{}

func init() {
	for shape, all := range map[int]string{
		Closed: "mbpपफबभम",
		Slight: "eihklgjrnxयकखगघङचजञटडणतदनरलहि\u093f\u0940इई\u0947ए\u0948ऐ",
		Wide:   "aअआ\u093e",
		Round:  "ouwqओऔउऊव\u094b\u094c\u0941\u0942",
		Teeth:  "fvsczतथशषसछझठढधझ",
	} {
		for _, r := range all {
			if _, ok := letters[r]; !ok {
				letters[r] = shape
			}
		}
	}
}

// shapesOf is the rhythm of a word: its letters as shapes, without repeats,
// and with an open mouth in it, since every word has a vowel.
func shapesOf(word string) (out []int) {
	open := false
	for _, r := range word {
		s, ok := letters[unicode.ToLower(r)]
		if !ok {
			if unicode.IsDigit(r) {
				s, ok = Wide, true
			} else {
				continue
			}
		}
		if len(out) > 0 && out[len(out)-1] == s {
			continue
		}
		open = open || s == Wide || s == Round
		out = append(out, s)
	}
	if len(out) == 0 {
		return []int{Slight}
	}
	if !open {
		for i, s := range out {
			if s == Slight { // the loudest part of "yes" or "this"
				out[i] = Wide
				return out
			}
		}
		out = append(out, Slight)
	}
	return out
}

// Track guesses the mouth for a whole narration from its words. loud holds how loud the voice
// is every Step seconds, 0 to 1; without it the word times decide alone.
func Track(words []transcript.Word, loud []float64) []Cue {
	out := []Cue{{0, Closed}}
	put := func(t float64, s int) {
		t = math.Round(t*1000) / 1000
		last := &out[len(out)-1]
		if last.S == s {
			return
		}
		if t-last.T < hold && len(out) > 1 {
			if s == Closed { // a pause may cut a shape short, never the other way round
				last.S = s
			}
			return
		}
		out = append(out, Cue{t, s})
	}
	quiet := threshold(loud)
	at := func(t float64) float64 {
		i := int(t / Step)
		if i < 0 || i >= len(loud) {
			return 0
		}
		return loud[i]
	}
	for i, w := range words {
		length := w.End - w.Start
		if length <= 0 {
			continue
		}
		shapes := shapesOf(w.Text)
		if most := max(1, int(length/hold/1.3)); len(shapes) > most { // too fast to show them all
			short := make([]int, most)
			for k := range short {
				short[k] = shapes[k*len(shapes)/most]
			}
			shapes = short
		}
		part := length / float64(len(shapes))
		for k, s := range shapes {
			t := w.Start + float64(k)*part
			if len(loud) == 0 {
				put(t, s)
				continue
			}
			// Inside a shape the voice may still stop.
			for u := t; u < t+part-1e-6; u += Step {
				switch l := at(u); {
				case l < quiet:
					put(u, Closed)
				case l < quiet*2.2 && s == Wide:
					put(u, Slight)
				default:
					put(u, s)
				}
			}
		}
		if i+1 == len(words) || words[i+1].Start-w.End > 0.09 {
			put(w.End, Closed)
		}
	}
	return out
}

// threshold is how loud the voice has to be to count as talking.
func threshold(loud []float64) float64 {
	peak := 0.0
	for _, l := range loud {
		peak = max(peak, l)
	}
	return max(0.004, peak*0.07)
}

// Loudness measures a mono recording, one value every Step seconds.
func Loudness(pcm []int16, rate int) []float64 {
	n := int(float64(rate) * Step)
	var out []float64
	for i := 0; i+n <= len(pcm); i += n {
		sum := 0.0
		for _, v := range pcm[i : i+n] {
			sum += float64(v) * float64(v)
		}
		out = append(out, math.Round(math.Sqrt(sum/float64(n))/32768*1e4)/1e4)
	}
	return out
}
