package plan

import "sort"

// Knot says that what was at From in the old recording is at To in the new one.
type Knot struct{ From, To float64 }

// Retime moves everything on the timeline from one recording to another.
// Between two knots time runs evenly, so a picture that came on a word still
// comes on that word. Pictures and faces that lasted until the end of their
// sentence still do. knots must be in order.
func (p *Plan) Retime(knots []Knot) {
	if len(knots) == 0 {
		return
	}
	at := func(t float64) float64 {
		i := sort.Search(len(knots), func(i int) bool { return knots[i].From > t })
		if i == 0 {
			first := knots[0]
			if first.From <= 0 {
				return max(0, first.To)
			}
			return first.To * max(0, t) / first.From
		}
		a := knots[i-1]
		if i == len(knots) {
			return a.To + t - a.From
		}
		b := knots[i]
		return a.To + (t-a.From)*(b.To-a.To)/(b.From-a.From)
	}
	const edge = 0.03
	starts := make([]float64, len(p.Beats)+1)
	for i, b := range p.Beats {
		starts[i], starts[i+1] = at(b.Start), at(b.End)
	}
	for i := range p.Beats {
		b := &p.Beats[i]
		was, length := b.Start, b.End-b.Start
		b.Start, b.End = round3(starts[i]), round3(starts[i+1])
		rel := func(t float64) float64 {
			if t <= edge {
				return max(0, t)
			}
			if t >= length-edge {
				return max(0, round3(b.End-b.Start))
			}
			return min(max(0, round3(at(was+t)-b.Start)), max(0, round3(b.End-b.Start)))
		}
		for j := range b.Shots {
			b.Shots[j].At = rel(b.Shots[j].At)
		}
		for j := range b.Overlays {
			o := &b.Overlays[j]
			end := rel(o.At + o.Dur)
			o.At = rel(o.At)
			if o.Dur > 0 {
				o.Dur = round3(max(0.04, end-o.At))
			}
		}
		for j := range b.Sounds {
			b.Sounds[j].At = rel(b.Sounds[j].At)
		}
		for j := range b.Sfx {
			b.Sfx[j].At = rel(b.Sfx[j].At)
		}
	}
	for i := range p.Markers {
		p.Markers[i].T = round3(at(p.Markers[i].T))
	}
}
