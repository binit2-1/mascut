package validate

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
)

// The strict check a first draft must pass before anyone improvises. The
// numbers come from references/fireship-study.md.
const (
	fsCut    = 2.6 // average seconds between cuts, outside building shots
	fsShot   = 4.0 // longest shot that does not build
	fsChange = 1.7 // average seconds between any two changes on screen
	fsStill  = 2.1 // longest time with nothing new on a still picture
	fsReal   = 0.5 // share of shots that show something real
	fsText   = 0.13
	fsLogo   = 0.15
	// Counted in the first 90 seconds of "Computers have 11 years left…".
	fsCollage = 5.5  // longest collage on the plain stage
	fsPerCut  = 5.0  // one background-free picture at least every so many seconds
	fsPerGIF  = 10.0 // one moving meme or sticker
	fsPerPile = 12.0 // one shot built from several pieces
)

var realTypes = map[string]bool{"footage": true, "clip": true, "image": true, "cutout": true, "screen": true, "cards": true}
var textTypes = map[string]bool{"kinetic": true, "keyword": true, "title": true, "emoji": true}

// Pace sums up how a video is cut.
type Pace struct {
	Shots   int     `json:"shots"`
	Cut     float64 `json:"cut"`    // average seconds between cuts, outside building shots
	Change  float64 `json:"change"` // average seconds between changes
	Longest float64 `json:"longest"`
}

// pieces are the pictures laid over a shot while it shows.
func (s shot) pieces() (out []plan.Overlay) {
	for _, o := range s.beat.Overlays {
		if t := s.beat.Start + o.At; o.Type == "image" && t >= s.start-0.05 && t < s.end {
			out = append(out, o)
		}
	}
	return out
}

// figure reports whether a character stands on the shot.
func (s shot) figure() bool {
	for _, o := range s.beat.Overlays {
		from := s.beat.Start + o.At
		if o.Type == "character" && from < s.end-0.3 && (o.Dur == 0 || from+o.Dur > s.start+0.3) {
			return true
		}
	}
	return false
}

// How much of a video its own character may be seen, and in which moods. The
// numbers come from references/character-study.md: a calm storyteller on
// screen about two thirds of the time, whose strong feelings are rare.
const (
	figureLeast  = 0.4
	figureMost   = 0.85
	figureHold   = 5.0  // longest time in one mood
	figureBrief  = 0.6  // shortest time in one mood
	figureStrong = 20.0 // one shocked, sad, angry, let down or crying moment at most every so many seconds
	figureSame   = 0.5  // share of one mood
)

var strong = map[string]bool{"surprised": true, "sad": true, "angry": true, "disappointed": true, "crying": true, "tired": true}
var cheerful = map[string]bool{"happy": true, "excited": true, "proud": true}

// figures checks the character that tells the story, when there is one.
func figures(p *plan.Plan, add func(beat, f string, a ...any)) {
	has := false
	for _, a := range p.Assets {
		has = has || a.Kind == "character"
	}
	if !has || p.Duration() <= 0 {
		return
	}
	seen, held, last, mood, face := 0.0, 0.0, -1.0, "", plan.Face{}
	share := map[string]float64{}
	var outbursts []string
	count := 0
	for _, b := range p.Beats {
		list := slices.Clone(b.Overlays)
		slices.SortStableFunc(list, func(a, b plan.Overlay) int { return cmp.Compare(a.At, b.At) })
		before := ""
		for _, o := range list {
			if o.Type != "character" {
				continue
			}
			from, to := b.Start+o.At, b.End
			if o.Dur > 0 {
				to = min(to, from+o.Dur)
			}
			look := plan.Face{}
			if o.Face != nil {
				look = *o.Face
			}
			if look != face { // another face on the same pose is something new, too
				held = 0
			}
			if o.Mood != mood || from > last+0.1 {
				held = 0
				count++
				if strong[o.Mood] {
					outbursts = append(outbursts, fmt.Sprintf("%s in %s", o.Mood, b.ID))
				}
			}
			if to-from < figureBrief {
				add(b.ID, "the character is %q for only %.1fs: nobody can read that, so keep the mood before it", o.Mood, to-from)
			}
			if cheerful[before] && strong[o.Mood] || strong[before] && cheerful[o.Mood] {
				add(b.ID, "the character jumps from %q to %q in one sentence: put a calmer mood in between, or keep one", before, o.Mood)
			}
			if now := held + to - from; now > figureHold && held <= figureHold {
				add(b.ID, "the character stays %q for %.1fs: change its mood on a new phrase, or let it leave", o.Mood, now)
			}
			held += to - from
			seen += to - from
			share[o.Mood] += to - from
			last, mood, before, face = to, o.Mood, o.Mood, look
		}
	}
	if s := seen / p.Duration(); s < figureLeast || s > figureMost && !p.OwnOnly {
		add("", "the character is on screen %.0f%% of the time: it must be 50 to 75%%", s*100)
	}
	if most := 1 + int(p.Duration()/figureStrong); len(outbursts) > most {
		add("", "the character is shocked, sad, angry, let down or crying %d times (%s): at most %d. The others are calm: explaining, open, pointing, idea, thinking or worried", len(outbursts), strings.Join(outbursts, ", "), most)
	}
	for _, m := range slices.Sorted(maps.Keys(share)) {
		if count >= 5 && share[m]/seen > figureSame {
			add("", "the character is %q %.0f%% of the time: vary its gestures", m, share[m]/seen*100)
		}
	}
}

type shot struct {
	beat       plan.Beat
	at         float64 // seconds into the beat
	start, end float64
	v          plan.Visual
}

func shotsOf(p *plan.Plan) []shot {
	var out []shot
	for _, b := range p.Beats {
		vs := b.Visuals()
		for i, s := range vs {
			end := b.End
			if i+1 < len(vs) {
				end = b.Start + vs[i+1].At
			}
			out = append(out, shot{b, s.At, b.Start + s.At, end, s.Visual})
		}
	}
	return out
}

// laid counts everything put on the shot.
func (s shot) laid() (n int) {
	for _, o := range s.beat.Overlays {
		if t := s.beat.Start + o.At; t >= s.start-0.05 && t < s.end {
			n++
		}
	}
	return n
}

// PaceOf measures the cutting.
func PaceOf(p *plan.Plan) Pace {
	var r Pace
	var plain float64
	n, changes := 0, 0
	for _, s := range shotsOf(p) {
		r.Shots++
		changes++
		if !building[s.v.Type] {
			n++
			plain += s.end - s.start
			r.Longest = max(r.Longest, s.end-s.start)
		}
		for _, o := range s.beat.Overlays {
			if t := s.beat.Start + o.At; t > s.start+0.15 && t < s.end {
				changes++
			}
		}
		for _, c := range s.v.Cards {
			if c.At > 0.15 {
				changes++
			}
		}
		for _, it := range s.v.Items {
			if it.At > 0.15 {
				changes++
			}
		}
		for _, a := range s.v.Arrows {
			if a.At > 0.15 {
				changes++
			}
		}
		if s.v.Zoom == "punch" {
			changes++
		}
	}
	if n > 0 {
		r.Cut = plain / float64(n)
	}
	if changes > 0 {
		r.Change = p.Duration() / float64(changes)
	}
	return r
}

// Fireship returns everything that keeps a draft from looking like the style.
// Every issue is an error: the draft passes with none left.
func Fireship(p *plan.Plan) []Issue {
	var out []Issue
	add := func(beat, f string, a ...any) { out = append(out, Issue{Error, beat, fmt.Sprintf(f, a...)}) }
	shots := shotsOf(p)
	if len(shots) == 0 {
		add("", "there are no shots")
		return out
	}
	pace := PaceOf(p)
	if pace.Cut > fsCut {
		add("", "cuts come every %.1fs on average: they must come every 2–2.5s, so add shots", pace.Cut)
	}
	if pace.Change > fsChange {
		add("", "something changes every %.1fs on average: it must be every 1–1.5s, so add stickers, pointers, arrows or cuts", pace.Change)
	}
	if d := shots[0].end; d > 2.5 {
		add(shots[0].beat.ID, "the first shot holds %.1fs: cut within 2.5s", d)
	}
	var real, text, logo, effects, builds, cutouts, gifs, piles int
	people := map[string]bool{}
	for i, s := range shots {
		id, d := s.beat.ID, s.end-s.start
		where := fmt.Sprintf("the %s shot at %.1fs", s.v.Type, s.at)
		pieces := s.pieces()
		if len(pieces) >= 2 || len(pieces) == 1 && s.v.Type == "cutout" {
			piles++
		}
		if s.v.Type == "plain" {
			if p.OwnOnly {
				if !s.figure() && s.laid() < 2 {
					add(id, "%s has %d things on it: it needs at least 2 texts, stickers or arrows, each on its own word", where, s.laid())
				}
			} else if len(pieces) < 2 && !s.figure() {
				add(id, "%s has %d pictures on it: a collage needs 2 to 5 image overlays, each landing on its own word", where, len(pieces))
			}
			if d > fsCollage {
				add(id, "%s runs %.1fs: at most %.1fs", where, d, fsCollage)
			}
		}
		used := []string{s.v.Asset}
		for _, o := range pieces {
			used = append(used, o.Asset)
		}
		for i, a := range used {
			src := p.Assets[a]
			if src.Source == "giphy" {
				gifs++
			}
			if ext := strings.ToLower(filepath.Ext(src.File)); (i > 0 || s.v.Type == "cutout") && (ext == ".png" || ext == ".webm") {
				cutouts++
			}
		}
		if realTypes[s.v.Type] || s.v.Type == "plain" && (len(pieces) > 0 || s.figure()) {
			real++
		}
		if textTypes[s.v.Type] {
			text++
		}
		if s.v.Type == "logo" {
			logo++
		}
		if s.v.Type == "diagram" {
			builds++
		}
		if s.v.Transition != "" && s.v.Transition != "cut" {
			effects++
		}
		if d < 0.45 {
			add(id, "%s lasts only %.2fs: nobody can see it", where, d)
		}
		if !building[s.v.Type] && d > fsShot {
			add(id, "%s runs %.1fs: cut it into two or more shots", where, d)
		}
		if !moving[s.v.Type] {
			if still := longestStill(s.beat, s.at, s.end-s.beat.Start); still > fsStill {
				add(id, "nothing new for %.1fs on %s: add an overlay, a punch zoom or a cut", still, where)
			}
		}
		for _, c := range s.v.Cards {
			if (c.Style == "tweet" || c.Style == "headline") && !strings.Contains(s.beat.Notes, "http") {
				add(id, "%s quotes a %s with no source link in notes: use a real one you found, or show something else", where, c.Style)
				break
			}
		}
		if i == 0 {
			continue
		}
		prev := shots[i-1].v
		if prev.Asset != "" && prev.Asset == s.v.Asset && s.v.Type != "diagram" {
			add(id, "%s shows the same picture as the shot before it", where)
		} else if textTypes[prev.Type] && textTypes[s.v.Type] {
			add(id, "%s is a second text card in a row", where)
		} else if i > 1 && prev.Type == s.v.Type && shots[i-2].v.Type == s.v.Type {
			add(id, "%s is the third %s in a row", where, s.v.Type)
		}
	}
	for _, b := range p.Beats {
		for _, o := range b.Overlays {
			if o.Type == "nametag" {
				if people[o.Text] {
					add(b.ID, "the name tag %q is shown again: only the first time", o.Text)
				}
				people[o.Text] = true
			}
		}
	}
	figures(p, add)
	if !p.OwnOnly { // there text carries the video
		writtenOut(p, add)
	}
	n := float64(len(shots))
	if p.OwnOnly { // the shares of photos, memes and words do not apply
		if p.Duration() > 40 && builds == 0 {
			add("", "there is no diagram: a video this long needs one \"how it works\" build")
		}
		return out
	}
	if float64(real)/n < fsReal {
		add("", "only %d of %d shots show something real: at least half must be footage, photos, cutouts, memes or real headlines", real, len(shots))
	}
	if n >= 8 && float64(text)/n > fsText {
		add("", "%d of %d shots are only words: at most 1 in 8", text, len(shots))
	}
	if n >= 8 && float64(logo)/n > fsLogo {
		add("", "%d of %d shots are only a logo: at most 1 in 8", logo, len(shots))
	}
	if n >= 10 && (effects == 0 || float64(effects)/n > 0.35) {
		add("", "%d of %d cuts use an effect: about 1 in 5", effects, len(shots))
	}
	if t := p.Duration(); t > 15 {
		for _, w := range []struct {
			have  int
			every float64
			what  string
		}{
			{cutouts, fsPerCut, "background-free pictures (cutout shots, or cutouts and stickers as image overlays)"},
			{gifs, fsPerGIF, "moving memes or GIF stickers"},
			{piles, fsPerPile, "collages (a shot with 2 or more image overlays)"},
		} {
			if want := int(t / w.every); w.have < want {
				add("", "only %d %s: at least %d are needed", w.have, w.what, want)
			}
		}
	}
	if p.Duration() > 40 && builds == 0 {
		add("", "there is no diagram: a video this long needs one \"how it works\" build")
	}
	return out
}
