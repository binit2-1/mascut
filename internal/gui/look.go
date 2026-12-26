package gui

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/skill"
	"github.com/wrenlyte/mascut/internal/validate"
)

// The chat works like an agent in a terminal: it may look at the video, tries
// its change on a copy, sees what the style check says and how it looks, and
// corrects it. Mascut does the looking and checking, so the AI needs no access
// to the computer, unless the person gives it (Full), and it is the same for
// every agent.

const (
	maxFixes = 2 // answers that cannot be used
	maxNeeds = 2 // times it may ask to see something first
	maxLooks = 2 // times it is shown its own change
	maxShown = 9 // frames in one picture
)

// Need is what the AI wants to see before it answers.
type Need struct {
	Frames []float64 `json:"frames,omitempty"`
	Guides []string  `json:"guides,omitempty"`
	Access string    `json:"access,omitempty"` // what it would do with files and commands
}

// Look is one moment before and after the change, as small data: pictures.
type Look struct {
	At     float64 `json:"at"`
	Before string  `json:"before"`
	After  string  `json:"after"`
}

// moreGuides are the ones the AI can ask for, and when.
var moreGuides = map[string]string{
	"memes":      "choosing a meme, GIF or sticker",
	"motion":     "movement, transitions, zooms, pace",
	"character":  "a drawn narrator and its moods",
	"audio":      "sound effects and music",
	"formats":    "another shape, safe areas",
	"script":     "writing or changing narration",
	"recordings": "screen recordings, a person's own voice",
}

func guideList() string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(moreGuides)) {
		out = append(out, fmt.Sprintf("%q (%s)", k, moreGuides[k]))
	}
	return strings.Join(out, ", ")
}

// draw makes the pictures; tests put something quicker in its place.
var draw = pipeline.StillsContext

// talk is one message of the person until it has an answer.
type talk struct {
	pr     *project.Project
	p      *plan.Plan
	q      AgentRequest
	mine   media.List
	dir    string
	on     func(agent.Event)
	prompt string
	images []string
	found  map[string]plan.Asset

	work    string                  // where an AI with full access works
	shot    map[string]assets.Entry // apps and screens that were captured
	refused map[string]bool         // and those the person did not allow
}

func (t *talk) step(f string, a ...any) {
	t.on(agent.Event{Kind: "step", Text: fmt.Sprintf(f, a...)})
}

func (s *Service) converse(ctx context.Context, t *talk, revision string) (AgentProposal, error) {
	var none AgentProposal
	work, err := os.MkdirTemp("", "mascut-look-")
	if err != nil {
		return none, err
	}
	defer os.RemoveAll(work)
	rules := chatRules(t.dir, t.q.Engine)
	t.work = filepath.Join(work, "agent")
	if err := os.Mkdir(t.work, 0o700); err != nil {
		return none, err
	}
	if t.q.Full {
		t.prompt += fullRules(t.pr.Dir, t.work)
	}
	base := t.prompt // the question itself; what happened since comes behind it
	var best *AgentProposal
	var shown []shot
	var fixes, needs, looks int
	styled, asked := false, false
	for {
		answer, err := agent.Ask(ctx, agent.Request{Engine: t.q.Engine, System: rules, Prompt: t.prompt, Images: t.images, Web: true, Full: t.q.Full, Dir: t.work}, t.on)
		if ctx.Err() != nil {
			return none, ctx.Err()
		}
		if err != nil {
			if best != nil { // the change was fine already
				break
			}
			return none, err
		}
		trimmed, ok := agent.JSON(answer)
		if !ok { // a plain reply, with nothing to change
			if best != nil {
				break
			}
			return AgentProposal{Summary: answer, Revision: revision}, nil
		}
		var r AgentProposal
		var problem error
		decoder := json.NewDecoder(strings.NewReader(trimmed))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&r); err != nil {
			problem = fmt.Errorf("the AI's changes could not be read. Try again, or ask for something smaller (%w)", err)
		}
		if problem == nil && best != nil && (r.OK || r.Need != nil || same(r.Edits, best.Edits) && len(r.Say)+len(r.Media) == 0) {
			best.Summary = cmp.Or(r.Summary, best.Summary)
			break
		}
		if problem == nil && r.Need != nil && r.Need.Access != "" && !asked {
			asked = true
			note, err := s.access(ctx, t, r.Need.Access)
			if err != nil {
				return none, err
			}
			base += note
			t.prompt = base
			if len(r.Need.Frames)+len(r.Need.Guides) == 0 {
				continue
			}
		}
		if problem == nil && r.Need != nil {
			if needs++; needs > maxNeeds {
				problem = fmt.Errorf("you have seen enough: answer now")
			} else {
				note, pictures := s.supply(ctx, t, *r.Need, filepath.Join(work, fmt.Sprint("need", needs)))
				if ctx.Err() != nil {
					return none, ctx.Err()
				}
				base += note
				t.prompt = base
				t.images = append(slices.Clone(t.images), pictures...)
				continue
			}
		}
		if problem == nil {
			problem = s.check(ctx, t, &r)
		}
		if ctx.Err() != nil {
			return none, ctx.Err()
		}
		if problem != nil {
			if fixes++; fixes >= maxFixes || best != nil && looks >= maxLooks {
				if best != nil {
					break
				}
				if errors.As(problem, &outside{}) {
					return none, fmt.Errorf("nothing was changed: the AI only had ideas that change more than you selected (%w). Say it differently, or remove the selection above the message box to ask about the whole video", problem)
				}
				return none, problem
			}
			t.step("Correcting the change")
			t.prompt = base + fmt.Sprintf("\nYou answered:\n%s\nThat cannot be used: %v.\nSend the whole JSON again without that problem. If it cannot be done, say why in the summary and leave edits empty.\n", trimmed, problem)
			continue
		}
		r.OK, r.Need = false, nil
		if len(r.Edits) == 0 {
			if best != nil {
				break
			}
			r.Revision = revision
			return r, nil
		}
		best = &r
		after, err := t.with(best)
		if err != nil {
			return none, err
		}
		worse := styleLost(t.p, after)
		if styled { // it was told once; the person may have wanted exactly this
			worse = nil
		}
		times := changedAt(t.p, after)
		times = slices.DeleteFunc(times, func(x float64) bool { return hiddenAt(after, t.mine, x) || hiddenAt(t.p, t.mine, x) })
		see := len(times) > 0 && worthALook(r.Edits)
		shown = nil
		if see {
			t.step("Looking at how it turned out")
			if shown, err = shots(ctx, t.pr, after, sample(times, maxShown), filepath.Join(work, fmt.Sprint("look", looks))); err != nil {
				if ctx.Err() != nil {
					return none, ctx.Err()
				}
				t.step("The change could not be drawn, so nobody looked at it: %v", err)
				see = false
			}
		}
		see = see && agent.Sees(t.q.Engine, "")
		if looks >= maxLooks || !see && len(worse) == 0 {
			break
		}
		looks++
		if len(worse) > 0 {
			styled = true
			t.step("The check found %s to improve", map[bool]string{true: "one thing", false: fmt.Sprint(len(worse), " things")}[len(worse) == 1])
		}
		var pictures []string
		if see {
			if sheet, err := contact(shown, filepath.Join(work, fmt.Sprintf("sheet%d.jpg", looks))); err == nil {
				pictures = []string{sheet}
			}
		}
		t.images = pictures
		t.prompt = base + reviewText(best, worse, len(pictures) > 0)
	}
	best.Revision = revision
	best.Looks = s.beforeAfter(ctx, t, shown, filepath.Join(work, "before"))
	return *best, ctx.Err()
}

func reviewText(r *AgentProposal, worse []string, pictures bool) string {
	now, _ := json.Marshal(struct {
		Edits []plan.Edit `json:"edits"`
		Say   []Sentence  `json:"say,omitempty"`
	}{r.Edits, r.Say})
	var b strings.Builder
	fmt.Fprintf(&b, "\nYour change, tried on a copy of the video (new media has its final id now):\n%s\n", now)
	if pictures {
		b.WriteString("The attached picture shows the changed moments with it, each with its time. Look closely: does it do what the person asked? Is every text readable and inside the frame? Does anything cover a face, a text or a logo? Is a picture wrong or ugly?\n")
	}
	if len(worse) > 0 {
		b.WriteString("The check found these problems, which were not there before:\n- " + strings.Join(worse, "\n- ") + "\nFix them, unless the person asked for exactly that.\n")
	}
	b.WriteString(`If it is good as it is, return only {"ok":true}. Otherwise send the whole JSON again: the summary and all edits, starting from the original plan above, not only what is different.` + "\n")
	return b.String()
}

// with is the video with a proposal in it.
func (t *talk) with(r *AgentProposal) (*plan.Plan, error) {
	after, err := copyPlan(t.p)
	if err != nil {
		return nil, err
	}
	keepFound(after, r)
	_, err = after.ApplyAll(r.Edits)
	return after, err
}

// supply answers a Need: a text for the question, and pictures.
func (s *Service) supply(ctx context.Context, t *talk, n Need, dir string) (string, []string) {
	var note strings.Builder
	var names []string
	for _, g := range n.Guides {
		if moreGuides[g] != "" && !slices.Contains(names, g) {
			names = append(names, g)
		}
	}
	if len(names) > 0 {
		t.step("Read up on %s", strings.Join(names, ", "))
		note.WriteString("\n" + skill.Pages(names...))
	}
	if len(n.Frames) == 0 {
		return note.String(), nil
	}
	if !agent.Sees(t.q.Engine, "") {
		return note.String() + "\nThis model cannot be shown pictures: answer from the plan.\n", nil
	}
	var times []float64
	private := false
	for _, x := range n.Frames {
		if x = max(0, min(x, t.p.Duration()-0.05)); hiddenAt(t.p, t.mine, x) {
			private = true
			continue
		}
		times = append(times, x)
	}
	if private {
		note.WriteString("\nSome of these moments show a private file of the person, so you do not get them.\n")
	}
	slices.Sort(times)
	times = sample(slices.Compact(times), maxShown)
	if len(times) == 0 {
		return note.String(), nil
	}
	t.step("Looking at %d moments of the video", len(times))
	list, err := shots(ctx, t.pr, t.p, times, dir)
	if err == nil {
		var sheet string
		if sheet, err = contact(list, dir+".jpg"); err == nil {
			return note.String() + "\nThe picture " + filepath.Base(sheet) + " shows the moments you asked for, each with its time.\n", []string{sheet}
		}
	}
	return note.String() + "\nThe frames could not be drawn: answer from the plan.\n", nil
}

type shot struct {
	at   float64
	file string
}

func shots(ctx context.Context, pr *project.Project, p *plan.Plan, times []float64, dir string) ([]shot, error) {
	var out []shot
	var files []string
	for i, at := range times {
		files = append(files, filepath.Join(dir, fmt.Sprintf("%02d.png", i)))
		out = append(out, shot{at, files[i]})
	}
	return out, draw(ctx, pr, p, times, files)
}

// contact is one picture of all shots: cheaper to look at than many.
func contact(list []shot, out string) (string, error) {
	var files, labels []string
	for _, s := range list {
		files, labels = append(files, s.file), append(labels, fmt.Sprintf("%.1fs", s.at))
	}
	png := out + ".png"
	if err := pipeline.Sheet(files, labels, min(3, len(files)), png); err != nil {
		return "", err
	}
	return out, run.FFmpeg("-i", png, "-q:v", "4", "-y", out)
}

// beforeAfter draws up to three changed moments as they were, for the person.
func (s *Service) beforeAfter(ctx context.Context, t *talk, after []shot, dir string) []Look {
	if len(after) == 0 || ctx.Err() != nil {
		return nil
	}
	if len(after) > 3 {
		after = []shot{after[0], after[len(after)/2], after[len(after)-1]}
	}
	var times []float64
	for _, x := range after {
		times = append(times, x.at)
	}
	before, err := shots(ctx, t.pr, t.p, times, dir)
	if err != nil {
		return nil
	}
	var out []Look
	for i := range after {
		a, errA := small(after[i].file)
		b, errB := small(before[i].file)
		if errA == nil && errB == nil {
			out = append(out, Look{after[i].at, b, a})
		}
	}
	return out
}

func small(png string) (string, error) {
	jpg := png + ".jpg"
	if err := run.FFmpeg("-i", png, "-vf", "scale=320:320:force_original_aspect_ratio=decrease", "-q:v", "5", "-y", jpg); err != nil {
		return "", err
	}
	data, err := os.ReadFile(jpg)
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(data), err
}

func same(a, b []plan.Edit) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

// plainFields only recolour, reword or animate something: nobody has to look.
var plainFields = []string{"color", "weight", "text", "transition", "enter", "exit", "move", "muted", "zoom", "style", "mood", "fill", "outline"}

// worthALook reports whether a change can go wrong in a way only eyes notice.
// A small one, like another colour, stays at one question.
func worthALook(edits []plan.Edit) bool {
	n := 0
	for _, e := range edits {
		switch e.Op {
		case "insert":
			if e.Sound == nil {
				return true
			}
		case "set":
			fields := []string{e.Field}
			if e.Field == "" {
				var v map[string]json.RawMessage
				if json.Unmarshal(e.Value, &v) != nil {
					return true
				}
				fields = slices.Collect(maps.Keys(v))
			}
			for _, f := range fields {
				if !slices.Contains(plainFields, f) {
					return true
				}
			}
			n++
		case "move", "trim", "delete", "split", "edge":
			n++
		}
	}
	return n > 3
}

// changedAt are the moments to look at: well inside everything that is new or
// different on the screen.
func changedAt(before, after *plan.Plan) []float64 {
	type thing struct {
		key string
		at  float64
	}
	things := func(p *plan.Plan) (out []thing) {
		for _, b := range p.Beats {
			vs := b.Visuals()
			for i, s := range vs {
				end := b.End - b.Start
				if i+1 < len(vs) {
					end = vs[i+1].At
				}
				raw, _ := json.Marshal(s.Visual)
				out = append(out, thing{fmt.Sprintf("%s %.2f %.2f %s", b.ID, s.At, end, raw), b.Start + s.At + (end-s.At)*0.75})
			}
			for _, o := range b.Overlays {
				end := b.End - b.Start
				if o.Dur > 0 {
					end = min(end, o.At+o.Dur)
				}
				raw, _ := json.Marshal(o)
				out = append(out, thing{b.ID + string(raw), b.Start + o.At + (end-o.At)*0.75})
			}
		}
		return out
	}
	old := map[string]bool{}
	for _, x := range things(before) {
		old[x.key] = true
	}
	var times []float64
	for _, x := range things(after) {
		if !old[x.key] {
			times = append(times, x.at)
		}
	}
	slices.Sort(times)
	return slices.CompactFunc(times, func(a, b float64) bool { return b-a < 0.25 })
}

// sample keeps at most n of the times, spread evenly.
func sample(times []float64, n int) []float64 {
	if len(times) <= n {
		return times
	}
	var out []float64
	for i := range n {
		out = append(out, times[i*(len(times)-1)/(n-1)])
	}
	return out
}

var digits = regexp.MustCompile(`[0-9]+(\.[0-9]+)?`)

// styleLost are the problems of the style check that a change brings. One that
// was there before is not the AI's fault, also when its numbers are different.
func styleLost(before, after *plan.Plan) []string {
	key := func(i validate.Issue) string { return i.Beat + digits.ReplaceAllString(i.Msg, "#") }
	all := func(p *plan.Plan) []validate.Issue { // also what `mascut plan validate` tells an agent in a terminal
		return append(validate.Fireship(p), validate.Check(p, validate.Defaults())...)
	}
	had := map[string]int{}
	for _, i := range all(before) {
		had[key(i)]++
	}
	var out []string
	for _, i := range all(after) {
		text := strings.TrimPrefix(i.Beat+": "+i.Msg, ": ")
		if k := key(i); had[k] > 0 {
			had[k]--
		} else if !slices.Contains(out, text) {
			out = append(out, text)
		}
	}
	return out[:min(len(out), 8)]
}
