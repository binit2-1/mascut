package draft

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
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

func TestTextLandsOnTheWordItRepeats(t *testing.T) {
	ws := say("from OpenAI but at a fraction of the cost for about two years a bad strategy", 0.3)
	for text, want := range map[string]float64{"BUT": 0.6, "A FRACTION": 1.2, "2 YEARS": 3.3, "BAD STRATEGY": 4.2} {
		if at, ok := spokenAt(ws, text, want+0.4); !ok || at < want-0.01 || at > want+0.01 {
			t.Errorf("%s at %v %v, want %v", text, at, ok, want)
		}
	}
	if _, ok := spokenAt(ws, "OH NO", 1); ok {
		t.Error("a joke that is not spoken has no word")
	}
}

func TestANamedCompanyIsOnScreenWhenItIsNamed(t *testing.T) {
	d := &job{pr: &project.Project{Dir: t.TempDir()}, pl: &plan.Plan{}, words: say("until Deepseek dropped a model and everybody lost it", 0.5),
		needs: []*need{{Key: "dslogo", How: "logo", Query: "deepseek", Asset: "x-ds"}, {Key: "city", How: "photo", Asset: "x-city"}},
		board: &board{Beats: []plan.Beat{{ID: "b01", Start: 0, End: 5, Visual: plan.Visual{Type: "image", Asset: "@city"}}}}}
	d.assemble()
	if miss := d.showNames(); len(miss) != 0 {
		t.Fatal(miss)
	}
	o := d.pl.Beats[0].Overlays
	if len(o) != 1 || o[0].Asset != "x-ds" || o[0].At != 0.5 {
		t.Fatalf("overlays %+v", o)
	}
	if d.showNames(); len(d.pl.Beats[0].Overlays) != 1 {
		t.Fatal("it is on screen already")
	}
	d.needs[0].Asset = ""
	d.assemble()
	if miss := d.showNames(); len(miss) != 1 || !strings.Contains(miss[0], "never shown") {
		t.Fatalf("missing %q", miss)
	}
	d.needs[0].Lost = true // looked for in vain: once more in other words, then it is let go
	if miss := d.showNames(); len(miss) != 1 {
		t.Fatalf("missing %q", miss)
	}
	if miss := d.showNames(); len(miss) != 0 {
		t.Fatalf("still asks for it: %q", miss)
	}
}

func TestSettleFindsAFreePlace(t *testing.T) {
	card := item{rect{25, 35, 50, 30}, "card"}
	word := item{rect{40, 45, 20, 8}, "text"}
	got, k, ok := settle(word, []item{card})
	if !ok || k != 1 || clash(got, []item{card}) != 0 {
		t.Fatalf("%+v %v %v", got, k, ok)
	}
	if _, _, ok := settle(word, []item{{rect{0, 0, 100, 100}, "text"}}); ok {
		t.Fatal("there is no room")
	}
}

func TestNoShotStaysEmptyOrBecomesASentence(t *testing.T) {
	d := &job{pl: &plan.Plan{}, words: say("one two three four five six", 0.5),
		needs: []*need{{Key: "a", How: "photo", Asset: "x-a"}, {Key: "gone", Lost: true}},
		board: &board{Beats: []plan.Beat{
			{ID: "b01", Text: "one two", Start: 0, End: 2, Visual: plan.Visual{Type: "image", Asset: "@gone"}},
			{ID: "b02", Text: "three", Start: 2, End: 3, Visual: plan.Visual{Type: "image", Asset: "@a"}}}}}
	if len(d.assemble()) != 1 {
		t.Fatal("the missing picture must be reported")
	}
	d.fill()
	if v := d.pl.Beats[0].Visual; v.Asset != "x-a" || v.Text != "" {
		t.Fatalf("filled with %+v", v)
	}
}

func TestIdeaSeconds(t *testing.T) {
	for idea, want := range map[string]float64{"create a video on golang in 30 sec": 30, "a 2 minute video about Rust": 120, "why is CSS": 45, "90s on Docker": 90} {
		if got := IdeaSeconds(idea); got != want {
			t.Errorf("%q: %v, want %v", idea, got, want)
		}
	}
}

func TestOpenStage(t *testing.T) {
	b := plan.Beat{Start: 10, End: 16, Visual: plan.Visual{Type: "plain"},
		Shots: []plan.Shot{{At: 2, Visual: plan.Visual{Type: "image", Asset: "a"}}, {At: 4, Visual: plan.Visual{Type: "plain"}}},
		Overlays: []plan.Overlay{
			{Type: "image", Asset: "b", At: 0.4, Dur: 1.6, Enter: "drop"},
			{Type: "image", Asset: "c", At: 4.5, Dur: 1.5, Enter: "left"},
		}}
	openStage(&b)
	if o := b.Overlays[0]; o.At != 0 || o.Dur != 2 || o.Enter != "none" {
		t.Errorf("the first picture has to be there at once: %+v", o)
	}
	if b.Shots[1].At != 4.5 || b.Overlays[1].Enter != "none" {
		t.Errorf("the cut has to wait for its picture: %+v %+v", b.Shots[1], b.Overlays[1])
	}
}

func TestHindiBeatsAndLength(t *testing.T) {
	bs := Beats(say("गूगल ने गो भाषा क्यों बनाई? क्योंकि सब इंतज़ार से थक गए थे। बस, अब और नहीं।", 0.4), 7)
	if len(bs) != 3 || bs[1].Text != "क्योंकि सब इंतज़ार से थक गए थे।" {
		t.Fatalf("beats %+v", bs)
	}
	if IdeaSeconds("गो पर 30 सेकंड का वीडियो") != 30 || IdeaSeconds("गो पर 2 मिनट") != 120 || IdeaSeconds("Go in 20 sec") != 20 {
		t.Fatal("length not read")
	}
	if at, ok := spokenAt(say("यह है गूगल का दफ़्तर", 0.5), "गूगल", 0); !ok || at != 1 {
		t.Fatalf("text should land on its Hindi word: %v %v", at, ok)
	}
}

func TestDraftsNeverSearchTheOpenWeb(t *testing.T) {
	for _, how := range []string{"photo", "cutout", "sticker", "meme", "moving", "stock", "anything"} {
		for _, s := range sources(how) {
			if s[0] == "web" {
				t.Errorf("%s would take pictures of unknown owners", how)
			}
		}
	}
}

func TestPictureNamedWithoutAtIsStillFetched(t *testing.T) {
	d := &job{board: &board{Beats: []plan.Beat{{Visual: plan.Visual{Type: "clip", Asset: "beanwait"},
		Overlays: []plan.Overlay{{Type: "image", Asset: "@hourglass"}, {Type: "sticker", Text: "unused"}}}}}}
	for key, want := range map[string]bool{"beanwait": true, "hourglass": true, "unused": false, "bean": false} {
		if got := d.wanted(&need{Key: key, How: "meme"}); got != want {
			t.Errorf("%s: wanted %v, got %v", key, want, got)
		}
	}
}
