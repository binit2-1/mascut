package validate

import (
	"strings"
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
)

func TestNarrationIsNotWrittenOut(t *testing.T) {
	const say = "Rust gives you speed without a garbage collector"
	beat := func(o ...plan.Overlay) *plan.Plan {
		return &plan.Plan{Beats: []plan.Beat{{ID: "b01", Text: say, End: 4, Visual: plan.Visual{Type: "image", Asset: "a"}, Overlays: o}}}
	}
	found := func(p *plan.Plan) (out []string) {
		writtenOut(p, func(b, f string, _ ...any) { out = append(out, b+f) })
		return out
	}
	if l := found(beat(plan.Overlay{Type: "sticker", Text: "SPEED"}, plan.Overlay{Type: "text", Text: "no garbage"})); len(l) != 0 {
		t.Errorf("a few words are fine: %v", l)
	}
	// Split over several texts, as an AI did it.
	p := beat(plan.Overlay{Type: "text", Text: "Rust gives you"}, plan.Overlay{Type: "text", Text: "SPEED without"}, plan.Overlay{Type: "sticker", Text: "a garbage collector!"})
	if l := found(p); len(l) != 1 || !strings.HasPrefix(l[0], "b01") {
		t.Errorf("the whole sentence is on the screen: %v", l)
	}
	// Words on pictures count for the whole video too.
	p.Beats = append(p.Beats, p.Beats[0], p.Beats[0])
	if l := found(p); len(l) != 4 {
		t.Errorf("three sentences and the video: %v", l)
	}
	if r, n := written(plan.Beat{Text: "नमस्ते दुनिया", Visual: plan.Visual{Type: "kinetic", Text: "दुनिया"}}); r != 1 || n != 2 {
		t.Errorf("Hindi: %d of %d", r, n)
	}
}
