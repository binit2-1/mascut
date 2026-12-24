// Package draft makes a first video from nothing but a recording: it writes
// down the words, plans a shot for them, finds real pictures, and checks the
// result against the Fireship style until it passes.
//
// The AI only plans and judges. Mascut itself searches, downloads and edits.
package draft

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/align"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/audio"
	"github.com/wrenlyte/mascut/internal/character"
	"github.com/wrenlyte/mascut/internal/lipsync"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/news"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/transcript"
	"github.com/wrenlyte/mascut/internal/validate"
	"github.com/wrenlyte/mascut/internal/voice"
)

// Options say what to make.
type Options struct {
	Audio    string       // any audio or video file with the narration
	Idea     string       // FromIdea: what the video is about, in the user's words
	Script   string       // FromIdea: the finished script, read as it is; Idea is not needed then
	Seconds  float64      // FromIdea: how long; 0 reads it from the idea, or 45
	Voice    voice.Choice // FromIdea: who reads the script; empty is the free voice
	Language string       // of the recording and of the text on screen: en (or empty) or hi
	Dir      string       // new project folder
	Title    string       // empty: the AI names it
	Format   string
	Engine   string // claude | codex
	// Background is the video's background; BackgroundFile is a picture or
	// video of the person's own to use for it.
	Background     plan.Background
	BackgroundFile string
	Character      string   // id of a saved character that tells the story; empty: none
	Sounds         bool     // a few sound effects at the strongest moments
	Music          string   // a mood ("fun") or an audio file; empty: none
	OwnOnly        bool     // nothing from the internet: no memes, photos, logos or clips
	Resume         bool     // carry on with a draft that was stopped in Dir
	Looks          int      // how often to look at the finished frames and improve them
	Mine           []Mine   // the person's own pictures, clips and folders
	Sources        []string // links to articles the video must be built on
	On             func(agent.Event)
	// Ask puts a question to the person, such as for a link to an article that
	// could not be found. "" means they have none. Nil: nobody is there.
	Ask func(ctx context.Context, question string) (string, error)

	// Review stops for a person's approval; nil goes straight on.
	Review func(context.Context, Review) (Decision, error)

	files  bool     // the person gave files of their own
	wishes []string // changes the person asked for, which later rounds must keep
	figure string   // the character as an asset of this video
	script string   // FromIdea: what the voice was given to read
	story  string   // the narration a new part is written for, see Extend
}

// Result is the finished draft.
type Result struct {
	Dir    string
	Title  string
	Pace   validate.Pace
	Issues []validate.Issue // what the strict check still finds; empty is a pass
	Unused []string         // files of the person that fit nowhere
}

type board struct {
	Title string      `json:"title"`
	Names []name      `json:"names,omitempty"`
	Beats []plan.Beat `json:"beats"`
	Media []*need     `json:"media"`

	Sources []*source `json:"sources,omitempty"` // articles that were opened and are real

	Approved bool     `json:"approved,omitempty"` // the person agreed to the shots
	Wishes   []string `json:"wishes,omitempty"`
	Sounds   bool     `json:"sounds,omitempty"`
	Music    string   `json:"music,omitempty"`
}

type job struct {
	o         Options
	pr        *project.Project
	lib       *assets.Library
	pl        *plan.Plan
	words     []transcript.Word
	board     *board
	needs     []*need
	mine      media.List // the person's own files
	knows     bool       // they were looked at
	slug      string
	work      string
	videos    sync.Map // online videos already looked at
	noYouTube atomic.Bool
	noCut     atomic.Bool  // removing backgrounds takes too long here
	toldKeys  bool         // which sources are not connected was said
	refusals  atomic.Int32 // videos YouTube refused in a row
	cut       sync.Mutex
	placing   sync.Mutex // one batch at a time writes the plan
	pages     *sync.Mutex
	hearing   chan struct{} // closed when the mouth of the character is worked out
	log       *os.File
	logMu     sync.Mutex

	spec    plan.FormatSpec
	sources []*source
	heads   []news.Item       // what the news search listed
	refused map[string]error  // links that did not open
	unreal  map[string]string // cards nobody could confirm, and what to tell the AI
	news    bool              // the video is about recent events
	single  bool              // looking for a few pictures only: no draft is being made
	asked   int

	over    *job           // the video this is a part of, see parts.go
	unfound map[string]int // how often a picture of a name was looked for in vain
	awake   func()         // lets the computer sleep again
	label   string         // "Part 2 of 8. "
	about   string         // tells the AI what is around the part
	slice   bool           // the part is a piece of a longer narration

	looked bool // articles were searched for
}

// top is the job of the whole video.
func (d *job) top() *job {
	for d.over != nil {
		d = d.over
	}
	return d
}

// name is the part's place in the video, before each step.
func (d *job) name() string {
	if d.over == nil {
		return d.label
	}
	return d.over.name() + d.label
}

func (d *job) step(f string, a ...any) {
	text := d.name() + fmt.Sprintf(f, a...)
	d.logf("== %s", text)
	if d.pr != nil && !d.single {
		p := project.Drafting{Step: text}
		d.placing.Lock()
		if d.board != nil {
			p.Have, p.Need = d.count()
		}
		d.placing.Unlock()
		project.SetDrafting(d.top().pr.Dir, &p)
	}
	d.o.On(agent.Event{Kind: "step", Text: text})
}

// FromAudio makes the project and its first draft.
func FromAudio(ctx context.Context, o Options) (*Result, error) {
	d, err := begin(o)
	if err != nil {
		return nil, err
	}
	defer d.close()
	return d.make(ctx)
}

// begin opens or makes the project folder, so it can be watched from the start.
func begin(o Options) (*job, error) {
	if o.On == nil {
		o.On = func(agent.Event) {}
	}
	spec, err := plan.LookupFormat(o.Format)
	if err != nil {
		return nil, err
	}
	lib, err := assets.Open(assets.DefaultDir())
	if err != nil {
		return nil, err
	}
	d := &job{o: o, lib: lib, pages: &sync.Mutex{}, spec: spec}
	if o.Resume {
		if d.pr, err = project.Open(o.Dir); err == nil {
			if d.pl, err = d.pr.Plan(); err == nil {
				o.Language = cmp.Or(d.pl.Audio.Language, o.Language)
				own := o.OwnOnly
				o.OwnOnly = d.pl.OwnOnly
				d.o = o
				d.spec, err = plan.LookupFormat(d.pl.Format)
				if own {
					d.ownOnly("")
				}
			}
		}
	} else {
		err = d.create()
	}
	if err != nil {
		return nil, err
	}
	for id, a := range d.pl.Assets {
		if a.Kind == "character" {
			d.o.figure = id
		}
	}
	d.slug = slugOf(d.pl.Title)
	if err := os.MkdirAll(d.pr.Path(".mascut"), 0o755); err != nil {
		return nil, err
	}
	if d.work, err = os.MkdirTemp("", "mascut-draft-"); err != nil {
		return nil, err
	}
	if !o.Resume {
		if err := d.remember(Unfinished{}); err != nil {
			return nil, err
		}
	}
	o.On(agent.Event{Kind: "project", Text: d.pr.Dir})
	d.awake = proc.StayAwake("Making a video")
	return d, nil
}

// person waits for an answer. The computer may sleep until it comes.
func (d *job) person(answer func()) {
	t := d.top()
	if t.awake != nil {
		t.awake()
	}
	answer()
	t.awake = proc.StayAwake("Making a video")
}

func (d *job) close() {
	if d.awake != nil {
		d.awake()
	}
	os.RemoveAll(d.work)
	if d.over == nil {
		project.SetDrafting(d.pr.Dir, nil)
	}
	if d.log != nil {
		d.log.Close()
	}
}

// make turns the recording into the finished draft.
func (d *job) make(ctx context.Context) (*Result, error) {
	o, spec, pr, pl := d.o, d.spec, d.pr, d.pl
	var err error
	if !o.Resume {
		if err := d.listen(); err != nil {
			return nil, err
		}
	}
	if d.words, err = transcript.Load(pr.Abs(pl.Audio.Transcript)); err != nil {
		return nil, err
	}
	total := pl.Duration()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	times := wordTimes(pl.Beats, d.words)
	if err := d.know(ctx); err != nil {
		return nil, err
	}
	if list := inParts(pl.Beats); len(list) > 1 {
		return d.makeParts(ctx, list)
	}
	if !d.load() {
		if !d.looked && !d.slice { // an idea was looked up before its script was written
			var said []string
			for _, b := range pl.Beats {
				said = append(said, b.Text)
			}
			if err := d.research(ctx, strings.Join(said, " ")); err != nil {
				return nil, err
			}
		}
		d.step("Planning the shots for %d sentences, %.0f seconds", len(pl.Beats), total)
		b, err := d.ask(ctx, agent.Request{Prompt: storyboardPrompt(d.o, spec, times, d.about+d.brief(false)+d.mineText()), Web: true, Effort: "medium"})
		if err != nil {
			return nil, fmt.Errorf("the storyboard failed: %w", err)
		}
		d.strip(b)
		d.board = &board{Title: b.Title, Names: b.Names, Beats: pl.Beats, Sounds: o.Sounds, Music: o.Music, Wishes: o.wishes}
		d.merge(b)
		if err := d.complete(ctx, times); err != nil {
			return nil, err
		}
		if err := d.approve(ctx, times); err != nil {
			return nil, err
		}
		d.act(ctx, nil)
		if err := d.writeShots(); err != nil {
			return nil, err
		}
		if o.Title == "" && b.Title != "" {
			pl.Title = b.Title
			if err := pr.Save(pl); err != nil {
				return nil, err
			}
		}
		d.o.On(agent.Event{Kind: "plan", Text: d.outline()})
	}
	if err := d.reviewShots(ctx, times); err != nil {
		return nil, err
	}
	d.recut()
	if err := d.collect(ctx); err != nil {
		return nil, err
	}
	issues, err := d.pass(ctx, times)
	if err != nil {
		return nil, err
	}
	looks := o.Looks
	if looks > 0 && !agent.Sees(o.Engine, "") {
		d.step("%s cannot look at pictures with this model, so only the style check goes over the draft", agent.Name(o.Engine))
		looks = 0
	}
	for i := range looks {
		d.step("Watching the draft, round %d", i+1)
		images, err := d.frames(ctx)
		if err != nil {
			return nil, err
		}
		b, err := d.ask(ctx, agent.Request{Prompt: watchPrompt(d.o, d.board, times, d.inventory()), Images: images, Effort: "medium"})
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			d.logf("look: %v", err)
			break
		}
		if len(b.Beats) == 0 {
			break
		}
		// Keep the round only if it still passes the check.
		oldBoard, oldNeeds, oldPlan := *d.board, d.needs, d.pl.Beats
		oldBoard.Beats = append([]plan.Beat{}, d.board.Beats...)
		d.step("Improving %d sentences", len(b.Beats))
		d.merge(b)
		d.act(ctx, d.recast(b))
		if err := d.collect(ctx); err != nil {
			return nil, err
		}
		next, err := d.pass(ctx, times)
		if err != nil {
			return nil, err
		}
		if len(next) > len(issues) {
			d.logf("round %d made it worse (%d > %d issues): undone", i+1, len(next), len(issues))
			d.board, d.needs, d.pl.Beats = &oldBoard, oldNeeds, oldPlan
			if err := d.save(); err != nil {
				return nil, err
			}
			break
		}
		issues = next
	}
	return d.conclude(issues, func() { d.finish(ctx) })
}

// conclude writes down the sources and adds the sounds: the last steps of a
// draft, short or long.
func (d *job) conclude(issues []validate.Issue, sounds func()) (*Result, error) {
	if d.hearing != nil {
		<-d.hearing
	}
	if err := d.writeReferences(); err != nil {
		return nil, err
	}
	sounds()
	unused := d.unusedMine()
	if len(unused) > 0 && d.over == nil {
		d.step("Not used, because nothing in the video is about it: %s", strings.Join(unused, ", "))
	}
	pace := validate.PaceOf(d.pl)
	if len(issues) == 0 {
		d.step("Passed the style check: %d shots, a change every %.1fs", pace.Shots, pace.Change)
	} else {
		d.step("Draft ready, with %d things to check by hand", len(issues))
	}
	if d.over == nil {
		d.finished()
	}
	return &Result{Dir: d.pr.Dir, Title: d.pl.Title, Pace: pace, Issues: issues, Unused: unused}, nil
}

// create makes the project folder.
func (d *job) create() error {
	name := d.o.Title
	if d.o.Idea == "" {
		if _, err := os.Stat(d.o.Audio); err != nil {
			return fmt.Errorf("no such audio file: %s", d.o.Audio)
		}
	} else if name == "" {
		words := strings.Fields(d.o.Idea)
		name = strings.Join(words[:min(8, len(words))], " ")
	}
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(d.o.Audio), filepath.Ext(d.o.Audio))
	}
	var err error
	if d.pr, d.pl, err = project.Create(d.o.Dir, name, d.o.Format, ""); err != nil {
		return err
	}
	if d.pl.OwnOnly = d.o.OwnOnly; d.o.OwnOnly {
		if err := d.pr.Save(d.pl); err != nil {
			return err
		}
	} else if WantsOwnOnly(d.o.Idea) && d.o.Script == "" {
		d.ownOnly("As you asked")
		if err := d.pr.Save(d.pl); err != nil {
			return err
		}
	}
	if err := d.setBackground(); err != nil {
		return err
	}
	if err := d.takeIn(); err != nil {
		return err
	}
	if d.o.Character != "" {
		if _, err := character.Use(d.o.Character, d.pr.Dir, d.pl); err != nil {
			return fmt.Errorf("the character: %w", err)
		}
		if err := d.pr.Save(d.pl); err != nil {
			return err
		}
	}
	return os.MkdirAll(d.pr.Path(".mascut"), 0o755)
}

func (d *job) setBackground() error {
	b := d.o.Background
	b.Color = plan.NamedColour(b.Color)
	if file := d.o.BackgroundFile; file != "" {
		lib, err := assets.ForProject(d.pr.Dir, d.pl)
		if err != nil {
			return err
		}
		e, err := lib.AddFile(file, assets.AddOptions{ID: lib.MakeID("my background")})
		if err != nil {
			return fmt.Errorf("the background: %w", err)
		}
		assets.Keep(d.pl, e)
		b.Asset = e.ID
	}
	if msg := b.Problem(d.pl.Assets); msg != "" {
		return errors.New(msg)
	}
	if b.Asset == "" && (b.Color == "" || b.Color == plan.Grid) {
		return nil
	}
	d.pl.Background = &b
	return d.pr.Save(d.pl)
}

// listen cleans the voice, writes down its words and cuts them into beats.
func (d *job) listen() error {
	d.step("Cleaning up the voice")
	a := &d.pl.Audio
	a.Narration, a.Transcript, a.Language = "audio/narration.wav", "audio/transcript.json", d.o.Language
	if err := pipeline.ImportNarration(d.o.Audio, d.pr.Abs(a.Narration), audio.Natural); err != nil {
		return err
	}
	d.step("Writing down every word")
	if err := pipeline.Transcribe(d.pr, d.pl, ""); err != nil {
		return err
	}
	words, err := transcript.Load(d.pr.Abs(a.Transcript))
	if err != nil {
		return err
	}
	// The script knows how the words are spelled; whisper knows when they come.
	if d.o.script != "" && len(words) > 0 {
		words = align.Words(d.o.script, words)
		data, err := json.MarshalIndent(words, "", " ")
		if err == nil {
			err = os.WriteFile(d.pr.Abs(a.Transcript), data, 0o644)
		}
		if err != nil {
			return err
		}
	}
	total, err := run.Duration(d.pr.Abs(a.Narration))
	if err != nil {
		return err
	}
	if d.pl.Beats = Beats(words, round(total)); len(d.pl.Beats) == 0 {
		return errors.New("no speech was found in this file")
	}
	if d.o.figure != "" {
		if lipsync.Installed() == "" {
			d.step("Getting the lip-sync tool, only this once")
		}
		d.hearing = make(chan struct{})
		audio := *d.pl // the plan changes while the voice is listened to
		go func() { defer close(d.hearing); pipeline.Sounds(d.pr, &audio, true) }()
	}
	// From here on the project can be opened: an empty stage and the voice,
	// until the pictures are in.
	for i := range d.pl.Beats {
		d.pl.Beats[i].Visual.Type = "plain"
	}
	return d.pr.Save(d.pl)
}

// The storyboard is kept in the project, so a stopped draft can carry on.
func (d *job) boardPath() string { return d.pr.Path(".mascut", "storyboard.json") }

func (d *job) load() bool {
	data, err := os.ReadFile(d.boardPath())
	if err != nil || !d.o.Resume {
		return false
	}
	var b board
	if json.Unmarshal(data, &b) != nil || len(b.Beats) == 0 {
		return false
	}
	d.board, d.needs, d.sources = &b, b.Media, b.Sources
	d.lendMine()
	if d.o.OwnOnly {
		d.board.Names = nil
		d.drawnOnly()
	}
	d.o.wishes = b.Wishes
	b.Approved = b.Approved || d.begun()
	for _, n := range d.needs {
		n.Lost = false // worth another try
	}
	d.step("Carrying on with the storyboard made before")
	return true
}

func (d *job) keep() {
	data, err := json.MarshalIndent(board{Title: d.board.Title, Names: d.board.Names, Beats: d.board.Beats, Media: d.needs, Sources: d.sources,
		Approved: d.board.Approved, Wishes: d.board.Wishes, Sounds: d.board.Sounds, Music: d.board.Music}, "", " ")
	if err == nil {
		err = os.WriteFile(d.boardPath(), data, 0o644)
	}
	if err != nil {
		d.logf("keep the storyboard: %v", err)
	}
}

// ask sends a storyboard question and reads the answer, once more if the
// JSON is broken.
func (d *job) ask(ctx context.Context, r agent.Request) (*board, error) {
	r.Engine, r.System = d.o.Engine, d.o.standing()
	var last error
	for range 2 {
		answer, err := agent.Ask(ctx, r, func(e agent.Event) {
			if e.Kind != "text" {
				d.o.On(e)
			}
		})
		if err != nil {
			return nil, err
		}
		var b board
		if last = agent.Read(answer, &b); last == nil {
			return &b, nil
		}
		d.logf("unreadable answer: %v\n%s", last, answer)
		r.Prompt += fmt.Sprintf("\n\nYour last answer was not valid JSON (%v). Send the whole JSON object again.", last)
	}
	return nil, last
}

// complete asks for the sentences an answer left out or broke off before, and
// only for those.
func (d *job) complete(ctx context.Context, times string) error {
	for range 2 {
		var open []string
		for _, b := range d.board.Beats {
			if b.Visual.Type == "plain" && len(b.Shots)+len(b.Overlays) == 0 {
				open = append(open, b.ID+" has no shots yet: plan them like the others")
			}
		}
		if len(open) == 0 {
			return nil
		}
		d.step("Planning %d more sentences", len(open))
		b, err := d.ask(ctx, agent.Request{Prompt: editPrompt(d.o, d.board, times, d.inventory(), "The storyboard is not complete. Write the beats in the list, and change nothing else.", open), Effort: "medium"})
		if err != nil {
			return err
		}
		d.merge(b)
	}
	return nil
}

// merge takes over changed beats and new pictures. Times stay ours.
func (d *job) merge(b *board) {
	d.strip(b)
	for _, nb := range b.Beats {
		for i := range d.board.Beats {
			old := &d.board.Beats[i]
			if old.ID != nb.ID || nb.Visual.Type == "" {
				continue
			}
			nb.Start, nb.End = old.Start, old.End
			if strings.TrimSpace(nb.Text) == "" {
				nb.Text = old.Text
			}
			*old = nb
		}
	}
	for _, n := range b.Media {
		n.Key = strings.TrimPrefix(n.Key, "@")
		if n.How == own { // listed although it is there already
			continue
		}
		known := false
		for i, o := range d.needs {
			if o.Key == n.Key {
				known = true
				if o.Lost { // asked for again, with other words
					d.needs[i] = n
				}
			}
		}
		if !known && n.Key != "" {
			d.needs = append(d.needs, n)
		}
	}
	d.keep()
}

// pass turns the storyboard into the plan and has it corrected until the
// strict check is happy, at most three times.
func (d *job) pass(ctx context.Context, times string) ([]validate.Issue, error) {
	var best []validate.Issue
	var bestBeats []plan.Beat
	for round := range 4 {
		if err := d.confirm(ctx); err != nil {
			return nil, err
		}
		missing := d.assemble()
		missing = append(missing, d.showNames()...)
		missing = append(missing, d.wantedMine()...)
		d.fill()
		if err := d.arrange(ctx); err != nil {
			return nil, err
		}
		d.lib.Resolve(d.pl) // the check counts GIFs and cutouts by their files
		issues := append(possible(validate.Fireship(d.pl)), errorsOf(validate.Check(d.pl, validate.Defaults()))...)
		if bestBeats == nil || len(issues)+len(missing) < len(best) {
			best, bestBeats = issues, append([]plan.Beat{}, d.pl.Beats...)
		}
		if err := d.save(); err != nil {
			return nil, err
		}
		list := append(missing, messages(issues)...)
		d.logf("check %d: %d problems\n%s", round+1, len(list), strings.Join(list, "\n"))
		if len(list) == 0 {
			return nil, nil
		}
		if round == 3 {
			break
		}
		d.step("Fixing %d problems the style check found", len(list))
		b, err := d.ask(ctx, agent.Request{Prompt: revisePrompt(d.o, d.board, times, d.inventory(), list), Effort: "low", Tier: agent.Fast})
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			d.logf("fix: %v", err)
			break
		}
		d.merge(b)
		d.act(ctx, d.recast(b))
		if err := d.collect(ctx); err != nil {
			return nil, err
		}
	}
	d.pl.Beats = bestBeats
	return best, d.save()
}

func errorsOf(is []validate.Issue) []validate.Issue {
	var out []validate.Issue
	for _, i := range is {
		if i.Level == validate.Error {
			out = append(out, i)
		}
	}
	return out
}

func (d *job) save() error {
	d.keep()
	d.lib.Resolve(d.pl)
	if err := d.writeScript(); err != nil {
		return err
	}
	return d.pr.Save(d.pl)
}

func (d *job) writeScript() error {
	var script []string
	for _, b := range d.pl.Beats {
		script = append(script, b.Text)
	}
	return os.WriteFile(d.pr.ScriptPath(), []byte(strings.Join(script, "\n")+"\n"), 0o644)
}

// assemble writes the storyboard into the plan with real asset ids, and
// tidies what an AI typically gets slightly wrong. It returns what is missing.
func (d *job) assemble() []string {
	ids := map[string]*need{}
	for _, n := range d.needs {
		ids[n.Key] = n
	}
	var missing []string
	d.pl.Beats = nil
	for _, src := range d.board.Beats {
		b := clone(src)
		length := b.End - b.Start
		resolve := func(ref *string, what string) bool {
			if *ref == "" {
				return true
			}
			key := strings.TrimPrefix(*ref, "@")
			if n := ids[key]; n != nil && n.Asset != "" {
				*ref = n.Asset
				return true
			}
			missing = append(missing, fmt.Sprintf("%s: the picture @%s for the %s could not be found: use another picture or another idea that still shows what the words say, not something merely connected with it", b.ID, key, what))
			*ref = ""
			return false
		}
		fix := func(v *plan.Visual) bool {
			ok := resolve(&v.Asset, v.Type+" shot") && resolve(&v.Vs, "logo")
			resolve(&v.Bg, "background")
			if b := v.Backdrop; b != nil && b.Asset != "" && !resolve(&b.Asset, "background") && b.Color == "" {
				v.Backdrop = nil
			}
			for i, c := range v.Cards {
				if why := d.unreal[cardKey(c)]; why != "" && quotes(c) {
					missing = append(missing, b.ID+": "+why)
					ok = false
				}
				resolve(&v.Cards[i].Avatar, "avatar")
			}
			if n := d.byAsset(v.Asset); n != nil {
				switch {
				case n.How == own:
					d.fitMine(v, n, length)
				case n.How == "record":
					d.fitFilm(v, n, length)
				case n.clear() && v.Type != "logo":
					v.Type, v.Trim = "cutout", nil
				case n.How == "footage" || n.How == "meme":
					if v.Type == "image" || v.Type == "footage" && n.How == "meme" {
						v.Type = "clip"
					}
					b.Commentary = true
					v.Trim = nil // the clip was cut to fit when it was fetched
				case v.Type == "footage" || v.Type == "clip":
					v.Type = "image"
				}
			}
			return ok
		}
		vs := b.Visuals()
		var kept []plan.Shot
		for _, s := range vs {
			s.At = d.snap(b, s.At)
			if s.At >= length-0.3 || len(kept) > 0 && s.At < kept[len(kept)-1].At+0.3 {
				continue
			}
			if !fix(&s.Visual) {
				if len(kept) > 0 {
					continue // the shot before it stays on
				}
				s.Visual = plan.Visual{Type: "plain"} // see fill
			}
			if len(kept) == 1 && kept[0].Visual.Type == "plain" && vs[0].Visual.Type != "plain" {
				s.At, kept = 0, nil // it takes over from the shot whose picture is missing
			}
			kept = append(kept, s)
		}
		b.Visual, b.Shots = kept[0].Visual, kept[1:]
		var overlays []plan.Overlay
		for _, o := range b.Overlays {
			if o.Type == "character" {
				if d.o.figure == "" || o.At > length-0.35 {
					continue
				}
				o.Asset, o.Exit, o.Text = d.o.figure, orText(o.Exit, "bottom"), ""
				if !slices.Contains(plan.Moods, o.Mood) {
					o.Mood = "explaining"
				}
				o.At = d.snap(b, o.At)
				if d.spec.Width > d.spec.Height && o.X != 0 { // it faces the content
					o.Flip = o.X > 55
				}
				overlays = append(overlays, o)
				continue
			}
			if o.At > length-0.35 {
				continue
			}
			if n := ids[strings.TrimPrefix(o.Asset, "@")]; o.Type == "image" && n != nil && n.Lost {
				d.logf("%s: goes without @%s", b.ID, n.Key) // the check says so if too little is left
				continue
			}
			if !resolve(&o.Asset, o.Type+" overlay") {
				continue
			}
			o.At = d.onWord(b, o)
			// An overlay belongs to the shot it was made for.
			for i, s := range kept {
				if end := length; o.At >= s.At-0.05 && (i+1 == len(kept) || o.At < kept[i+1].At-0.05) {
					if i+1 < len(kept) {
						end = kept[i+1].At
					}
					if o.Dur == 0 || o.At+o.Dur > end {
						o.Dur = round(max(0.4, end-o.At))
					}
				}
			}
			overlays = append(overlays, o)
		}
		b.Overlays = oneFigure(overlays, kept, length)
		d.pl.Beats = append(d.pl.Beats, b)
	}
	return missing
}

// oneFigure gives every appearance of the character its end: when it changes
// its mood, or with the shot it began on. It is never on screen twice.
func oneFigure(list []plan.Overlay, shots []plan.Shot, length float64) []plan.Overlay {
	slices.SortStableFunc(list, func(a, b plan.Overlay) int { return cmp.Compare(a.At, b.At) })
	var out []plan.Overlay
	last := -1
	for _, o := range list {
		if o.Type == "character" {
			end := length
			if o.Dur > 0 {
				end = min(length, o.At+o.Dur)
			} else {
				for _, s := range shots {
					if s.At > o.At+0.8 { // a mood needs time to be read
						end = s.At
						break
					}
				}
			}
			for _, s := range shots { // no flash of it over the next shot
				if s.At < end && end-s.At < 0.35 && s.At > o.At+0.3 {
					end = s.At
				}
			}
			if last >= 0 {
				before := &out[last]
				if o.At-before.At < 0.35 { // too short to be seen
					before.Dur = round(max(before.Dur, end-before.At))
					continue
				}
				if gap := o.At - before.At - before.Dur; gap < 0.35 { // no blink between two moods
					before.Dur, before.Exit = round(o.At-before.At), ""
				}
			}
			// It walks off only when the shot goes on without it. Before a cut
			// that would leave the shot empty.
			if end > length-0.1 || slices.ContainsFunc(shots, func(s plan.Shot) bool { return math.Abs(s.At-end) < 0.1 }) {
				o.Exit = ""
			}
			o.Dur = round(end - o.At)
			last = len(out)
		}
		out = append(out, o)
	}
	return out
}

func orText(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func (d *job) byAsset(id string) *need {
	for _, n := range d.needs {
		if id != "" && n.Asset == id {
			return n
		}
	}
	return nil
}

// snap moves a cut onto the word it was meant for.
func (d *job) snap(b plan.Beat, at float64) float64 {
	if at <= 0 {
		return 0
	}
	best, dist := at, 0.2
	for _, w := range d.words {
		if t := w.Start - b.Start; math.Abs(t-at) < dist {
			best, dist = t, math.Abs(t-at)
		}
	}
	return round(max(0, best))
}

// frames renders one frame per shot and tiles them for the AI.
func (d *job) frames(ctx context.Context) ([]string, error) {
	var ts []float64
	var outs, labels []string
	for _, b := range d.pl.Beats {
		if d.hides(b) {
			continue
		}
		vs := b.Visuals()
		for i, s := range vs {
			end := b.End - b.Start
			if i+1 < len(vs) {
				end = vs[i+1].At
			}
			// Late in the shot, when its stickers have arrived.
			t := b.Start + s.At + (end-s.At)*0.8
			ts = append(ts, t)
			outs = append(outs, filepath.Join(d.work, fmt.Sprintf("frame-%03d.png", len(ts))))
			labels = append(labels, fmt.Sprintf("%s +%.1fs", b.ID, s.At))
		}
	}
	if err := pipeline.StillsContext(ctx, d.pr, d.pl, ts, outs); err != nil {
		return nil, fmt.Errorf("draw the draft: %w", err)
	}
	var sheets []string
	for i := 0; i < len(outs); i += 9 {
		to := min(i+9, len(outs))
		png := filepath.Join(d.work, fmt.Sprintf("draft-%d.png", i/9+1))
		if err := pipeline.Sheet(outs[i:to], labels[i:to], 3, png); err != nil {
			return nil, err
		}
		jpg := strings.TrimSuffix(png, ".png") + ".jpg"
		if err := run.FFmpeg("-i", png, "-q:v", "4", jpg); err != nil {
			return nil, err
		}
		sheets = append(sheets, jpg)
	}
	return sheets, nil
}

func clone(b plan.Beat) plan.Beat {
	data, _ := json.Marshal(b)
	var c plan.Beat
	_ = json.Unmarshal(data, &c)
	return c
}

func slugOf(s string) string {
	s = strings.Trim(badKey.ReplaceAllString(strings.ToLower(s), "-"), "-")
	return strings.Trim(s[:min(14, len(s))], "-")
}
