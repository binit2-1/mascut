package pipeline

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/transcript"
)

func TestNewRecordingMovesPicturesWithTheirWords(t *testing.T) {
	pr, pl, err := project.Create(filepath.Join(t.TempDir(), "v"), "v", "landscape", "")
	if err != nil {
		t.Fatal(err)
	}
	pl.Audio.Transcript = "audio/transcript.json"
	write := func(ws []transcript.Word) {
		raw, _ := json.Marshal(ws)
		if err := os.MkdirAll(pr.Path("audio"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pr.Abs(pl.Audio.Transcript), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := []transcript.Word{{Text: "Two", Start: 0.1, End: 0.5}, {Text: "eyes,", Start: 0.5, End: 1}, {Text: "one", Start: 1.5, End: 2}, {Text: "mouth.", Start: 2, End: 2.5}, {Text: "Right?", Start: 3, End: 3.5}}
	write(old)
	plain := plan.Visual{Type: "plain"}
	fresh := func() []plan.Beat {
		return []plan.Beat{
			{ID: "b01", Text: "Two eyes, one mouth.", End: 3, Visual: plain, Shots: []plan.Shot{{At: 2, Visual: plain}},
				Overlays: []plan.Overlay{{Type: "sticker", At: 0.5, Dur: 1}, {Type: "sticker", At: 2, Dur: 1}}},
			{ID: "b02", Text: "Right?", Start: 3, End: 4.1, Visual: plain, Overlays: []plan.Overlay{{Type: "sticker", Dur: 1.1}}},
		}
	}
	pl.Beats = fresh()
	KeepTimes(pr, pl)
	now := []transcript.Word{{Text: "Two", Start: 0.2, End: 0.6}, {Text: "eyes", Start: 0.8, End: 1.6}, {Text: "one", Start: 3, End: 3.4}, {Text: "mouth", Start: 3.6, End: 4}, {Text: "Right", Start: 5, End: 5.5}}
	write(now)
	if err := Sync(pr, pl); err != nil {
		t.Fatal(err)
	}
	near := func(what string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 0.02 {
			t.Errorf("%s: %.3f, want %.3f", what, got, want)
		}
	}
	b := pl.Beats
	near("cut on mouth", b[0].Shots[0].At, 3.6)
	near("sticker on eyes", b[0].Overlays[0].At, 0.8)
	near("it leaves on one", b[0].Overlays[0].At+b[0].Overlays[0].Dur, 3)
	near("the last one stays to the end", b[0].Overlays[1].At+b[0].Overlays[1].Dur, 5)
	near("sentence 2", b[1].Start, 5)
	if fileExists(beforePath(pr)) {
		t.Error("the old times were not forgotten")
	}

	// The same recording again changes nothing.
	before, _ := json.Marshal(pl.Beats)
	KeepTimes(pr, pl)
	if err := Sync(pr, pl); err != nil {
		t.Fatal(err)
	}
	if after, _ := json.Marshal(pl.Beats); string(before) != string(after) {
		t.Errorf("synced twice:\n%s\n%s", before, after)
	}

	// A timeline that was never timed to the old words keeps its offsets.
	pl.Beats = fresh()
	pl.Beats[1].Start = 9
	write(old)
	KeepTimes(pr, pl)
	write(now)
	if err := Sync(pr, pl); err != nil {
		t.Fatal(err)
	}
	near("left alone", pl.Beats[0].Shots[0].At, 2)
}

func TestCompareFindsDroppedAndUnclearLines(t *testing.T) {
	pl := &plan.Plan{Beats: []plan.Beat{{ID: "b01", Text: "Hi, I'm Martin."}, {ID: "b02", Text: "Two eyes at your code."}, {ID: "b03", Text: "Just cloned.", End: 1}, {ID: "b04", Text: "So... what first?"}}}
	var heard []transcript.Word
	for i, w := range []string{"Hi", "I'm", "Marten", "2", "eyes", "at", "your", "core.", "So", "what", "first?"} {
		heard = append(heard, transcript.Word{Text: w, Start: float64(i), End: float64(i) + 0.8})
	}
	gone, check, share := compare(pl, heard)
	if len(gone) != 1 || gone[0] != "b03" {
		t.Errorf("dropped %v", gone)
	}
	if len(check) != 1 || check[0] != `b02 at 3.0 s, "Two eyes at your code.": "code" sounded like "core"` {
		t.Errorf("to listen to: %q", check)
	}
	if share < 0.7 {
		t.Errorf("share %.2f", share)
	}
	if _, _, other := compare(pl, []transcript.Word{{Text: "Something"}, {Text: "else"}}); other > 0.2 {
		t.Errorf("another text matches %.2f", other)
	}
}
