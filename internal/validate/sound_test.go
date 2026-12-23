package validate

import (
	"testing"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/transcript"
)

func TestSoundRules(t *testing.T) {
	quiet := 0.15
	loud := 0.9
	one := func(at float64, s plan.Sound) plan.Sound { s.At = at; return s }
	pop, horn := plan.Sound{Asset: "pop"}, plan.Sound{Asset: "horn"}
	words := []transcript.Word{{Text: "a", Start: 1, End: 1.9}, {Text: "b", Start: 2, End: 2.9}, {Text: "c", Start: 5, End: 5.8}}
	for name, c := range map[string]struct {
		sounds []plan.Sound
		want   string // "" is no issue
	}{
		"a pop after a word":           {[]plan.Sound{one(2.9, pop)}, ""},
		"a long one in the pause":      {[]plan.Sound{one(3, horn)}, ""},
		"a long one over words":        {[]plan.Sound{one(1, horn)}, "over 1."},
		"the same, but quiet":          {[]plan.Sound{one(1, plan.Sound{Asset: "horn", Gain: &quiet})}, ""},
		"two at once":                  {[]plan.Sound{one(3, horn), one(4, pop)}, "at the same time"},
		"two within a second":          {[]plan.Sound{one(3, pop), one(3.6, horn)}, "within a second"},
		"clicks of a list":             {[]plan.Sound{one(3, pop), one(3.5, pop), one(4, pop), one(4.5, pop), one(5, pop)}, ""},
		"as loud as the voice":         {[]plan.Sound{one(3, plan.Sound{Asset: "pop", Gain: &loud})}, "as loud as the voice"},
		"too many":                     {[]plan.Sound{one(3, pop), one(7, horn), one(11, pop), one(15, horn)}, "too many"},
		"a picture is not a sound":     {[]plan.Sound{one(3, plan.Sound{Asset: "pic"})}, "not an audio"},
		"the music stops all the time": {[]plan.Sound{one(1, plan.Sound{Hush: 1}), one(4, plan.Sound{Hush: 1}), one(8, plan.Sound{Hush: 1}), one(12, plan.Sound{Hush: 1})}, "music stops 4"},
	} {
		p := &plan.Plan{Assets: map[string]plan.Asset{"pop": {Kind: "audio", Duration: 0.2}, "horn": {Kind: "audio", Duration: 1.8}, "pic": {Kind: "image"}},
			Beats: []plan.Beat{{ID: "b01", Start: 0, End: 20, Sounds: c.sounds}}}
		got := Sounds(p, words)
		if c.want == "" && len(got) > 0 || c.want != "" && !has(got, got0(got), c.want) {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func got0(is []Issue) Level {
	if len(is) > 0 {
		return is[0].Level
	}
	return Warning
}
