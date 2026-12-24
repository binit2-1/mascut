package pipeline

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/align"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// beforePath holds the word times the timeline was made for, while a new
// recording waits for Sync.
func beforePath(pr *project.Project) string { return pr.Path(".mascut", "words-before.json") }

// KeepTimes remembers when each word was said before the narration or its
// transcript is replaced. Sync needs both to move the pictures along.
func KeepTimes(pr *project.Project, pl *plan.Plan) {
	if pl.Audio.Transcript == "" || fileExists(beforePath(pr)) {
		return
	}
	data, err := os.ReadFile(pr.Abs(pl.Audio.Transcript))
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(beforePath(pr)), 0o755) == nil {
		_ = os.WriteFile(beforePath(pr), data, 0o644)
	}
}

// follow moves the timeline from the old recording's words to the new ones.
// It does nothing when the timeline was not made for the old words.
func follow(pl *plan.Plan, heard, now []transcript.Word) {
	was := align.Words(align.ScriptOf(pl), heard)
	if len(was) == 0 || len(was) != len(now) || !timedTo(pl, was) {
		return
	}
	var knots []plan.Knot
	add := func(from, to float64) {
		if n := len(knots); n > 0 && (from < knots[n-1].From+0.02 || to < knots[n-1].To) {
			return
		}
		knots = append(knots, plan.Knot{From: from, To: to})
	}
	for i := range was {
		add(was[i].Start, now[i].Start)
	}
	last := len(was) - 1
	add(was[last].End, now[last].End)
	pl.Retime(knots)
}

// timedTo reports whether the sentences start where these words do.
func timedTo(pl *plan.Plan, words []transcript.Word) bool {
	k, seen, fit := 0, 0, 0
	for i, b := range pl.Beats {
		if i > 0 && !b.Locked && k < len(words) {
			seen++
			if math.Abs(b.Start-words[k].Start) < 0.15 {
				fit++
			}
		}
		k += len(strings.Fields(b.Text))
	}
	return pl.Duration() > 0 && fit*10 >= seen*7
}

// Recorded is what a new recording changed, for the person and for any agent.
type Recorded struct {
	Seconds float64  `json:"seconds"`
	Moved   bool     `json:"moved"`   // pictures and faces moved with their words
	Dropped []string `json:"dropped"` // sentences taken out because they were not said
	Check   []string `json:"check"`   // sentences that may be unclear or worded differently
}

// String is the report in plain words.
func (r Recorded) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "The new recording is in: %.1f s.", r.Seconds)
	if r.Moved {
		b.WriteString(" Every picture and face moved with its word; nothing was planned again.")
	}
	for _, d := range r.Dropped {
		fmt.Fprintf(&b, "\nTaken out, because it was not said: %s", d)
	}
	for _, c := range r.Check {
		fmt.Fprintf(&b, "\nPlease listen: %s", c)
	}
	return b.String()
}

// NewRecording puts a person's recording into the project. It cleans it,
// finds every word, takes out sentences that were not said and moves pictures
// and faces along with their words. The recording gets new file names, so undo
// brings the old voice back. clean is audio.Natural, audio.Strong or "".
func NewRecording(pr *project.Project, file, clean string) (Recorded, error) {
	var rep Recorded
	pl, err := pr.Plan()
	if err != nil {
		return rep, err
	}
	if len(pl.Beats) == 0 {
		return rep, errors.New("this project has no sentences yet: write script.txt and run `mascut plan init` first")
	}
	a := &pl.Audio
	narration := fresh(pr, cmp.Or(a.Narration, "audio/narration.wav"))
	narration = strings.TrimSuffix(narration, filepath.Ext(narration)) + ".wav"
	times := fresh(pr, cmp.Or(a.Transcript, "audio/transcript.json"))
	done := false
	defer func() {
		if !done {
			_ = os.Remove(pr.Abs(narration))
			_ = os.Remove(pr.Abs(times))
		}
	}()
	if err := ImportNarration(file, pr.Abs(narration), clean); err != nil {
		return rep, err
	}
	before, _ := transcript.Load(beforePath(pr))
	if before == nil && a.Transcript != "" {
		before, _ = transcript.Load(pr.Abs(a.Transcript))
	}
	next := *pl
	next.Audio.Narration, next.Audio.Transcript, next.Audio.Voice = narration, times, nil
	if err := write(pr, &next); err != nil {
		return rep, err
	}
	heard, err := transcript.Load(pr.Abs(times))
	if err != nil {
		return rep, err
	}
	if len(heard) == 0 {
		return rep, errors.New("no words were found in this recording. Nothing was changed")
	}
	if heard, err = trimEnds(pr.Abs(narration), pr.Abs(times), heard); err != nil {
		return rep, err
	}

	// The plan may have been edited while the words were being written down.
	err = pr.WithPlanLock(func() error {
		pl, err := pr.Plan()
		if err != nil {
			return err
		}
		gone, check, share := compare(pl, heard)
		if share < 0.5 {
			return fmt.Errorf("this recording does not say the script: only %.0f%% of the words match. Nothing was changed. If the words were changed on purpose, change script.txt and the sentences first", 100*share)
		}
		rep.Check = check
		if before != nil && timedTo(pl, align.Words(align.ScriptOf(pl), before)) {
			rep.Moved = true
		}
		for _, id := range gone {
			rep.Dropped = append(rep.Dropped, drop(pl, id))
		}
		pl.Audio.Narration, pl.Audio.Transcript, pl.Audio.Voice = narration, times, nil
		pl.Captions.Words = nil
		for i := range pl.Beats {
			pl.Beats[i].Voices = 0 // shouts were in the old voice
		}
		words := align.Words(align.ScriptOf(pl), heard)
		if rep.Moved {
			follow(pl, before, words)
		}
		fit(pr, pl, words)
		rep.Seconds = pl.Duration()
		return Save(pr, pl)
	})
	if err != nil {
		return rep, err
	}
	done = true
	_ = os.Remove(beforePath(pr))
	script, err := os.ReadFile(pr.ScriptPath())
	if err == nil && len(rep.Dropped) > 0 {
		text := string(script)
		for _, d := range rep.Dropped {
			if strings.Count(text, d) == 1 {
				text = strings.ReplaceAll(strings.Replace(text, d, "", 1), " \n", "\n")
			}
		}
		_ = os.WriteFile(pr.ScriptPath(), []byte(text), 0o644)
	}
	return rep, nil
}

// NewLine replaces one sentence with a recording of only that sentence.
// Everything else stays; what comes later moves by the difference. text is
// what it says now, or "" if the words are the same.
func NewLine(ctx context.Context, pr *project.Project, beat, text, file, clean string) error {
	return pr.WithPlanLock(func() error {
		pl, err := pr.Plan()
		if err != nil {
			return err
		}
		for _, b := range pl.Beats {
			if b.ID == beat && text == "" {
				text = b.Text
			}
		}
		if text == "" {
			return fmt.Errorf("there is no sentence %q", beat)
		}
		if err := resay(ctx, pr, pl, beat, text, func(_ context.Context, _, out string, _ float64) error {
			return ImportNarration(file, out, clean)
		}, true); err != nil {
			return err
		}
		return Save(pr, pl)
	})
}

var write = func(pr *project.Project, pl *plan.Plan) error { return Transcribe(pr, pl, "") } // replaced in tests

// fresh is name if there is no such file yet, otherwise name with a number.
func fresh(pr *project.Project, name string) string {
	if !fileExists(pr.Abs(name)) {
		return name
	}
	return unused(pr, name)
}

// trimEnds cuts what comes long before the first and after the last word.
func trimEnds(narration, times string, heard []transcript.Word) ([]transcript.Word, error) {
	s, err := pcm(narration)
	if err != nil {
		return nil, err
	}
	a := max(0, int((heard[0].Start-0.25)*rate))
	b := min(len(s), int((heard[len(heard)-1].End+0.6)*rate))
	if a >= b {
		return heard, nil
	}
	s = s[a:b]
	fade(s, true)
	fade(s, false)
	if err := writePCM(s, narration); err != nil {
		return nil, err
	}
	out := make([]transcript.Word, len(heard))
	for i, w := range heard {
		w.Start, w.End = round3(max(0, w.Start-float64(a)/rate)), round3(max(0, w.End-float64(a)/rate))
		out[i] = w
	}
	data, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		return nil, err
	}
	return out, os.WriteFile(times, data, 0o644)
}

// compare finds sentences that were not said, sentences to listen to, and how
// much of the script was heard.
func compare(pl *plan.Plan, heard []transcript.Word) (gone, check []string, share float64) {
	match := align.Match(align.ScriptOf(pl), heard)
	k, good := 0, 0
	for _, b := range pl.Beats {
		words := strings.Fields(b.Text)
		found := 0
		var odd []string
		first := -1
		for i, w := range words {
			j := match[k+i]
			if j < 0 {
				odd = append(odd, fmt.Sprintf("%q was not heard", bare(w)))
				continue
			}
			found++
			if first < 0 {
				first = j
			}
			if alike(w, heard[j].Text) {
				good++
			} else {
				odd = append(odd, fmt.Sprintf("%q sounded like %q", bare(w), bare(heard[j].Text)))
			}
		}
		k += len(words)
		switch {
		case found == 0 && len(words) > 1:
			gone = append(gone, b.ID)
		case len(odd) > 0:
			at := ""
			if first >= 0 {
				at = fmt.Sprintf(" at %.1f s", heard[first].Start)
			}
			check = append(check, fmt.Sprintf("%s%s, %q: %s", b.ID, at, b.Text, strings.Join(odd, ", ")))
		}
	}
	return gone, check, float64(good) / float64(max(1, len(match)))
}

// drop takes a sentence out of the plan. Its time goes to its neighbour. It
// returns the words.
func drop(pl *plan.Plan, id string) string {
	i := 0
	for pl.Beats[i].ID != id {
		i++
	}
	b := pl.Beats[i]
	if i > 0 {
		p := &pl.Beats[i-1]
		length := p.End - p.Start
		for j := range p.Overlays {
			if o := &p.Overlays[j]; o.Dur > 0 && o.At+o.Dur > length-0.03 {
				o.Dur = round3(b.End - p.Start - o.At)
			}
		}
		p.End = b.End
	}
	pl.Beats = append(pl.Beats[:i:i], pl.Beats[i+1:]...)
	return b.Text
}

var numbers = map[string]string{"0": "zero", "1": "one", "2": "two", "3": "three", "4": "four", "5": "five", "6": "six", "7": "seven", "8": "eight", "9": "nine", "10": "ten", "im": "iam", "am": "im"}

// alike allows for how differently the same sound is written down: "2" for
// "two", "Marten" for "Martin".
func alike(a, b string) bool {
	a, b = transcript.Norm(a), transcript.Norm(b)
	if a == b || numbers[a] == b || numbers[b] == a {
		return true
	}
	if min(len([]rune(a)), len([]rune(b))) < 5 { // short words differ in one sound: code, core
		return false
	}
	return align.Differ(a, b) <= 0.5
}

func bare(w string) string { return strings.Trim(w, ".,!?…:;\"'") }

func join(ws []transcript.Word) string {
	var out []string
	for _, w := range ws {
		out = append(out, w.Text)
	}
	return strings.Join(out, " ")
}

// says reports whether at least half of the words were heard.
func says(text string, heard []transcript.Word) bool {
	good, words := 0, strings.Fields(text)
	for i, j := range align.Match(text, heard) {
		if j >= 0 && alike(words[i], heard[j].Text) {
			good++
		}
	}
	return good*2 >= len(words)
}

// match gives piece the volume of the sentence it replaces.
func match(piece, old []int16) {
	a, b := loud(voiced(old)), loud(piece)
	if a < 0.003 || b < 0.0001 {
		return
	}
	peak := 1.0
	for _, v := range piece {
		peak = max(peak, math.Abs(float64(v)))
	}
	k := min(a/b, 0.85*32767/peak)
	for i, v := range piece {
		piece[i] = int16(float64(v) * k)
	}
}
