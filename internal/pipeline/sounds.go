package pipeline

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/sound"
	"github.com/wrenlyte/mascut/internal/transcript"
	"github.com/wrenlyte/mascut/internal/validate"
)

// PlaceSounds gets edits ready that put in sound effects or music: names from
// the library become files of the project, and spoken words become times.
func PlaceSounds(pr *project.Project, pl *plan.Plan, edits []plan.Edit) ([]plan.Edit, error) {
	if !slices.ContainsFunc(edits, func(e plan.Edit) bool { return e.Sound != nil || e.Word != "" || e.Field == "music" }) {
		return edits, nil
	}
	edits = slices.Clone(edits)
	if err := sound.Resolve(pr.Dir, pl, edits); err != nil {
		return nil, err
	}
	edits, err := sound.ResolveSongs(pr.Dir, pl, edits)
	if err != nil {
		return nil, err
	}
	for i := range edits {
		e := &edits[i]
		if e.Word == "" {
			continue
		}
		if e.Sound == nil {
			return nil, fmt.Errorf("word places only sounds")
		}
		t, err := AfterWords(pr, pl, e.Word, e.Ref.Beat, e.Start)
		if err != nil {
			return nil, err
		}
		e.Start, e.Word = t, ""
	}
	return edits, nil
}

var letters = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func plain(s string) string { return letters.ReplaceAllString(strings.ToLower(s), "") }

// AfterWords is when the voice has just finished saying text: in the named
// sentence, or else the time closest to near.
func AfterWords(pr *project.Project, pl *plan.Plan, text, beat string, near float64) (float64, error) {
	words := spoken(pr, pl)
	if len(words) == 0 {
		return 0, fmt.Errorf("the times of the words are not known yet: record or make the narration first, or give a time")
	}
	from, to := 0.0, pl.Duration()+1
	if beat != "" {
		at := slices.IndexFunc(pl.Beats, func(b plan.Beat) bool { return b.ID == beat })
		if at < 0 {
			return 0, fmt.Errorf("there is no sentence %s", beat)
		}
		from, to = pl.Beats[at].Start-0.15, pl.Beats[at].End+0.15
	}
	var want []string
	for _, w := range strings.Fields(text) {
		if w = plain(w); w != "" {
			want = append(want, w)
		}
	}
	best, off := -1.0, 0.0
	for i := 0; len(want) > 0 && i+len(want) <= len(words); i++ {
		if words[i].Start < from || words[i].Start > to {
			continue
		}
		same := true
		for k, w := range want {
			same = same && plain(words[i+k].Text) == w
		}
		if !same {
			continue
		}
		end := words[i+len(want)-1].End
		if d := max(end-near, near-end); best < 0 || d < off {
			best, off = end, d
		}
	}
	if best < 0 {
		return 0, fmt.Errorf("the voice does not say %q%s", text, map[bool]string{true: " in " + beat}[beat != ""])
	}
	return best, nil
}

// spoken are the words of the narration with their times, or none. Each ends
// where the voice stops, not where the next one begins.
func spoken(pr *project.Project, pl *plan.Plan) []transcript.Word {
	words := slices.Clone(pl.Captions.Words)
	if len(words) == 0 {
		if pl.Audio.Transcript == "" {
			return nil
		}
		ws, err := Words(pr, pl)
		if err != nil {
			return nil
		}
		words = slices.Clone(ws)
	}
	if pl.Audio.Narration == "" {
		return words
	}
	if ends, err := sound.SpeechEnds(pr.Abs(pl.Audio.Narration)); err == nil {
		for i := range words {
			words[i].End = ends(words[i].Start, words[i].End)
		}
	}
	return words
}

// SoundIssues are the warnings about the sound effects of a video.
func SoundIssues(pr *project.Project, pl *plan.Plan) []validate.Issue {
	if !slices.ContainsFunc(pl.Beats, func(b plan.Beat) bool { return len(b.Sounds) > 0 }) {
		return nil
	}
	return validate.Sounds(pl, spoken(pr, pl))
}
