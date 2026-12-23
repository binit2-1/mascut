package plan

// Stretch makes the part of the video from..to longer by grown seconds (or
// shorter). What lies in it is spread over its new length; what comes after
// moves along.
func (p *Plan) Stretch(from, to, grown float64) {
	at := func(t float64) float64 {
		switch {
		case t <= from || to <= from:
			return t
		case t >= to:
			return t + grown
		}
		return from + (t-from)*(to-from+grown)/(to-from)
	}
	for i := range p.Beats {
		b := &p.Beats[i]
		start := b.Start
		begin := round3(at(start))
		rel := func(t float64) float64 { return max(0, round3(at(start+t)-begin)) }
		for j := range b.Shots {
			b.Shots[j].At = rel(b.Shots[j].At)
		}
		for j := range b.Overlays {
			o := &b.Overlays[j]
			end := rel(o.At + o.Dur)
			o.At = rel(o.At)
			if o.Dur > 0 {
				o.Dur = round3(max(MinShot, end-o.At))
			}
		}
		for j := range b.Sounds {
			b.Sounds[j].At = rel(b.Sounds[j].At)
		}
		for j := range b.Sfx {
			b.Sfx[j].At = rel(b.Sfx[j].At)
		}
		b.Start, b.End = begin, round3(at(b.End))
	}
	for i := range p.Markers {
		p.Markers[i].T = round3(at(p.Markers[i].T))
	}
}
