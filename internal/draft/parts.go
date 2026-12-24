package draft

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/validate"
)

// A long video is planned, given its pictures, checked and looked at one part
// after the other. So no question to the AI grows with the video, and each
// finished part is in the project at once.
const (
	partSeconds  = 60.0
	wholeSeconds = 100.0 // up to here a video is made in one go
)

// inParts groups sentences into parts of about a minute.
func inParts(beats []plan.Beat) [][]plan.Beat {
	if len(beats) == 0 {
		return nil
	}
	total := beats[len(beats)-1].End
	if total <= wholeSeconds {
		return [][]plan.Beat{beats}
	}
	size := total / math.Round(total/partSeconds)
	var out [][]plan.Beat
	from := 0
	for i := range beats {
		edge := size * float64(len(out)+1)
		if i+1 == len(beats) || math.Abs(beats[i+1].End-edge) > math.Abs(beats[i].End-edge) && edge < total-1 {
			out, from = append(out, beats[from:i+1]), i+1
		}
	}
	return out
}

// partsState is what all parts of a long video share, so a stopped one can
// carry on.
type partsState struct {
	Sources []*source       `json:"sources,omitempty"`
	News    bool            `json:"news,omitempty"`
	Sounds  bool            `json:"sounds,omitempty"`
	Music   string          `json:"music,omitempty"`
	Wishes  []string        `json:"wishes,omitempty"`
	Must    map[string]int  `json:"must,omitempty"` // the part that has to show a file of the person
	Done    map[string]bool `json:"done,omitempty"`
}

func (d *job) partsDir() string { return d.pr.Path(".mascut", "parts") }

func (d *job) keepParts(st *partsState) error {
	data, err := json.MarshalIndent(st, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(d.partsDir(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(d.partsDir(), "state.json"), data, 0o644)
}

// makeParts makes a long video: every part is a draft of its own in a work
// folder, and its shots go into the video as soon as it is done.
func (d *job) makeParts(ctx context.Context, list [][]plan.Beat) (*Result, error) {
	st := &partsState{}
	data, err := os.ReadFile(filepath.Join(d.partsDir(), "state.json"))
	if err != nil || !d.o.Resume || json.Unmarshal(data, st) != nil {
		if err := os.RemoveAll(d.partsDir()); err != nil {
			return nil, err
		}
		if !d.looked { // a recording: what it says is looked up first
			var said []string
			for _, b := range d.pl.Beats {
				said = append(said, b.Text)
			}
			if err := d.research(ctx, strings.Join(said, " ")); err != nil {
				return nil, err
			}
		}
		st = &partsState{Sources: d.sources, News: d.news, Sounds: d.o.Sounds || WantsSounds(d.o.Idea), Music: d.o.Music, Must: d.share(ctx, list)}
		if err := d.keepParts(st); err != nil {
			return nil, err
		}
	}
	if d.hearing != nil { // the parts take their mouths from it
		<-d.hearing
	}
	d.sources, d.news, d.o.Music = st.Sources, st.News, cmp.Or(d.o.Music, st.Music)
	if st.Done == nil {
		st.Done = map[string]bool{}
	}
	d.step("%.0f minutes are made in %d parts, one after the other. Each is in the video as soon as it is done", d.pl.Duration()/60, len(list))

	d.board = &board{Title: d.pl.Title, Sounds: st.Sounds, Music: st.Music}
	var shots strings.Builder
	var issues []validate.Issue
	planned := ""
	for i, beats := range list {
		s, err := d.part(i, list, st)
		if err != nil {
			return nil, err
		}
		from := beats[0].Start
		s.o.On = func(e agent.Event) {
			if e.Kind == "plan" {
				e.Text = planned + later(e.Text, from)
			}
			d.o.On(e)
		}
		if name := filepath.Base(s.pr.Dir); !st.Done[name] || !s.load() {
			r, err := s.make(ctx)
			if err != nil {
				s.close()
				return nil, err
			}
			if i == 0 {
				st.Wishes = s.o.wishes
				if d.o.Title == "" {
					d.pl.Title = s.pl.Title
				}
			}
			if err := d.takeShots(s, i == 0); err != nil {
				s.close()
				return nil, err
			}
			st.Done[name] = true
			if err := d.keepParts(st); err != nil {
				s.close()
				return nil, err
			}
			issues = append(issues, r.Issues...)
		}
		planned += later(s.outline(), from)
		fmt.Fprintf(&shots, "## Part %d, from %s\n\n%s\n", i+1, clockOf(from), s.shotList())
		d.board.Beats = append(d.board.Beats, s.board.Beats...)
		d.needs = append(d.needs, s.needs...)
		s.close()
	}
	d.keep()
	if err := os.WriteFile(d.pr.Path("storyboard.md"), []byte(shots.String()), 0o644); err != nil {
		return nil, err
	}
	return d.conclude(issues, func() { d.music() })
}

func clockOf(s float64) string { return fmt.Sprintf("%d:%02d", int(s)/60, int(s)%60) }

// later moves the times of an outline.
func later(outline string, by float64) string {
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(outline), "\n") {
		at, rest, ok := strings.Cut(line, "\t")
		var t float64
		if _, err := fmt.Sscan(at, &t); !ok || err != nil {
			continue
		}
		fmt.Fprintf(&b, "%.1f\t%s\n", t+by, rest)
	}
	return b.String()
}

// part opens the work folder of one part, or makes it.
func (d *job) part(i int, list [][]plan.Beat, st *partsState) (*job, error) {
	beats := list[i]
	name := fmt.Sprintf("%02d", i+1)
	s := d.under(filepath.Join(d.partsDir(), name), fmt.Sprintf("Part %d of %d. ", i+1, len(list)))
	s.slug, s.slice, s.o.Audio = d.slug+"-"+name, true, ""
	s.o.Title, s.o.Music, s.o.Sounds, s.o.wishes = cmp.Or(d.o.Title, map[bool]string{false: d.pl.Title}[i == 0]), "", st.Sounds, st.Wishes
	s.about = d.around(beats[0].Start, beats[len(beats)-1].End, fmt.Sprintf("This is part %d of %d of one long video.", i+1, len(list)))
	for _, f := range s.mine { // files that must be seen belong to one part
		f.Must = f.Must && st.Must[f.ID] == i+1
	}
	if ask := d.o.Review; i > 0 {
		s.o.Review = nil
	} else if ask != nil {
		s.o.Review = func(ctx context.Context, r Review) (Decision, error) {
			r.Parts = len(list)
			return ask(ctx, r)
		}
	}
	err := s.openPart(d, func() error { return pipeline.Slice(d.pr, d.pl, s.pr, s.pl, beats) })
	return s, err
}

// under is a job for a part of this one, in a folder of its own.
func (d *job) under(dir, label string) *job {
	s := &job{o: d.o, lib: d.lib, pages: d.pages, spec: d.spec, over: d, label: label, slug: d.slug,
		knows: true, sources: d.sources, heads: d.heads, refused: d.refused, news: d.news}
	for _, f := range d.mine {
		own := *f
		s.mine = append(s.mine, &own)
	}
	s.o.Dir, s.o.Mine, s.o.Resume = dir, nil, true
	s.o.files = len(s.mine) > 0
	s.lendMine()
	s.noYouTube.Store(d.noYouTube.Load())
	s.noCut.Store(d.noCut.Load())
	s.toldKeys = true // the whole video said it
	return s
}

// openPart opens the folder of a part, or makes one that looks like the video
// it belongs to. fill puts in what is there from the start.
func (s *job) openPart(d *job, fill func() error) (err error) {
	ready := filepath.Join(s.o.Dir, ".mascut", "ready")
	if _, err := os.Stat(ready); err != nil {
		if err := os.RemoveAll(s.o.Dir); err != nil {
			return err
		}
		if s.pr, s.pl, err = project.Create(s.o.Dir, d.pl.Title, d.pl.Format, ""); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(ready), 0o755); err != nil {
			return err
		}
		s.pl.Theme, s.pl.Fonts, s.pl.Background, s.pl.OwnOnly = d.pl.Theme, d.pl.Fonts, d.pl.Background, d.pl.OwnOnly
		s.pl.Captions = d.pl.Captions
		s.pl.Captions.Words = nil
		s.pl.Audio.Language, s.pl.Audio.Voice = d.pl.Audio.Language, d.pl.Audio.Voice
		s.pl.Beats, s.pl.Assets = nil, map[string]plan.Asset{}
		for id, a := range d.pl.Assets {
			if !filepath.IsAbs(a.File) {
				a.File = d.pr.Path(a.File)
			}
			s.pl.Assets[id] = a
		}
		if fonts := d.pr.Path("fonts"); fonts != "" {
			if err := os.CopyFS(s.pr.Path("fonts"), os.DirFS(fonts)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		if fill != nil {
			if err := fill(); err != nil {
				return err
			}
		}
		if err := s.pr.Save(s.pl); err != nil {
			return err
		}
		if err := os.WriteFile(ready, nil, 0o644); err != nil {
			return err
		}
	} else {
		if s.pr, err = project.Open(s.o.Dir); err != nil {
			return err
		}
		if s.pl, err = s.pr.Plan(); err != nil {
			return err
		}
	}
	s.o.OwnOnly, s.o.figure = s.pl.OwnOnly, d.o.figure
	s.work, err = os.MkdirTemp("", "mascut-draft-")
	return err
}

// takeShots puts the shots of a finished part into the video. The times of
// its sentences are the same in both.
func (d *job) takeShots(s *job, first bool) error {
	return d.pr.WithPlanLock(func() error {
		pl, err := d.pr.Plan()
		if err != nil {
			return err
		}
		for _, b := range s.pl.Beats {
			for i := range pl.Beats {
				if o := &pl.Beats[i]; o.ID == b.ID {
					b.Start, b.End = o.Start, o.End
					*o = b
				}
			}
		}
		if err := pipeline.Bring(s.pr, s.pl, d.pr, pl); err != nil {
			return err
		}
		if first {
			pl.Title, pl.OwnOnly = d.pl.Title, s.pl.OwnOnly
			d.o.OwnOnly = pl.OwnOnly
		}
		*d.pl = *pl
		if err := d.writeScript(); err != nil {
			return err
		}
		return d.pr.Save(d.pl)
	})
}

// around tells the AI what comes before and after a part, and what the video
// has shown already.
func (d *job) around(from, to float64, what string) string {
	var before, after []string
	var last string
	shown, tags := map[string]bool{}, map[string]bool{}
	var used []string
	shows := map[string]string{}
	for _, n := range d.needs {
		shows[n.Asset] = n.Show
	}
	for _, b := range d.pl.Beats {
		if b.Start >= to-0.01 {
			after = append(after, b.Text)
			continue
		}
		if b.End > from+0.01 {
			continue
		}
		before = append(before, b.Text)
		last = b.Visual.Type
		if n := len(b.Shots); n > 0 {
			last = b.Shots[n-1].Visual.Type
		}
		for _, id := range b.Assets() {
			a := d.pl.Assets[id]
			if name := shows[id]; !shown[id] && a.Kind != "character" && a.Kind != "audio" {
				used = append(used, cmp.Or(name, id))
			}
			shown[id] = true
		}
		for _, o := range b.Overlays {
			if o.Type == "nametag" {
				tags[o.Text] = true
			}
		}
	}
	var s strings.Builder
	s.WriteString(what + " Work only on this part. It is cut straight onto the rest, so it has to fit in without a seam.\n")
	if len(before) > 0 {
		fmt.Fprintf(&s, "Said just before it: %q (the last shot there is of type %q, so begin with another)\n", strings.Join(before[max(0, len(before)-3):], " "), last)
	} else {
		s.WriteString("It opens the video.\n")
	}
	if len(after) > 0 {
		fmt.Fprintf(&s, "Said right after it: %q\n", strings.Join(after[:min(2, len(after))], " "))
	}
	if len(used) > 0 {
		fmt.Fprintf(&s, "Pictures the video has shown already. Choose others, except for a logo or a person who comes back: %s\n", strings.Join(used[max(0, len(used)-80):], "; "))
	}
	if len(tags) > 0 {
		var names []string
		for t := range tags {
			names = append(names, t)
		}
		fmt.Fprintf(&s, "These had their name tag already, so they get none again: %s\n", strings.Join(names, ", "))
	}
	return s.String()
}

// share decides which part shows a file that the person wants to be seen.
func (d *job) share(ctx context.Context, list [][]plan.Beat) map[string]int {
	var files strings.Builder
	must := map[string]int{}
	for _, f := range d.mine {
		if f.Must {
			fmt.Fprintf(&files, "- %s: %s. Wanted: %s\n", f.ID, orText(f.Shows, f.Name), orText(f.Use, "somewhere it fits"))
			must[f.ID] = len(list)
		}
	}
	if len(must) == 0 {
		return nil
	}
	var text strings.Builder
	for i, beats := range list {
		fmt.Fprintf(&text, "Part %d:", i+1)
		for _, b := range beats {
			text.WriteString(" " + b.Text)
		}
		text.WriteString("\n")
	}
	var r struct{ Parts map[string]int }
	if err := d.small(ctx, agent.Request{Tier: agent.Fast, Effort: "low", Prompt: fmt.Sprintf(`The narration of a video in parts:
<narration>
%s</narration>
These pictures and clips must be seen in it:
%sSay for each the one part where it fits the words best.
Answer with only JSON: {"parts":{"file-id":2}}`, text.String(), files.String())}, &r); err != nil {
		d.logf("share: %v", err)
	}
	for id := range must {
		if n := r.Parts[id]; n >= 1 && n <= len(list) {
			must[id] = n
		}
	}
	return must
}
