package pipeline

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/transcript"
)

func spoken3(t *testing.T, name string, length float64, words []transcript.Word) (*project.Project, *plan.Plan) {
	t.Helper()
	pr, pl, err := project.Create(filepath.Join(t.TempDir(), name), name, "landscape", "")
	if err != nil {
		t.Fatal(err)
	}
	pl.Audio.Narration, pl.Audio.Transcript = "audio/narration.wav", "audio/transcript.json"
	if err := writePCM(tones(length, words), pr.Abs(pl.Audio.Narration)); err != nil {
		t.Fatal(err)
	}
	if err := writeWords(pr.Abs(pl.Audio.Transcript), words); err != nil {
		t.Fatal(err)
	}
	pl.Beats = nil
	for i, w := range words { // one sentence for each word
		b := plan.Beat{ID: []string{"b01", "b02", "b07"}[i], Text: w.Text, Start: w.Start, End: length, Visual: plan.Visual{Type: "plain"}}
		if i == 0 {
			b.Start = 0
		} else {
			pl.Beats[i-1].End = b.Start
		}
		pl.Beats = append(pl.Beats, b)
	}
	return pr, pl
}

func TestInsertPutsAPartAnywhere(t *testing.T) {
	old := []transcript.Word{{Text: "One.", Start: 0.3, End: 1.4}, {Text: "Two.", Start: 2, End: 3.1}, {Text: "Three.", Start: 4, End: 5.5}}
	extra := []transcript.Word{{Text: "New.", Start: 0.4, End: 1.2}, {Text: "Part.", Start: 1.6, End: 2.2}}
	for _, c := range []struct {
		after string
		text  []string
	}{
		{"", []string{"One.", "Two.", "Three.", "New.", "Part."}},
		{"b01", []string{"One.", "New.", "Part.", "Two.", "Three."}},
		{"start", []string{"New.", "Part.", "One.", "Two.", "Three."}},
	} {
		pr, pl := spoken3(t, "v", 6, old)
		part, add := spoken3(t, "p", 2.5, extra)
		pl.Markers = []plan.Marker{{T: 1}, {T: 5}}
		pl.Beats[2].Shots = []plan.Shot{{At: 0.7}}
		add.Beats[0].Visual = plan.Visual{Type: "image", Asset: "pic"}
		add.Assets = map[string]plan.Asset{"pic": {File: "media/pic.png"}, "far": {File: "/lib/far.png"}}
		if err := os.MkdirAll(part.Path("media"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(part.Path("media/pic.png"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if ids, err := Insert(pr, pl, part, add, c.after); err != nil || len(ids) != 2 || ids[0] != "b08" {
			t.Fatalf("%q: %v %v", c.after, ids, err)
		}
		words, err := transcript.Load(pr.Abs(pl.Audio.Transcript))
		if err != nil {
			t.Fatal(err)
		}
		sound, err := pcm(pr.Abs(pl.Audio.Narration))
		if err != nil {
			t.Fatal(err)
		}
		at, ids := 0.0, map[string]bool{}
		for i, b := range pl.Beats {
			if b.Text != c.text[i] || words[i].Text != c.text[i] {
				t.Fatalf("%q: sentence %d is %q, word %q, want %q", c.after, i, b.Text, words[i].Text, c.text[i])
			}
			if b.Start != at || b.End <= b.Start || ids[b.ID] {
				t.Errorf("%q: %s runs %v to %v, want it from %v", c.after, b.ID, b.Start, b.End, at)
			}
			at, ids[b.ID] = b.End, true
			w := words[i]
			if w.Start < b.Start-0.01 || w.End > b.End+0.01 {
				t.Errorf("%q: %q is said at %v to %v, outside its sentence %v to %v", c.after, w.Text, w.Start, w.End, b.Start, b.End)
			}
			mid := int((w.Start + w.End) / 2 * rate)
			before := int((w.Start - 0.06) * rate)
			if loud(sound[mid:mid+window]) < 0.05 || loud(sound[before:before+window]) > 0.01 {
				t.Errorf("%q: %q is not heard at its time", c.after, w.Text)
			}
		}
		if end := float64(len(sound)) / rate; end < at-0.02 || end > at+0.02 {
			t.Errorf("%q: the voice is %v long, the video %v", c.after, end, at)
		}
		if pl.Assets["pic"].File != "media/pic.png" || !fileExists(pr.Path("media/pic.png")) || pl.Assets["far"].File != "/lib/far.png" {
			t.Errorf("%q: files %+v", c.after, pl.Assets)
		}
		if moved := pl.Markers[1].T > 5; moved != (c.after != "") {
			t.Errorf("%q: markers %v", c.after, pl.Markers)
		}
		if _, err := os.Stat(pr.Path("audio/narration.wav")); err != nil {
			t.Error("undo needs the old voice")
		}
	}
}

func TestSliceStartsFromZero(t *testing.T) {
	old := []transcript.Word{{Text: "One.", Start: 0.3, End: 1.4}, {Text: "Two.", Start: 2, End: 3.1}, {Text: "Three.", Start: 4, End: 5.5}}
	pr, pl := spoken3(t, "v", 6, old)
	part, into, err := project.Create(filepath.Join(t.TempDir(), "p"), "p", "landscape", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := Slice(pr, pl, part, into, pl.Beats[1:]); err != nil {
		t.Fatal(err)
	}
	words, _ := transcript.Load(part.Abs(into.Audio.Transcript))
	if len(words) != 2 || words[0].Start != 0 || words[1].Start != 2 || into.Beats[0].ID != "b02" || into.Beats[1].Start != 2 || into.Duration() != 4 {
		t.Fatalf("words %+v, beats %+v", words, into.Beats)
	}
	if s, err := pcm(part.Abs(into.Audio.Narration)); err != nil || len(s) != 4*rate {
		t.Fatalf("%d samples, %v", len(s), err)
	}
}
