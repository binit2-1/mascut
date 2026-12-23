package draft

import (
	"context"
	"fmt"
	"maps"
	"os"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/validate"
)

// approve has the storyboard corrected until its plan passes the style check,
// before one picture is looked for. A plan without enough GIFs, cutouts and
// collages never becomes a video.
func (d *job) approve(ctx context.Context, times string) error {
	for round := range 3 {
		if err := d.confirm(ctx); err != nil {
			return err
		}
		issues := messages(d.rehearse())
		d.logf("plan check %d: %d problems\n%s", round+1, len(issues), strings.Join(issues, "\n"))
		if len(issues) == 0 || round == 2 {
			break
		}
		d.step("Improving the plan: %d things are not in the style yet", len(issues))
		b, err := d.ask(ctx, agent.Request{Prompt: revisePrompt(d.o, d.board, times, d.inventory(), issues, false), Effort: "low", Tier: agent.Fast})
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			d.logf("plan: %v", err)
			break
		}
		d.merge(b)
	}
	d.step("The plan: %s", d.summary())
	return d.writeShots()
}

func (d *job) writeShots() error {
	return os.WriteFile(d.pr.Path("storyboard.md"), []byte(d.shotList()), 0o644)
}

// rehearse checks the plan as if every picture had been found.
func (d *job) rehearse() []validate.Issue {
	real, assets := d.pl, map[string]plan.Asset{}
	maps.Copy(assets, d.pl.Assets) // the character and the background are there already
	sham := *d.pl
	var lent []*need
	for _, n := range d.needs {
		if n.Asset != "" {
			continue
		}
		n.Asset = "plan-" + n.Key
		lent = append(lent, n)
		a := plan.Asset{File: n.Key + ".jpg", Kind: "image"}
		if n.clear() {
			a.File = n.Key + ".png"
		}
		if n.gif() {
			a.Source = "giphy"
		}
		assets[n.Asset] = a
	}
	sham.Assets = assets
	d.pl = &sham
	missing := d.assemble()
	missing = append(missing, d.showNames()...)
	missing = append(missing, d.wantedMine()...)
	issues := validate.Fireship(&sham)
	d.pl = real
	for _, n := range lent {
		n.Asset = ""
	}
	for _, m := range missing {
		issues = append(issues, validate.Issue{Level: validate.Error, Msg: m})
	}
	return issues
}

func (d *job) summary() string {
	var shots, gifs, cuts, clips, logos, photos, figure int
	for _, b := range d.board.Beats {
		shots += len(b.Visuals())
		for _, o := range b.Overlays {
			if o.Type == "character" {
				figure++
			}
		}
	}
	for _, n := range d.needs {
		if n.How == own {
			continue
		}
		switch {
		case n.gif():
			gifs++
		case n.How == "cutout":
			cuts++
		case n.How == "footage", n.How == "record":
			clips++
		case n.How == "logo":
			logos++
		default:
			photos++
		}
	}
	mine := ""
	if used := d.plannedMine(); used > 0 {
		mine = fmt.Sprintf(", %d of your own files", used)
	}
	if d.o.OwnOnly && mine != "" {
		return fmt.Sprintf("%d shots%s, the rest drawn by Mascut, nothing from the internet", shots, mine)
	}
	if d.o.OwnOnly {
		s := fmt.Sprintf("%d shots, all drawn by Mascut, nothing from the internet", shots)
		if figure > 0 {
			s += fmt.Sprintf(", and the character %d times", figure)
		}
		return s
	}
	s := fmt.Sprintf("%d shots with %d GIFs and memes, %d cutouts, %d video clips, %d photos and %d logos", shots, gifs, cuts, clips, photos, logos) + mine
	if figure > 0 {
		s += fmt.Sprintf(", and the character %d times", figure)
	}
	return s
}

// outline is the plan in a few lines: what is said, and what is seen then.
func (d *job) outline() string {
	show := map[string]string{}
	for _, n := range d.needs {
		show[n.Key] = n.Show
	}
	var s strings.Builder
	for _, b := range d.board.Beats {
		var see []string
		vs := b.Visuals()
		for i, v := range vs {
			what := show[strings.TrimPrefix(v.Visual.Asset, "@")]
			if what == "" {
				what = firstOf(v.Visual.Text, v.Visual.Type)
			}
			var moods []string
			for _, o := range b.Overlays {
				if o.Type == "character" && o.At >= v.At-0.05 && (i+1 == len(vs) || o.At < vs[i+1].At-0.05) {
					moods = append(moods, o.Mood)
				}
			}
			if len(moods) > 0 {
				if v.Visual.Type == "plain" {
					what = ""
				} else {
					what += " + "
				}
				what += "the character, " + strings.Join(moods, ", then ")
			}
			see = append(see, what)
		}
		fmt.Fprintf(&s, "%.1f\t%s\t%s\n", b.Start, strings.Join(strings.Fields(b.Text), " "), strings.Join(strings.Fields(strings.Join(see, " → ")), " "))
	}
	return s.String()
}

// shotList is the plan for a person to read.
func (d *job) shotList() string {
	show := func(ref string) string {
		for _, n := range d.needs {
			if n.Key == strings.TrimPrefix(ref, "@") {
				return n.How + ": " + n.Show
			}
		}
		return ref
	}
	var s strings.Builder
	fmt.Fprintf(&s, "# %s\n\n%s.\n\n| time | on screen | arrives on its word |\n|---|---|---|\n", d.board.Title, d.summary())
	for _, b := range d.board.Beats {
		fmt.Fprintf(&s, "| **%.1f** | **%s** | |\n", b.Start, strings.ReplaceAll(b.Text, "|", "/"))
		vs := b.Visuals()
		for i, v := range vs {
			end := b.End - b.Start
			if i+1 < len(vs) {
				end = vs[i+1].At
			}
			what := v.Visual.Type
			if v.Visual.Asset != "" {
				what += ", " + show(v.Visual.Asset)
			}
			var on []string
			for _, o := range b.Overlays {
				if o.At >= v.At-0.05 && o.At < end-0.05 {
					t := o.Text
					if o.Asset != "" {
						t = show(o.Asset)
					}
					if o.Type == "character" {
						t = "the character, " + o.Mood
					}
					on = append(on, fmt.Sprintf("%.1f %s", b.Start+o.At, t))
				}
			}
			fmt.Fprintf(&s, "| %.1f | %s | %s |\n", b.Start+v.At, strings.ReplaceAll(what, "|", "/"), strings.ReplaceAll(strings.Join(on, "; "), "|", "/"))
		}
	}
	if m := d.moods(); m != "" {
		s.WriteString("\n## The character\nDoes each mood fit what the speaker is doing with these words?\n\n" + m)
	}
	return s.String()
}

// openStage makes sure an empty stage is never seen: the cut to it waits for
// its first picture, and that picture is simply there when the cut comes.
func openStage(b *plan.Beat) {
	vs := b.Visuals()
	for j := range vs {
		v := &b.Visual
		if j > 0 {
			v = &b.Shots[j-1].Visual
		}
		if v.Type != "plain" {
			continue
		}
		end := b.End - b.Start
		if j+1 < len(vs) {
			end = vs[j+1].At
		}
		first := -1
		for k, o := range b.Overlays {
			if (o.Type == "image" || o.Type == "character") && o.At >= vs[j].At-0.05 && o.At < end && (first < 0 || o.At < b.Overlays[first].At) {
				first = k
			}
		}
		if first < 0 {
			continue
		}
		o := &b.Overlays[first]
		if wait := o.At - vs[j].At; wait > 0.05 {
			// Text that comes before the picture keeps its word, so the
			// picture comes to it; otherwise the cut waits.
			early := j == 0
			for _, t := range b.Overlays {
				early = early || t.Type != "image" && t.At >= vs[j].At-0.05 && t.At < o.At
			}
			if early {
				o.Dur = round(o.Dur + wait)
				o.At = vs[j].At
			} else {
				b.Shots[j-1].At = o.At
			}
		}
		o.Enter = "none"
	}
}

// fill covers a shot that ended up with nothing on it: the picture before or
// after it carries on. An empty stage or a written-out sentence never stays.
func (d *job) fill() {
	for i := range d.pl.Beats {
		openStage(&d.pl.Beats[i])
	}
	type at struct{ v *plan.Visual }
	var all []at
	var empty []bool
	for i := range d.pl.Beats {
		b := &d.pl.Beats[i]
		vs := b.Visuals()
		for j := range vs {
			v := &b.Visual
			if j > 0 {
				v = &b.Shots[j-1].Visual
			}
			end := b.End - b.Start
			if j+1 < len(vs) {
				end = vs[j+1].At
			}
			bare := v.Type == "plain"
			for _, o := range b.Overlays {
				if (o.Type == "image" || o.Type == "character" || d.o.OwnOnly) && o.At >= vs[j].At-0.05 && o.At < end {
					bare = false
				}
			}
			all, empty = append(all, at{v}), append(empty, bare)
		}
	}
	carries := func(i int) bool {
		return i >= 0 && i < len(all) && !empty[i] && all[i].v.Asset != "" && all[i].v.Type != "logo"
	}
	for i := range all {
		if !empty[i] {
			continue
		}
		for k := 1; k < len(all); k++ {
			from := -1
			if carries(i - k) {
				from = i - k
			} else if carries(i + k) {
				from = i + k
			}
			if from >= 0 {
				v := *all[from].v
				v.Transition, v.Zoom = "", "punch"
				*all[i].v = v
				break
			}
		}
	}
}
