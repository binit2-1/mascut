package sound

import (
	"os"
	"slices"
	"sync"
)

// step is the length of one piece Levels looks at.
const step = 0.02

type levels struct {
	of   string
	size int64
	mod  int64
	rms  []float64
}

// The editor asks again after every change, always about the same recording.
var last struct {
	sync.Mutex
	levels
}

// SpeechEnds gives, for the end of a word, the moment the voice really stops:
// speech recognition counts the pause after a word as part of it. The answer
// is never before start.
func SpeechEnds(narration string) (func(start, end float64) float64, error) {
	info, err := os.Stat(narration)
	if err != nil {
		return nil, err
	}
	last.Lock()
	defer last.Unlock()
	if last.of != narration || last.size != info.Size() || last.mod != info.ModTime().UnixNano() {
		const hz = 8000
		x, err := decode(narration, hz, 7200)
		if err != nil {
			return nil, err
		}
		l := levels{of: narration, size: info.Size(), mod: info.ModTime().UnixNano()}
		n := int(hz * step)
		for i := 0; i+n <= len(x); i += n {
			l.rms = append(l.rms, rms(x[i:i+n]))
		}
		last.levels = l
	}
	es := last.rms
	if len(es) == 0 {
		return func(_, end float64) float64 { return end }, nil
	}
	quiet := slices.Sorted(slices.Values(es))[len(es)*8/10] / 10 // 20 dB below the loud parts
	return func(start, end float64) float64 {
		i := min(int(end/step+0.5), len(es)) - 1
		first := int(start/step) + 2
		for i >= first && es[i] < quiet {
			i--
		}
		return min(end, float64(i+1)*step)
	}, nil
}
