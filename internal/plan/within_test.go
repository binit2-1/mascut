package plan

import (
	"encoding/json"
	"testing"
)

func TestWithin(t *testing.T) {
	base := func() *Plan {
		return &Plan{Beats: []Beat{
			{ID: "b01", Text: "one", Start: 0, End: 4, Visual: Visual{Type: "title", Text: "A"},
				Shots:    []Shot{{At: 2, Visual: Visual{Type: "title", Text: "B"}}},
				Overlays: []Overlay{{Type: "sticker", Text: "S", At: 0.5, Dur: 1}, {Type: "sticker", Text: "T", At: 2.5, Dur: 1}},
				Sounds:   []Sound{{Asset: "boing", At: 1}, {Asset: "boing", At: 3}}},
			{ID: "b02", Text: "two", Start: 4, End: 8, Visual: Visual{Type: "title", Text: "C"}},
		}, Audio: Audio{Music: "song"}, Assets: map[string]Asset{"song": {Kind: "audio"}, "boing": {Kind: "audio", Duration: 0.5}}}
	}
	raw := func(s string) json.RawMessage { return json.RawMessage(s) }
	shot := func(i int) Ref { return Ref{"b01", "shot", i} }
	over := func(i int) Ref { return Ref{"b01", "overlay", i} }
	music := Ref{Kind: "music"}
	sound := func(i int) Ref { return Ref{"b01", "sound", i} }
	boing := &Sound{Asset: "boing"}
	sticker := &Overlay{Type: "sticker", Text: "new"}
	for name, c := range map[string]struct {
		sel   Ref
		edits []Edit
		ok    bool
	}{
		"the selected shot":           {shot(1), []Edit{{Op: "set", Ref: shot(1), Field: "text", Value: raw(`"X"`)}}, true},
		"another shot":                {shot(1), []Edit{{Op: "set", Ref: shot(0), Field: "text", Value: raw(`"X"`)}}, false},
		"replaced by inserting":       {shot(1), []Edit{{Op: "insert", Start: 2, End: 4, Visual: &Visual{Type: "plain"}}}, true},
		"inserted over another":       {shot(1), []Edit{{Op: "insert", Start: 4, End: 8, Visual: &Visual{Type: "plain"}}}, false},
		"a longer shot":               {shot(1), []Edit{{Op: "trim", Ref: shot(1), Start: 1.5, End: 4}}, true},
		"split elsewhere":             {shot(1), []Edit{{Op: "split", T: 6}}, false},
		"split here":                  {shot(1), []Edit{{Op: "split", T: 3}}, true},
		"a sticker on the shot":       {shot(1), []Edit{{Op: "insert", Start: 2.5, End: 3.5, Overlay: sticker}}, true},
		"a sticker elsewhere":         {shot(1), []Edit{{Op: "insert", Start: 5, End: 6, Overlay: sticker}}, false},
		"the other sticker":           {over(1), []Edit{{Op: "delete", Ref: over(0)}}, false},
		"this sticker":                {over(1), []Edit{{Op: "delete", Ref: over(1)}}, true},
		"this sticker, moved":         {over(1), []Edit{{Op: "move", Ref: over(1), Start: 5}}, true},
		"moved, and one more":         {over(1), []Edit{{Op: "move", Ref: over(1), Start: 5}, {Op: "insert", Start: 6, End: 7, Overlay: sticker}}, false},
		"the background":              {shot(1), []Edit{{Op: "background", Value: raw(`{"color":"#000000"}`)}}, false},
		"the music from a shot":       {shot(1), []Edit{{Op: "mix", Field: "music", Value: raw(`""`)}}, false},
		"the music":                   {music, []Edit{{Op: "mix", Field: "musicGain", Value: raw(`0.05`)}}, true},
		"the voice from the music":    {music, []Edit{{Op: "mix", Field: "narrationGain", Value: raw(`0.05`)}}, false},
		"a shot from the music":       {music, []Edit{{Op: "set", Ref: shot(0), Field: "text", Value: raw(`"X"`)}}, false},
		"all pictures of a sentence":  {Ref{"b01", "beat", 0}, []Edit{{Op: "delete", Ref: shot(1)}, {Op: "delete", Ref: over(0)}}, true},
		"the words without the voice": {Ref{"b01", "beat", 0}, []Edit{{Op: "set", Ref: Ref{"b01", "beat", 0}, Field: "text", Value: raw(`"X"`)}}, false},
		"this sound":                  {sound(1), []Edit{{Op: "move", Ref: sound(1), Start: 6}, {Op: "set", Ref: Ref{"b02", "sound", 0}, Field: "gain", Value: raw(`0.2`)}}, true},
		"the other sound":             {sound(1), []Edit{{Op: "delete", Ref: sound(0)}}, false},
		"a shot from a sound":         {sound(1), []Edit{{Op: "set", Ref: shot(1), Field: "text", Value: raw(`"X"`)}}, false},
		"a sound on the shot":         {shot(1), []Edit{{Op: "insert", Start: 2.5, Sound: boing}}, true},
		"a sound elsewhere":           {shot(1), []Edit{{Op: "insert", Start: 5, Sound: boing}}, false},
		"a marker":                    {shot(1), []Edit{{Op: "mark", T: 1, Value: raw(`"x"`)}}, false},
	} {
		before, after := base(), base()
		if _, err := after.ApplyAll(c.edits); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := before.Within(after, []Ref{c.sel}); (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}
