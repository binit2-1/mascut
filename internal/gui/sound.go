package gui

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/sound"
)

// SoundGroup is one use of the library with its sounds.
type SoundGroup struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	When   string        `json:"when"`
	Sounds []sound.Entry `json:"sounds"`
}

// SoundLibrary lists the sound effects by use, or only what fits the words.
func (s *Service) SoundLibrary(query string) []SoundGroup {
	out := []SoundGroup{}
	found := sound.Find(query)
	for _, u := range sound.Uses {
		g := SoundGroup{ID: u.ID, Name: u.Name, When: u.When}
		for _, e := range found {
			if e.Use == u.ID {
				g.Sounds = append(g.Sounds, e)
			}
		}
		if len(g.Sounds) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// SoundData is a sound of the library to listen to.
func (s *Service) SoundData(id string) (string, error) {
	e, err := sound.Get(id)
	if err != nil {
		return "", err
	}
	data, err := e.Bytes()
	if err != nil {
		return "", err
	}
	return "data:audio/flac;base64," + base64.StdEncoding.EncodeToString(data), nil
}

// AddSound puts a sound effect at a time: a library name, a found one, or an
// asset of the project.
func (s *Service) AddSound(dir, what string, at float64) (EditResult, error) {
	pr, _, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	ref, _, err := pipeline.AddSound(pr, what, plan.Sound{}, at, "")
	return s.saved(dir, ref, err)
}

// ClickSounds puts a mouse click on every click that is seen.
func (s *Service) ClickSounds(dir string) (EditResult, error) {
	pr, _, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	_, err = pipeline.ClickSounds(pr)
	return s.saved(dir, plan.Ref{}, err)
}

// ShortenPauses takes the too long pauses out of the voice.
func (s *Service) ShortenPauses(dir string) (EditResult, error) {
	pr, _, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	_, err = pipeline.ShortenPauses(pr)
	return s.saved(dir, plan.Ref{}, err)
}

// Shout lays copies of a spoken sentence over each other; 1 is normal.
func (s *Service) Shout(dir, beat string, voices int) (EditResult, error) {
	pr, _, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	return s.saved(dir, plan.Ref{Beat: beat, Kind: "beat"}, pipeline.Shout(pr, beat, voices))
}

// SetMusic makes a song the background music, quiet enough for a voice.
// "" is no music.
func (s *Service) SetMusic(dir, what string) (EditResult, error) {
	pr, _, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	_, _, err = pipeline.SetMusic(pr, what, 0)
	return s.saved(dir, plan.Ref{}, err)
}

// saved answers after something outside this package has saved the plan.
func (s *Service) saved(dir string, ref plan.Ref, err error) (EditResult, error) {
	if err != nil {
		return EditResult{}, err
	}
	pr, pl, err := openPlan(dir)
	if err != nil {
		return EditResult{}, err
	}
	s.watch.wrote(pr.PlanPath())
	return s.result(pr, pl, ref)
}

// SongList is what fits a mood. Mood is the one that was used when the page
// asked for a suggestion.
type SongList struct {
	Mood  string       `json:"mood"`
	Moods []string     `json:"moods"`
	Songs []sound.Song `json:"songs"`
}

// Songs lists background music by mood or words. Without words it suggests
// what fits the video.
func (s *Service) Songs(dir, query string) SongList {
	out := SongList{Mood: strings.TrimSpace(query)}
	for _, m := range sound.Moods {
		out.Moods = append(out.Moods, m.ID)
	}
	if out.Mood == "" {
		out.Mood = "fun"
		if _, pl, err := openPlan(dir); err == nil {
			out.Mood = sound.MoodFor(pl)
		}
	}
	out.Songs = sound.Songs(out.Mood)
	out.Songs = out.Songs[:min(24, len(out.Songs))]
	if out.Songs == nil {
		out.Songs = []sound.Song{}
	}
	return out
}

// FindAudio asks free sources online for a sound effect ("sound") or a song
// ("music") that any video may use.
func (s *Service) FindAudio(query, kind string) (FoundMedia, error) {
	out := FoundMedia{Items: []FoundItem{}, NoKey: []string{}, Failed: []string{}}
	if strings.TrimSpace(query) == "" {
		return out, errors.New("type what to look for")
	}
	if kind != "music" {
		kind = "sound"
	}
	rs, failed := assets.SearchAudio(query, kind, 24)
	for _, err := range failed {
		why := err.Error()
		if busy := (*assets.Busy)(nil); errors.As(err, &busy) {
			why = sourceName(strings.SplitN(why, ":", 2)[0]) + " is busy, try it again later"
		}
		out.Failed = append(out.Failed, why)
	}
	s.found.Lock()
	defer s.found.Unlock()
	if s.found.items == nil {
		s.found.items = map[string]assets.Result{}
	}
	for _, r := range rs {
		s.found.items[r.Ref()] = r // so its page can be opened
		out.Items = append(out.Items, FoundItem{Ref: r.Ref(), Title: r.Title, Kind: "audio", Preview: r.PreviewURL, Author: r.Author,
			Source: sourceName(r.Provider), License: r.License, Seconds: r.Seconds})
	}
	return out, nil
}

// audioFile are the files that can be a voice, music or a sound effect.
func audioFile(file string) bool {
	return slices.Contains([]string{".mp3", ".wav", ".m4a", ".aac", ".ogg", ".opus", ".flac"}, strings.ToLower(filepath.Ext(file)))
}

// AudioGuess says what a dropped audio file probably is.
type AudioGuess struct {
	Audio   bool    `json:"audio"`
	Name    string  `json:"name"`
	Seconds float64 `json:"seconds"`
	As      string  `json:"as"` // voice, music or sound
}

// GuessAudio looks at a dropped file, so the question about it starts with
// the likely answer.
func (s *Service) GuessAudio(file string) (AudioGuess, error) {
	g := AudioGuess{Name: filepath.Base(file), Audio: audioFile(file)}
	if !g.Audio {
		return g, nil
	}
	var err error
	g.As, g.Seconds, err = sound.Guess(file)
	return g, err
}

// UsedAudio is the video with a dropped file in it, and what happened.
type UsedAudio struct {
	Edit EditResult `json:"edit"`
	Note string     `json:"note"`
}

// UseAudio puts a dropped audio file into the video: as the voice (line: only
// for that sentence), as the music, or as a sound effect at a time.
func (s *Service) UseAudio(ctx context.Context, dir, file, as string, at float64, clean, line string) (UsedAudio, error) {
	if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
		return UsedAudio{}, fmt.Errorf("cannot read %s", filepath.Base(file))
	}
	switch as {
	case "voice":
		note, err := s.ImportNarration(ctx, dir, file, clean, line)
		if err == nil && note == "" { // the first recording of this video
			err = s.SyncToNarration(dir)
			note = "Your recording is the voice of the video now."
		}
		res, err := s.saved(dir, plan.Ref{}, err)
		return UsedAudio{res, note}, err
	case "music":
		res, err := s.SetMusic(dir, file)
		return UsedAudio{res, "It plays quietly under the voice. The level is under Audio."}, err
	case "sound":
		res, err := s.AddSound(dir, file, at)
		return UsedAudio{res, "It is on the Effects track. Drag it to where it belongs."}, err
	}
	return UsedAudio{}, fmt.Errorf("unknown use %q", as)
}

// KeepSound puts a file into the person's own library, for every video.
func (s *Service) KeepSound(file, name, use string) (sound.Entry, error) {
	return sound.Add(file, name, use, nil)
}

// ForgetSound takes one of the person's own sounds out of the library.
func (s *Service) ForgetSound(id string) error { return sound.Remove(id) }

// OwnVoice is a proposal to use an attached recording as the voice.
type OwnVoice struct {
	File int    `json:"file"`
	Line string `json:"line,omitempty"` // only this sentence
}

const fileRef = "file:"

// attached turns "file:1" in the edits into assets of the project. The person
// attached these files to the message.
func attached(dir string, p *plan.Plan, files []string, edits []plan.Edit) ([]plan.Edit, error) {
	at := func(ref string) (string, error) {
		n := 0
		if _, err := fmt.Sscanf(ref, fileRef+"%d", &n); err != nil || n < 1 || n > len(files) {
			return "", fmt.Errorf("there is no attached file %q", ref)
		}
		return files[n-1], nil
	}
	level := slices.ContainsFunc(edits, func(e plan.Edit) bool { return e.Op == "mix" && e.Field == "musicGain" })
	var more []plan.Edit
	for i := range edits {
		e := &edits[i]
		var music string
		switch {
		case e.Sound != nil && strings.HasPrefix(e.Sound.Asset, fileRef):
			file, err := at(e.Sound.Asset)
			if err != nil {
				return nil, err
			}
			c := *e.Sound
			if c.Asset, err = sound.File(dir, p, file); err != nil {
				return nil, err
			}
			e.Sound = &c
		case e.Op == "mix" && e.Field == "music" && json.Unmarshal(e.Value, &music) == nil && strings.HasPrefix(music, fileRef):
			file, err := at(music)
			if err != nil {
				return nil, err
			}
			id, gain, err := sound.FileMusic(dir, p, file, "")
			if err != nil {
				return nil, err
			}
			e.Value, _ = json.Marshal(id)
			if !level {
				v, _ := json.Marshal(gain)
				more = append(more, plan.Edit{Op: "mix", Field: "musicGain", Value: v})
			}
		}
	}
	return append(edits, more...), nil
}

// soundHelp tells the AI about sounds and music, only when the message or the
// video is about them: the lists are long.
func soundHelp(p *plan.Plan, q AgentRequest) string {
	has := slices.ContainsFunc(p.Beats, func(b plan.Beat) bool { return len(b.Sounds) > 0 })
	if len(q.Files) == 0 && !has && !sound.Wanted(q.Text) {
		return "Mascut also has sound effects and background music. Only bring them up when the person asks.\n"
	}
	var s strings.Builder
	fmt.Fprintf(&s, `Sound effects are in a beat's "sounds" (kind "sound" in a ref) and can be moved, trimmed, set and deleted like overlays. A new one:
{"op":"insert","ref":{"beat":"b03"},"word":"panic","sound":{"asset":"sfx:buzzer"}} plays right after the voice says these words. "word" is copied from the beat's text. Instead of "word" you may give "start" in seconds.
Fields of a sound: "gain" (0 to 1, usually 0.35; 0.15 to 0.2 when it runs under speech), "dur" (seconds, to cut it short), "hush" (the music stops for so many seconds; also alone, without an asset).
Few and well placed: at most %d in this video, never two at once, never the same joke twice, only after a punchline, a fail or a reveal. No whooshes. Do not add one because of a word alone.
The library:
%s`, max(1, int(p.Duration()/20)), sound.Menu())
	if p.OwnOnly {
		s.WriteString("Music: only files of the person, this video uses nothing from the internet.\n")
	} else {
		fmt.Fprintf(&s, `Music: {"op":"mix","field":"music","value":"song:some-id"} with a song from this list; its level is set for you. All of them may be used in any video:
%s`, sound.SongMenu())
	}
	for i, f := range q.Files {
		as, secs, _ := sound.Guess(f)
		fmt.Fprintf(&s, "Attached file:%d is %q, %.1f seconds, probably %s.\n", i+1, filepath.Base(f), secs,
			map[string]string{"voice": "a recording of a voice", "music": "music", "sound": "a short sound effect"}[as])
	}
	if len(q.Files) > 0 {
		s.WriteString(`Use an attached file as {"asset":"file:1"} in a sound, or as {"op":"mix","field":"music","value":"file:1"}, or as the voice of the video with "voice":{"file":1} next to "summary" (with "line":"b03" for one sentence only). With "voice" leave edits empty: Mascut cleans the recording and moves the pictures to the new words by itself.
If the message does not say what a file is for, ask in the summary and leave edits empty.
`)
	}
	return s.String()
}
