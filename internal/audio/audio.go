// Package audio cleans narration with ffmpeg: optional noise reduction,
// optional pause tightening, a de-esser, and two-pass loudness normalisation
// to the -14 LUFS that Shorts, Reels and YouTube play back at.
package audio

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Options for Process. Zero values mean "off" except Target/Peak.
type Options struct {
	Clean    string  // Natural or Strong: a recording of a person, echo included ("" = off)
	Denoise  bool    // FFT noise reduction (afftdn); use for noisy rooms
	Tighten  float64 // shorten pauses longer than this many seconds (0 = off)
	DeEss    bool    // tame harsh "s" sounds
	Compress bool    // gentle voiceover compression so peaks do not cap the loudness
	Target   float64 // integrated loudness, LUFS (default -14)
	Peak     float64 // true peak ceiling, dBTP (default -1.5)
}

// Defaults are tuned for a voiceover recorded at a desk.
func Defaults() Options { return Options{DeEss: true, Compress: true, Target: -14, Peak: -1.5} }

// Filters builds the ffmpeg filter chain before loudness normalisation.
func Filters(o Options) []string {
	f := []string{"highpass=f=80"} // rumble, desk bumps
	if o.Denoise {
		f = append(f, "afftdn=nr=12:nf=-40")
	}
	if o.Tighten > 0 {
		f = append(f, tighten(o.Tighten))
	}
	if o.DeEss {
		f = append(f, "deesser=i=0.4:m=0.5:f=0.5:s=o")
	}
	if o.Compress {
		f = append(f, "acompressor=threshold=-20dB:ratio=3:attack=5:release=80:makeup=2", "alimiter=limit=0.8:level=false")
	}
	return f
}

func tighten(longest float64) string {
	return fmt.Sprintf("silenceremove=stop_periods=-1:stop_duration=%.2f:stop_threshold=-42dB:stop_silence=%.2f", longest, min(0.25, longest))
}

type loudStats struct {
	InputI      string `json:"input_i"`
	InputTP     string `json:"input_tp"`
	InputLRA    string `json:"input_lra"`
	InputThresh string `json:"input_thresh"`
	Offset      string `json:"target_offset"`
}

var jsonBlock = regexp.MustCompile(`(?s)\{[^{}]*"input_i"[^{}]*\}`)

// Process cleans in and writes out (WAV 48 kHz mono). in and out may be the
// same path.
func Process(in, out string, o Options) error {
	if o.Target == 0 {
		o.Target = -14
	}
	if o.Peak == 0 {
		o.Peak = -1.5
	}
	if o.Clean != "" {
		return restore(in, out, o)
	}
	pre := strings.Join(append([]string{Mono(in)}, Filters(o)...), ",")
	// Pass 1: measure.
	measure := fmt.Sprintf("%s,loudnorm=I=%g:TP=%g:LRA=11:print_format=json", pre, o.Target, o.Peak)
	res, err := proc.Command("ffmpeg", "-hide_banner", "-nostats", "-i", in, "-af", measure, "-f", "null", "-").CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg measure: %v: %s", err, tail(res))
	}
	m := jsonBlock.Find(res)
	if m == nil {
		return fmt.Errorf("ffmpeg loudnorm printed no stats")
	}
	var s loudStats
	if err := json.Unmarshal(m, &s); err != nil {
		return err
	}
	// Pass 2: apply with measured values (linear, so no pumping).
	apply := fmt.Sprintf("%s,loudnorm=I=%g:TP=%g:LRA=11:measured_I=%s:measured_TP=%s:measured_LRA=%s:measured_thresh=%s:offset=%s:linear=true",
		pre, o.Target, o.Peak, s.InputI, s.InputTP, s.InputLRA, s.InputThresh, s.Offset)
	tmp := out + ".tmp.wav"
	if err := encode(in, apply, tmp); err != nil {
		return err
	}
	return os.Rename(tmp, out)
}

// loudness reads the integrated loudness from what loudnorm printed.
func loudness(printed []byte) (float64, error) {
	var s loudStats
	m := jsonBlock.Find(printed)
	if m == nil {
		return 0, fmt.Errorf("ffmpeg loudnorm printed no stats")
	}
	if err := json.Unmarshal(m, &s); err != nil {
		return 0, err
	}
	v, err := strconv.ParseFloat(s.InputI, 64)
	if err != nil || v < -70 {
		return 0, fmt.Errorf("the recording is silent")
	}
	return v, nil
}

func encode(in, filter, out string) error {
	res, err := proc.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-i", in, "-af", filter,
		"-ar", "48000", "-ac", "1", "-c:a", "pcm_s16le", out).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg: %v: %s", err, tail(res))
	}
	return nil
}

func tail(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 400 {
		s = s[len(s)-400:]
	}
	return s
}
