package plan

import "math"

// Spot is a moment in a recording when the pointer did something: At seconds
// into the clip, at X and Y in % of the picture. Until is when it was done,
// for example after the last typed letter.
type Spot struct {
	At    float64 `json:"at"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Click bool    `json:"click,omitempty"`
	Until float64 `json:"until,omitempty"`
}

// CameraPoint is where the camera has arrived At seconds into the shot: X and
// Y in % of the frame, Closer times as big (1 is the whole frame). It moves
// there softly; Dur is how long that takes, 0 for the usual time.
type CameraPoint struct {
	At     float64 `json:"at"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Closer float64 `json:"closer"`
	Dur    float64 `json:"dur,omitempty"`
}

const (
	spotCloser = 1.8 // how close the camera goes to a click
	spotNear   = 14  // % of the frame: this close to the last click it stays put
	spotRest   = 1.2 // seconds it stays after a click
	spotApart  = 3.8 // seconds between two clicks after which it goes back out
	spotOut    = 1.0 // seconds the way out takes
)

// Follows reports whether the camera follows the clicks of the recording.
// That is so by itself, until another camera or a close-up is chosen.
func (v Visual) Follows(a Asset) bool {
	if len(v.Camera) > 0 || len(a.Spots) == 0 || v.FocusX != nil || v.FocusY != nil || v.Closer > 1 {
		return false
	}
	return v.Zoom == "clicks" || v.Zoom == "" && (v.Type == "clip" || v.Type == "screen" || v.Type == "footage")
}

// CameraFor is the way of the camera through a shot of dur seconds: the
// points that were set, or a way from click to click.
func (v Visual) CameraFor(a Asset, dur float64) []CameraPoint {
	if !v.Follows(a) {
		return v.Camera
	}
	from := 0.0
	if len(v.Trim) > 0 {
		from = v.Trim[0]
	}
	var out []CameraPoint
	in := false      // it is close
	last := Spot{}   // where it is
	away := func() { // back to the whole frame
		at := last.Until + spotRest + spotOut
		out = append(out, CameraPoint{At: cents(at), X: 50, Y: 50, Closer: 1, Dur: spotOut})
		in = false
	}
	for _, s := range a.Spots {
		s.At, s.Until = s.At-from, max(s.At, s.Until)-from
		if s.Until < 0 || s.At > dur-0.3 {
			continue
		}
		if in && s.At-last.Until > spotApart {
			away()
		}
		if in && math.Abs(s.X-last.X) < spotNear && math.Abs(s.Y-last.Y) < spotNear {
			last.Until = s.Until
			continue
		}
		p := CameraPoint{At: cents(s.At + 0.2), X: cents(s.X), Y: cents(s.Y), Closer: spotCloser}
		if !in && p.At < 0.6 { // no time to get there: the shot starts close
			p.At = 0
		}
		out = append(out, p)
		in, last = true, s
	}
	if in && dur-last.Until > spotRest+spotOut+0.2 {
		away()
	}
	return out
}

func cents(f float64) float64 { return math.Round(f*100) / 100 }

// ClickAt is a click of a recording as it is seen in the video, At seconds
// into the beat.
type ClickAt struct {
	Beat string
	At   float64
}

// Clicks are all clicks that are seen in the video.
func (p *Plan) Clicks() (out []ClickAt) {
	for _, b := range p.Beats {
		shots := b.Visuals()
		for i, sh := range shots {
			end := b.End - b.Start
			if i+1 < len(shots) {
				end = shots[i+1].At
			}
			from := 0.0
			if len(sh.Visual.Trim) > 0 {
				from = sh.Visual.Trim[0]
			}
			for _, s := range p.Assets[sh.Visual.Asset].Spots {
				if at := sh.At + s.At - from; s.Click && at >= sh.At && at < end {
					out = append(out, ClickAt{b.ID, at})
				}
			}
		}
	}
	return out
}
