package pipeline

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/align"
	"github.com/wrenlyte/mascut/internal/audio"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/transcript"
)

const rate = 48000

var listen = transcribeExact // replaced in tests

// Resay has one sentence of the narration read again with other words and puts
// it into the recording. Everything after it moves by the difference. The new
// recording and its words get new file names, so undo finds the old ones. pl
// is changed but not saved.
//
// say reads text into a file, in about the given number of seconds.
func Resay(ctx context.Context, pr *project.Project, pl *plan.Plan, beat, text string, say func(ctx context.Context, text, out string, seconds float64) error) error {
	return resay(ctx, pr, pl, beat, text, say, false)
}

// resay with person set takes a cleaned recording: only its volume is matched
// to the sentence it replaces, and it has to say the words.
func resay(ctx context.Context, pr *project.Project, pl *plan.Plan, beat, text string, say func(ctx context.Context, text, out string, seconds float64) error, person bool) error {
	text = strings.Join(strings.Fields(text), " ")
	at := -1
	for i, b := range pl.Beats {
		if b.ID == beat {
			at = i
		}
	}
	if at < 0 || text == "" {
		return errors.New("choose a sentence and say what it should be")
	}
	words, err := transcript.Load(pr.Abs(pl.Audio.Transcript))
	if err != nil {
		return fmt.Errorf("the times of the spoken words are missing. Choose Script & voice, then Sync: %w", err)
	}
	first, end := len(words), 0
	for i, w := range words {
		if mid := (w.Start + w.End) / 2; mid >= pl.Beats[at].Start && mid < pl.Beats[at].End {
			first, end = min(first, i), i+1
		}
	}
	if first >= end {
		return errors.New("no words were found in this sentence")
	}

	work, err := os.MkdirTemp("", "mascut-resay-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	spoken := 0.0 // the pace of the whole video, so the new sentence fits in
	letters := 0
	for _, w := range words {
		spoken += w.End - w.Start
		letters += len([]rune(w.Text))
	}
	seconds := spoken / float64(max(1, letters)) * float64(len([]rune(strings.ReplaceAll(text, " ", ""))))
	raw, clean, heard := filepath.Join(work, "raw.wav"), filepath.Join(work, "new.wav"), filepath.Join(work, "words.json")
	if err := say(ctx, text, raw, max(0.5, seconds)); err != nil {
		return err
	}
	if person {
		clean = raw
	} else if err := audio.Process(raw, clean, audio.Defaults()); err != nil {
		return err
	}
	old, err := pcm(pr.Abs(pl.Audio.Narration))
	if err != nil {
		return err
	}
	piece, err := pcm(clean)
	if err != nil {
		return err
	}
	piece = voiced(piece)
	if person {
		match(piece, old[int(words[first].Start*rate):min(len(old), int(words[end-1].End*rate))])
	}

	// Cut in the pauses around the sentence, where nothing is heard.
	from, to := 0.0, float64(len(old))/rate
	if first > 0 {
		from = quietest(old, words[first-1].End-0.08, words[first].Start+0.04)
	}
	if end < len(words) {
		to = quietest(old, words[end-1].End-0.08, words[end].Start+0.04)
	}
	lead := max(0, words[first].Start-from)
	trail := max(0, to-words[end-1].End)
	a, b := int(from*rate), min(len(old), int(to*rate))
	quiet := func(s float64) []int16 { return make([]int16, int(s*rate)) }
	fade(old[:a], false)
	fade(old[b:], true)
	out := append([]int16{}, old[:a]...)
	out = append(out, quiet(lead)...)
	speech := float64(len(out)) / rate
	out = append(out, piece...)
	out = append(out, quiet(trail)...)
	grown := float64(len(out))/rate - to
	out = append(out, old[b:]...)

	narration := unused(pr, pl.Audio.Narration)
	times := unused(pr, pl.Audio.Transcript)
	if err := writePCM(out, pr.Abs(narration)); err != nil {
		return err
	}

	// When each new word is said; without a listener, spread them evenly.
	piecewav := filepath.Join(work, "piece.wav")
	if err := writePCM(piece, piecewav); err != nil {
		return err
	}
	said := []transcript.Word{{Start: 0, End: float64(len(piece)) / rate}}
	language := pl.Audio.Language
	if language == "" {
		language = "en"
	}
	if listen(piecewav, heard, whisperModels[language], language) == nil {
		if ws, err := transcript.Load(heard); err == nil && len(ws) > 0 {
			said = ws
			if person && !says(text, ws) {
				_ = os.Remove(pr.Abs(narration))
				return fmt.Errorf("this recording says %q, not %q. Nothing was changed", join(ws), text)
			}
		}
	}
	fresh := spread(text, said, float64(len(piece))/rate)
	all := append([]transcript.Word{}, words[:first]...)
	for _, w := range fresh {
		all = append(all, transcript.Word{Text: w.Text, Start: round3(speech + w.Start), End: round3(speech + w.End)})
	}
	later := func(ws []transcript.Word) (out []transcript.Word) {
		for _, w := range ws {
			w.Start, w.End = round3(w.Start+grown), round3(w.End+grown)
			out = append(out, w)
		}
		return out
	}
	all = append(all, later(words[end:])...)
	data, err := json.MarshalIndent(all, "", " ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(pr.Abs(times), data, 0o644); err != nil {
		return err
	}

	// Captions corrected by hand keep their corrections in the other sentences.
	if ws := pl.Captions.Words; len(ws) > 0 {
		var kept []transcript.Word
		i := 0
		for ; i < len(ws) && (ws[i].Start+ws[i].End)/2 < from; i++ {
			kept = append(kept, ws[i])
		}
		kept = append(kept, all[first:first+len(fresh)]...)
		for ; i < len(ws) && (ws[i].Start+ws[i].End)/2 < to; i++ {
		}
		pl.Captions.Words = append(kept, later(ws[i:])...)
	}
	pl.Stretch(words[first].Start, words[end-1].End, grown) // the pauses keep their length
	pl.Beats[at].Text = text
	pl.Beats[at].Voices = 0 // the new voice is a plain one
	pl.Audio.Narration, pl.Audio.Transcript = narration, times
	return nil
}

// spread gives every word of text a time inside a reading of the given length.
func spread(text string, heard []transcript.Word, length float64) []transcript.Word {
	if len(heard) == 1 && heard[0].Text == "" { // nobody listened
		tokens := strings.Fields(text)
		total, at := 0, 0.0
		for _, t := range tokens {
			total += len([]rune(t))
		}
		var out []transcript.Word
		for _, t := range tokens {
			d := length * float64(len([]rune(t))) / float64(total)
			out = append(out, transcript.Word{Text: t, Start: at, End: at + d})
			at += d
		}
		return out
	}
	out := align.Words(text, heard)
	for i := range out {
		out[i].End = min(out[i].End, length)
		out[i].Start = min(out[i].Start, out[i].End)
	}
	return out
}

// unused is name with a number that no file has yet: narration-2.wav.
func unused(pr *project.Project, name string) string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if i := strings.LastIndex(base, "-"); i > 0 && strings.Trim(base[i+1:], "0123456789") == "" {
		base = base[:i]
	}
	for n := 2; ; n++ {
		if next := fmt.Sprintf("%s-%d%s", base, n, ext); !fileExists(pr.Abs(next)) {
			return next
		}
	}
}

func pcm(file string) ([]int16, error) {
	tmp := file + ".pcm"
	if dir, err := os.MkdirTemp("", "mascut-pcm-"); err == nil {
		defer os.RemoveAll(dir)
		tmp = filepath.Join(dir, "voice.pcm")
	}
	if err := run.FFmpeg("-i", file, "-f", "s16le", "-ac", "1", "-ar", fmt.Sprint(rate), tmp); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(tmp)
	if err != nil {
		return nil, err
	}
	out := make([]int16, len(data)/2)
	return out, binary.Read(bytes.NewReader(data[:len(out)*2]), binary.LittleEndian, out)
}

func writePCM(s []int16, file string) error {
	var b bytes.Buffer
	size := uint32(len(s) * 2)
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, 36+size)
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, binary.LittleEndian, struct {
		Size           uint32
		Format, Chan   uint16
		Rate, ByteRate uint32
		Align, Bits    uint16
	}{16, 1, 1, rate, rate * 2, 2, 16})
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, size)
	_ = binary.Write(&b, binary.LittleEndian, s)
	return os.WriteFile(file, b.Bytes(), 0o644)
}

const window = rate / 50 // 20 ms

func loud(s []int16) float64 {
	sum := 0.0
	for _, v := range s {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum/float64(max(1, len(s)))) / 32768
}

// quietest is the calmest moment between two times.
func quietest(s []int16, from, to float64) float64 {
	if to-from < 0.04 {
		mid := (from + to) / 2
		from, to = mid-0.02, mid+0.02
	}
	best, at := math.Inf(1), (from+to)/2
	for i := max(0, int(from*rate)); i+window <= min(len(s), int(to*rate)); i += window / 4 {
		if l := loud(s[i : i+window]); l < best {
			best, at = l, float64(i+window/2)/rate
		}
	}
	return max(0, min(at, float64(len(s))/rate))
}

// voiced removes the silence before and after speech.
func voiced(s []int16) []int16 {
	const floor = 0.006 // -44 dB
	a, b := 0, len(s)
	for a+window < b && loud(s[a:a+window]) < floor {
		a += window
	}
	for b-window > a && loud(s[b-window:b]) < floor {
		b -= window
	}
	return s[max(0, a-window):min(len(s), b+2*window)]
}

// fade takes the click out of a cut.
func fade(s []int16, in bool) {
	n := min(len(s), rate/200)
	for i := range n {
		k := float64(i) / float64(n)
		if in {
			s[i] = int16(float64(s[i]) * k)
		} else {
			s[len(s)-1-i] = int16(float64(s[len(s)-1-i]) * k)
		}
	}
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
