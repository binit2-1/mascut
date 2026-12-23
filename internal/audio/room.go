package audio

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/wrenlyte/mascut/internal/proc"
)

// Clean is how strongly a recording of a person is cleaned.
const (
	Natural = "natural" // for nearly every recording
	Strong  = "strong"  // for a noisy or echoing room; may sound a little thin
)

const (
	fs    = 48000
	bins  = fft/2 + 1
	fft   = 2048
	hop   = fft / 4
	taps  = 10 // how many earlier frames may hold the echo
	delay = 3  // frames left alone, so speech itself is kept
	block = 1876 * hop
	lap   = 48 * hop
)

// room is what was measured in a recording after the echo was taken out.
type room struct {
	gain float64 // dB, brings speech to the level the filters expect
	boxy float64 // 0..1, how much too strong 250 to 700 Hz is
	dull float64 // 0..1, how much 3 to 6 kHz is missing
}

// dry writes in to out as one channel without most of the room's echo: what
// earlier sound predicts is echo (weighted prediction error). It uses both
// microphones of a phone if there are two.
func dry(in, out string) (room, error) {
	if _, err := os.Stat(in); err != nil {
		return room{}, fmt.Errorf("the recording was not found: %s", in)
	}
	pick := Mono(in)
	channels, from := 1, 0
	filter := pick
	if strings.HasPrefix(pick, "pan=") { // the microphones differ
		channels, filter = 2, "aformat=channel_layouts=stereo"
		if strings.HasSuffix(pick, "c1") {
			from = 1
		}
	}
	cmd := proc.Command("ffmpeg", "-v", "error", "-i", in, "-vn", "-af", filter, "-ar", fmt.Sprint(fs), "-f", "f32le", "-")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return room{}, err
	}
	if err := cmd.Start(); err != nil {
		return room{}, err
	}
	fail := func(err error) (room, error) {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return room{}, err
	}
	f, err := os.Create(out)
	if err != nil {
		return fail(err)
	}
	defer f.Close()
	if _, err := f.Write(floatHeader(0)); err != nil {
		return fail(err)
	}

	var m meter
	read := func(n int) ([][]float64, bool) {
		raw := make([]byte, n*4*channels)
		got, err := io.ReadFull(pipe, raw)
		got /= 4 * channels
		x := make([][]float64, channels)
		for c := range x {
			x[c] = make([]float64, got)
			for i := range x[c] {
				v := float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[4*(i*channels+c):])))
				if math.IsNaN(v) || math.IsInf(v, 0) {
					v = 0
				}
				x[c][i] = v
			}
		}
		return x, err != nil
	}
	total := 0
	write := func(y []float64) error {
		b := make([]byte, 4*len(y))
		for i, v := range y {
			binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(float32(v)))
		}
		m.add(y)
		total += len(y)
		_, err := f.Write(b)
		return err
	}
	// Blocks of 20 s, so an hour of speech needs no more memory than a minute.
	// Neighbours overlap for half a second and are blended.
	var keep [][]float64
	var tail []float64
	for {
		n := block
		if keep != nil {
			n -= lap
		}
		x, last := read(n)
		if keep != nil {
			for c := range x {
				x[c] = append(append([]float64{}, keep[c]...), x[c]...)
			}
		}
		y := wpe(x, from)
		for i := range tail {
			k := float64(i) / float64(len(tail))
			y[i] = tail[i]*(1-k) + y[i]*k
		}
		if last {
			if err := write(y); err != nil {
				return fail(err)
			}
			break
		}
		cut := len(y) - lap
		if err := write(y[:cut]); err != nil {
			return fail(err)
		}
		tail = append([]float64{}, y[cut:]...)
		keep = make([][]float64, channels)
		for c := range x {
			keep[c] = append([]float64{}, x[c][cut:]...)
		}
	}
	if err := cmd.Wait(); err != nil {
		return room{}, fmt.Errorf("could not read the recording: %w", err)
	}
	if total == 0 {
		return room{}, errors.New("there is no sound in this file")
	}
	if _, err := f.WriteAt(floatHeader(total), 0); err != nil {
		return room{}, err
	}
	return m.room()
}

func floatHeader(samples int) []byte {
	b := make([]byte, 0, 44)
	size := uint32(samples * 4)
	b = append(b, "RIFF"...)
	b = binary.LittleEndian.AppendUint32(b, 36+size)
	b = append(b, "WAVEfmt "...)
	b = binary.LittleEndian.AppendUint32(b, 16)
	b = binary.LittleEndian.AppendUint16(b, 3) // float
	b = binary.LittleEndian.AppendUint16(b, 1)
	b = binary.LittleEndian.AppendUint32(b, fs)
	b = binary.LittleEndian.AppendUint32(b, fs*4)
	b = binary.LittleEndian.AppendUint16(b, 4)
	b = binary.LittleEndian.AppendUint16(b, 32)
	b = append(b, "data"...)
	return binary.LittleEndian.AppendUint32(b, size)
}

var hann = func() []float64 {
	w := make([]float64, fft)
	for i := range w {
		w[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/fft)
	}
	return w
}()

// wpe returns channel from of x without its late echo.
func wpe(x [][]float64, from int) []float64 {
	n := len(x[from])
	if n < fft {
		return append([]float64{}, x[from]...)
	}
	frames := (n+fft-1)/hop + 1
	spec := make([][][]complex128, len(x)) // channel, bin, frame
	for c := range x {
		spec[c] = make([][]complex128, bins)
		for b := range spec[c] {
			spec[c][b] = make([]complex128, frames)
		}
		each(frames, func(t int) {
			buf := make([]complex128, fft)
			at := t*hop - (fft - hop)
			for i := range buf {
				if j := at + i; j >= 0 && j < n {
					buf[i] = complex(x[c][j]*hann[i], 0)
				}
			}
			transform(buf, false)
			for b := range bins {
				spec[c][b][t] = buf[b]
			}
		})
	}
	clean := make([][]complex128, bins)
	each(bins, func(b int) {
		obs := make([][]complex128, len(x))
		for c := range x {
			obs[c] = spec[c][b]
		}
		clean[b] = predict(obs, from)
	})
	out, norm := make([]float64, n), make([]float64, n)
	parts := make([][]float64, frames)
	each(frames, func(t int) {
		buf := make([]complex128, fft)
		for b := range bins {
			buf[b] = clean[b][t]
			if b > 0 && b < fft/2 {
				buf[fft-b] = cmplx.Conj(clean[b][t])
			}
		}
		transform(buf, true)
		p := make([]float64, fft)
		for i := range p {
			p[i] = real(buf[i]) * hann[i]
		}
		parts[t] = p
	})
	for t, p := range parts {
		at := t*hop - (fft - hop)
		for i, v := range p {
			if j := at + i; j >= 0 && j < n {
				out[j] += v
				norm[j] += hann[i] * hann[i]
			}
		}
	}
	for i := range out {
		if norm[i] > 1e-6 {
			out[i] /= norm[i]
		}
	}
	return out
}

// predict takes what earlier frames predict out of one frequency.
func predict(obs [][]complex128, from int) []complex128 {
	frames, size := len(obs[0]), len(obs)*taps
	past := make([][]complex128, size)
	for i := range past {
		c, k := i%len(obs), delay+i/len(obs)
		past[i] = make([]complex128, frames)
		if k < frames {
			copy(past[i][k:], obs[c][:frames-k])
		}
	}
	power := make([]float64, frames)
	mean := 0.0
	for t := range power {
		for c := range obs {
			power[t] += sq(obs[c][t]) / float64(len(obs))
		}
		mean += power[t] / float64(frames)
	}
	out := append([]complex128{}, obs[from]...)
	if mean < 1e-14 {
		return out
	}
	// All microphones share one estimate of how loud the dry speech is.
	dryAll := make([][]complex128, len(obs))
	a := make([][]complex128, size)
	for i := range a {
		a[i] = make([]complex128, size+len(obs))
	}
	row := make([]complex128, frames)
	for range 3 {
		trace := 0.0
		for i := range size {
			for t := range row {
				row[t] = past[i][t] * complex(1/max(power[t], 1e-4*mean), 0)
			}
			for j := i; j < size; j++ {
				s := dot(row, past[j])
				a[i][j], a[j][i] = s, cmplx.Conj(s)
			}
			for c := range obs {
				a[i][size+c] = dot(row, obs[c])
			}
			trace += real(a[i][i])
		}
		for i := range size {
			a[i][i] += complex(1e-6*trace/float64(size)+1e-12, 0)
		}
		if !solve(a) {
			return out
		}
		for c := range obs {
			d := append([]complex128{}, obs[c]...)
			for i := range size {
				g := cmplx.Conj(a[i][size+c])
				for t := range d {
					d[t] -= g * past[i][t]
				}
			}
			dryAll[c] = d
		}
		for t := range power {
			power[t] = 0
			for c := range obs {
				power[t] += sq(dryAll[c][t]) / float64(len(obs))
			}
		}
	}
	return dryAll[from]
}

func sq(v complex128) float64 { return real(v)*real(v) + imag(v)*imag(v) }

// dot is the sum of a times the conjugate of b.
func dot(a, b []complex128) complex128 {
	re, im := 0.0, 0.0
	for i, v := range a {
		w := b[i]
		re += real(v)*real(w) + imag(v)*imag(w)
		im += imag(v)*real(w) - real(v)*imag(w)
	}
	return complex(re, im)
}

// solve brings the left square of a to the identity (Gauss-Jordan).
func solve(a [][]complex128) bool {
	n := len(a)
	for i := range n {
		p := i
		for r := i + 1; r < n; r++ {
			if sq(a[r][i]) > sq(a[p][i]) {
				p = r
			}
		}
		a[i], a[p] = a[p], a[i]
		if sq(a[i][i]) < 1e-40 {
			return false
		}
		inv := 1 / a[i][i]
		for k := i; k < len(a[i]); k++ {
			a[i][k] *= inv
		}
		for r := range n {
			if r == i || a[r][i] == 0 {
				continue
			}
			q := a[r][i]
			for k := i; k < len(a[i]); k++ {
				a[r][k] -= q * a[i][k]
			}
		}
	}
	return true
}

var turns = func() []complex128 {
	w := make([]complex128, fft/2)
	for i := range w {
		w[i] = cmplx.Rect(1, -2*math.Pi*float64(i)/fft)
	}
	return w
}()

// transform is the FFT of fft values, in place.
func transform(x []complex128, back bool) {
	n := len(x)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	for size := 2; size <= n; size *= 2 {
		step := n / size
		for at := 0; at < n; at += size {
			for k := range size / 2 {
				w := turns[k*step]
				if back {
					w = cmplx.Conj(w)
				}
				u, v := x[at+k], x[at+k+size/2]*w
				x[at+k], x[at+k+size/2] = u+v, u-v
			}
		}
	}
	if back {
		for i := range x {
			x[i] /= complex(float64(n), 0)
		}
	}
}

// each runs f for 0..n-1 on half of the processor's cores.
func each(n int, f func(int)) {
	workers := max(1, runtime.NumCPU()/2)
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := w; i < n; i += workers {
				f(i)
			}
		}()
	}
	wg.Wait()
}

// meter measures the loud half of a recording: its level and its tone.
type meter struct {
	rest   []float64
	frames []tone
}

type tone struct{ all, low, mid, high float64 }

func (m *meter) add(x []float64) {
	x = append(m.rest, x...)
	for ; len(x) >= fft; x = x[fft:] {
		buf := make([]complex128, fft)
		for i := range buf {
			buf[i] = complex(x[i]*hann[i], 0)
		}
		transform(buf, false)
		var t tone
		for b := 4; b < bins; b++ {
			p, hz := sq(buf[b]), float64(b)*fs/fft
			t.all += p
			switch {
			case hz >= 250 && hz < 700:
				t.low += p / 450
			case hz >= 700 && hz < 1500:
				t.mid += p / 800
			case hz >= 3000 && hz < 6000:
				t.high += p / 3000
			}
		}
		m.frames = append(m.frames, t)
	}
	m.rest = append([]float64{}, x...)
}

func (m *meter) room() (room, error) {
	top := 0.0
	for _, f := range m.frames {
		top = max(top, f.all)
	}
	var sum tone
	n := 0.0
	for _, f := range m.frames {
		if f.all > top/300 { // within 25 dB of the loudest moment
			sum.all += f.all
			sum.low += f.low
			sum.mid += f.mid
			sum.high += f.high
			n++
		}
	}
	if n == 0 || sum.mid == 0 || sum.high == 0 || sum.low == 0 {
		if top == 0 && len(m.frames) > 0 {
			return room{}, errors.New("the recording is silent")
		}
		return room{}, nil
	}
	db := func(v float64) float64 { return 10 * math.Log10(v) }
	unit := func(v float64) float64 { return min(1, max(0, v)) }
	// Power of the frame: Parseval, one side, and the window's 3/8.
	level := db(sum.all / n * 2 / (fft * fft * 3 / 8))
	return room{
		gain: min(30, speechLevel-level),
		boxy: unit((db(sum.low/sum.mid) - 4) / 5),
		dull: unit((-9 - db(sum.high/sum.mid)) / 10),
	}, nil
}

// speechLevel is what the thresholds below were set at, in dBFS.
const speechLevel = -22

// roomFilters turns what was measured into a filter chain. A recording that is
// neither boxy nor dull keeps its tone.
func roomFilters(r room, clean string) []string {
	type set struct{ nr, low, mid, clear, air, gate, ratio, floor, release float64 }
	s := set{10, -3.5, -2.5, 3, 3, 0.012, 1.8, 0.25, 180}
	if clean == Strong {
		s = set{14, -6, -4.5, 4.5, 4.5, 0.018, 2.5, 0.12, 140}
	}
	return []string{
		fmt.Sprintf("volume=%.2fdB", r.gain),
		"highpass=f=85",
		fmt.Sprintf("afftdn=nr=%g:nf=-42", s.nr),
		fmt.Sprintf("equalizer=f=330:t=q:w=0.9:g=%.2f", s.low*r.boxy),
		fmt.Sprintf("equalizer=f=570:t=q:w=1.1:g=%.2f", s.mid*r.boxy),
		fmt.Sprintf("equalizer=f=3200:t=q:w=0.9:g=%.2f", s.clear*r.dull),
		fmt.Sprintf("treble=f=8000:g=%.2f", s.air*r.dull),
		"deesser=i=0.3:m=0.5:f=0.5:s=o",
		fmt.Sprintf("agate=threshold=%g:ratio=%g:range=%g:attack=8:release=%g:knee=6", s.gate, s.ratio, s.floor, s.release),
		"acompressor=threshold=-20dB:ratio=2:attack=8:release=120",
	}
}

// restore cleans a recording of a person: echo, noise, a boxy or dull tone.
// Its volume is evened out gently, because strong levelling lifts the room.
func restore(in, out string, o Options) error {
	if o.Clean != Natural && o.Clean != Strong {
		return fmt.Errorf("unknown cleaning %q (natural, strong or off)", o.Clean)
	}
	tmp := out + ".dry.wav"
	defer os.Remove(tmp)
	r, err := dry(in, tmp)
	if err != nil {
		return err
	}
	pre := roomFilters(r, o.Clean)
	if o.Tighten > 0 {
		pre = append(pre, tighten(o.Tighten))
	}
	chain := strings.Join(pre, ",")
	limit := fmt.Sprintf("alimiter=limit=%.3f:level=false:attack=2:release=60", math.Pow(10, o.Peak/20))
	gain := 0.0
	// The limiter takes some loudness away again; the second round adds half of
	// it, so peaks are never pushed hard into it.
	for i := range 2 {
		res, err := proc.Command("ffmpeg", "-hide_banner", "-nostats", "-i", tmp, "-af",
			fmt.Sprintf("%s,volume=%.2fdB,%s,loudnorm=print_format=json", chain, gain, limit), "-f", "null", "-").CombinedOutput()
		if err != nil {
			return fmt.Errorf("ffmpeg measure: %v: %s", err, tail(res))
		}
		is, err := loudness(res)
		if err != nil {
			return err
		}
		if i == 0 {
			gain = o.Target - is
		} else {
			gain += min(1.5, max(0, o.Target-is)) / 2
		}
	}
	final := out + ".tmp.wav"
	if err := encode(tmp, fmt.Sprintf("%s,volume=%.2fdB,%s", chain, gain, limit), final); err != nil {
		return err
	}
	return os.Rename(final, out)
}
