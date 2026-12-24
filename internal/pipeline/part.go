package pipeline

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/lipsync"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// Slice makes part a piece of a video: some of its sentences in a row, with
// their voice and the times of their words, from zero.
func Slice(pr *project.Project, pl *plan.Plan, part *project.Project, into *plan.Plan, beats []plan.Beat) error {
	from, to := beats[0].Start, beats[len(beats)-1].End
	words, err := transcript.Load(pr.Abs(pl.Audio.Transcript))
	if err != nil {
		return err
	}
	into.Audio = plan.Audio{Narration: "audio/narration.wav", Transcript: "audio/transcript.json", Language: pl.Audio.Language, Voice: pl.Audio.Voice}
	if err := run.FFmpeg("-ss", fmt.Sprintf("%.3f", from), "-t", fmt.Sprintf("%.3f", to-from), "-i", pr.Abs(pl.Audio.Narration), "-ac", "1", "-ar", fmt.Sprint(rate), part.Abs(into.Audio.Narration)); err != nil {
		return err
	}
	var mine []transcript.Word
	for _, w := range words {
		if mid := (w.Start + w.End) / 2; mid >= from && mid < to {
			w.Start, w.End = round3(max(0, w.Start-from)), round3(w.End-from)
			mine = append(mine, w)
		}
	}
	if err := writeWords(part.Abs(into.Audio.Transcript), mine); err != nil {
		return err
	}
	var mouths []lipsync.Sound
	for _, s := range readSounds(mouthFile(pr, pr.Abs(pl.Audio.Narration))) {
		if s.End > from && s.Start < to {
			mouths = append(mouths, lipsync.Sound{Start: round3(max(0, s.Start-from)), End: round3(min(s.End, to) - from), Value: s.Value})
		}
	}
	writeSounds(part, part.Abs(into.Audio.Narration), mouths)
	into.Beats = nil
	for _, b := range beats {
		into.Beats = append(into.Beats, plan.Beat{ID: b.ID, Text: b.Text, Start: round3(b.Start - from), End: round3(b.End - from), Visual: plan.Visual{Type: "plain"}})
	}
	return nil
}

func writeWords(file string, ws []transcript.Word) error {
	data, err := json.MarshalIndent(ws, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}

// Bring lists the files a part uses in the video's own plan. Files that live
// in the part's folder are copied, because that folder goes away.
func Bring(part *project.Project, from *plan.Plan, pr *project.Project, pl *plan.Plan) error {
	if pl.Assets == nil {
		pl.Assets = map[string]plan.Asset{}
	}
	for id, a := range from.Assets {
		if _, there := pl.Assets[id]; there {
			continue
		}
		if !filepath.IsAbs(a.File) {
			if err := copyInto(part.Path(a.File), pr.Path(a.File)); err != nil {
				return fmt.Errorf("take over %s: %w", id, err)
			}
		}
		pl.Assets[id] = a
	}
	return nil
}

func copyInto(from, to string) error {
	if fileExists(to) {
		return nil // the same file was brought by an earlier part
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// PlaceOf is when a new part begins: after a sentence, at the "start", or, for
// "" and "end", when the video is over.
func PlaceOf(pl *plan.Plan, after string) (float64, error) {
	switch after {
	case "", "end":
		return pl.Duration(), nil
	case "start":
		return 0, nil
	}
	for _, b := range pl.Beats {
		if b.ID == after {
			return b.End, nil
		}
	}
	return 0, fmt.Errorf("there is no sentence %q to put it after. Leave it out to add it at the end", after)
}

// Insert puts a finished part into the video: its voice, its words and its
// sentences with all their pictures. What comes later moves back; nothing else
// changes. The voice and the words get new file names, so undo finds the old
// ones. It returns the new names of the sentences. pl is changed, not saved.
func Insert(pr *project.Project, pl *plan.Plan, part *project.Project, add *plan.Plan, after string) ([]string, error) {
	if len(add.Beats) == 0 {
		return nil, errors.New("the new part is empty")
	}
	at, err := PlaceOf(pl, after)
	if err != nil {
		return nil, err
	}
	words, err := transcript.Load(pr.Abs(pl.Audio.Transcript))
	if err != nil {
		return nil, fmt.Errorf("the times of the spoken words are missing. Choose Script & voice, then Sync: %w", err)
	}
	extra, err := transcript.Load(part.Abs(add.Audio.Transcript))
	if err != nil {
		return nil, err
	}
	voice, piece := pr.Abs(pl.Audio.Narration), part.Abs(add.Audio.Narration)
	total, err := run.Duration(voice)
	if err != nil {
		return nil, err
	}
	length, err := run.Duration(piece)
	if err != nil {
		return nil, err
	}
	last := at >= pl.Duration()-0.001
	if last {
		at = round3(max(at, total))
	}

	// Cut in the pause before the next sentence, where nothing is heard.
	cut := min(at, total)
	first := slices.IndexFunc(words, func(w transcript.Word) bool { return (w.Start+w.End)/2 >= at })
	if !last && first > 0 {
		if cut, err = pause(voice, words[first-1].End-0.08, words[first].Start+0.04); err != nil {
			return nil, err
		}
		cut = min(cut, at)
	}
	grown := round3(at - cut + length)

	narration, times := unused(pr, pl.Audio.Narration), unused(pr, pl.Audio.Transcript)
	const same = "aresample=48000,aformat=sample_fmts=s16:channel_layouts=mono"
	var graph []string
	var chain string
	if at > 0 {
		graph = append(graph, fmt.Sprintf("[0:a]%s,atrim=end=%.4f,afade=t=out:st=%.4f:d=0.005,apad=whole_dur=%.4f[a]", same, cut, max(0, cut-0.005), at))
		chain = "[a]"
	}
	graph = append(graph, "[1:a]"+same+"[b]")
	chain += "[b]"
	if !last {
		graph = append(graph, fmt.Sprintf("[2:a]%s,atrim=start=%.4f,asetpts=PTS-STARTPTS,afade=t=in:d=0.005[c]", same, cut))
		chain += "[c]"
	}
	graph = append(graph, fmt.Sprintf("%sconcat=n=%d:v=0:a=1[o]", chain, strings.Count(chain, "[")))
	args := []string{"-i", voice, "-i", piece}
	if !last {
		args = append(args, "-i", voice)
	}
	if err := run.FFmpeg(append(args, "-filter_complex", strings.Join(graph, ";"), "-map", "[o]", "-ar", fmt.Sprint(rate), "-ac", "1", "-c:a", "pcm_s16le", pr.Abs(narration))...); err != nil {
		return nil, fmt.Errorf("join the voices: %w", err)
	}

	put := func(old, fresh []transcript.Word) []transcript.Word {
		var out []transcript.Word
		i := 0
		for ; i < len(old) && (old[i].Start+old[i].End)/2 < at; i++ {
			out = append(out, old[i])
		}
		for _, w := range fresh {
			out = append(out, transcript.Word{Text: w.Text, Start: round3(w.Start + at), End: round3(w.End + at)})
		}
		for ; i < len(old); i++ {
			w := old[i]
			w.Start, w.End = round3(w.Start+grown), round3(w.End+grown)
			out = append(out, w)
		}
		return out
	}
	if err := writeWords(pr.Abs(times), put(words, extra)); err != nil {
		return nil, err
	}
	// The mouths are known from both recordings, so nobody has to listen again.
	was, more := readSounds(mouthFile(pr, voice)), readSounds(mouthFile(part, piece))
	if len(was) > 0 && len(more) > 0 {
		var all []lipsync.Sound
		for _, s := range was {
			if s.Start < cut {
				all = append(all, lipsync.Sound{Start: s.Start, End: min(s.End, cut), Value: s.Value})
			}
		}
		for _, s := range more {
			all = append(all, lipsync.Sound{Start: round3(s.Start + at), End: round3(s.End + at), Value: s.Value})
		}
		for _, s := range was {
			if s.End > cut && !last {
				all = append(all, lipsync.Sound{Start: round3(max(s.Start, cut) + grown), End: round3(s.End + grown), Value: s.Value})
			}
		}
		writeSounds(pr, pr.Abs(narration), all)
	}
	if len(pl.Captions.Words) > 0 { // corrected by hand: the corrections stay
		pl.Captions.Words = put(pl.Captions.Words, extra)
	}
	if err := Bring(part, add, pr, pl); err != nil {
		return nil, err
	}

	number := 0
	for _, b := range pl.Beats {
		n := 0
		if _, err := fmt.Sscanf(b.ID, "b%d", &n); err == nil {
			number = max(number, n)
		}
	}
	var fresh []plan.Beat
	var ids []string
	for _, b := range add.Beats {
		number++
		b.ID = fmt.Sprintf("b%02d", number)
		b.Start, b.End = round3(b.Start+at), round3(b.End+at)
		fresh, ids = append(fresh, b), append(ids, b.ID)
	}
	where := len(pl.Beats)
	for i := range pl.Beats {
		b := &pl.Beats[i]
		if b.Start >= at-0.001 && !last {
			where = min(where, i)
			b.Start, b.End = round3(b.Start+grown), round3(b.End+grown)
		}
	}
	if last {
		if n := len(pl.Beats); n > 0 {
			pl.Beats[n-1].End = at
		}
		fresh[len(fresh)-1].End = round3(at + length)
	} else {
		fresh[len(fresh)-1].End = pl.Beats[where].Start
	}
	pl.Beats = slices.Insert(pl.Beats, where, fresh...)
	for i := range pl.Markers {
		if pl.Markers[i].T >= at && !last {
			pl.Markers[i].T = round3(pl.Markers[i].T + grown)
		}
	}
	pl.Audio.Narration, pl.Audio.Transcript = narration, times
	pl.Audio.Voice = cmp.Or(pl.Audio.Voice, add.Audio.Voice)
	return ids, nil
}

// pause finds the quietest moment between two times of a recording. It reads
// only that bit, so an hour of voice is no problem.
func pause(file string, from, to float64) (float64, error) {
	from = max(0, from)
	dir, err := os.MkdirTemp("", "mascut-pause-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(dir)
	bit := filepath.Join(dir, "bit.wav")
	if err := run.FFmpeg("-ss", fmt.Sprintf("%.4f", from), "-t", fmt.Sprintf("%.4f", max(0.1, to-from)), "-i", file, bit); err != nil {
		return 0, err
	}
	s, err := pcm(bit)
	if err != nil {
		return 0, err
	}
	return round3(from + quietest(s, 0, to-from)), nil
}
