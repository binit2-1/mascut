package draft

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/transcript"
)

func say(text string, each float64) []transcript.Word {
	var ws []transcript.Word
	for i, w := range strings.Fields(text) {
		t := float64(i) * each
		ws = append(ws, transcript.Word{Text: w, Start: t, End: t + each*0.9})
	}
	return ws
}

func TestBeatsFollowSentencesWithoutGaps(t *testing.T) {
	words := say("Back in 2022, the U.S. banned Nvidia from selling chips. That plan held up. "+
		"But this one is a very long sentence that keeps going and going, because the narrator never stops to breathe at all when he talks about chips.", 0.4)
	bs := Beats(words, 20)
	if bs[0].Text != "Back in 2022, the U.S. banned Nvidia from selling chips." || bs[1].Text != "That plan held up." {
		t.Fatalf("sentences: %q, %q", bs[0].Text, bs[1].Text)
	}
	if bs[2].Text != "But this one is a very long sentence that keeps going and going," {
		t.Fatalf("a long sentence should split at its comma: %q", bs[2].Text)
	}
	at := 0.0
	for _, b := range bs {
		if b.Start != at || b.End <= b.Start {
			t.Fatalf("gap at %s: %v–%v, want start %v", b.ID, b.Start, b.End, at)
		}
		at = b.End
	}
	if at != 20 {
		t.Fatalf("ends at %v", at)
	}
}

func TestAssembleUsesFoundPicturesAndReportsMissingOnes(t *testing.T) {
	d := &job{pl: &plan.Plan{}, words: say("one two three four five six", 0.5),
		needs: []*need{{Key: "jensen", How: "cutout", Asset: "x-jensen"}, {Key: "news", How: "footage", Asset: "x-news"}, {Key: "gone", Lost: true}},
		board: &board{Beats: []plan.Beat{{ID: "b01", Text: "one two", Start: 0, End: 6,
			Visual: plan.Visual{Type: "image", Asset: "@jensen"},
			Shots: []plan.Shot{{At: 1.08, Visual: plan.Visual{Type: "image", Asset: "@news"}},
				{At: 3, Visual: plan.Visual{Type: "image", Asset: "@gone"}},
				{At: 9, Visual: plan.Visual{Type: "logo", Asset: "@jensen"}}},
			Overlays: []plan.Overlay{{Type: "sticker", Text: "HI", At: 0.4}, {Type: "sticker", Text: "LATE", At: 8}}}}}}
	missing := d.assemble()
	b := d.pl.Beats[0]
	if len(missing) != 1 || !strings.Contains(missing[0], "@gone") {
		t.Fatalf("missing %q", missing)
	}
	if b.Visual.Type != "cutout" || b.Visual.Asset != "x-jensen" {
		t.Fatalf("first shot %+v", b.Visual)
	}
	if len(b.Shots) != 1 || b.Shots[0].At != 1 || b.Shots[0].Visual.Type != "clip" || !b.Commentary {
		t.Fatalf("shots %+v", b.Shots)
	}
	if len(b.Overlays) != 1 || b.Overlays[0].At != 0.5 || b.Overlays[0].Dur != 0.5 {
		t.Fatalf("overlays must land on their word and end with their shot: %+v", b.Overlays)
	}
	if d.board.Beats[0].Visual.Asset != "@jensen" {
		t.Fatal("the storyboard itself must not change")
	}
}

func TestVerdictAcceptsTheFileName(t *testing.T) {
	for _, k := range []string{"this-is-fine", "this-is-fine.jpg", "@this-is-fine"} {
		if v, ok := verdict(map[string]string{k: "A", "other.jpg": "B"}, "this-is-fine"); !ok || v != "A" {
			t.Errorf("%q: %q %v", k, v, ok)
		}
	}
	if _, ok := verdict(map[string]string{"other": "B"}, "this-is-fine"); ok {
		t.Error("found an answer that is not there")
	}
}

func TestFirstCutStopsBeforeTheSceneChanges(t *testing.T) {
	file := filepath.Join(t.TempDir(), "jump.mp4")
	if err := run.FFmpeg("-f", "lavfi", "-i", "color=red:s=160x120:d=1", "-f", "lavfi", "-i", "color=white:s=160x120:d=2",
		"-filter_complex", "[0][1]concat=n=2", file); err != nil {
		t.Skip("needs ffmpeg:", err)
	}
	if at := firstCut(file, 2.4); at < 0.8 || at > 1 {
		t.Fatalf("cut at %v, want just before 1", at)
	}
}
