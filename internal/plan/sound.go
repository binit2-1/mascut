package plan

import (
	"fmt"
	"math"
	"sort"
)

// Sound is a sound effect in a beat. It moves with the words around it.
type Sound struct {
	At    float64  `json:"at"`              // seconds after the beat's start
	Asset string   `json:"asset,omitempty"` // an audio asset; empty: only a pause in the music
	Gain  *float64 `json:"gain,omitempty"`  // 0 to 1; without it DefaultSoundGain
	From  float64  `json:"from,omitempty"`  // seconds into the file
	Dur   float64  `json:"dur,omitempty"`   // seconds; 0 plays the file to its end
	// Hush silences the music for so many seconds from here, for a punchline.
	Hush float64 `json:"hush,omitempty"`
}

// DefaultSoundGain sits an effect under the voice. Files from the library are
// all equally loud, see internal/sound.
const DefaultSoundGain = 0.35

// SoundLen is how long s is heard, or how long it keeps the music away when
// it has no sound of its own.
func (p *Plan) SoundLen(s Sound) float64 {
	if s.Asset == "" {
		return s.Hush
	}
	whole := p.Assets[s.Asset].Duration
	if whole <= 0 {
		whole = 1
	}
	whole = max(0.05, whole-s.From)
	if s.Dur > 0 {
		whole = min(whole, s.Dur)
	}
	return whole
}

// Check says what is wrong with s, or "".
func (s Sound) Check(assets map[string]Asset) string {
	switch {
	case s.Asset == "" && s.Hush <= 0:
		return "a sound needs an asset, or hush for a pause in the music"
	case s.Asset != "" && assets[s.Asset].Kind != "audio":
		return fmt.Sprintf("sound: %q is not an audio asset", s.Asset)
	case s.At < 0 || s.From < 0 || s.Dur < 0 || s.Hush < 0 || s.Hush > 20:
		return "sound: at, from, dur and hush are seconds, not negative; hush is at most 20"
	case s.Gain != nil && (*s.Gain < 0 || *s.Gain > 1):
		return "sound: gain is between 0 and 1"
	}
	return ""
}

func (p *Plan) soundAt(r Ref) (*Beat, error) {
	bi, err := p.beatIndex(r.Beat)
	if err != nil {
		return nil, err
	}
	b := &p.Beats[bi]
	if r.Index < 0 || r.Index >= len(b.Sounds) {
		return nil, fmt.Errorf("no sound %d in %s", r.Index, b.ID)
	}
	return b, nil
}

// putSound adds s so that it starts at start. It may ring on after its beat.
func (p *Plan) putSound(bi int, start float64, s Sound) Ref {
	b := &p.Beats[bi]
	s.At = round3(clamp(start, b.Start, math.Max(b.Start, b.End-0.01)) - b.Start)
	i := sort.Search(len(b.Sounds), func(i int) bool { return b.Sounds[i].At > s.At })
	b.Sounds = append(b.Sounds[:i], append([]Sound{s}, b.Sounds[i:]...)...)
	return Ref{b.ID, "sound", i}
}

// trimSound cuts the start or the end off the sound itself.
func (p *Plan) trimSound(r Ref, start, end float64) (Ref, error) {
	b, err := p.soundAt(r)
	if err != nil {
		return r, err
	}
	s := b.Sounds[r.Index]
	from := b.Start + s.At
	if s.Asset == "" {
		start = max(b.Start, start)
		s.Hush = round3(clamp(end-start, 0.1, 20))
	} else {
		whole := p.Assets[s.Asset].Duration
		if math.Abs(start-from) > 1e-6 {
			start = max(start, from-s.From, b.Start)
			s.From = round3(max(0, s.From+start-from))
		}
		s.Dur = round3(max(0.05, end-start))
		if whole > 0 && s.From+s.Dur >= whole-0.01 {
			s.Dur = 0
		}
	}
	b.Sounds = append(b.Sounds[:r.Index], b.Sounds[r.Index+1:]...)
	bi, _ := p.beatIndex(r.Beat)
	if start >= p.Beats[bi].End {
		bi, _ = p.beatAt(start)
	}
	return p.putSound(bi, start, s), nil
}
