package sound

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"path/filepath"

	"github.com/wrenlyte/mascut/internal/proc"
)

const rate = 48000

// level is the loudest tenth of a second of every prepared sound, in dB,
// weighted like loudness is. With plan.DefaultSoundGain it stays about 9 dB
// under a voice at -14 LUFS.
const level = -14.0

// longest is how much of a file is kept as an effect.
const longest = 20 * rate

// Prepare makes a sound effect of any audio file: one channel, no silence
// around it, and the loudness all effects have. It returns its length.
func Prepare(in, out string) (float64, error) {
	x, err := decode(in, rate, longest/rate)
	if err != nil {
		return 0, err
	}
	if x = cut(x); len(x) < rate/200 {
		return 0, fmt.Errorf("%s is silent", filepath.Base(in))
	}
	gain := math.Pow(10, (level-loudest(x))/20)
	peak := 0.0
	for _, v := range x {
		peak = max(peak, math.Abs(float64(v)))
	}
	gain = min(gain, 0.89/peak)
	fade := min(rate/100, len(x)/4)
	buf := make([]byte, 0, len(x)*2)
	for i, v := range x {
		g := gain
		if left := len(x) - i; left < fade {
			g *= float64(left) / float64(fade)
		}
		buf = binary.LittleEndian.AppendUint16(buf, uint16(int16(math.Round(float64(v)*g*32767))))
	}
	cmd := proc.Command("ffmpeg", "-v", "error", "-y", "-f", "s16le", "-ar", fmt.Sprint(rate), "-ac", "1", "-i", "-",
		"-map_metadata", "-1", "-c:a", "flac", "-compression_level", "12", out)
	cmd.Stdin = bytes.NewReader(buf)
	if msg, err := cmd.CombinedOutput(); err != nil {
		return 0, fmt.Errorf("write the sound: %w: %s", err, msg)
	}
	return math.Round(float64(len(x))/rate*1000) / 1000, nil
}

// decode reads up to seconds of a file as one channel.
func decode(in string, hz, seconds int) ([]float32, error) {
	cmd := proc.Command("ffmpeg", "-v", "error", "-i", in, "-vn", "-t", fmt.Sprint(seconds), "-ac", "1", "-ar", fmt.Sprint(hz), "-f", "f32le", "-")
	var msg bytes.Buffer
	cmd.Stderr = &msg
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s has no sound that can be read: %s", filepath.Base(in), bytes.TrimSpace(msg.Bytes()))
	}
	if len(raw) < 4 {
		return nil, errors.New(filepath.Base(in) + " has no sound in it")
	}
	x := make([]float32, len(raw)/4)
	for i := range x {
		x[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	return x, nil
}

// cut takes the silence off both ends.
func cut(x []float32) []float32 {
	const win = rate / 200 // 5 ms
	var es []float64
	top := 0.0
	for i := 0; i+win <= len(x); i += win {
		e := rms(x[i : i+win])
		es, top = append(es, e), max(top, e)
	}
	if top < 1e-5 {
		return nil
	}
	first, last := 0, len(es)-1
	for first < last && es[first] < top*0.03 {
		first++
	}
	for last > first && es[last] < top*0.006 {
		last--
	}
	return x[first*win : min(len(x), (last+3)*win)]
}

func rms(x []float32) float64 {
	sum := 0.0
	for _, v := range x {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(x)))
}

// loudest is the level of the loudest tenth of a second in dB, after the two
// filters of ITU-R BS.1770, which stand for how people hear.
func loudest(x []float32) float64 {
	y := biquad(x, 1.53512485958697, -2.69169618940638, 1.19839281085285, -1.69065929318241, 0.73248077421585)
	y = biquad(y, 1, -2, 1, -1.99004745483398, 0.99007225036621)
	const win = rate / 10
	if len(y) < win { // a click is as loud as if silence followed
		y = append(y, make([]float32, win-len(y))...)
	}
	top := 1e-9
	for i := 0; i+win <= len(y); i += win / 10 {
		top = max(top, rms(y[i:i+win]))
	}
	return 20 * math.Log10(top)
}

func biquad(x []float32, b0, b1, b2, a1, a2 float64) []float32 {
	y := make([]float32, len(x))
	var x1, x2, y1, y2 float64
	for i, v := range x {
		in := float64(v)
		out := b0*in + b1*x1 + b2*x2 - a1*y1 - a2*y2
		x2, x1, y2, y1 = x1, in, y1, out
		y[i] = float32(out)
	}
	return y
}
