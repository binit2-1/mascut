package plan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Hand edits from the editor's timeline, inspector and preview. They work in
// absolute time (seconds from the start of the video) and keep the plan's
// shape: inside a beat, shots fill it end to end (shot 0 is the beat's main
// visual and starts with the beat); overlays and sound effects are placed in
// the beat that holds their start.

// Ref names one item: a shot, overlay or sound in a beat, or the beat itself.
type Ref struct {
	Beat  string `json:"beat"`
	Kind  string `json:"kind"` // shot | overlay | sound | beat
	Index int    `json:"index"`
}

// Edit is one hand edit. Op picks which fields matter:
//
//	move     Ref, Start               move an item so it starts at Start
//	trim     Ref, Start, End          change an item's start and/or end
//	split    T                        cut the shot under T in two
//	delete   Ref
//	insert   Start, End, Visual | Overlay | Sound
//	set      Ref, Field, Value        set one JSON field (null removes it);
//	                                  with no Field, Value is an object of fields
//	edge     Ref (beat), Start        move the boundary at the beat's start; locks both beats
//	background Value                 the video's background (null: the built-in stage)
//	mark     T, Value (note)          add a marker (Ref kind "marker": change that one)
//	unmark   Ref (kind marker, Index) remove a marker
type Edit struct {
	Op      string          `json:"op"`
	Ref     Ref             `json:"ref"`
	Start   float64         `json:"start"`
	End     float64         `json:"end"`
	T       float64         `json:"t"`
	Visual  *Visual         `json:"visual,omitempty"`
	Overlay *Overlay        `json:"overlay,omitempty"`
	Sound   *Sound          `json:"sound,omitempty"`
	Word    string          `json:"word,omitempty"` // for a sound: right after these spoken words, instead of Start
	Field   string          `json:"field,omitempty"`
	Value   json.RawMessage `json:"value,omitempty"`
}

// mark adds a marker at T (or, with Ref.Kind "marker", changes that one's
// time and note). Markers stay sorted by time.
func (p *Plan) mark(e Edit) (Ref, error) {
	if e.T < 0 || (p.Duration() > 0 && e.T > p.Duration()) {
		return Ref{}, fmt.Errorf("marker time %.2fs is outside the video", e.T)
	}
	var note string
	if len(e.Value) > 0 {
		if err := json.Unmarshal(e.Value, &note); err != nil {
			return Ref{}, fmt.Errorf("a marker note is text")
		}
	}
	m := Marker{T: round3(e.T), Note: note}
	if e.Ref.Kind == "marker" {
		if e.Ref.Index < 0 || e.Ref.Index >= len(p.Markers) {
			return Ref{}, fmt.Errorf("no marker %d", e.Ref.Index)
		}
		p.Markers = append(p.Markers[:e.Ref.Index], p.Markers[e.Ref.Index+1:]...)
	}
	p.Markers = append(p.Markers, m)
	sort.SliceStable(p.Markers, func(i, j int) bool { return p.Markers[i].T < p.Markers[j].T })
	for i := range p.Markers {
		if p.Markers[i] == m {
			return Ref{Kind: "marker", Index: i}, nil
		}
	}
	return Ref{}, nil
}

// ApplyAll performs edits in order and stops at the first error; the caller
// saves only when all succeeded, so a batch is all or nothing.
func (p *Plan) ApplyAll(edits []Edit) ([]Ref, error) {
	refs := make([]Ref, 0, len(edits))
	for i, e := range edits {
		r, err := p.Apply(e)
		if err != nil {
			if len(edits) > 1 {
				return refs, fmt.Errorf("edit %d (%s): %w", i+1, e.Op, err)
			}
			return refs, err
		}
		refs = append(refs, r)
	}
	return refs, nil
}

// String is the ref as agents and the CLI write it: b03:overlay:1.
func (r Ref) String() string {
	if r.Kind == "beat" || r.Kind == "" {
		return r.Beat
	}
	return fmt.Sprintf("%s:%s:%d", r.Beat, r.Kind, r.Index)
}

// ParseRef reads "b03", "b03:shot:2", "b03:overlay:0" or "b03:sound:0".
func ParseRef(s string) (Ref, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	switch len(parts) {
	case 1:
		if parts[0] == "" {
			return Ref{}, fmt.Errorf("empty ref")
		}
		return Ref{Beat: parts[0], Kind: "beat"}, nil
	case 3:
		switch parts[1] {
		case "shot", "overlay", "sound":
		default:
			return Ref{}, fmt.Errorf("ref %q: kind must be shot, overlay or sound", s)
		}
		i, err := strconv.Atoi(parts[2])
		if err != nil || i < 0 {
			return Ref{}, fmt.Errorf("ref %q: index must be a number from 0", s)
		}
		return Ref{Beat: parts[0], Kind: parts[1], Index: i}, nil
	}
	return Ref{}, fmt.Errorf("ref %q: write beat, or beat:kind:index (e.g. b03:overlay:0)", s)
}

// Item is one block on the timeline in absolute seconds.
type Item struct {
	Ref   string  `json:"ref"`
	Kind  string  `json:"kind"`
	Type  string  `json:"type"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Label string  `json:"label"`
	Asset string  `json:"asset,omitempty"`
}

// Items lists every shot, overlay and sound in time order per kind,
// the same blocks the editor's timeline shows.
func (p *Plan) Items() []Item {
	var out []Item
	for bi := range p.Beats {
		b := &p.Beats[bi]
		segs := segsOf(b)
		for i, sg := range segs {
			end := b.End
			if i+1 < len(segs) {
				end = segs[i+1].start
			}
			out = append(out, Item{Ref: Ref{b.ID, "shot", i}.String(), Kind: "shot", Type: sg.v.Type,
				Start: round3(sg.start), End: round3(end), Label: visualLabel(sg.v), Asset: sg.v.Asset})
		}
		for i, o := range b.Overlays {
			start := b.Start + o.At
			end := b.End
			if o.Dur > 0 && start+o.Dur < end {
				end = start + o.Dur
			}
			out = append(out, Item{Ref: Ref{b.ID, "overlay", i}.String(), Kind: "overlay", Type: o.Type,
				Start: round3(start), End: round3(end), Label: o.Text, Asset: o.Asset})
		}
		for i, s := range b.Sounds {
			start, label := b.Start+s.At, s.Asset
			if label == "" {
				label = "music pauses"
			}
			out = append(out, Item{Ref: Ref{b.ID, "sound", i}.String(), Kind: "sound", Type: "sound",
				Start: round3(start), End: round3(start + p.SoundLen(s)), Label: label, Asset: s.Asset})
		}
	}
	return out
}

func visualLabel(v Visual) string {
	for _, s := range []string{v.Text, v.Title, v.Emoji, v.Asset} {
		if s != "" {
			return s
		}
	}
	if v.Code != "" {
		return strings.SplitN(v.Code, "\n", 2)[0]
	}
	return v.Type
}

// MinShot is the shortest shot or beat an edit leaves behind.
const MinShot = 0.2

// Apply performs e on p and returns where the edited item is now (for the
// selection to follow it).
func (p *Plan) Apply(e Edit) (Ref, error) {
	if e.Ref.Index < 0 {
		return Ref{}, fmt.Errorf("an edit reference cannot have a negative index")
	}
	switch e.Op {
	case "move":
		return p.move(e.Ref, e.Start)
	case "trim":
		return p.trim(e.Ref, e.Start, e.End)
	case "split":
		return p.split(e.T)
	case "delete":
		return Ref{}, p.remove(e.Ref)
	case "insert":
		return p.insert(e)
	case "caption-font":
		var font string
		if err := json.Unmarshal(e.Value, &font); err != nil {
			return Ref{}, err
		}
		p.Captions.Typeface = font
		return Ref{}, nil
	case "background":
		return Ref{}, p.setBackground(e.Value)
	case "mix":
		return Ref{}, p.mix(e)
	case "set":
		return e.Ref, p.set(e.Ref, e.Field, e.Value)
	case "edge":
		return e.Ref, p.edge(e.Ref.Beat, e.Start)
	case "mark":
		return p.mark(e)
	case "unmark":
		if e.Ref.Index < 0 || e.Ref.Index >= len(p.Markers) {
			return Ref{}, fmt.Errorf("no marker %d", e.Ref.Index)
		}
		p.Markers = append(p.Markers[:e.Ref.Index], p.Markers[e.Ref.Index+1:]...)
		return Ref{}, nil
	}
	return Ref{}, fmt.Errorf("unknown edit %q", e.Op)
}

// ---- lookups ---------------------------------------------------------------

func (p *Plan) mix(e Edit) error {
	var gain **float64
	switch e.Field {
	case "music":
		var id string
		if err := json.Unmarshal(e.Value, &id); err != nil {
			return err
		}
		if id != "" && p.Assets[id].Kind != "audio" {
			return fmt.Errorf("choose an audio asset for the music track")
		}
		p.Audio.Music = id
		return nil
	case "narrationGain":
		gain = &p.Audio.NarrationGain
	case "musicGain":
		gain = &p.Audio.MusicGain
	default:
		return fmt.Errorf("unknown audio control %q", e.Field)
	}
	var value *float64
	if err := json.Unmarshal(e.Value, &value); err != nil {
		return err
	}
	if value != nil && (*value < 0 || *value > 1) {
		return fmt.Errorf("gain must be between 0 and 1")
	}
	*gain = value
	return nil
}

func (p *Plan) beatIndex(id string) (int, error) {
	for i := range p.Beats {
		if p.Beats[i].ID == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("no beat %q", id)
}

// beatAt is the beat that holds time t (the last one for t past the end).
func (p *Plan) beatAt(t float64) (int, error) {
	if len(p.Beats) == 0 {
		return -1, fmt.Errorf("the plan has no beats")
	}
	for i, b := range p.Beats {
		if t < b.End-1e-9 {
			return i, nil
		}
	}
	return len(p.Beats) - 1, nil
}

// seg is a shot in absolute time; its end is the next seg's start.
type seg struct {
	start float64
	v     Visual
}

func segsOf(b *Beat) []seg {
	out := []seg{{b.Start, b.Visual}}
	for _, s := range b.Shots {
		out = append(out, seg{b.Start + s.At, s.Visual})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].start < out[j].start })
	return out
}

// setSegs writes segments back, dropping any shorter than a frame.
func setSegs(b *Beat, ss []seg) {
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].start < ss[j].start })
	var keep []seg
	for i, s := range ss {
		end := b.End
		if i+1 < len(ss) {
			end = ss[i+1].start
		}
		if end-s.start > 0.02 || (len(keep) == 0 && i == len(ss)-1) {
			keep = append(keep, s)
		}
	}
	keep[0].start = b.Start
	b.Visual = keep[0].v
	b.Shots = nil
	for _, s := range keep[1:] {
		b.Shots = append(b.Shots, Shot{At: round3(s.start - b.Start), Visual: s.v})
	}
}

func segEnd(b *Beat, ss []seg, i int) float64 {
	if i+1 < len(ss) {
		return ss[i+1].start
	}
	return b.End
}

// shifted returns v starting dt seconds later into its media (for the second
// half of a cut video).
func shifted(v Visual, dt float64) Visual {
	switch v.Type {
	case "clip", "footage", "screen":
	default:
		return v
	}
	from := 0.0
	if len(v.Trim) > 0 {
		from = v.Trim[0]
	}
	nf := math.Max(0, round3(from+dt)) // extended earlier than its start: play from the top
	if nf == 0 && len(v.Trim) < 2 {
		v.Trim = nil
		return v
	}
	t := []float64{nf}
	if len(v.Trim) == 2 {
		t = append(t, v.Trim[1])
	}
	v.Trim = t
	return v
}

// overwrite places v on [t, t+l) inside beat b, cutting what was there.
func overwrite(b *Beat, t, l float64, v Visual) int {
	t = math.Max(b.Start, t)
	end := math.Min(b.End, t+l)
	ss := segsOf(b)
	var out []seg
	for i, s := range ss {
		e := segEnd(b, ss, i)
		if s.start < t {
			out = append(out, s)
		}
		if e > end && s.start < e {
			if s.start < end {
				out = append(out, seg{end, shifted(s.v, end-s.start)})
			} else {
				out = append(out, s)
			}
		}
	}
	out = append(out, seg{t, v})
	setSegs(b, out)
	for i, s := range segsOf(b) {
		if math.Abs(s.start-t) < 1e-6 {
			return i
		}
	}
	return 0
}

// ---- operations ------------------------------------------------------------

func (p *Plan) move(r Ref, start float64) (Ref, error) {
	bi, err := p.beatIndex(r.Beat)
	if err != nil {
		return r, err
	}
	b := &p.Beats[bi]
	start = math.Max(0, start)
	switch r.Kind {
	case "shot":
		ss := segsOf(b)
		if r.Index < 0 || r.Index >= len(ss) {
			return r, fmt.Errorf("no shot %d in %s", r.Index, r.Beat)
		}
		if len(ss) == 1 {
			return r, fmt.Errorf("%s has only this shot; change its type, or move the beat's edge instead", b.ID)
		}
		l := segEnd(b, ss, r.Index) - ss[r.Index].start
		v := ss[r.Index].v
		if err := p.remove(r); err != nil {
			return r, err
		}
		ti, _ := p.beatAt(start)
		return Ref{p.Beats[ti].ID, "shot", overwrite(&p.Beats[ti], start, l, v)}, nil
	case "overlay":
		if r.Index < 0 || r.Index >= len(b.Overlays) {
			return r, fmt.Errorf("no overlay %d in %s", r.Index, b.ID)
		}
		o := b.Overlays[r.Index]
		b.Overlays = append(b.Overlays[:r.Index], b.Overlays[r.Index+1:]...)
		ti, _ := p.beatAt(start)
		return p.putOverlay(ti, start, o), nil
	case "sound":
		if _, err := p.soundAt(r); err != nil {
			return r, err
		}
		s := b.Sounds[r.Index]
		b.Sounds = append(b.Sounds[:r.Index], b.Sounds[r.Index+1:]...)
		ti, _ := p.beatAt(start)
		return p.putSound(ti, start, s), nil
	}
	return r, fmt.Errorf("can't move a %s", r.Kind)
}

func (p *Plan) putOverlay(bi int, start float64, o Overlay) Ref {
	b := &p.Beats[bi]
	start = clamp(start, b.Start, b.End-MinShot)
	if o.Dur > 0 {
		o.Dur = round3(math.Min(o.Dur, b.End-start))
	}
	o.At = round3(start - b.Start)
	b.Overlays = append(b.Overlays, o)
	sort.SliceStable(b.Overlays, func(i, j int) bool { return b.Overlays[i].At < b.Overlays[j].At })
	for i := range b.Overlays {
		if b.Overlays[i] == o {
			return Ref{b.ID, "overlay", i}
		}
	}
	return Ref{b.ID, "overlay", 0}
}

func (p *Plan) trim(r Ref, start, end float64) (Ref, error) {
	bi, err := p.beatIndex(r.Beat)
	if err != nil {
		return r, err
	}
	b := &p.Beats[bi]
	switch r.Kind {
	case "shot":
		ss := segsOf(b)
		if r.Index < 0 || r.Index >= len(ss) {
			return r, fmt.Errorf("no shot %d in %s", r.Index, b.ID)
		}
		s, e := ss[r.Index].start, segEnd(b, ss, r.Index)
		if math.Abs(start-s) > 1e-6 {
			if r.Index == 0 {
				// The first shot starts with its beat: trimming it moves the beat edge.
				if err := p.edge(b.ID, start); err != nil {
					return r, err
				}
				b = &p.Beats[bi]
				ss = segsOf(b)
			} else {
				lo := ss[r.Index-1].start + MinShot
				ns := clamp(start, lo, e-MinShot)
				ss[r.Index].v = shifted(ss[r.Index].v, ns-s)
				ss[r.Index].start = ns
				setSegs(b, ss)
				ss = segsOf(b)
			}
		}
		if math.Abs(end-e) > 1e-6 {
			if r.Index == len(ss)-1 {
				if bi+1 >= len(p.Beats) {
					return r, fmt.Errorf("the last shot ends with the narration")
				}
				if err := p.edge(p.Beats[bi+1].ID, end); err != nil {
					return r, err
				}
			} else {
				hi := segEnd(b, ss, r.Index+1) - MinShot
				ne := clamp(end, ss[r.Index].start+MinShot, hi)
				ss[r.Index+1].v = shifted(ss[r.Index+1].v, ne-ss[r.Index+1].start)
				ss[r.Index+1].start = ne
				setSegs(b, ss)
			}
		}
		return r, nil
	case "overlay":
		if r.Index < 0 || r.Index >= len(b.Overlays) {
			return r, fmt.Errorf("no overlay %d in %s", r.Index, b.ID)
		}
		o := &b.Overlays[r.Index]
		s := clamp(start, b.Start, b.End-MinShot)
		e := clamp(end, s+MinShot, b.End)
		o.At = round3(s - b.Start)
		o.Dur = 0
		if e < b.End-1e-6 {
			o.Dur = round3(e - s)
		}
		return r, nil
	case "sound":
		return p.trimSound(r, start, end)
	}
	return r, fmt.Errorf("can't trim a %s", r.Kind)
}

func (p *Plan) split(t float64) (Ref, error) {
	bi, err := p.beatAt(t)
	if err != nil {
		return Ref{}, err
	}
	b := &p.Beats[bi]
	ss := segsOf(b)
	for i, s := range ss {
		e := segEnd(b, ss, i)
		if t > s.start+MinShot/2 && t < e-MinShot/2 {
			ss = append(ss, seg{t, shifted(s.v, t-s.start)})
			setSegs(b, ss)
			return Ref{b.ID, "shot", i + 1}, nil
		}
	}
	return Ref{}, fmt.Errorf("nothing to split at %.2fs (too close to a cut)", t)
}

func (p *Plan) remove(r Ref) error {
	bi, err := p.beatIndex(r.Beat)
	if err != nil {
		return err
	}
	b := &p.Beats[bi]
	switch r.Kind {
	case "shot":
		ss := segsOf(b)
		if r.Index < 0 || r.Index >= len(ss) {
			return fmt.Errorf("no shot %d in %s", r.Index, b.ID)
		}
		if len(ss) == 1 {
			return fmt.Errorf("%s needs at least one shot; change its type instead", b.ID)
		}
		// The shot before grows to fill the gap (or the next one, for the first).
		if r.Index == 0 {
			ss[1].start = b.Start
		}
		ss = append(ss[:r.Index], ss[r.Index+1:]...)
		setSegs(b, ss)
	case "overlay":
		if r.Index < 0 || r.Index >= len(b.Overlays) {
			return fmt.Errorf("no overlay %d in %s", r.Index, b.ID)
		}
		b.Overlays = append(b.Overlays[:r.Index], b.Overlays[r.Index+1:]...)
	case "sound":
		if _, err := p.soundAt(r); err != nil {
			return err
		}
		b.Sounds = append(b.Sounds[:r.Index], b.Sounds[r.Index+1:]...)
	default:
		return fmt.Errorf("can't delete a %s here", r.Kind)
	}
	return nil
}

func (p *Plan) insert(e Edit) (Ref, error) {
	bi, err := p.beatAt(e.Start)
	if err != nil {
		return Ref{}, err
	}
	switch {
	case e.Visual != nil:
		l := e.End - e.Start
		if l < MinShot {
			l = 1.5
		}
		b := &p.Beats[bi]
		return Ref{b.ID, "shot", overwrite(b, e.Start, l, *e.Visual)}, nil
	case e.Overlay != nil:
		o := *e.Overlay
		if e.End > e.Start {
			o.Dur = e.End - e.Start
		}
		return p.putOverlay(bi, e.Start, o), nil
	case e.Sound != nil:
		if msg := e.Sound.Check(p.Assets); msg != "" {
			return Ref{}, fmt.Errorf("%s", msg)
		}
		return p.putSound(bi, e.Start, *e.Sound), nil
	}
	return Ref{}, fmt.Errorf("insert needs a visual, an overlay or a sound")
}

// edge moves the boundary between beat id and the beat before it to t, and
// locks both so narration sync keeps the hand timing. Shots, overlays and
// sounds keep their place in absolute time and change beat if they must.
func (p *Plan) edge(id string, t float64) error {
	bi, err := p.beatIndex(id)
	if err != nil {
		return err
	}
	if bi == 0 {
		return fmt.Errorf("the first beat starts at 0")
	}
	prev, cur := &p.Beats[bi-1], &p.Beats[bi]
	t = round3(clamp(t, prev.Start+MinShot, cur.End-MinShot))
	all := append(segsOf(prev), segsOf(cur)...)
	type absO struct {
		t float64
		o Overlay
	}
	type absS struct {
		t float64
		s Sfx
	}
	type absE struct {
		t float64
		s Sound
	}
	var ovs []absO
	var sfx []absS
	var sounds []absE
	for _, b := range []*Beat{prev, cur} {
		for _, o := range b.Overlays {
			ovs = append(ovs, absO{b.Start + o.At, o})
		}
		for _, x := range b.Sfx {
			sfx = append(sfx, absS{b.Start + x.At, x})
		}
		for _, x := range b.Sounds {
			sounds = append(sounds, absE{b.Start + x.At, x})
		}
	}
	prev.End, cur.Start = t, t
	var ps, cs []seg
	var last seg
	for _, sg := range all {
		if sg.start < t {
			ps = append(ps, sg)
			last = sg
		} else {
			cs = append(cs, sg)
		}
	}
	if len(cs) == 0 || cs[0].start > t+1e-6 {
		// The shot running at t carries on into the later beat.
		cs = append([]seg{{t, shifted(last.v, t-last.start)}}, cs...)
	}
	setSegs(prev, ps)
	setSegs(cur, cs)
	prev.Overlays, cur.Overlays, prev.Sfx, cur.Sfx = nil, nil, nil, nil
	prev.Sounds, cur.Sounds = nil, nil
	for _, o := range ovs {
		b := cur
		if o.t < t {
			b = prev
		}
		o.o.At = round3(o.t - b.Start)
		if o.o.Dur > 0 {
			o.o.Dur = round3(math.Min(o.o.Dur, b.End-o.t))
		}
		b.Overlays = append(b.Overlays, o.o)
	}
	for _, x := range sfx {
		b := cur
		if x.t < t {
			b = prev
		}
		x.s.At = round3(x.t - b.Start)
		b.Sfx = append(b.Sfx, x.s)
	}
	for _, x := range sounds {
		b := cur
		if x.t < t {
			b = prev
		}
		x.s.At = round3(x.t - b.Start)
		b.Sounds = append(b.Sounds, x.s)
	}
	prev.Locked, cur.Locked = true, true
	return nil
}

func (p *Plan) set(r Ref, field string, value json.RawMessage) error {
	if field == "" {
		// No field: value is an object of fields to change at once (null
		// removes one), so a move in the preview (x and y) is one edit.
		var patch map[string]json.RawMessage
		if err := json.Unmarshal(value, &patch); err != nil || patch == nil {
			return fmt.Errorf("set needs a field name, or an object of fields as its value")
		}
		keys := make([]string, 0, len(patch))
		for k := range patch {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if err := p.set(r, k, patch[k]); err != nil {
				return err
			}
		}
		return nil
	}
	bi, err := p.beatIndex(r.Beat)
	if err != nil {
		return err
	}
	b := &p.Beats[bi]
	var target any
	switch r.Kind {
	case "beat":
		target = b
	case "shot":
		if r.Index == 0 {
			target = &b.Visual
		} else if r.Index-1 < len(b.Shots) {
			target = &b.Shots[r.Index-1].Visual
		}
	case "overlay":
		if r.Index < len(b.Overlays) {
			target = &b.Overlays[r.Index]
		}
	case "sound":
		if r.Index < len(b.Sounds) {
			target = &b.Sounds[r.Index]
		}
	}
	if target == nil {
		return fmt.Errorf("no %s %d in %s", r.Kind, r.Index, b.ID)
	}
	raw, err := json.Marshal(target)
	if err != nil {
		return err
	}
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	if len(value) == 0 || string(value) == "null" {
		delete(m, field)
	} else {
		m[field] = value
	}
	raw, _ = json.Marshal(m)
	// Decode into a fresh value so removed fields really go away.
	switch t := target.(type) {
	case *Beat:
		var nb Beat
		if err := strictDecode(raw, &nb); err != nil {
			return fieldErr(field, err)
		}
		if nb.Start != b.Start || nb.End != b.End {
			return fmt.Errorf("move a beat's edges on the timeline, not with set")
		}
		*t = nb
	case *Visual:
		var nv Visual
		if err := strictDecode(raw, &nv); err != nil {
			return fieldErr(field, err)
		}
		if d := nv.Backdrop; d != nil {
			d.Color = NamedColour(d.Color)
			if msg := d.Problem(p.Assets); msg != "" {
				return fmt.Errorf("%s", msg)
			}
		}
		*t = nv
	case *Sound:
		var ns Sound
		if err := strictDecode(raw, &ns); err != nil {
			return fieldErr(field, err)
		}
		if msg := ns.Check(p.Assets); msg != "" {
			return fmt.Errorf("%s", msg)
		}
		*t = ns
	case *Overlay:
		var no Overlay
		if err := strictDecode(raw, &no); err != nil {
			return fieldErr(field, err)
		}
		*t = no
	}
	return nil
}

func strictDecode(raw []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

func fieldErr(field string, err error) error {
	return fmt.Errorf("%s: %w", field, err)
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
