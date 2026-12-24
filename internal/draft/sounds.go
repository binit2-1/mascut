package draft

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/sound"
)

var (
	wantSounds = regexp.MustCompile(`(?i)\b(sound effects?|sfx|with sounds?)\b`)
	noSounds   = regexp.MustCompile(`(?i)\b(no|without|avoid|don'?t (use|add|want)|zero|bina)\s+(any\s+|the\s+)*(sound effects?|sfx|sounds?)\b`)
)

// WantsSounds reports whether a request asks for sound effects in plain words.
func WantsSounds(request string) bool {
	return wantSounds.MatchString(noSounds.ReplaceAllString(request, " "))
}

// effectsPerSecond is how many sound effects a draft may get at most.
const effectsPerSecond = 1.0 / 15

// finish adds what the person asked to hear: a few sound effects and music.
// The video is complete without them, so nothing here stops it.
func (d *job) finish(ctx context.Context) {
	if d.board != nil { // chosen before the draft was stopped and resumed
		d.o.Sounds = d.o.Sounds || d.board.Sounds
		if d.o.Music == "" {
			d.o.Music = d.board.Music
		}
	}
	if d.o.Sounds || WantsSounds(d.o.Idea) {
		d.effects(ctx)
	}
	d.music()
}

func (d *job) music() {
	if d.o.Music != "" && d.pl.Audio.Music == "" {
		what := d.o.Music
		if !strings.Contains(what, ".") {
			songs := sound.Songs(what)
			if len(songs) == 0 || d.pl.OwnOnly {
				d.step("No music: %s", map[bool]string{true: "this video uses nothing from the internet", false: "no song fits “" + what + "”"}[d.pl.OwnOnly])
				return
			}
			what = songs[0].ID
		}
		d.step("Adding quiet music")
		pl, _, err := pipeline.SetMusic(d.pr, what, 0)
		if err != nil {
			d.step("Went on without music: %v", err)
			return
		}
		d.pl = pl
	}
}

type effect struct {
	Beat  string  `json:"beat"`
	Word  string  `json:"word"`
	Sound string  `json:"sound"`
	Hush  float64 `json:"hush"`
	Why   string  `json:"why"`
}

// effects asks for the two or three moments that deserve a sound and puts
// them in, each only if it breaks none of the rules.
func (d *job) effects(ctx context.Context) {
	most := max(1, int(d.pl.Duration()*effectsPerSecond))
	d.step("Choosing at most %d sound effects", most)
	show := map[string]string{}
	for _, n := range d.needs {
		if n.Asset != "" {
			show[n.Asset] = n.Show
		}
	}
	var list strings.Builder
	for _, b := range d.pl.Beats {
		var see []string
		for _, s := range b.Visuals() {
			see = append(see, firstOf(show[s.Visual.Asset], s.Visual.Text, s.Visual.Type))
		}
		for _, o := range b.Overlays {
			see = append(see, firstOf(show[o.Asset], o.Mood, o.Text, o.Type))
		}
		fmt.Fprintf(&list, "%s: %s (on screen: %s)\n", b.ID, b.Text, strings.Join(see, "; "))
	}
	var r struct {
		Sounds []effect `json:"sounds"`
	}
	err := d.small(ctx, agent.Request{Tier: agent.Fast, Effort: "low", Prompt: fmt.Sprintf(`This is a finished short video, sentence by sentence:
<video>
%s</video>
Choose where a sound effect makes it funnier or clearer: at most %d, fewer is better, none is fine. The voice and the pictures carry the video.
- Only right after a punchline, a fail or a reveal, never only because a word names something that makes a noise.
- The sound says the same as the picture that is on screen at that moment.
- At least 4 seconds between two. No sound twice, unless it counts the items of a list.
- "word" is the last word or two before the sound, copied from the sentence. The end of a sentence is best.
- "hush" stops the music for up to 1.5 seconds. Only for the one strongest joke, else 0.
Sounds:
%sAnswer with only JSON: {"sounds":[{"beat":"b04","word":"one mouth","sound":"sfx:buzzer","hush":0,"why":"the plan fails"}]}`, list.String(), most, sound.Menu())}, &r)
	if err != nil {
		d.logf("sounds: %v", err)
		return
	}
	n := 0
	for _, e := range r.Sounds {
		if n == most {
			break
		}
		if !strings.HasPrefix(e.Sound, sound.Prefix) {
			e.Sound = sound.Prefix + e.Sound
		}
		if err := d.addEffect(e); err != nil {
			d.logf("sound %+v: %v", e, err)
			continue
		}
		n++
	}
	if err := d.pr.Save(d.pl); err != nil {
		d.logf("sounds: %v", err)
	}
	d.step("Added %d sound effects", n)
}

func (d *job) addEffect(e effect) error {
	was := map[string][]plan.Sound{}
	for _, b := range d.pl.Beats {
		was[b.ID] = append([]plan.Sound{}, b.Sounds...)
	}
	// Full length first; if that covers words, short, and then quiet.
	soft := 0.18
	var why error
	for _, s := range []plan.Sound{{}, {Dur: 0.6}, {Gain: &soft}} {
		s.Asset, s.Hush = e.Sound, min(max(e.Hush, 0), 1.5)
		edits, err := pipeline.PlaceSounds(d.pr, d.pl, []plan.Edit{{Op: "insert", Ref: plan.Ref{Beat: e.Beat}, Word: e.Word, Sound: &s}})
		if err != nil {
			return err
		}
		if _, err := d.pl.ApplyAll(edits); err != nil {
			return err
		}
		issues := pipeline.SoundIssues(d.pr, d.pl)
		if len(issues) == 0 {
			return nil
		}
		why = fmt.Errorf("%s", issues[0].Msg)
		for i := range d.pl.Beats {
			d.pl.Beats[i].Sounds = was[d.pl.Beats[i].ID]
		}
	}
	return why
}
