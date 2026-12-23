package gui

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// PeaksPerSecond is the waveform resolution sent to the timeline.
const PeaksPerSecond = 100

// Voice is the narration track for the timeline: waveform peaks (0–1) and the
// spoken words, for drawing and for snapping cuts to words.
type Voice struct {
	Peaks []float64         `json:"peaks"`
	Words []transcript.Word `json:"words"`
}

// Voice returns the project's narration waveform and words. Peaks are cached
// next to the narration and rebuilt when the narration changes.
func (s *Service) Voice(dir string) (Voice, error) {
	pr, pl, err := openPlan(dir)
	if err != nil {
		return Voice{}, err
	}
	v := Voice{Peaks: []float64{}, Words: []transcript.Word{}}
	if pl.Audio.Transcript != "" {
		if w, err := transcript.Load(pr.Abs(pl.Audio.Transcript)); err == nil {
			v.Words = w
		}
	}
	if pl.Audio.Narration == "" {
		return v, nil
	}
	audio := pr.Abs(pl.Audio.Narration)
	fi, err := os.Stat(audio)
	if err != nil {
		return v, nil
	}
	cache := filepath.Join(pr.BuildDir(), "waveform.json")
	key := fmt.Sprint(fi.ModTime().UnixNano(), fi.Size())
	var cached struct {
		Key   string    `json:"key"`
		Peaks []float64 `json:"peaks"`
	}
	if data, err := os.ReadFile(cache); err == nil && json.Unmarshal(data, &cached) == nil && cached.Key == key {
		v.Peaks = cached.Peaks
		return v, nil
	}
	if v.Peaks, err = peaks(audio); err != nil {
		return v, err
	}
	cached.Key, cached.Peaks = key, v.Peaks
	if data, err := json.Marshal(cached); err == nil {
		_ = os.MkdirAll(pr.BuildDir(), 0o755)
		_ = os.WriteFile(cache, data, 0o644)
	}
	return v, nil
}

// peaks decodes audio to 8 kHz mono and returns the loudest sample of each
// 1/PeaksPerSecond slice, scaled so the loudest slice is 1.
func peaks(audio string) ([]float64, error) {
	const rate = 8000
	raw, err := proc.Command("ffmpeg", "-v", "error", "-i", audio, "-ac", "1", "-ar", fmt.Sprint(rate), "-f", "s16le", "-").Output()
	if err != nil {
		return nil, fmt.Errorf("reading the narration for its waveform: %v", err)
	}
	return peaksOf(raw, rate/PeaksPerSecond), nil
}

func peaksOf(pcm []byte, per int) []float64 {
	n := len(pcm) / 2
	out := make([]float64, 0, n/per+1)
	top := 0.0
	for i := 0; i < n; i += per {
		m := 0.0
		for j := i; j < min(i+per, n); j++ {
			v := math.Abs(float64(int16(binary.LittleEndian.Uint16(pcm[2*j:]))))
			m = math.Max(m, v)
		}
		out = append(out, m)
		top = math.Max(top, m)
	}
	for i := range out {
		if top > 0 {
			out[i] = math.Round(out[i]/top*100) / 100
		}
	}
	return out
}
