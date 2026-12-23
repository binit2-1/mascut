package sound

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/run"
)

// tone writes a WAV file: silence, then a tone, then silence.
func tone(t *testing.T, file string, before, long, after, level float64) {
	t.Helper()
	var pcm []byte
	for _, part := range [][2]float64{{before, 0}, {long, level}, {after, 0}} {
		for i := range int(part[0] * 44100) {
			v := part[1] * math.Sin(float64(i)*2*math.Pi*800/44100)
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(v*32767)))
		}
	}
	h := []byte("RIFF")
	h = binary.LittleEndian.AppendUint32(h, uint32(36+len(pcm)))
	h = append(h, "WAVEfmt "...)
	h = binary.LittleEndian.AppendUint32(h, 16)
	h = binary.LittleEndian.AppendUint16(h, 1)
	h = binary.LittleEndian.AppendUint16(h, 1)
	h = binary.LittleEndian.AppendUint32(h, 44100)
	h = binary.LittleEndian.AppendUint32(h, 88200)
	h = binary.LittleEndian.AppendUint16(h, 2)
	h = binary.LittleEndian.AppendUint16(h, 16)
	h = append(h, "data"...)
	h = binary.LittleEndian.AppendUint32(h, uint32(len(pcm)))
	if err := os.WriteFile(file, append(h, pcm...), 0o644); err != nil {
		t.Fatal(err)
	}
}

func needFFmpeg(t *testing.T) {
	t.Helper()
	if run.Need("ffmpeg") != nil {
		t.Skip("no ffmpeg")
	}
}

func TestPreparedSoundsStartAtOnceAndAreEquallyLoud(t *testing.T) {
	needFFmpeg(t)
	dir := t.TempDir()
	for name, level := range map[string]float64{"quiet": 0.02, "loud": 0.9} {
		in, out := filepath.Join(dir, name+".wav"), filepath.Join(dir, name+".flac")
		tone(t, in, 0.8, 0.5, 1, level)
		n, err := Prepare(in, out)
		if err != nil {
			t.Fatal(err)
		}
		if n < 0.49 || n > 0.53 {
			t.Errorf("%s: %.3f s long, the silence should be gone", name, n)
		}
		x, err := decode(out, rate, 5)
		if err != nil {
			t.Fatal(err)
		}
		if l := loudest(x); math.Abs(l-(-14)) > 0.5 {
			t.Errorf("%s: %.1f dB, want -14", name, l)
		}
	}
	silent := filepath.Join(dir, "silent.wav")
	tone(t, silent, 1, 0, 0, 0)
	if _, err := Prepare(silent, filepath.Join(dir, "x.flac")); err == nil {
		t.Error("a silent file became a sound effect")
	}
	text := filepath.Join(dir, "note.wav")
	os.WriteFile(text, []byte("not a sound"), 0o644)
	if _, err := Prepare(text, filepath.Join(dir, "x.flac")); err == nil {
		t.Error("a broken file became a sound effect")
	}
}

func TestOwnLibrary(t *testing.T) {
	needFFmpeg(t)
	t.Setenv("MASCUT_LIBRARY", filepath.Join(t.TempDir(), "library"))
	in := filepath.Join(t.TempDir(), "my boom.wav")
	tone(t, in, 0.1, 0.3, 0, 0.5)
	if _, err := Add(in, "My boom", "music", nil); err == nil {
		t.Error("an unknown use was accepted")
	}
	e, err := Add(in, "Vine thing", "surprise", []string{"meme"})
	if err != nil {
		t.Fatal(err)
	}
	if got := Find("meme"); len(got) == 0 || got[0].ID != e.ID || !got[0].Own {
		t.Errorf("not found: %+v", got)
	}
	dir := t.TempDir()
	p := &plan.Plan{}
	edits := []plan.Edit{{Op: "insert", Sound: &plan.Sound{Asset: Prefix + e.ID}}}
	if err := Resolve(dir, p, edits); err != nil {
		t.Fatal(err)
	}
	a := p.Assets[edits[0].Sound.Asset]
	if a.Kind != "audio" || a.Outside() || a.Duration < 0.29 {
		t.Errorf("asset: %+v", a)
	}
	if _, err := os.Stat(filepath.Join(dir, a.File)); err != nil {
		t.Error("the project has no copy:", err)
	}
	if err := Remove(e.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := Get(e.ID); err == nil {
		t.Error("still there")
	}
}

func TestTheLibraryIsComplete(t *testing.T) {
	t.Setenv("MASCUT_LIBRARY", filepath.Join(t.TempDir(), "library"))
	seen := map[string]bool{}
	for _, e := range All() {
		if data, err := e.Bytes(); err != nil || len(data) < 200 {
			t.Errorf("%s: no file: %v", e.ID, err)
		}
		if seen[e.ID] || e.Len <= 0 || e.License != "CC0" || e.Source == "" || e.Author == "" {
			t.Errorf("incomplete: %+v", e)
		}
		seen[e.ID] = true
	}
	if g := MusicGain(-14); g < 0.05 || g > 0.09 {
		t.Errorf("music at usual loudness plays at %v", g)
	}
	if MusicGain(-8) >= MusicGain(-20) {
		t.Error("loud songs must be turned down more")
	}
}

func TestSpeechEndsBeforeThePause(t *testing.T) {
	needFFmpeg(t)
	f := filepath.Join(t.TempDir(), "voice.wav")
	tone(t, f, 0.5, 0.6, 0.8, 0.5) // a word from 0.5 to 1.1 s
	ends, err := SpeechEnds(f)
	if err != nil {
		t.Fatal(err)
	}
	if e := ends(0.5, 1.9); math.Abs(e-1.1) > 0.03 {
		t.Errorf("the word ends at %.2f, want 1.10", e)
	}
	if e := ends(0.5, 0.9); e != 0.9 {
		t.Errorf("cut inside the word: %.2f", e)
	}
	if e := ends(1.3, 1.9); e < 1.3 {
		t.Errorf("before its own start: %.2f", e)
	}
}
