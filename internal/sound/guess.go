package sound

import (
	"fmt"
	"math"
	"path/filepath"

	"github.com/wrenlyte/mascut/internal/run"
)

// Guess says whether a file is probably a "voice", "music" or a short "sound",
// and how long it is.
//
// Speech switches between hissing consonants, vowels and short silences many
// times a second; music does so far less. In 11 narrations and 16 songs the
// score was 2.5 and more for every voice, and 1.6 and less for every song.
func Guess(file string) (as string, seconds float64, err error) {
	if seconds, err = run.Duration(file); err == nil && seconds <= 0 {
		err = fmt.Errorf("empty")
	}
	if err != nil {
		return "", 0, fmt.Errorf("%s is not a sound this computer can read", filepath.Base(file))
	}
	x, err := decode(file, 8000, 60)
	if err != nil {
		return "", seconds, err
	}
	talks := speechScore(x) > 2
	switch {
	case seconds < 4 || seconds < 8 && !talks:
		return "sound", seconds, nil
	case talks && seconds < 1200:
		return "voice", seconds, nil
	}
	return "music", seconds, nil
}

// speechScore looks at pieces of 25 ms: how much the pitch of the noise
// (zero crossings) varies, and how many pieces are far quieter than the second
// around them. x has 8000 samples a second.
func speechScore(x []float32) float64 {
	const win, second = 200, 40
	var level, cross []float64
	for i := 0; i+win <= len(x); i += win {
		n := 0
		for j := i + 1; j < i+win; j++ {
			if (x[j] < 0) != (x[j-1] < 0) {
				n++
			}
		}
		cross = append(cross, float64(n)/win)
		level = append(level, rms(x[i:i+win]))
	}
	if len(level) < second {
		return 0
	}
	quiet, all := 0, 0
	for i := 0; i+second <= len(level); i += second {
		sum := 0.0
		for _, l := range level[i : i+second] {
			sum += l
		}
		for _, l := range level[i : i+second] {
			if all++; l < sum/second/2 {
				quiet++
			}
		}
	}
	mean, dev := 0.0, 0.0
	for _, c := range cross {
		mean += c / float64(len(cross))
	}
	for _, c := range cross {
		dev += (c - mean) * (c - mean) / float64(len(cross))
	}
	return math.Sqrt(dev)/0.105 + float64(quiet)/float64(all)/0.21
}
