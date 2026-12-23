package plan

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
)

// Within reports an error when after differs from p anywhere but at the
// selected items. It compares the two videos instead of reading the edits, so
// it does not matter how a change was written.
//
// A selected shot or sentence may change everything during its own time; a
// selected sticker or text may also move. A shot may grow into its neighbour,
// as long as something of the neighbour is left.
func (p *Plan) Within(after *Plan, selected []Ref) error {
	type span struct{ from, to float64 }
	var spans []span
	picked := map[Ref]bool{}
	music, moved := false, 0
	for _, r := range selected {
		if r.Kind == "music" {
			music = true
			continue
		}
		if r.Kind == "sound" {
			if _, err := p.soundAt(r); err != nil {
				return err
			}
			picked[r] = true
			continue
		}
		picked[r] = true
		bi, err := p.beatIndex(r.Beat)
		if err != nil {
			return err
		}
		b := &p.Beats[bi]
		s := span{b.Start, b.End}
		switch ss := segsOf(b); {
		case r.Kind == "shot" && r.Index < len(ss):
			s = span{ss[r.Index].start, segEnd(b, ss, r.Index)}
		case r.Kind == "overlay" && r.Index < len(b.Overlays):
			o := b.Overlays[r.Index]
			s.from += o.At
			if o.Dur > 0 {
				s.to = math.Min(s.to, s.from+o.Dur)
			}
			moved++
		case r.Kind == "shot" || r.Kind == "overlay":
			return fmt.Errorf("no %s %d in %s", r.Kind, r.Index, r.Beat)
		}
		spans = append(spans, s)
	}
	inside := func(from, to float64) bool {
		for _, s := range spans {
			if from >= s.from-0.05 && to <= s.to+0.05 {
				return true
			}
		}
		return false
	}
	touches := func(from, to float64) bool {
		for _, s := range spans {
			if from < s.to+0.02 && to > s.from-0.02 {
				return true
			}
		}
		return false
	}

	// The rest of the video: everything but shots and overlays.
	rest := func(q *Plan) (string, error) {
		c := *q
		if music {
			c.Audio.Music, c.Audio.MusicGain = "", nil
		}
		c.Assets, c.Beats = nil, nil
		beats := []any{c}
		for _, b := range q.Beats {
			if picked[Ref{b.ID, "beat", 0}] {
				b = Beat{ID: b.ID, Text: b.Text}
			}
			b.Visual, b.Shots, b.Overlays = Visual{}, nil, nil
			b.Sounds = nil                         // compared below
			b.Start, b.End, b.Locked = 0, 0, false // the edge of a selected shot can move it
			beats = append(beats, b)
		}
		raw, err := json.Marshal(beats)
		return string(raw), err
	}
	old, err := rest(p)
	if err != nil {
		return err
	}
	now, err := rest(after)
	if err != nil {
		return err
	}
	if old != now {
		return fmt.Errorf("it changes something else than the selected item")
	}

	type shown struct {
		Item
		what   string
		chosen bool
	}
	list := func(q *Plan, kind string) []shown {
		var out []shown
		for bi := range q.Beats {
			b := &q.Beats[bi]
			add := func(i int, from, to float64, v any) {
				raw, _ := json.Marshal(v)
				out = append(out, shown{Item{Start: round3(from), End: round3(to)}, string(raw), picked[Ref{b.ID, kind, i}] || picked[Ref{b.ID, "beat", 0}]})
			}
			if kind == "shot" {
				ss := segsOf(b)
				for i, s := range ss {
					s.v.Trim = nil // moves along when a neighbour grows
					add(i, s.start, segEnd(b, ss, i), s.v)
				}
				continue
			}
			for i, o := range b.Overlays {
				from, to := b.Start+o.At, b.End
				if o.Dur > 0 {
					to = math.Min(to, from+o.Dur)
				}
				o.At, o.Dur = 0, 0
				add(i, from, to, o)
			}
		}
		return out
	}

	// Overlays: the others are all still there, at their time. What is new
	// lies on the selection, except for a selected one that was moved.
	left := list(after, "overlay")
	for _, o := range list(p, "overlay") {
		if o.chosen {
			continue
		}
		found := false
		for i, n := range left {
			if n.what == o.what && math.Abs(n.Start-o.Start) < 0.02 && math.Abs(n.End-o.End) < 0.02 {
				left, found = append(left[:i], left[i+1:]...), true
				break
			}
		}
		if !found {
			return fmt.Errorf("it changes another sticker or text, at %.1fs", o.Start)
		}
	}
	for _, n := range left {
		if inside(n.Start, n.End) {
			continue
		}
		if moved--; moved < 0 {
			return fmt.Errorf("it adds something outside the selection, at %.1fs", n.Start)
		}
	}

	// Sounds: the same for them.
	hear := func(q *Plan) (out []shown) {
		for bi := range q.Beats {
			b := &q.Beats[bi]
			for i, s := range b.Sounds {
				from := b.Start + s.At
				s.At = 0
				raw, _ := json.Marshal(s)
				out = append(out, shown{Item{Start: round3(from), End: round3(from)}, string(raw), picked[Ref{b.ID, "sound", i}] || picked[Ref{b.ID, "beat", 0}]})
			}
		}
		return out
	}
	heard := hear(after)
	free := 0
	for _, o := range hear(p) {
		if o.chosen {
			free++
			continue
		}
		at := slices.IndexFunc(heard, func(n shown) bool { return n.what == o.what && math.Abs(n.Start-o.Start) < 0.02 })
		if at < 0 {
			return fmt.Errorf("it changes another sound, at %.1fs", o.Start)
		}
		heard = slices.Delete(heard, at, at+1)
	}
	for _, n := range heard {
		if inside(n.Start, n.Start) {
			continue
		}
		if free--; free < 0 {
			return fmt.Errorf("it adds a sound outside the selection, at %.1fs", n.Start)
		}
	}

	// Shots: the others are all still there and in order.
	shots, next := list(after, "shot"), 0
	for _, o := range list(p, "shot") {
		if o.chosen {
			continue
		}
		for next < len(shots) && shots[next].what != o.what {
			if !touches(shots[next].Start, shots[next].End) {
				return fmt.Errorf("it changes another shot, at %.1fs", shots[next].Start)
			}
			next++
		}
		if next == len(shots) {
			return fmt.Errorf("it removes another shot, at %.1fs", o.Start)
		}
		n := shots[next]
		if (math.Abs(n.Start-o.Start) > 0.02 && !touches(o.Start, o.Start)) || (math.Abs(n.End-o.End) > 0.02 && !touches(o.End, o.End)) {
			return fmt.Errorf("it moves another shot, at %.1fs", o.Start)
		}
		next++
	}
	for ; next < len(shots); next++ {
		if !touches(shots[next].Start, shots[next].End) {
			return fmt.Errorf("it adds a shot outside the selection, at %.1fs", shots[next].Start)
		}
	}
	return nil
}
