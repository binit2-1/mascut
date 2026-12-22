package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// tones is a recording with sound only during the words.
func tones(length float64, words []transcript.Word) []int16 {
	s := make([]int16, int(length*rate))
	for _, w := range words {
		for i := int(w.Start * rate); i < int(w.End*rate); i++ {
			s[i] = int16(9000 * math.Sin(float64(i)*2*math.Pi*300/rate))
		}
	}
	return s
}

func TestResayMovesWhatComesAfter(t *testing.T) {
	was := listen
	listen = func(string, string, string, string) error { return errors.New("nobody listens") }
	defer func() { listen = was }()
	pr, pl, err := project.Create(filepath.Join(t.TempDir(), "v"), "v", "landscape", "")
	if err != nil {
		t.Fatal(err)
	}
	words := []transcript.Word{{Text: "One.", Start: 0.2, End: 1.6}, {Text: "Two", Start: 2.2, End: 2.8}, {Text: "too.", Start: 2.9, End: 3.6}, {Text: "Three.", Start: 4.3, End: 5.6}}
	pl.Audio.Narration, pl.Audio.Transcript = "audio/narration.wav", "audio/transcript.json"
	if err := os.MkdirAll(pr.Path("audio"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writePCM(tones(6, words), pr.Abs(pl.Audio.Narration)); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(words)
	if err := os.WriteFile(pr.Abs(pl.Audio.Transcript), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	pl.Beats = []plan.Beat{
		{ID: "b01", Text: "One.", End: 2.2, Visual: plan.Visual{Type: "plain"}},
		{ID: "b02", Text: "Two too.", Start: 2.2, End: 4.3, Visual: plan.Visual{Type: "plain"}},
		{ID: "b03", Text: "Three.", Start: 4.3, End: 6, Visual: plan.Visual{Type: "plain"},
			Shots: []plan.Shot{{At: 0.7}}, Overlays: []plan.Overlay{{Type: "sticker", At: 0.5, Dur: 0.6}}},
	}
	pl.Markers = []plan.Marker{{T: 1}, {T: 5}}

	// The new reading is 2.4 s of sound where the old one had 1.4 s.
	err = Resay(context.Background(), pr, pl, "b02", " Two and  a half. ", func(_ context.Context, text, out string, seconds float64) error {
		if text != "Two and a half." || seconds < 1 || seconds > 4 {
			t.Errorf("asked to read %q in %.1f s", text, seconds)
		}
		return writePCM(tones(3, []transcript.Word{{Start: 0.3, End: 2.7}}), out)
	})
	if err != nil {
		t.Fatal(err)
	}
	near := func(what string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 0.12 {
			t.Errorf("%s: %.2f, want about %.2f", what, got, want)
		}
	}
	b := pl.Beats
	near("sentence 1 ends", b[0].End, 2.2)
	near("sentence 3 starts", b[2].Start, 5.3)
	near("the video ends", b[2].End, 7)
	near("its shot stays on its word", b[2].Shots[0].At, 0.7)
	near("its sticker stays", b[2].Overlays[0].Dur, 0.6)
	near("the first marker", pl.Markers[0].T, 1)
	near("the second marker", pl.Markers[1].T, 6)
	if b[1].Text != "Two and a half." || b[0].End != b[1].Start || b[1].End != b[2].Start {
		t.Errorf("beats: %+v", b)
	}
	if pl.Audio.Narration != "audio/narration-2.wav" || pl.Audio.Transcript != "audio/transcript-2.json" {
		t.Errorf("undo needs the old files, so the new ones must be others: %+v", pl.Audio)
	}
	sound, err := pcm(pr.Abs(pl.Audio.Narration))
	if err != nil {
		t.Fatal(err)
	}
	near("the recording", float64(len(sound))/rate, 7)
	now, err := transcript.Load(pr.Abs(pl.Audio.Transcript))
	if err != nil || len(now) != 6 || now[1].Text != "Two" || now[4].Text != "half." || now[5].Text != "Three." {
		t.Fatalf("words %+v: %v", now, err)
	}
	near("the last word", now[5].Start, 5.3)
	for _, w := range now { // the sound is where the words are, and quiet between them
		if l := loud(sound[int((w.Start+0.05)*rate):int((w.End-0.05)*rate)]); l < 0.05 {
			t.Errorf("no sound at %q (%.2f): %.3f", w.Text, w.Start, l)
		}
	}
	if l := loud(sound[int((now[4].End+0.15)*rate):int((now[5].Start-0.1)*rate)]); l > 0.01 {
		t.Errorf("sound in the pause: %.3f", l)
	}

	// Again: a third pair of files.
	if err := Resay(context.Background(), pr, pl, "b01", "Zero.", func(_ context.Context, _, out string, _ float64) error {
		return writePCM(tones(1, []transcript.Word{{Start: 0.1, End: 0.8}}), out)
	}); err != nil || pl.Audio.Narration != "audio/narration-3.wav" {
		t.Fatalf("%s: %v", pl.Audio.Narration, err)
	}
}
