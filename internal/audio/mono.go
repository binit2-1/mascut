package audio

import (
	"regexp"
	"strconv"

	"github.com/wrenlyte/mascut/internal/proc"
)

var meanVolume = regexp.MustCompile(`mean_volume: (-?[0-9.]+) dB`)

// Mono is the filter that turns a recording into one channel. Phones record
// with two microphones, and the voice reaches them at slightly different
// times. Mixed together, parts of it cancel out and it sounds hollow, as if
// recorded in a box. Then only the louder microphone is used.
func Mono(file string) string {
	const mix = "aformat=channel_layouts=mono"
	level := func(pan string) (float64, bool) { // where speech is clearest
		out, err := proc.Command("ffmpeg", "-hide_banner", "-nostats", "-i", file, "-vn", "-af",
			"aformat=channel_layouts=stereo,pan=mono|c0="+pan+",highpass=f=800,lowpass=f=2000,volumedetect", "-f", "null", "-").CombinedOutput()
		m := meanVolume.FindSubmatch(out)
		if err != nil || m == nil {
			return 0, false
		}
		v, err := strconv.ParseFloat(string(m[1]), 64)
		return v, err == nil
	}
	if out, err := proc.Command("ffprobe", "-v", "error", "-select_streams", "a:0", "-show_entries", "stream=channels", "-of", "csv=p=0", file).Output(); err != nil || len(out) == 0 || out[0] != '2' {
		return mix
	}
	left, ok1 := level("c0")
	right, ok2 := level("c1")
	both, ok3 := level("0.5*c0+0.5*c1")
	if !ok1 || !ok2 || !ok3 || both > max(left, right)-2 {
		return mix
	}
	if right > left {
		return "pan=mono|c0=c1"
	}
	return "pan=mono|c0=c0"
}
