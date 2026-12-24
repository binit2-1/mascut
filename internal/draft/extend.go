package draft

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/validate"
	"github.com/wrenlyte/mascut/internal/voice"
)

// Unfinished is what was asked for in a draft that was stopped: by the person,
// by a limit of their AI, or by a lost connection. With it the draft carries on
// where it was.
type Unfinished struct {
	Extend  bool         `json:"extend,omitempty"` // a part for a finished video
	After   string       `json:"after,omitempty"`
	Idea    string       `json:"idea,omitempty"`
	Script  string       `json:"script,omitempty"`
	Audio   string       `json:"audio,omitempty"`
	Title   string       `json:"title,omitempty"`
	Seconds float64      `json:"seconds,omitempty"`
	Voice   voice.Choice `json:"voice"`
	Lang    string       `json:"language,omitempty"`
	Sources []string     `json:"sources,omitempty"`
	Sounds  bool         `json:"sounds,omitempty"`
	Music   string       `json:"music,omitempty"`
	Looks   int          `json:"looks,omitempty"`
	Engine  string       `json:"engine,omitempty"`
}

func unfinishedFile(pr *project.Project) string { return pr.Path(".mascut", "unfinished.json") }

func (d *job) remember(u Unfinished) error {
	o := d.o
	u.Idea, u.Script, u.Audio, u.Title, u.Seconds = o.Idea, o.Script, o.Audio, o.Title, o.Seconds
	u.Voice, u.Lang, u.Sources, u.Sounds, u.Music, u.Looks, u.Engine = o.Voice, o.Language, o.Sources, o.Sounds, o.Music, o.Looks, o.Engine
	data, err := json.MarshalIndent(u, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(unfinishedFile(d.pr), data, 0o644)
}

// finished forgets the request and the work folders of a draft that is done.
func (d *job) finished() {
	_ = os.Remove(unfinishedFile(d.pr))
	_ = os.Remove(d.pr.Path(".mascut", "script.json"))
	for _, dir := range []string{d.partsDir(), d.newPartDir()} {
		if err := os.RemoveAll(dir); err != nil {
			d.logf("%v", err)
		}
	}
}

func (d *job) newPartDir() string { return d.pr.Path(".mascut", "new-part") }

// UnfinishedOf returns what was asked for in a draft that was stopped, or nil.
func UnfinishedOf(dir string) *Unfinished {
	pr := &project.Project{Dir: dir}
	data, err := os.ReadFile(unfinishedFile(pr))
	var u Unfinished
	if err != nil || json.Unmarshal(data, &u) != nil {
		return nil
	}
	return &u
}

// GiveUp forgets a new part that was stopped. The video stays as it is.
func GiveUp(dir string) error {
	pr, err := project.Open(dir)
	if err != nil {
		return err
	}
	if u := UnfinishedOf(pr.Dir); u == nil || !u.Extend {
		return errors.New("there is no stopped part here")
	}
	if project.DraftingOf(pr.Dir) != nil {
		return errors.New("it is still being made: stop it first")
	}
	(&job{pr: pr, o: Options{Dir: pr.Dir}}).finished()
	return nil
}

// Resume carries on with a draft that was stopped, whatever it was. The engine,
// the number of looks and the approval may be chosen anew.
func Resume(ctx context.Context, o Options) (*Result, error) {
	o.Resume = true
	u := UnfinishedOf(o.Dir)
	if u == nil { // finished, or made by an older version: go over it again
		if pr, err := project.Open(o.Dir); err == nil {
			if pl, err := pr.Plan(); err == nil && len(inParts(pl.Beats)) > 1 {
				return nil, errors.New("this video is finished. To make it longer: mascut extend " + o.Dir + ` "what comes next"`)
			}
		}
		o.Engine = cmp.Or(o.Engine, "claude")
		return FromAudio(ctx, o)
	}
	o.Idea, o.Script, o.Audio, o.Title, o.Seconds = u.Idea, u.Script, u.Audio, cmp.Or(o.Title, u.Title), u.Seconds
	o.Voice, o.Language, o.Sources = u.Voice, u.Lang, u.Sources
	o.Sounds, o.Music, o.Engine = o.Sounds || u.Sounds, cmp.Or(o.Music, u.Music), cmp.Or(o.Engine, u.Engine)
	if u.Extend {
		return Extend(ctx, o, u.After)
	}
	d, err := begin(o)
	if err != nil {
		return nil, err
	}
	defer d.close()
	return d.carryOn(ctx)
}

// carryOn goes on from what is there: the voice, only the script, or nothing.
func (d *job) carryOn(ctx context.Context) (*Result, error) {
	d.o.Resume = true
	if a := d.pl.Audio; a.Transcript != "" && len(d.pl.Beats) > 0 {
		if _, err := os.Stat(d.pr.Abs(a.Transcript)); err == nil {
			return d.make(ctx)
		}
	}
	if d.o.Audio != "" || d.o.Idea+d.o.Script == "" {
		d.o.Resume = false // the recording has to be listened to first
		return d.make(ctx)
	}
	script := d.o.Script
	if data, err := os.ReadFile(d.pr.ScriptPath()); err == nil && strings.TrimSpace(string(data)) != "" {
		script = strings.TrimSpace(string(data)) // written, and maybe corrected, before the stop
	}
	return d.tell(ctx, script)
}

// toLength is a wish for the length of the whole video, not of the new part.
var toLength = regexp.MustCompile(`(?i)\b(?:to|until it is|up to)\s+(?:be\s+)?(?:about\s+|around\s+)?(\d.*)$`)

// partLength is how long a new part should be.
func partLength(request string, now float64) float64 {
	if m := toLength.FindStringSubmatch(request); m != nil {
		if s, ok := lengthIn(m[1]); ok && s > now+5 && lengthWords.FindStringIndex(m[1])[0] == 0 {
			return s - now
		}
	}
	if s, ok := lengthIn(request); ok {
		return s
	}
	return 30
}

// PartLetters is about how many characters a new part will have, for showing
// what a paid voice will cost.
func PartLetters(o Options, pl *plan.Plan) int {
	if o.Script != "" {
		return len([]rune(o.Script))
	}
	if o.Seconds == 0 {
		o.Seconds = partLength(o.Idea, pl.Duration())
	}
	return int(o.Seconds * wordsPerSecond(pl.Audio.Language) * 6)
}

// PartVoice is who reads a new part: the voice of the video, or the one that
// was chosen for it. A person's recording can only go on with another one.
func PartVoice(pl *plan.Plan, chosen voice.Choice) (voice.Choice, error) {
	if chosen.Engine == "" && pl.Audio.Voice != nil {
		chosen = voice.Choice{Engine: pl.Audio.Voice.Engine, Voice: pl.Audio.Voice.Voice}
	}
	chosen.Language = cmp.Or(pl.Audio.Language, "en")
	if chosen.Engine == "" {
		return chosen, errors.New("a person speaks in this video. Give a recording of the new part, or choose a voice that reads it")
	}
	return chosen, nil
}

// Extend adds a part to a video that is there already: from a request, a
// finished script or a recording. It is written to fit in, read by the same
// voice and made like any draft, in a work folder. Only when it is done does it
// go into the video, after the named sentence, at the "start", or at the end.
// Nothing that was there changes.
func Extend(ctx context.Context, o Options, after string) (*Result, error) {
	if o.On == nil {
		o.On = func(agent.Event) {}
	}
	pr, err := project.Open(o.Dir)
	if err != nil {
		return nil, err
	}
	pl, err := pr.Plan()
	if err != nil {
		return nil, err
	}
	if len(pl.Beats) == 0 || pl.Audio.Narration == "" || pl.Audio.Transcript == "" {
		return nil, errors.New("this video has no voice yet, so there is nothing to add a part to. Make its first part with a script and a voice")
	}
	at, err := pipeline.PlaceOf(pl, after)
	if err != nil {
		return nil, err
	}
	if u := UnfinishedOf(pr.Dir); u != nil && !u.Extend {
		return nil, errors.New("this video is not finished yet. Carry on with it first: mascut create --resume " + o.Dir)
	}
	if strings.TrimSpace(o.Idea+o.Script+o.Audio) == "" {
		return nil, errors.New("say what the new part is about")
	}
	if o.Audio == "" {
		if o.Voice, err = PartVoice(pl, o.Voice); err != nil {
			return nil, err
		}
		if err := voice.Ready(o.Voice); err != nil {
			return nil, err
		}
	} else if _, err := os.Stat(o.Audio); err != nil {
		return nil, fmt.Errorf("no such audio file: %s", o.Audio)
	}
	if o.Script = strings.TrimSpace(o.Script); o.Script != "" {
		o.Seconds = float64(len(strings.Fields(o.Script))) / wordsPerSecond(pl.Audio.Language)
	} else if o.Seconds == 0 {
		o.Seconds = partLength(o.Idea, pl.Duration())
	}
	spec, err := plan.LookupFormat(pl.Format)
	if err != nil {
		return nil, err
	}
	lib, err := assets.Open(assets.DefaultDir())
	if err != nil {
		return nil, err
	}
	o.Dir, o.Language, o.OwnOnly = pr.Dir, pl.Audio.Language, pl.OwnOnly
	resume := o.Resume
	d := &job{o: o, pr: pr, pl: pl, lib: lib, pages: &sync.Mutex{}, spec: spec, slug: slugOf(pl.Title)}
	for id, a := range pl.Assets {
		if a.Kind == "character" {
			d.o.figure = id
		}
	}
	if err := os.MkdirAll(pr.Path(".mascut"), 0o755); err != nil {
		return nil, err
	}
	if d.work, err = os.MkdirTemp("", "mascut-draft-"); err != nil {
		return nil, err
	}
	defer d.close()
	if !resume {
		if err := os.RemoveAll(d.newPartDir()); err != nil {
			return nil, err
		}
		if err := d.remember(Unfinished{Extend: true, After: after}); err != nil {
			return nil, err
		}
	}
	d.o.On(agent.Event{Kind: "project", Text: pr.Dir})

	// Their files go into the project itself. Those of the first draft were
	// placed then, and none of them has to be seen again.
	old := map[string]bool{}
	for id := range pl.Assets {
		old[id] = true
	}
	if !resume {
		if err := d.takeIn(); err != nil {
			return nil, err
		}
	}
	if err := d.know(ctx); err != nil {
		return nil, err
	}
	s := d.under(d.newPartDir(), "")
	for _, f := range s.mine {
		f.Must = f.Must && !old[f.ID]
	}
	s.slug = slugOf(pl.Title + " more")
	s.o.Title, s.o.Music = pl.Title, "" // the music of the video plays on
	s.o.story = d.story(at)
	s.about = d.around(at, at, "This is a new part of a video that is there already.")
	s.o.On = func(e agent.Event) {
		if e.Kind == "plan" {
			e.Text = later(e.Text, at)
		}
		o.On(e)
	}
	if o.Idea == "" {
		s.o.Idea = o.Script
	} else if o.Script == "" {
		s.o.Idea = fmt.Sprintf("For a video called %q: %s", pl.Title, o.Idea)
	}
	if err := s.openPart(d, nil); err != nil {
		return nil, err
	}
	defer s.close()
	if WantsOwnOnly(o.Idea) && !s.pl.OwnOnly {
		s.ownOnly("As you asked")
	}
	r, err := s.carryOn(ctx)
	if err != nil {
		return nil, err
	}
	d.step("Putting the new part into the video")
	var names []string
	if err := pr.WithPlanLock(func() error {
		now, err := pr.Plan()
		if err != nil {
			return err
		}
		if names, err = pipeline.Insert(pr, now, s.pr, s.pl, after); err != nil {
			return err
		}
		if err := pipeline.Commit(pr, now); err != nil {
			return err
		}
		*d.pl = *now
		return d.writeScript()
	}); err != nil {
		return nil, err
	}
	for i := range r.Issues { // their sentences have other numbers in the video
		for j, b := range s.pl.Beats {
			if r.Issues[i].Beat == b.ID {
				r.Issues[i].Beat = names[j]
				break
			}
		}
	}
	d.addNotes(s)
	d.finished()
	d.step("The new part of %.0f seconds is in. The video is %s long now", s.pl.Duration(), clockOf(d.pl.Duration()))
	return &Result{Dir: pr.Dir, Title: d.pl.Title, Pace: validate.PaceOf(d.pl), Issues: r.Issues, Unused: r.Unused}, nil
}

// story is the narration so far, with the place of the new part, and the task.
func (d *job) story(at float64) string {
	var before, after []string
	for _, b := range d.pl.Beats {
		if b.Start < at-0.01 {
			before = append(before, b.Text)
		} else {
			after = append(after, b.Text)
		}
	}
	b, a := strings.Fields(strings.Join(before, " ")), strings.Fields(strings.Join(after, " "))
	head := ""
	if len(b) > 1500 { // a long video: its beginning and what leads up to the place
		head = strings.Join(b[:300], " ") + "\n[…]\n"
		b = b[len(b)-1200:]
	}
	a = a[:min(len(a), 600)]
	where := "It leads from the sentence before it to the sentence after it."
	switch {
	case len(before) == 0:
		where = "It is the new beginning of the video and leads to the sentence after it."
	case len(after) == 0:
		where = "It goes on where the video ended until now. If the last sentences there sound like a goodbye, pick that up in passing and go on. It is the new end of the video, so it closes it, unless the request says that more is to come."
	}
	return fmt.Sprintf(`This video is there already. Its narration, with the place where a new part goes:
<narration>
%s%s
[THE NEW PART]
%s
</narration>
Write only the new part, from this request:
<request>
%s
</request>
%s It is the same person who goes on talking: the same voice, pace and humour. No greeting, no summary, nothing told twice, and no word about this being a new part.`,
		head, strings.Join(b, " "), strings.Join(a, " "), d.o.Idea, where)
}

// addNotes adds the pictures, shots and sources of a new part to those that
// are written down for the video.
func (d *job) addNotes(s *job) {
	var b board
	if data, err := os.ReadFile(d.boardPath()); err == nil {
		_ = json.Unmarshal(data, &b)
	}
	b.Media = append(b.Media, s.needs...)
	if data, err := json.MarshalIndent(b, "", " "); err == nil {
		_ = os.WriteFile(d.boardPath(), data, 0o644)
	}
	for _, name := range []string{"storyboard.md", "sources.md"} {
		add, err := os.ReadFile(s.pr.Path(name))
		if err != nil {
			continue
		}
		old, _ := os.ReadFile(d.pr.Path(name))
		text := strings.TrimSpace(string(old)) + "\n\n" + strings.TrimSpace(strings.Replace(string(add), "# Sources", "# More sources", 1)) + "\n"
		if err := os.WriteFile(d.pr.Path(name), []byte(strings.TrimLeft(text, "\n")), 0o644); err != nil {
			d.logf("%s: %v", name, err)
		}
	}
}
