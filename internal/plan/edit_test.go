package plan

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// two beats: b1 0–4 (title, then image at 2), b2 4–8 (code), with an overlay
// and a sound in b1.
func editFixture() *Plan {
	return &Plan{Beats: []Beat{
		{ID: "b1", Start: 0, End: 4, Visual: Visual{Type: "title", Text: "hi"},
			Shots:    []Shot{{At: 2, Visual: Visual{Type: "footage", Asset: "f"}}},
			Overlays: []Overlay{{Type: "sticker", Text: "wow", At: 1, Dur: 1}},
			Sfx:      []Sfx{{At: 0.5, Sound: "pop"}}},
		{ID: "b2", Start: 4, End: 8, Visual: Visual{Type: "code", Code: "x"}},
	}}
}

// shape prints every beat as "id[start-end] type@abs ... | overlays | sfx".
func shape(p *Plan) string {
	var out []string
	for _, b := range p.Beats {
		s := fmt.Sprintf("%s[%g-%g]", b.ID, b.Start, b.End)
		for _, sg := range segsOf(&b) {
			s += fmt.Sprintf(" %s@%g", sg.v.Type, sg.start)
			if len(sg.v.Trim) > 0 {
				s += fmt.Sprintf("~%g", sg.v.Trim[0])
			}
		}
		for _, o := range b.Overlays {
			s += fmt.Sprintf(" +%s@%g/%g", o.Text, b.Start+o.At, o.Dur)
		}
		for _, x := range b.Sfx {
			s += fmt.Sprintf(" ♪%s@%g", x.Sound, b.Start+x.At)
		}
		if b.Locked {
			s += " locked"
		}
		out = append(out, s)
	}
	return strings.Join(out, " | ")
}

func mustApply(t *testing.T, p *Plan, e Edit) Ref {
	t.Helper()
	r, err := p.Apply(e)
	if err != nil {
		t.Fatalf("%s: %v", e.Op, err)
	}
	return r
}

func TestEditShots(t *testing.T) {
	cases := []struct {
		name string
		e    Edit
		want string
	}{
		{"split cuts the footage and continues it", Edit{Op: "split", T: 3},
			"b1[0-4] title@0 footage@2 footage@3~1 +wow@1/1 ♪pop@0.5 | b2[4-8] code@4"},
		{"trim a shot's start moves the cut", Edit{Op: "trim", Ref: Ref{"b1", "shot", 1}, Start: 1.5, End: 4},
			"b1[0-4] title@0 footage@1.5 +wow@1/1 ♪pop@0.5 | b2[4-8] code@4"},
		{"delete the main visual: the next shot takes the beat start", Edit{Op: "delete", Ref: Ref{"b1", "shot", 0}},
			"b1[0-4] footage@0 +wow@1/1 ♪pop@0.5 | b2[4-8] code@4"},
		{"move a shot into the next beat overwrites there", Edit{Op: "move", Ref: Ref{"b1", "shot", 1}, Start: 5},
			"b1[0-4] title@0 +wow@1/1 ♪pop@0.5 | b2[4-8] code@4 footage@5 code@7"},
		{"insert a shot at the playhead", Edit{Op: "insert", Start: 0.5, End: 1.5, Visual: &Visual{Type: "kinetic", Text: "go"}},
			"b1[0-4] title@0 kinetic@0.5 title@1.5 footage@2 +wow@1/1 ♪pop@0.5 | b2[4-8] code@4"},
		{"move the beat edge earlier: the footage continues into b2", Edit{Op: "edge", Ref: Ref{Beat: "b2"}, Start: 3},
			"b1[0-3] title@0 footage@2 +wow@1/1 ♪pop@0.5 locked | b2[3-8] footage@3~1 code@4 locked"},
		{"move the beat edge later: b1's last shot runs on", Edit{Op: "edge", Ref: Ref{Beat: "b2"}, Start: 5},
			"b1[0-5] title@0 footage@2 code@4 +wow@1/1 ♪pop@0.5 locked | b2[5-8] code@5 locked"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := editFixture()
			mustApply(t, p, c.e)
			if got := shape(p); got != c.want {
				t.Errorf("\n got %s\nwant %s", got, c.want)
			}
		})
	}
}

func TestEditOverlays(t *testing.T) {
	p := editFixture()
	r := mustApply(t, p, Edit{Op: "move", Ref: Ref{"b1", "overlay", 0}, Start: 6})
	if r != (Ref{"b2", "overlay", 0}) {
		t.Fatalf("ref after move: %+v", r)
	}
	mustApply(t, p, Edit{Op: "trim", Ref: r, Start: 5, End: 8})
	// The old plan's sound stays where it was: kept in the file, never edited.
	want := "b1[0-4] title@0 footage@2 ♪pop@0.5 | b2[4-8] code@4 +wow@5/0"
	if got := shape(p); got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
}

func TestEditSet(t *testing.T) {
	p := editFixture()
	mustApply(t, p, Edit{Op: "set", Ref: Ref{"b1", "overlay", 0}, Field: "style", Value: json.RawMessage(`"yellow"`)})
	mustApply(t, p, Edit{Op: "set", Ref: Ref{"b1", "shot", 1}, Field: "asset", Value: json.RawMessage(`null`)})
	mustApply(t, p, Edit{Op: "set", Ref: Ref{"b2", "beat", 0}, Field: "locked", Value: json.RawMessage(`true`)})
	if p.Beats[0].Overlays[0].Style != "yellow" || p.Beats[0].Shots[0].Visual.Asset != "" || !p.Beats[1].Locked {
		t.Fatalf("set did not apply: %+v", p.Beats)
	}
	for _, e := range []Edit{
		{Op: "set", Ref: Ref{"b1", "overlay", 0}, Field: "nope", Value: json.RawMessage(`1`)},
		{Op: "set", Ref: Ref{"b1", "overlay", 0}, Field: "x", Value: json.RawMessage(`"left"`)},
		{Op: "set", Ref: Ref{"b1", "beat", 0}, Field: "end", Value: json.RawMessage(`9`)},
		{Op: "delete", Ref: Ref{"b2", "shot", 0}},
		{Op: "split", T: 2.02},
	} {
		if _, err := p.Apply(e); err == nil {
			t.Errorf("%s %s should fail", e.Op, e.Field)
		}
	}
}

func TestRefsItemsAndBatches(t *testing.T) {
	for in, want := range map[string]string{"b03": "b03", "b03:overlay:1": "b03:overlay:1", " b1:shot:0 ": "b1:shot:0"} {
		r, err := ParseRef(in)
		if err != nil || r.String() != want {
			t.Errorf("ParseRef(%q) = %v, %v", in, r, err)
		}
	}
	for _, bad := range []string{"", "b1:clip:0", "b1:shot:-1", "b1:shot"} {
		if _, err := ParseRef(bad); err == nil {
			t.Errorf("ParseRef(%q) should fail", bad)
		}
	}

	p := editFixture()
	var got []string
	for _, it := range p.Items() {
		got = append(got, fmt.Sprintf("%s@%g-%g", it.Ref, it.Start, it.End))
	}
	want := "b1:shot:0@0-2 b1:shot:1@2-4 b1:overlay:0@1-2 b2:shot:0@4-8"
	if strings.Join(got, " ") != want {
		t.Fatalf("items\n got %s\nwant %s", strings.Join(got, " "), want)
	}

	// Several fields in one set; null removes one.
	if _, err := p.Apply(Edit{Op: "set", Ref: Ref{"b1", "overlay", 0}, Value: []byte(`{"x":20,"y":30,"text":null}`)}); err != nil {
		t.Fatal(err)
	}
	if o := p.Beats[0].Overlays[0]; o.X != 20 || o.Y != 30 || o.Text != "" {
		t.Fatalf("patched overlay %+v", o)
	}

	// A batch stops at the first bad edit (the caller then saves nothing).
	_, err := p.ApplyAll([]Edit{{Op: "split", T: 3}, {Op: "delete", Ref: Ref{"zz", "shot", 0}}})
	if err == nil || !strings.Contains(err.Error(), "edit 2 (delete)") {
		t.Fatalf("batch error %v", err)
	}
}

func TestMarkers(t *testing.T) {
	p := editFixture()
	for _, e := range []Edit{
		{Op: "mark", T: 5, Value: []byte(`"punchier"`)},
		{Op: "mark", T: 1},
		{Op: "mark", T: 3, Ref: Ref{Kind: "marker", Index: 1}, Value: []byte(`"moved"`)},
	} {
		if _, err := p.Apply(e); err != nil {
			t.Fatal(err)
		}
	}
	if got := fmt.Sprint(p.Markers); got != "[{1 } {3 moved}]" {
		t.Fatalf("markers %s", got)
	}
	if _, err := p.Apply(Edit{Op: "unmark", Ref: Ref{Kind: "marker", Index: 0}}); err != nil || len(p.Markers) != 1 {
		t.Fatalf("unmark: %v %v", err, p.Markers)
	}
	if _, err := p.Apply(Edit{Op: "mark", T: 99}); err == nil {
		t.Fatal("marker past the end should fail")
	}
}

func TestBackground(t *testing.T) {
	p := editFixture()
	p.Assets = map[string]Asset{"song": {Kind: "audio"}, "loop": {Kind: "video"}}
	mustApply(t, p, Edit{Op: "background", Value: json.RawMessage(`{"color":"black"}`)})
	if p.Background == nil || p.Background.Color != "#000000" {
		t.Fatalf("%+v", p.Background)
	}
	for _, bad := range []string{`{"color":"red;}"}`, `{"asset":"song"}`, `{"asset":"loop","dim":2}`, `{"colour":"#000000"}`} {
		if _, err := p.Apply(Edit{Op: "background", Value: json.RawMessage(bad)}); err == nil {
			t.Errorf("%s was accepted", bad)
		}
	}
	mustApply(t, p, Edit{Op: "set", Ref: Ref{"b1", "shot", 1}, Field: "backdrop", Value: json.RawMessage(`{"asset":"loop","dim":0.3}`)})
	if got := p.Beats[0].Assets(); len(got) != 2 || got[1] != "loop" {
		t.Errorf("the backdrop is not among the shot's media: %v", got)
	}
	mustApply(t, p, Edit{Op: "background", Value: json.RawMessage(`{"color":"grid"}`)})
	if p.Background != nil {
		t.Error("the grid is no background at all")
	}
	if raw, _ := json.Marshal(editFixture()); strings.Contains(string(raw), "back") {
		t.Errorf("a plan without one says nothing: %s", raw)
	}
}
