package draft

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// ---- Text lands on the word it repeats --------------------------------------

var numbers = map[string]string{"zero": "0", "one": "1", "two": "2", "three": "3", "four": "4", "five": "5", "six": "6",
	"seven": "7", "eight": "8", "nine": "9", "ten": "10"}

// Words too common to say which moment a text belongs to.
var filler = map[string]bool{"a": true, "an": true, "the": true, "and": true, "or": true, "to": true, "of": true, "in": true, "on": true,
	"at": true, "it": true, "is": true, "was": true, "be": true, "for": true, "with": true, "that": true, "this": true, "they": true,
	"you": true, "your": true, "their": true, "its": true, "not": true, "no": true, "all": true, "from": true, "by": true, "as": true,
	"है": true, "हैं": true, "था": true, "थे": true, "थी": true, "का": true, "की": true, "के": true, "को": true, "में": true, "से": true,
	"ने": true, "पर": true, "और": true, "या": true, "भी": true, "ही": true, "तो": true, "यह": true, "ये": true, "वह": true, "वो": true, "कि": true}

func plainWord(s string) string {
	s = strings.ToLower(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
			return r
		}
		return -1
	}, strings.TrimSuffix(strings.TrimSuffix(s, "'s"), "’s")))
	if n := numbers[s]; n != "" {
		return n
	}
	return s
}

func plainWords(s string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '-' || r == '/' }) {
		if w := plainWord(f); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// spokenAt finds when a text on screen is said: the start of its longest run
// of words, the one nearest to near when it is said more than once. Times are
// in the same clock as the words.
func spokenAt(words []transcript.Word, text string, near float64) (float64, bool) {
	want := plainWords(text)
	best, length, dist := 0.0, 0, math.Inf(1)
	for i := range words {
		for j := range want {
			n, telling := 0, false
			for i+n < len(words) && j+n < len(want) && plainWord(words[i+n].Text) == want[j+n] {
				telling = telling || !filler[want[j+n]]
				n++
			}
			if n == 0 || !telling && n < len(want) {
				continue
			}
			if d := math.Abs(words[i].Start - near); n > length || n == length && d < dist {
				best, length, dist = words[i].Start, n, d
			}
		}
	}
	return best, length > 0
}

// heard returns the words of one beat, timed from its start.
func (d *job) heard(b plan.Beat) []transcript.Word {
	var out []transcript.Word
	for _, w := range d.words {
		if w.Start >= b.Start-0.01 && w.Start < b.End-0.01 {
			w.Start, w.End = max(0, w.Start-b.Start), w.End-b.Start
			out = append(out, w)
		}
	}
	return out
}

// onWord is when an overlay should arrive.
func (d *job) onWord(b plan.Beat, o plan.Overlay) float64 {
	if o.Type == "text" || o.Type == "sticker" || o.Type == "label" {
		if at, ok := spokenAt(d.heard(b), o.Text, o.At); ok && math.Abs(at-o.At) < 2 {
			return round(at)
		}
	}
	return d.snap(b, o.At)
}

// ---- A named company, product or person is on screen ------------------------

// name is something the narration says that must be seen when it is said.
type name struct {
	Say   string `json:"say"`
	Media string `json:"media"`
}

// names lists what the storyboard promised, and every logo it asked for.
func (d *job) names() []name {
	out := slices.Clone(d.board.Names)
	for _, n := range d.needs {
		if n.How != "logo" {
			continue
		}
		if !slices.ContainsFunc(out, func(x name) bool { return slices.Equal(plainWords(x.Say), plainWords(n.Query)) }) {
			out = append(out, name{n.Query, n.Key})
		}
	}
	return out
}

func mentions(text, say string) bool {
	hay, want := plainWords(text), plainWords(say)
	for i := 0; len(want) > 0 && i+len(want) <= len(hay); i++ {
		if slices.Equal(hay[i:i+len(want)], want) {
			return true
		}
	}
	return false
}

// restSeen is how long a name counts as just seen.
const restSeen = 6.0

// showNames puts the picture of every named thing on screen when it is said,
// wherever the storyboard forgot, and reports what has no picture at all.
func (d *job) showNames() []string {
	byKey := map[string]*need{}
	for _, n := range d.needs {
		byKey[n.Key] = n
	}
	var missing []string
	if d.unfound == nil {
		d.unfound = map[string]int{}
	}
	for _, nm := range d.names() {
		want := plainWords(nm.Say)
		counted := false
		if len(want) == 0 {
			continue
		}
		shows := func(asset string) bool {
			n := d.byAsset(asset)
			return n != nil && (n.Key == strings.TrimPrefix(nm.Media, "@") || mentions(n.Show+" "+n.Query, nm.Say))
		}
		seen := math.Inf(-1)
		for i := range d.pl.Beats {
			b := &d.pl.Beats[i]
			ws := d.heard(*b)
			for k := 0; k+len(want) <= len(ws); k++ {
				same := true
				for j, w := range want {
					same = same && plainWord(ws[k+j].Text) == w
				}
				if !same {
					continue
				}
				at := ws[k].Start
				if d.onScreen(*b, at, shows) {
					seen = b.Start + at
					continue
				}
				if b.Start+at-seen < restSeen {
					continue
				}
				n := byKey[strings.TrimPrefix(nm.Media, "@")]
				if n != nil && n.Lost && !counted {
					counted = true
					if d.unfound[nm.Say]++; d.unfound[nm.Say] == 2 {
						d.logf("nobody has a picture of %q: it is only named", nm.Say)
					}
				}
				if d.unfound[nm.Say] > 1 { // asked for in other words already: asking again finds nothing either
					break
				}
				if n == nil || n.Asset == "" {
					missing = append(missing, fmt.Sprintf("%s: %q is named at %.2f but never shown: add its real logo or photo there", b.ID, nm.Say, at))
					seen = b.Start + at
					continue
				}
				end := b.End - b.Start
				for _, s := range b.Shots {
					if s.At > at+0.05 {
						end = min(end, s.At)
					}
				}
				if end-at < 0.6 { // too short to be seen: stay over the next cut
					end = min(b.End-b.Start, at+1)
				}
				if end-at < 0.35 {
					continue
				}
				b.Overlays = append(b.Overlays, plan.Overlay{Type: "image", Asset: n.Asset, X: 80, Y: 24, Scale: 18, At: round(at), Dur: round(end - at), Enter: "pop"})
				seen = b.Start + at
			}
		}
	}
	return missing
}

// onScreen reports whether a picture that fits shows within a moment of at.
func (d *job) onScreen(b plan.Beat, at float64, fits func(asset string) bool) bool {
	vs := b.Visuals()
	for i, s := range vs {
		end := b.End - b.Start
		if i+1 < len(vs) {
			end = vs[i+1].At
		}
		if s.At <= at+0.8 && end > at+0.2 && (fits(s.Visual.Asset) || fits(s.Visual.Vs)) {
			return true
		}
	}
	for _, o := range b.Overlays {
		if o.At <= at+0.8 && (o.Dur == 0 || o.At+o.Dur > at+0.2) && fits(o.Asset) {
			return true
		}
	}
	return false
}

// ---- Nothing covers anything ------------------------------------------------

type rect struct{ x, y, w, h float64 }

func (a rect) shared(b rect) float64 {
	w := min(a.x+a.w, b.x+b.w) - max(a.x, b.x)
	h := min(a.y+a.h, b.y+b.h) - max(a.y, b.y)
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h
}

type item struct {
	rect
	kind string // text | card | picture
}

// allowed is how much of the smaller of two things may be covered.
func allowed(a, b string) float64 {
	if a == "picture" && b == "picture" {
		return 0.3 // a collage may overlap a little
	}
	if a == "picture" || b == "picture" {
		return 0.08
	}
	return 0.01
}

// Everything stays inside this part of the frame.
const edge = 3.0

// clash scores how badly a sits where it is; 0 is fine.
func clash(a item, others []item) float64 {
	sum := 0.0
	for _, b := range others {
		over := a.shared(b.rect) / max(1, min(a.w*a.h, b.w*b.h))
		if limit := allowed(a.kind, b.kind); over > limit {
			sum += over - limit + 0.05
		}
	}
	inside := a.shared(rect{edge, edge, 100 - 2*edge, 100 - 2*edge}) / max(1, a.w*a.h)
	if inside < 0.99 {
		sum += 1 - inside + 0.05
	}
	return sum
}

// settle finds a free place for a near where it is, shrinking it if there is
// none. Without any free place it takes the least bad one for a smaller a and
// returns ok=false.
func settle(a item, others []item) (item, float64, bool) {
	least, worst, leastK := a, clash(a, others), 1.0
	for _, k := range []float64{1, 0.85, 0.7, 0.55} {
		w, h := a.w*k, a.h*k
		cx, cy := a.x+a.w/2, a.y+a.h/2
		best, far := item{}, math.Inf(1)
		try := func(x, y float64) {
			c := item{rect{x - w/2, y - h/2, w, h}, a.kind}
			d, bad := math.Hypot(x-cx, (y-cy)*0.6), clash(c, others)
			if bad == 0 && d < far {
				best, far = c, d
			} else if k >= 0.7 && bad < worst {
				least, worst, leastK = c, bad, k
			}
		}
		try(cx, cy)
		for y := edge + h/2; y <= 100-edge-h/2; y += 2 {
			for x := edge + w/2; x <= 100-edge-w/2; x += 2 {
				try(x, y)
			}
		}
		if !math.IsInf(far, 1) {
			return best, k, true
		}
	}
	return least, leastK, false
}

// stand finds the place for a character that covers the least of what others
// is made of: where it is, on the other side, or smaller. It always stands on
// the lower edge when it has to move.
func stand(a rect, others []item) (rect, bool, bool) {
	covers := func(r rect) float64 {
		most := 0.0
		for _, o := range others {
			most = max(most, r.shared(o.rect)/max(1, min(r.w*r.h, o.w*o.h)))
		}
		return most
	}
	best, least := a, covers(a)
	if least <= 0.12 {
		return a, false, true
	}
	for _, k := range []float64{1, 0.8, 0.62} {
		w, h := a.w*k, a.h*k
		for _, x := range []float64{a.x + a.w/2, 100 - a.x - a.w/2, 100 - w/2 - 2, w/2 + 2} {
			r := rect{x - w/2, 101.5 - h, w, h}
			if c := covers(r); c < least-0.02 {
				best, least = r, c
			}
		}
		if least <= 0.12 {
			break
		}
	}
	return best, best != a, least <= 0.45
}

// outsideOf leaves out the empty diagram box that r was put into on purpose.
func outsideOf(r rect, v plan.Visual, fixed []item) []item {
	if v.Type != "diagram" {
		return fixed
	}
	for _, it := range v.Items {
		w, h := orElse(it.W, 18), orElse(it.H, 16) // as the renderer draws it
		if it.Kind != "box" && it.Kind != "" {
			continue
		}
		box := rect{it.X - w/2, it.Y - h/2, w, h}
		const slack = 1.0
		if r.x < box.x-slack || r.y < box.y-slack || r.x+r.w > box.x+box.w+slack || r.y+r.h > box.y+box.h+slack {
			continue
		}
		var rest []item
		for _, f := range fixed {
			// The drawn box may be measured with its label.
			if box.shared(f.rect) < 0.8*box.w*box.h {
				rest = append(rest, f)
			}
		}
		return rest
	}
	return fixed
}

// arrange measures every shot as drawn and moves whatever covers something
// else. Stickers that fit nowhere go: they are only decoration.
func (d *job) arrange(ctx context.Context) error {
	type look struct {
		beat   int
		at, to float64
		v      plan.Visual
	}
	var looks []look
	var ts []float64
	for i, b := range d.pl.Beats {
		vs := b.Visuals()
		for j, s := range vs {
			end := b.End - b.Start
			if j+1 < len(vs) {
				end = vs[j+1].At
			}
			looks = append(looks, look{i, s.At, end, s.Visual})
			ts = append(ts, b.Start+max(s.At, end-0.05))
		}
	}
	d.lib.Resolve(d.pl)
	all, err := pipeline.Boxes(ctx, d.pr, d.pl, ts)
	if err != nil {
		return fmt.Errorf("measure the draft: %w", err)
	}
	moved, gone := 0, map[int][]int{}
	settled := map[[2]int]bool{} // an overlay over a cut keeps its first place
	for i, l := range looks {
		b := &d.pl.Beats[l.beat]
		var fixed []item
		var movers []pipeline.Box
		for _, x := range all[i] {
			key := [2]int{l.beat, x.Overlay}
			if x.Beat != b.ID {
				continue
			}
			if x.Overlay < 0 || b.Overlays[x.Overlay].Type == "nametag" || settled[key] {
				fixed = append(fixed, item{rect{x.X, x.Y, x.W, x.H}, x.Kind})
			} else {
				movers = append(movers, x)
			}
		}
		if n := d.byAsset(l.v.Asset); n != nil { // words that are part of a meme
			words := n.Words
			if words == "" && n.How == "meme" {
				words = "bottom" // where memes have them, unless someone looked
			}
			switch words {
			case "bottom":
				fixed = append(fixed, item{rect{8, 64, 84, 32}, "text"})
			case "top":
				fixed = append(fixed, item{rect{8, 4, 84, 28}, "text"})
			}
		}
		// The character stands where it fits best, and the rest goes around it.
		for k, m := range slices.Backward(movers) {
			if m.Kind != "figure" {
				continue
			}
			movers = slices.Delete(movers, k, k+1)
			settled[[2]int{l.beat, m.Overlay}] = true
			at, change, ok := stand(rect{m.X, m.Y, m.W, m.H}, fixed)
			if !ok {
				gone[l.beat] = append(gone[l.beat], m.Overlay)
				continue
			}
			if change {
				o := &b.Overlays[m.Overlay]
				if side := at.x + at.w/2; (side < 50) != (m.X+m.W/2 < 50) {
					o.Flip = !o.Flip
				}
				o.X, o.Y, o.Scale = round(at.x+at.w/2), 0, round(at.w)
				moved++
			}
			fixed = append(fixed, item{at, "picture"})
		}
		// Pictures first, big before small: words find a gap more easily.
		slices.SortStableFunc(movers, func(a, b pipeline.Box) int {
			if (a.Kind == "picture") != (b.Kind == "picture") {
				if a.Kind == "picture" {
					return -1
				}
				return 1
			}
			return int(b.W*b.H - a.W*a.H)
		})
		for _, m := range movers {
			o := &b.Overlays[m.Overlay]
			was := item{rect{m.X, m.Y, m.W, m.H}, m.Kind}
			settled[[2]int{l.beat, m.Overlay}] = true
			if clash(was, outsideOf(was.rect, l.v, fixed)) == 0 { // free, or inside an empty box of a diagram
				fixed = append(fixed, was)
				continue
			}
			now, k, ok := settle(was, fixed)
			if !ok && (o.Type == "sticker" || o.Type == "emoji" || o.Type == "label") {
				gone[l.beat] = append(gone[l.beat], m.Overlay)
				continue
			}
			o.X, o.Y = round(now.x+now.w/2), round(now.y+now.h/2)
			if k < 1 {
				switch {
				case o.Type == "image":
					o.Scale = round(orElse(o.Scale, 30) * k)
				case o.Type == "text":
					o.Size = round(orElse(o.Size, 90) * k)
				default:
					o.Scale = round(orElse(o.Scale, 100) * k)
				}
			}
			moved++
			fixed = append(fixed, now)
		}
	}
	for i, list := range gone {
		b := &d.pl.Beats[i]
		slices.Sort(list)
		for _, k := range slices.Backward(list) {
			b.Overlays = slices.Delete(b.Overlays, k, k+1)
		}
	}
	for i := range d.pl.Beats {
		for k := range d.pl.Beats[i].Overlays {
			if o := &d.pl.Beats[i].Overlays[k]; o.Type == "text" && o.Outline == "" && o.Fill == "" && dark(o.Color) {
				o.Outline = "#ffffff" // it may lie on the dark stage now
			}
		}
	}
	d.logf("arranged: moved %d things that covered something, dropped stickers in %d sentences", moved, len(gone))
	return nil
}

// dark reports whether letters of this colour vanish on a dark background.
func dark(colour string) bool {
	h := strings.TrimPrefix(colour, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil || len(h) != 6 {
		return colour == "black"
	}
	return 0.3*float64(v>>16)+0.59*float64(v>>8&255)+0.11*float64(v&255) < 80
}

func orElse(v, def float64) float64 {
	if v == 0 {
		return def
	}
	return v
}
