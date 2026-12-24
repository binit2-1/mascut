package draft

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/transcript"
	"github.com/wrenlyte/mascut/internal/voice"
)

func TestLongVideosAreMadeInParts(t *testing.T) {
	for _, c := range []struct {
		beats int
		each  float64
		parts int
	}{{1, 5, 1}, {20, 4, 1}, {26, 4, 2}, {250, 2.4, 10}, {900, 4, 60}} {
		var beats []plan.Beat
		for i := range c.beats {
			beats = append(beats, plan.Beat{ID: fmt.Sprint(i), Start: float64(i) * c.each, End: float64(i+1) * c.each})
		}
		list, n := inParts(beats), 0
		for _, p := range list {
			if len(list) > 1 {
				if long := p[len(p)-1].End - p[0].Start; long < 40 || long > 80 {
					t.Errorf("%d sentences: a part of %.0f s", c.beats, long)
				}
			}
			for _, b := range p {
				if b.ID != fmt.Sprint(n) {
					t.Fatalf("%d sentences: %s is out of order", c.beats, b.ID)
				}
				n++
			}
		}
		if len(list) != c.parts || n != c.beats {
			t.Errorf("%d sentences: %d parts with %d sentences, want %d parts", c.beats, len(list), n, c.parts)
		}
	}
	if inParts(nil) != nil {
		t.Error("nothing has no parts")
	}
}

func TestLengths(t *testing.T) {
	for text, want := range map[string]float64{
		"a video on Go in 30 seconds": 30, "why Rust, 12 minutes": 720, "a 25-minute video on Linux": 1500,
		"a 1 hour video on Rome": 3600, "an hour long documentary": 3600, "a half an hour long video": 1800,
		"the 24 hours of Le Mans": 45, "the 24 hours of Le Mans in 2 minutes": 120, "Go": 45,
	} {
		if got := IdeaSeconds(text); got != want {
			t.Errorf("%q: %v s, want %v", text, got, want)
		}
	}
	for text, want := range map[string]float64{
		"tell what happened next": 30, "20 seconds on garbage collection": 20, "extend it to 3 minutes": 140,
		"make it up to about 2 minutes long with an example": 80, "go on to the 5 seconds that crashed it": 10,
	} {
		if got := partLength(text, 40); got != want {
			t.Errorf("part %q: %v s, want %v", text, got, want)
		}
	}
}

// talking is a finished little video with a real voice and its words.
func talking(t *testing.T, sentences ...string) (*project.Project, *plan.Plan) {
	t.Helper()
	pr, pl, err := project.Create(filepath.Join(t.TempDir(), "v"), "why go is fast", "landscape", "")
	if err != nil {
		t.Fatal(err)
	}
	pl.Audio = plan.Audio{Narration: "audio/narration.wav", Transcript: "audio/transcript.json", Voice: &plan.Reader{Engine: "espeak"}}
	pl.Assets = map[string]plan.Asset{"gopher": {File: "media/gopher.png", Kind: "image"}}
	pl.Beats = nil
	var words []transcript.Word
	at := 0.0
	for i, s := range sentences {
		ws := say(s, 0.4)
		for _, w := range ws {
			words = append(words, transcript.Word{Text: w.Text, Start: at + w.Start, End: at + w.End})
		}
		end := at + float64(len(ws))*0.4 + 0.2
		pl.Beats = append(pl.Beats, plan.Beat{ID: fmt.Sprintf("b%02d", i+1), Text: s, Start: round(at), End: round(end), Visual: plan.Visual{Type: "title", Text: "Go"}})
		at = end
	}
	raw, _ := json.Marshal(words)
	if err := os.WriteFile(pr.Abs(pl.Audio.Transcript), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run.FFmpeg("-f", "lavfi", "-i", "sine=frequency=300", "-t", fmt.Sprintf("%.2f", at), "-ar", "48000", "-ac", "1", pr.Abs(pl.Audio.Narration)); err != nil {
		t.Fatal(err)
	}
	if err := pr.Save(pl); err != nil {
		t.Fatal(err)
	}
	return pr, pl
}

func TestThePlaceOfANewPartIsShownToTheAI(t *testing.T) {
	pr, pl := talking(t, "Go was born out of boredom.", "Then it got fast.", "Bye.")
	pl.Beats[0].Overlays = []plan.Overlay{{Type: "nametag", Text: "Rob Pike"}}
	pl.Beats[0].Visual = plan.Visual{Type: "image", Asset: "gopher"}
	d := &job{pr: pr, pl: pl, o: Options{Idea: "how the scheduler works"}, needs: []*need{{Key: "g", Asset: "gopher", Show: "the Go gopher"}}}
	if s := d.story(pl.Beats[1].End); !strings.Contains(s, "Then it got fast.\n[THE NEW PART]\nBye.") || !strings.Contains(s, "how the scheduler works") {
		t.Errorf("%s", s)
	}
	if s := d.story(pl.Duration()); !strings.Contains(s, "Bye.\n[THE NEW PART]\n\n") || !strings.Contains(s, "new end") {
		t.Errorf("%s", s)
	}
	at := pl.Beats[1].End
	s := d.around(at, at, "New.")
	for _, want := range []string{"Then it got fast", `after it: "Bye."`, "the Go gopher", "Rob Pike", `type "title"`} {
		if !strings.Contains(s, want) {
			t.Errorf("%q is missing in:\n%s", want, s)
		}
	}
	if s := d.around(0, 0, "New."); !strings.Contains(s, "opens the video") || strings.Contains(s, "gopher") {
		t.Errorf("at the start: %s", s)
	}
}

func TestExtendSaysWhatIsMissing(t *testing.T) {
	pr, pl := talking(t, "Go is fast.")
	ctx, quiet := context.Background(), func(agent.Event) {}
	for _, c := range []struct {
		o     Options
		after string
		want  string
	}{
		{Options{}, "", "say what the new part"},
		{Options{Idea: "more"}, "b99", "no sentence"},
		{Options{Audio: "/nowhere.mp3"}, "", "no such audio"},
	} {
		c.o.Dir, c.o.On = pr.Dir, quiet
		if _, err := Extend(ctx, c.o, c.after); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v", c.o, err)
		}
	}
	pl.Audio.Voice = nil
	if err := pr.Save(pl); err != nil {
		t.Fatal(err)
	}
	if _, err := Extend(ctx, Options{Dir: pr.Dir, Idea: "more"}, ""); err == nil || !strings.Contains(err.Error(), "a person speaks") {
		t.Errorf("a person's voice: %v", err)
	}
	if c, err := PartVoice(pl, voice.Choice{Engine: "local"}); err != nil || c.Language != "en" {
		t.Errorf("another voice may read it: %+v %v", c, err)
	}
	if u := UnfinishedOf(pr.Dir); u != nil {
		t.Errorf("nothing was begun: %+v", u)
	}
}
