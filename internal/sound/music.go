package sound

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/wrenlyte/mascut"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/run"
)

// Song is background music that may be used in any video, also a monetised
// one. Mascut comes with the list, not with the files: a song is downloaded
// when it is used. The numbers were measured from the recordings.
type Song struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Artist  string   `json:"artist"`
	Album   string   `json:"album,omitempty"`
	License string   `json:"license"`
	Page    string   `json:"page"`
	URL     string   `json:"url"`
	Moods   []string `json:"moods"`
	Len     float64  `json:"len"`
	BPM     int      `json:"bpm"`
	LUFS    float64  `json:"lufs"`
	Steady  bool     `json:"steady"` // no quiet holes, so it also covers a little noise
}

// SongPrefix marks a song of the list where an asset id is expected.
const SongPrefix = "song:"

// Moods are the words songs are sorted by, with what else people call them.
var Moods = []struct {
	ID    string
	Words string
}{
	{"fun", "funny happy playful quirky cheerful cute silly comedy friendly joyful mazedaar"},
	{"upbeat", "energetic fast exciting dance party action sport hype"},
	{"groovy", "funky hiphop hip hop beat rap cool jazzy disco swagger"},
	{"chill", "calm relaxed relaxing lofi lo fi soft gentle study slow ambient quiet peaceful"},
	{"warm", "hopeful inspiring emotional nice acoustic ukulele heartfelt story"},
	{"adventure", "epic game heroic journey cinematic big"},
	{"tense", "dark suspense serious mystery scary spooky dramatic problem news horror"},
	{"sad", "melancholic lonely loss regret"},
}

// Songs lists all songs, or those that fit the words best first.
func Songs(query string) []Song {
	var all []Song
	data, err := fs.ReadFile(mascut.Files, builtin+"/music.json")
	if err != nil || json.Unmarshal(data, &all) != nil {
		return nil
	}
	want := word.FindAllString(strings.ToLower(query), -1)
	if len(want) == 0 {
		return all
	}
	var moods []string
	for _, m := range Moods {
		if slices.ContainsFunc(want, func(w string) bool {
			return w == m.ID || slices.Contains(strings.Fields(m.Words), w)
		}) {
			moods = append(moods, m.ID)
		}
	}
	type hit struct {
		s Song
		n float64
	}
	var hits []hit
	for _, s := range all {
		n := 0.0
		for _, m := range moods {
			if at := slices.Index(s.Moods, m); at >= 0 {
				n += 3 - float64(at) // its first mood is the clearest
			}
		}
		name := word.FindAllString(strings.ToLower(s.Title+" "+s.Artist+" "+s.Album), -1)
		for _, w := range want {
			if len(w) > 2 && slices.Contains(name, w) {
				n += 2.5
			}
		}
		if n > 0 && s.Steady {
			n += 0.5
		}
		if n > 0 {
			hits = append(hits, hit{s, n})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int {
		switch {
		case a.n > b.n:
			return -1
		case a.n < b.n:
			return 1
		}
		return 0
	})
	out := make([]Song, len(hits))
	for i, h := range hits {
		out[i] = h.s
	}
	return out
}

// GetSong finds a song by its id, with or without SongPrefix.
func GetSong(id string) (Song, error) {
	id = strings.TrimPrefix(id, SongPrefix)
	for _, s := range Songs("") {
		if s.ID == id {
			return s, nil
		}
	}
	return Song{}, fmt.Errorf("no song %q in the list: `mascut music search fun` shows what fits a mood", id)
}

// MoodFor suggests a mood for a video from how its narrator feels.
func MoodFor(p *plan.Plan) string {
	good, bad := 0, 0
	for _, b := range p.Beats {
		for _, o := range b.Overlays {
			switch o.Mood {
			case "happy", "excited", "proud", "idea", "open":
				good++
			case "sad", "crying", "disappointed", "angry", "worried":
				bad++
			}
		}
	}
	if bad > good && bad > 2 {
		return "tense"
	}
	return "fun"
}

// quiet is the gain that puts music of quietLUFS about 30 dB under a voice
// once the ducking is added; measured in finished videos.
const (
	quiet     = 0.07
	quietLUFS = -13.2
)

// MusicGain is how loud a song has to play to stay in the background.
func MusicGain(lufs float64) float64 {
	g := quiet * math.Pow(10, (quietLUFS-lufs)/20)
	return math.Round(min(0.3, max(0.03, g))*1000) / 1000
}

// SongInto downloads a song into the project, once, and returns the id of
// its asset.
func SongInto(dir string, p *plan.Plan, id string) (string, Song, error) {
	s, err := GetSong(id)
	if err != nil {
		return "", s, err
	}
	if p.OwnOnly {
		return "", s, errors.New("this video uses nothing from the internet: use a song from your computer")
	}
	as := "song-" + s.ID
	if a, ok := p.Assets[as]; ok && a.Kind == "audio" {
		return as, s, nil
	}
	lib, err := assets.ForProject(dir, p)
	if err != nil {
		return "", s, err
	}
	if _, left := lib.Entries[as]; left { // taken out of the plan by an undo
		delete(lib.Entries, as)
	}
	e, err := lib.AddResult(assets.Result{Provider: "archive.org", ID: s.ID, Title: s.Title, Kind: "audio", DownloadURL: s.URL,
		PageURL: s.Page, Author: s.Artist, License: s.License}, assets.AddOptions{ID: as})
	if err != nil {
		return "", s, fmt.Errorf("download %q: %w", s.Title, err)
	}
	if e.Duration, err = run.Duration(lib.Path(e)); err != nil || e.Duration < 5 {
		return "", s, fmt.Errorf("the download of %q was not complete. Try again", s.Title)
	}
	assets.Keep(p, e)
	return as, s, nil
}

// ResolveSongs downloads the songs that edits name ("song:some-id"). A song
// that comes without a level gets the one that keeps it in the background.
func ResolveSongs(dir string, p *plan.Plan, edits []plan.Edit) ([]plan.Edit, error) {
	level := slices.ContainsFunc(edits, func(e plan.Edit) bool { return e.Op == "mix" && e.Field == "musicGain" })
	var more []plan.Edit
	for i := range edits {
		var id string
		if e := edits[i]; e.Op != "mix" || e.Field != "music" || json.Unmarshal(e.Value, &id) != nil || !strings.HasPrefix(id, SongPrefix) {
			continue
		}
		as, s, err := SongInto(dir, p, id)
		if err != nil {
			return nil, err
		}
		edits[i].Value, _ = json.Marshal(as)
		if !level {
			g, _ := json.Marshal(MusicGain(s.LUFS))
			more = append(more, plan.Edit{Op: "mix", Field: "musicGain", Value: g})
		}
	}
	return append(edits, more...), nil
}

// FileMusic puts a song from this computer into the project and says how loud
// it should play. Without a name the file's own is used.
func FileMusic(dir string, p *plan.Plan, file, name string) (string, float64, error) {
	lib, err := assets.ForProject(dir, p)
	if err != nil {
		return "", 0, err
	}
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}
	e, err := lib.AddFile(file, assets.AddOptions{ID: lib.MakeID(name)})
	if err != nil {
		return "", 0, err
	}
	if e.Kind != "audio" { // the sound of a video
		old := lib.Path(e)
		e.Kind, e.File = "audio", filepath.Join("files", e.ID+".m4a")
		if err := run.FFmpeg("-i", old, "-vn", "-c:a", "aac", "-b:a", "192k", lib.Path(e)); err != nil {
			return "", 0, fmt.Errorf("%s has no sound that can be used: %w", filepath.Base(file), err)
		}
		_ = os.Remove(old)
	}
	if e.Duration, err = run.Duration(lib.Path(e)); err != nil {
		return "", 0, fmt.Errorf("%s cannot be read as music: %w", filepath.Base(file), err)
	}
	lib.Entries[e.ID] = e
	if err := lib.Save(); err != nil {
		return "", 0, err
	}
	assets.Keep(p, e)
	lufs, _, err := run.Loudness(lib.Path(e))
	if err != nil || lufs < -60 {
		return "", 0, fmt.Errorf("%s is silent or cannot be read", filepath.Base(file))
	}
	return e.ID, MusicGain(lufs), nil
}

// SongMenu lists a few songs per mood for an AI.
func SongMenu() string {
	var b strings.Builder
	seen := map[string]bool{}
	for _, m := range Moods {
		var in []string
		for _, s := range Songs(m.ID) {
			if len(in) == 4 {
				break
			}
			if !seen[s.ID] {
				seen[s.ID] = true
				in = append(in, fmt.Sprintf("%s%s (%s, %d bpm, %s)", SongPrefix, s.ID, strings.Join(s.Moods, "+"), s.BPM, clock(s.Len)))
			}
		}
		if len(in) > 0 {
			fmt.Fprintf(&b, "- %s: %s\n", m.ID, strings.Join(in, ", "))
		}
	}
	return b.String()
}

func clock(s float64) string { return fmt.Sprintf("%d:%02d", int(s)/60, int(s)%60) }

var aboutSound = regexp.MustCompile(`(?i)\b(sounds?|sfx|effects?|noise|music|songs?|track|tune|beat|audio|bgm|gaan[ae]|sangeet|awaa?z|boing|buzzer|trombone|applause|laugh(ter)?)\b|संगीत|गाना|आवाज`)

// Wanted reports whether a request is about sounds or music, so an AI needs
// the lists.
func Wanted(request string) bool { return aboutSound.MatchString(request) }
