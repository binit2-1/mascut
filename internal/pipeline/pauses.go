package pipeline

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// How long a pause may stay, in seconds. A person leaves gaps to breathe and
// to read the next line; a fast video does not. "..." is a pause on purpose.
const (
	insideSentence = 0.14
	afterSentence  = 0.26
	onPurpose      = 0.55
)

// ShortenPauses takes the too long pauses out of the narration. Pictures,
// faces, sounds and captions move along. It returns the seconds saved. The new
// narration is a new file, so undo brings the old one back.
func ShortenPauses(pr *project.Project) (saved float64, err error) {
	err = pr.WithPlanLock(func() error {
		pl, err := pr.Plan()
		if err != nil {
			return err
		}
		words, err := Words(pr, pl) // the script's spelling: it has the commas and dots
		if err != nil {
			return err
		}
		s, err := pcm(pr.Abs(pl.Audio.Narration))
		if err != nil {
			return err
		}
		cuts := pauses(s, words)
		if len(cuts) == 0 {
			return nil
		}
		heard, err := transcript.Load(pr.Abs(pl.Audio.Transcript))
		if err != nil {
			return err
		}
		out := s
		for i := len(cuts) - 1; i >= 0; i-- { // from the end, so earlier times stay true
			c := cuts[i]
			out = cut(out, int(c[0]*rate), int(c[1]*rate))
			pl.Stretch(c[0], c[1], c[0]-c[1])
			saved += c[1] - c[0]
		}
		narration, times := unused(pr, pl.Audio.Narration), unused(pr, pl.Audio.Transcript)
		if err := writePCM(out, pr.Abs(narration)); err != nil {
			return err
		}
		data, err := json.MarshalIndent(earlier(heard, cuts), "", " ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(pr.Abs(times), data, 0o644); err != nil {
			return err
		}
		if len(pl.Captions.Words) > 0 {
			pl.Captions.Words = earlier(pl.Captions.Words, cuts)
		}
		pl.Audio.Narration, pl.Audio.Transcript = narration, times
		return Commit(pr, pl)
	})
	return saved, err
}

// pauses finds the parts of silences that are too much, as from and to.
func pauses(s []int16, words []transcript.Word) (cuts [][2]float64) {
	const step = rate / 100
	end := func(from, to int) {
		a, b := float64(from)/rate+0.06, float64(to)/rate-0.05 // soft ends and beginnings stay
		stay := insideSentence
		for _, w := range words { // the last word that began before the middle of the silence
			if w.Start > (a+b)/2 {
				break
			}
			t := strings.TrimRight(w.Text, "\"”')")
			switch {
			case strings.HasSuffix(t, "...") || strings.HasSuffix(t, "…"):
				stay = onPurpose
			case strings.HasSuffix(t, ".") || strings.HasSuffix(t, "!") || strings.HasSuffix(t, "?") || strings.HasSuffix(t, "।"):
				stay = afterSentence
			default:
				stay = insideSentence
			}
		}
		if from == 0 || to >= len(s)-step {
			return // the beginning and the end are not pauses
		}
		if extra := b - a + 0.11 - stay; extra > 0.04 {
			mid := (a + b) / 2
			half := min(extra, b-a) / 2
			cuts = append(cuts, [2]float64{round3(mid - half), round3(mid + half)})
		}
	}
	// Between words there is breath and room, not zero: what counts as silent
	// depends on how loud this person speaks.
	var levels []float64
	for i := 0; i+step <= len(s); i += step {
		levels = append(levels, loud(s[i:i+step]))
	}
	if len(levels) == 0 {
		return nil
	}
	sorted := slices.Clone(levels)
	slices.Sort(sorted)
	silent := max(0.006, min(0.022, sorted[len(sorted)*9/10]*0.09))
	began, last := -1, -1 // the silence so far; last is its newest silent step
	for i, l := range levels {
		switch {
		case l < silent:
			if began < 0 {
				began = i
			}
			last = i
		case began >= 0 && (i-last > 6 || l > 3*silent): // a short breath does not end it
			end(began*step, (last+1)*step)
			began = -1
		}
	}
	return cuts
}

// cut takes from..to out and crosses the two ends over, so nothing clicks.
func cut(s []int16, from, to int) []int16 {
	n := min(rate/100, from, to-from)
	out := append([]int16{}, s[:from]...)
	for i := range n {
		k := float64(i) / float64(n)
		out[from-n+i] = int16(float64(s[from-n+i])*(1-k) + float64(s[to-n+i])*k)
	}
	return append(out, s[to:]...)
}

// earlier moves words by what was cut out before them.
func earlier(words []transcript.Word, cuts [][2]float64) []transcript.Word {
	at := func(t float64) float64 {
		gone := 0.0
		for _, c := range cuts {
			gone += max(0, min(t, c[1])-c[0])
		}
		return round3(t - gone)
	}
	out := make([]transcript.Word, len(words))
	for i, w := range words {
		w.Start, w.End = at(w.Start), at(w.End)
		out[i] = w
	}
	return out
}

// Shout lays copies of one spoken sentence over each other, a little lower and
// higher and a moment apart: the same voice, but enraged. layers is how many
// voices there are together, 2 to 4; 1 makes the sentence normal again.
func Shout(pr *project.Project, beat string, layers int) error {
	if layers < 1 || layers > 4 {
		return errors.New("a sentence can have 1 (normal) to 4 voices on top of each other")
	}
	return pr.WithPlanLock(func() error {
		pl, err := pr.Plan()
		if err != nil {
			return err
		}
		var b *plan.Beat
		for i := range pl.Beats {
			if pl.Beats[i].ID == beat {
				b = &pl.Beats[i]
			}
		}
		if b == nil {
			return fmt.Errorf("there is no sentence %q", beat)
		}
		if layers == max(1, b.Voices) {
			return nil
		}
		s, err := pcm(pr.Abs(pl.Audio.Narration))
		if err != nil {
			return err
		}
		from, to := max(0, int(b.Start*rate)), min(len(s), int(b.End*rate))
		if to-from < rate/10 {
			return errors.New("this sentence is too short")
		}
		piece := append([]int16{}, s[from:to]...)
		plain := pr.Abs("audio/plain-" + b.ID + ".wav")
		if b.Voices > 1 { // start from the voice as it was
			was, err := pcm(plain)
			if err != nil || cmp.Compare(math.Abs(float64(len(was)-len(piece))), 480) > 0 {
				return errors.New("the normal voice of this sentence is gone: use undo, or record the sentence again")
			}
			piece = was
		} else if err := writePCM(piece, plain); err != nil {
			return err
		}
		if layers > 1 {
			if piece, err = together(piece, plain, layers); err != nil {
				return err
			}
		}
		n := min(len(piece), len(s)-from)
		copy(s[from:], piece[:n])
		narration := unused(pr, pl.Audio.Narration)
		if err := writePCM(s, pr.Abs(narration)); err != nil {
			return err
		}
		pl.Audio.Narration = narration
		b.Voices = layers
		if layers == 1 {
			b.Voices = 0
		}
		return Commit(pr, pl)
	})
}

// together mixes the voices of a shout. piece is what file holds.
func together(piece []int16, file string, layers int) ([]int16, error) {
	voices := []struct{ pitch, late, gain float64 }{{1, 0, 1}, {0.84, 14, 0.9}, {1.09, 27, 0.7}, {0.7, 38, 0.8}}[:layers]
	graph, names := fmt.Sprintf("[0:a]asplit=%d", layers), ""
	for i := range voices {
		graph += fmt.Sprintf("[i%d]", i)
	}
	for i, v := range voices {
		graph += fmt.Sprintf(";[i%d]asetrate=%d,aresample=%d,atempo=%.4f,adelay=%g:all=1,volume=%g[o%d]", i, int(rate*v.pitch), rate, 1/v.pitch, v.late, v.gain, i)
		names += fmt.Sprintf("[o%d]", i)
	}
	// Pushed into a soft ceiling: louder to the ear, but not over the limit.
	graph += fmt.Sprintf(";%samix=inputs=%d:normalize=0:duration=longest,volume=%.1fdB,asoftclip=type=tanh,alimiter=limit=0.84:level=false", names, layers, 1.5+1.5*float64(layers))
	out := file + ".loud.wav"
	defer os.Remove(out)
	if err := run.FFmpeg("-i", file, "-filter_complex", graph, "-ar", fmt.Sprint(rate), "-ac", "1", out); err != nil {
		return nil, err
	}
	loudest, err := pcm(out)
	if err != nil {
		return nil, err
	}
	loudest = loudest[:min(len(loudest), len(piece))]
	fade(loudest, true)
	fade(loudest, false)
	return loudest, nil
}
