package validate

import (
	"fmt"
	"math"
	"slices"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// The limits come from templates/skill/references/sound-study.md.
const (
	soundsPerMinute = 4.0
	soundsNear      = 3    // different effects in any soundWindow
	soundWindow     = 20.0 // seconds
	soundApart      = 1.0  // seconds between the starts of two different effects
	soundOverWords  = 0.6  // seconds an effect may play at full level under speech
	soundQuiet      = 0.2  // a gain that never covers a word
	soundLoud       = 0.7
	hushes          = 3
)

type effect struct {
	plan.Sound
	beat       string
	start, end float64
	gain       float64
}

// Sounds warns when effects crowd a video or cover the voice. words may be
// empty: then nothing is said about covered words.
func Sounds(p *plan.Plan, words []transcript.Word) (out []Issue) {
	warn := func(beat, f string, a ...any) {
		out = append(out, Issue{Warning, beat, fmt.Sprintf(f, a...)})
	}
	var es []effect
	pauses := 0
	seen := p.Clicks()
	for _, b := range p.Beats {
		for _, s := range b.Sounds {
			if msg := s.Check(p.Assets); msg != "" {
				out = append(out, Issue{Error, b.ID, msg})
				continue
			}
			if s.Hush > 0 {
				pauses++
			}
			if s.Asset == "" {
				continue
			}
			// The sound of a click that is seen belongs to the picture.
			if slices.ContainsFunc(seen, func(c plan.ClickAt) bool { return c.Beat == b.ID && math.Abs(c.At-s.At) < 0.12 }) {
				continue
			}
			e := effect{Sound: s, beat: b.ID, start: b.Start + s.At, gain: plan.DefaultSoundGain}
			if s.Gain != nil {
				e.gain = *s.Gain
			}
			e.end = e.start + p.SoundLen(s)
			es = append(es, e)
		}
	}
	if pauses > hushes {
		warn("", "the music stops %d times: keep that for the one or two strongest jokes", pauses)
	}
	if d := p.Duration(); d > 0 && len(es) > 2 && float64(len(steps(es))) > max(2, soundsPerMinute*d/60)+0.5 {
		warn("", "%d sound effects in %.0f seconds are too many: at most %.0f a minute, only for the strongest jokes and reveals", len(steps(es)), d, soundsPerMinute)
	}
	near := steps(es)
	for i := soundsNear; i < len(near); i++ {
		if near[i].start-near[i-soundsNear].start < soundWindow {
			warn(near[i].beat, "%d sound effects within %.0f seconds: take out the weaker ones", soundsNear+1, soundWindow)
			break
		}
	}
	for i, e := range es {
		if i > 0 {
			before := es[i-1]
			switch {
			case before.Asset == e.Asset:
			case e.start < before.end-0.15 && before.gain > soundQuiet:
				warn(e.beat, "two sound effects play at the same time at %.1fs: keep one", e.start)
			case e.start-before.start < soundApart:
				warn(e.beat, "two sound effects within a second at %.1fs: keep one", e.start)
			}
		}
		if e.gain > soundLoud {
			warn(e.beat, "the sound effect at %.1fs is as loud as the voice (%.0f%%): %.0f%% is usual", e.start, e.gain*100, plan.DefaultSoundGain*100)
		}
		if e.gain <= soundQuiet {
			continue
		}
		covered := 0.0
		for _, w := range words {
			covered += max(0, min(w.End, e.end)-max(w.Start, e.start))
		}
		if covered > soundOverWords {
			warn(e.beat, "the sound effect at %.1fs plays over %.1f s of speech: shorten it (dur), start it in a pause, or set gain to %.1f", e.start, covered, soundQuiet)
		}
	}
	return out
}

// steps counts the same sound for the items of a list as one.
func steps(es []effect) (out []effect) {
	for i, e := range es {
		if i > 0 && es[i-1].Asset == e.Asset && e.start-es[i-1].start < 2 {
			continue
		}
		out = append(out, e)
	}
	return out
}
