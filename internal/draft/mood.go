package draft

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/character"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/skill"
)

// turn is one appearance of the character in a sentence, from when it comes
// until it goes. The storyboard says when and where; act says in which moods.
type turn struct {
	beat     int // index in the storyboard
	first    int // index of its first overlay
	overlays []int
	at, end  float64
}

// feeling is one mood of a turn.
type feeling struct {
	At   float64 `json:"at"`
	Does string  `json:"does"`
	Mood string  `json:"mood"`

	Face *plan.Face `json:"face,omitempty"`
}

// faceHelp is for characters whose face can act; the words are plan.FaceWords.
const faceHelp = `This character's face can act. Where the words call for more than the mood gives, add "face" with one or two of these: "brows" (up, down, left-up, right-up, worried, angry), "eyes" (wide, squint, half, closed, happy), "gaze" (viewer, content, up, down, away), "mouth" (smile, smirk, flat, frown), "mark" (anger, gloom, bags, tears, tear, blush, sparkle, weary, tongue). For example {"at":1.4,"does":"jokes about itself","mood":"explaining","face":{"brows":"right-up","mouth":"smirk"}}. One brow up is for doubt, teasing and irony; squint for looking closely or distrust; gaze content just before or while it talks about the thing beside it; back to the viewer for the punchline. A mark is a comic sign of a strong feeling (a red vein, a grey forehead, tears, pink cheeks): at most one every 20 seconds. Leave "face" out for about half of the moods. The same mood again with another face counts as a new one: people change their face more often than their pose.
`

// acts reports whether the character has a face of its own.
func (d *job) acts() bool {
	a, ok := d.pl.Assets[d.o.figure]
	if !ok {
		return false
	}
	file := a.File
	if !filepath.IsAbs(file) {
		file = d.pr.Path(file)
	}
	c, err := character.Load(file)
	return err == nil && c.Face != nil
}

// shortest is the least time a mood needs to be read.
const shortest = 0.9

// turns finds the appearances in the named sentences; nil means all.
func (d *job) turns(only map[string]bool) (out []turn) {
	for i, b := range d.board.Beats {
		if only != nil && !only[b.ID] {
			continue
		}
		length := b.End - b.Start
		var own []int
		for k, o := range b.Overlays {
			if o.Type == "character" && o.At < length-0.35 {
				own = append(own, k)
			}
		}
		slices.SortStableFunc(own, func(x, y int) int {
			return cmp.Compare(b.Overlays[x].At, b.Overlays[y].At)
		})
		for _, k := range own {
			o := b.Overlays[k]
			end := length
			if o.Dur > 0 {
				end = min(length, o.At+o.Dur)
			} else {
				for _, s := range b.Shots {
					if s.At > o.At+0.8 {
						end = s.At
						break
					}
				}
			}
			if n := len(out); n > 0 && out[n-1].beat == i {
				last := &out[n-1]
				before := b.Overlays[last.first]
				if o.At-last.end < 0.35 && before.X == o.X && before.Scale == o.Scale {
					last.end, last.overlays = max(last.end, end), append(last.overlays, k)
					continue
				}
				last.end = min(last.end, o.At)
			}
			out = append(out, turn{beat: i, first: k, overlays: []int{k}, at: o.At, end: end})
		}
	}
	return out
}

// act chooses the moods of the character, apart from everything else: whoever
// picks pictures and jokes at the same time acts out the topic of a sentence
// ("ruled out" is a loss, so it cries) instead of the person who says it.
func (d *job) act(ctx context.Context, only map[string]bool) {
	if d.o.figure == "" {
		return
	}
	turns := d.turns(only)
	if len(turns) == 0 {
		return
	}
	show := map[string]string{}
	for _, n := range d.needs {
		show[n.Key] = n.Show
	}
	var script, list strings.Builder
	for _, b := range d.board.Beats {
		script.WriteString(b.Text + "\n")
	}
	for i, t := range turns {
		b := d.board.Beats[t.beat]
		var see []string
		vs := b.Visuals()
		for k, s := range vs {
			if s.At >= t.end-0.05 || k+1 < len(vs) && vs[k+1].At <= t.at+0.05 {
				continue
			}
			see = append(see, firstOf(show[strings.TrimPrefix(s.Visual.Asset, "@")], s.Visual.Text, s.Visual.Type))
		}
		for _, o := range b.Overlays {
			if o.Type != "character" && o.At >= t.at-0.05 && o.At < t.end {
				see = append(see, firstOf(show[strings.TrimPrefix(o.Asset, "@")], o.Text, o.Type))
			}
		}
		where := "left"
		if x := b.Overlays[t.first].X; x >= 40 && x <= 60 {
			where = "middle, big"
		} else if x > 60 {
			where = "right"
		}
		fmt.Fprintf(&list, "%d. %.2f to %.2f, on the %s, next to: %s. Words:", i+1, t.at, t.end, where, strings.Join(see, "; "))
		for _, w := range d.words {
			if at := w.Start - b.Start; at >= t.at-0.05 && at < t.end-0.05 {
				fmt.Fprintf(&list, " %.2f %s |", max(0, at), w.Text)
			}
		}
		fmt.Fprintf(&list, " (whole sentence: %s)\n", b.Text)
	}
	wishes := ""
	if len(d.o.wishes) > 0 {
		wishes = "What the person who ordered the video asked for. Where it is about the character, it always wins:\n- " + strings.Join(d.o.wishes, "\n- ") + "\n"
	}
	faces := ""
	if d.acts() {
		faces = faceHelp
	}
	d.step("Choosing the character's moods")
	var r struct {
		Turns []struct {
			N     int       `json:"n"`
			Moods []feeling `json:"moods"`
		} `json:"turns"`
	}
	err := d.small(ctx, agent.Request{Effort: "medium", Prompt: fmt.Sprintf(`%s
You direct a drawn character who tells this whole story as its own:
<script>
%s</script>
It is on screen in these moments. Times are seconds from the start of the sentence.
<moments>
%s</moments>
%sFor every moment say what the speaker is doing with those words ("does": presents, makes a point, wonders, admits a problem, does not know, objects, jokes, cheers, …), and from that the mood. The topic of the words does not matter, only the speaker's attitude to it. Read the sentences before and after: the moods together must feel like one person talking.
Use one mood for a moment, or two to four when it is longer than 2.5 seconds or the attitude turns ("but", "however", "so"). Each starts on the word where the attitude begins, the first one at the start of the moment, and lasts at least %.1f seconds.
Moods: %s.
%sAnswer with only JSON: {"turns":[{"n":1,"moods":[{"at":0,"does":"presents the topic","mood":"open"},{"at":2.1,"does":"admits a problem","mood":"worried"}]}]}`,
		skill.Guide(d.o.Dir, "character"), script.String(), list.String(), wishes, shortest, strings.Join(plan.Moods, ", "), faces)}, &r)
	if err != nil {
		d.logf("moods: %v", err)
		return // the storyboard's own moods stay
	}
	acted := map[int][]feeling{}
	for _, t := range r.Turns {
		acted[t.N-1] = t.Moods
	}
	// From the back, so the indexes of earlier turns stay right.
	for i := len(turns) - 1; i >= 0; i-- {
		t := turns[i]
		b := &d.board.Beats[t.beat]
		if to := play(b.Overlays[t.first], t, acted[i], func(at float64) float64 { return d.snap(*b, at) }); to != nil {
			said, _ := json.Marshal(acted[i])
			d.logf("moods %s %.2f: %s", b.ID, t.at, said)
			var kept []plan.Overlay
			for k, o := range b.Overlays {
				if !slices.Contains(t.overlays, k) {
					kept = append(kept, o)
				}
			}
			// Later turns were rewritten already and stand at the end.
			b.Overlays = append(kept, to...)
			for j := range i {
				if turns[j].beat == t.beat {
					turns[j].first -= below(t.overlays, turns[j].first)
					for q, k := range turns[j].overlays {
						turns[j].overlays[q] = k - below(t.overlays, k)
					}
				}
			}
		}
	}
	d.keep()
}

// moods lists every mood with the words it is for, to be judged by a person.
func (d *job) moods() string {
	var s strings.Builder
	for _, b := range d.board.Beats {
		var own []plan.Overlay
		for _, o := range b.Overlays {
			if o.Type == "character" {
				own = append(own, o)
			}
		}
		slices.SortStableFunc(own, func(x, y plan.Overlay) int { return cmp.Compare(x.At, y.At) })
		for i, o := range own {
			end := b.End
			if o.Dur > 0 {
				end = min(end, b.Start+o.At+o.Dur)
			}
			if i+1 < len(own) {
				end = min(end, b.Start+own[i+1].At)
			}
			var said []string
			for _, w := range d.words {
				if w.Start >= b.Start+o.At-0.05 && w.Start < end-0.05 {
					said = append(said, strings.TrimSpace(w.Text))
				}
			}
			fmt.Fprintf(&s, "- %.1f **%s**: %s\n", b.Start+o.At, o.Mood, strings.Join(said, " "))
		}
	}
	return s.String()
}

func below(list []int, k int) (n int) {
	for _, i := range list {
		if i < k {
			n++
		}
	}
	return n
}

// recast names the sentences whose appearances are new or moved in b, so their
// moods are chosen again. The others keep theirs.
func (d *job) recast(b *board) map[string]bool {
	out := map[string]bool{}
	for _, nb := range b.Beats {
		if slices.ContainsFunc(nb.Overlays, func(o plan.Overlay) bool { return o.Type == "character" }) {
			out[nb.ID] = true
		}
	}
	return out
}

// play writes the moods of one turn as overlays that swap in place.
func play(from plan.Overlay, t turn, moods []feeling, snap func(float64) float64) (out []plan.Overlay) {
	slices.SortStableFunc(moods, func(a, b feeling) int {
		return cmp.Compare(a.At, b.At)
	})
	for _, m := range moods {
		if !slices.Contains(plan.Moods, m.Mood) {
			continue
		}
		at := snap(m.At)
		if len(out) == 0 {
			at = t.at
		}
		if at > t.end-shortest+0.05 && len(out) > 0 {
			break
		}
		if m.Face.Check() != nil || m.Face != nil && *m.Face == (plan.Face{}) {
			m.Face = nil
		}
		same := func(o plan.Overlay) bool {
			return o.Mood == m.Mood && (o.Face == nil) == (m.Face == nil) && (o.Face == nil || *o.Face == *m.Face)
		}
		if n := len(out); n > 0 && (same(out[n-1]) || at-out[n-1].At < shortest-0.05) {
			continue
		}
		o := from
		o.At, o.Dur, o.Mood, o.Face = round(at), 0, m.Mood, m.Face
		out = append(out, o)
	}
	for i := range out {
		end := t.end
		if i+1 < len(out) {
			end = out[i+1].At
		}
		out[i].Dur = round(end - out[i].At)
	}
	return out
}
