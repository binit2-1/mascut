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

// toned makes a project whose voice is a tone where words are, and near
// silence with a little noise between them.
func toned(t *testing.T, words []transcript.Word, seconds float64, beats []plan.Beat) *project.Project {
	t.Helper()
	pr, pl, err := project.Create(filepath.Join(t.TempDir(), "v"), "v", "landscape", "")
	if err != nil {
		t.Fatal(err)
	}
	s := make([]int16, int(seconds*rate))
	for i := range s {
		s[i] = int16(40 * math.Sin(float64(i)*1.7))
	}
	for _, w := range words {
		for i := int(w.Start * rate); i < int(w.End*rate); i++ {
			s[i] = int16(9000 * math.Sin(2*math.Pi*150*float64(i)/rate))
		}
	}
	if err := os.MkdirAll(pr.Path("audio"), 0o755); err != nil {
		t.Fatal(err)
	}
	pl.Audio.Narration, pl.Audio.Transcript = "audio/narration.wav", "audio/transcript.json"
	if err := writePCM(s, pr.Abs(pl.Audio.Narration)); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(words)
	if err := os.WriteFile(pr.Abs(pl.Audio.Transcript), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	pl.Beats = beats
	if err := pr.Save(pl); err != nil {
		t.Fatal(err)
	}
	return pr
}

func tone(s []int16) (seconds float64) {
	for i := 0; i+rate/100 <= len(s); i += rate / 100 {
		if loud(s[i:i+rate/100]) > 0.05 {
			seconds += 0.01
		}
	}
	return seconds
}

func TestShortenPauses(t *testing.T) {
	words := []transcript.Word{{Text: "Hi", Start: 0.2, End: 0.6}, {Text: "there.", Start: 1.6, End: 2}, {Text: "Wait...", Start: 3.5, End: 4}, {Text: "Now!", Start: 6, End: 6.5}}
	plain := plan.Visual{Type: "plain"}
	pr := toned(t, words, 7, []plan.Beat{
		{ID: "b01", Text: "Hi there.", End: 3.5, Visual: plain, Overlays: []plan.Overlay{{Type: "sticker", Text: "x", At: 1.6, Dur: 0.4}}},
		{ID: "b02", Text: "Wait...", Start: 3.5, End: 6, Visual: plain},
		{ID: "b03", Text: "Now!", Start: 6, End: 7, Visual: plain},
	})
	was, _ := pr.Plan()
	before, _ := pcm(pr.Abs(was.Audio.Narration))
	saved, err := ShortenPauses(pr)
	if err != nil {
		t.Fatal(err)
	}
	pl, _ := pr.Plan()
	after, err := pcm(pr.Abs(pl.Audio.Narration))
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(float64(len(before)-len(after))/rate-saved) > 0.01 || saved < 2.8 {
		t.Errorf("saved %.2f s, the file is %.2f s shorter", saved, float64(len(before)-len(after))/rate)
	}
	if a, b := tone(before), tone(after); math.Abs(a-b) > 0.04 {
		t.Errorf("%.2f s of speech before, %.2f s after", a, b)
	}
	now, err := transcript.Load(pr.Abs(pl.Audio.Transcript))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []float64{insideSentence, afterSentence, onPurpose} {
		if gap := now[i+1].Start - now[i].End; math.Abs(gap-want) > 0.05 {
			t.Errorf("pause %d is %.2f s, want about %.2f", i+1, gap, want)
		}
	}
	b := pl.Beats
	if math.Abs(b[0].Overlays[0].At-now[1].Start) > 0.03 || math.Abs(b[1].Start-now[2].Start) > 0.03 || math.Abs(b[2].Start-now[3].Start) > 0.03 {
		t.Errorf("the pictures did not move with the words: %+v, words %+v", b, now)
	}
	if again, err := ShortenPauses(pr); err != nil || again > 0.1 {
		t.Errorf("a second time saved %.2f s, %v", again, err)
	}
	if old, err := pcm(pr.Abs(was.Audio.Narration)); err != nil || len(old) != len(before) {
		t.Error("the old voice is gone, so undo cannot bring it back")
	}
}

func TestShout(t *testing.T) {
	plain := plan.Visual{Type: "plain"}
	pr := toned(t, []transcript.Word{{Text: "Hi.", Start: 0.2, End: 0.8}, {Text: "Angry!", Start: 1.2, End: 1.8}}, 2, []plan.Beat{
		{ID: "b01", Text: "Hi.", End: 1, Visual: plain}, {ID: "b02", Text: "Angry!", Start: 1, End: 2, Visual: plain}})
	voice := func() ([]int16, *plan.Plan) {
		pl, _ := pr.Plan()
		s, err := pcm(pr.Abs(pl.Audio.Narration))
		if err != nil {
			t.Fatal(err)
		}
		return s, pl
	}
	was, _ := voice()
	if err := Shout(pr, "b02", 3); err != nil {
		t.Fatal(err)
	}
	now, pl := voice()
	if pl.Beats[1].Voices != 3 || len(now) != len(was) {
		t.Fatalf("%d voices, %d samples, was %d", pl.Beats[1].Voices, len(now), len(was))
	}
	if a, b := loud(was[rate*13/10:rate*17/10]), loud(now[rate*13/10:rate*17/10]); b < 1.3*a {
		t.Errorf("not louder: %.3f, was %.3f", b, a)
	}
	for i := range was[:rate] {
		if was[i] != now[i] {
			t.Fatal("the other sentence changed")
		}
	}
	for i, v := range now {
		if v > 29500 || v < -29500 {
			t.Fatalf("too loud at %d: %d", i, v)
		}
	}
	// Back to normal gives the very same voice, also after another number.
	for _, n := range []int{2, 1} {
		if err := Shout(pr, "b02", n); err != nil {
			t.Fatal(err)
		}
	}
	back, pl := voice()
	if pl.Beats[1].Voices != 0 {
		t.Error("still a shout")
	}
	for i := range was {
		if was[i] != back[i] {
			t.Fatal("the normal voice did not come back")
		}
	}
	if Shout(pr, "b02", 9) == nil || Shout(pr, "b77", 2) == nil {
		t.Error("nonsense was accepted")
	}
}
