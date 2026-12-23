// Package publish prepares what a video site asks for next to the video:
// titles, a description with credits, tags, chapters and subtitles. It writes
// files for the person to copy from. It never posts anything.
package publish

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/transcript"
)

// What YouTube accepts. The other sites allow no less, except for the title.
const (
	maxTitle       = 100
	maxDescription = 5000
	maxTags        = 500
	minChapter     = 10.0 // seconds; and at least three of them, the first at 0
)

type Chapter struct {
	Beat  string  `json:"beat,omitempty"`
	At    float64 `json:"at"`
	Title string  `json:"title"`
}

// Kit is what a person may still change before copying it.
type Kit struct {
	Titles      []string  `json:"titles"`
	Description string    `json:"description"` // without chapters and credits
	Tags        []string  `json:"tags"`
	Chapters    []Chapter `json:"chapters,omitempty"`
}

// Ready is the kit as it can be copied, with everything around it.
type Ready struct {
	Kit
	Dir       string   `json:"dir"`
	Full      string   `json:"full"`      // description with chapters and credits
	Subtitles string   `json:"subtitles"` // file
	Notes     []string `json:"notes"`     // to look at before publishing
}

// Dir is where the files of the kit go.
func Dir(pr *project.Project) string { return pr.Path("publish") }

func file(pr *project.Project) string { return filepath.Join(Dir(pr), "kit.json") }

// Load reads a kit made before.
func Load(pr *project.Project) (Kit, error) {
	var k Kit
	data, err := os.ReadFile(file(pr))
	if err == nil {
		err = json.Unmarshal(data, &k)
	}
	return k, err
}

// Make has an AI write the kit from the narration. change says what should be
// different from the last one.
func Make(ctx context.Context, pr *project.Project, pl *plan.Plan, engine, change string, on func(agent.Event)) (Kit, error) {
	if len(pl.Beats) == 0 || strings.TrimSpace(narration(pl)) == "" {
		return Kit{}, errors.New("the video has no narration yet, so there is nothing to describe")
	}
	prompt := prompt(pl)
	if old, err := Load(pr); err == nil && strings.TrimSpace(change) != "" {
		data, _ := json.Marshal(old)
		prompt += fmt.Sprintf("\n\nThis is the kit now:\n%s\nThe person wants this changed, and the rest kept: %s", data, change)
	}
	var last error
	for range 3 {
		answer, err := agent.Ask(ctx, agent.Request{Engine: engine, Prompt: prompt, Effort: "low"}, func(e agent.Event) {
			if on != nil && e.Kind != "text" {
				on(e)
			}
		})
		if err != nil {
			return Kit{}, err
		}
		var k Kit
		if last = agent.Read(answer, &k); last == nil {
			if last = k.tidy(pl); last == nil {
				return k, nil
			}
		}
		prompt += fmt.Sprintf("\n\nYour last answer could not be used: %v. Send the whole JSON again.", last)
	}
	return Kit{}, last
}

func narration(pl *plan.Plan) string {
	var b strings.Builder
	for _, x := range pl.Beats {
		fmt.Fprintf(&b, "%s [%s] %s\n", x.ID, clock(x.Start, false), x.Text)
	}
	return b.String()
}

func prompt(pl *plan.Plan) string {
	chapters := `"chapters": leave it empty, the video is too short for them.`
	if pl.Duration() >= 60 {
		chapters = `"chapters": 3 to 8 parts, each with the "beat" it starts with and a "title" of 2 to 5 words. The first starts with the first beat. Each is at least 10 seconds long.`
	}
	lang := ""
	if pl.Audio.Language == "hi" {
		lang = "The narration is Hindi. Write the titles and the description the way Hindi viewers search and read, with English technical words as they are. Give tags in both.\n"
	}
	return fmt.Sprintf(`This is the narration of a finished video, "%s", %.0f seconds long. Write what goes next to it on YouTube.
<narration>
%s</narration>
%s
"titles": exactly 3, clearly different from each other: one that opens a question, one that states the surprising fact, one that is a dry joke. 30 to 60 characters each. Only what the video really shows: no invented numbers, no "you won't believe", no capitals for shouting.
"description": 2 to 4 short sentences in plain words. The first line says what the viewer learns and works on its own, because only that is seen in a search. Then, on a line of its own, one that invites a comment with a real question about the topic. No links, no hashtags, no lists of chapters or sources: the program adds those.
"tags": 8 to 14 search words, the most exact first, 1 to 4 words each.
%s
Answer with only JSON: {"titles":["","",""],"description":"","tags":[""],"chapters":[{"beat":"b01","title":""}]}`, pl.Title, pl.Duration(), narration(pl), lang, chapters)
}

// tidy brings an answer into what the sites accept, and refuses it only when
// something is missing.
func (k *Kit) tidy(pl *plan.Plan) error {
	var titles []string
	for _, t := range k.Titles {
		if t = plain(t); t != "" && !slices.Contains(titles, t) {
			titles = append(titles, t)
		}
	}
	k.Titles = titles
	if len(titles) < 3 {
		return fmt.Errorf("it needs 3 different titles, not %d", len(titles))
	}
	k.Titles = titles[:3]
	for _, t := range k.Titles {
		if n := utf8.RuneCountInString(t); n > maxTitle {
			return fmt.Errorf("the title %q has %d characters, more than %d", t, n, maxTitle)
		}
	}
	if k.Description = plain(k.Description); k.Description == "" {
		return errors.New("the description is empty")
	}
	var tags []string
	length := 0
	for _, t := range k.Tags {
		t = strings.Trim(strings.ReplaceAll(plain(t), ",", " "), "# ")
		// A tag with a space counts with two quotation marks around it.
		n := utf8.RuneCountInString(t) + 1
		if strings.Contains(t, " ") {
			n += 2
		}
		if t == "" || slices.Contains(tags, t) || length+n > maxTags {
			continue
		}
		tags, length = append(tags, t), length+n
	}
	k.Tags = tags
	k.Chapters = chapters(k.Chapters, pl)
	return nil
}

// plain takes out what YouTube refuses.
func plain(s string) string {
	return strings.TrimSpace(strings.NewReplacer("<", "", ">", "").Replace(s))
}

// chapters puts them on the sentences they start with. YouTube shows none at
// all if one breaks its rules, so those that would are left out.
func chapters(list []Chapter, pl *plan.Plan) []Chapter {
	for i, c := range list {
		for _, b := range pl.Beats {
			if b.ID == c.Beat {
				list[i].At = b.Start
			}
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].At < list[j].At })
	var out []Chapter
	for _, c := range list {
		if c.Title = plain(c.Title); c.Title == "" || pl.Duration()-c.At < minChapter {
			continue
		}
		if len(out) == 0 {
			c.At = 0
		} else if c.At-out[len(out)-1].At < minChapter {
			continue
		}
		out = append(out, c)
	}
	if len(out) < 3 {
		return nil
	}
	return out
}

// Write saves the kit and makes the files to copy from.
func Write(pr *project.Project, pl *plan.Plan, k Kit) (*Ready, error) {
	if err := os.MkdirAll(Dir(pr), 0o755); err != nil {
		return nil, err
	}
	k.Chapters = chapters(k.Chapters, pl) // the sentences may have moved since
	r := &Ready{Kit: k, Dir: Dir(pr), Notes: notes(pl)}
	var err error
	if r.Full, err = full(k, pl); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return nil, err
	}
	files := map[string]string{"kit.json": string(data) + "\n", "titles.txt": strings.Join(k.Titles, "\n") + "\n",
		"description.txt": r.Full + "\n", "tags.txt": strings.Join(k.Tags, ", ") + "\n"}
	if words, err := pipeline.Words(pr, pl); err == nil {
		if len(pl.Captions.Words) > 0 {
			words = pl.Captions.Words
		}
		files["subtitles.srt"] = Subtitles(words)
		r.Subtitles = filepath.Join(r.Dir, "subtitles.srt")
	} else {
		r.Notes = append(r.Notes, "There are no subtitles, because the video has no words with times yet.")
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(r.Dir, name), []byte(text), 0o644); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// full is the description with chapters and credits, within what fits.
func full(k Kit, pl *plan.Plan) (string, error) {
	text := k.Description
	if len(k.Chapters) > 0 {
		text += "\n"
		for _, c := range k.Chapters {
			text += "\n" + clock(c.At, pl.Duration() >= 3600) + " " + c.Title
		}
	}
	if len(text) > maxDescription {
		return "", fmt.Errorf("the description has %d characters, more than the %d YouTube takes", len(text), maxDescription)
	}
	must, others := credits(pl)
	if len(must)+len(others) > 0 {
		text += "\n\nCredits"
	}
	for i, line := range append(must, others...) {
		if len(text)+len(line)+1 > maxDescription {
			if i < len(must) {
				return "", errors.New("the credits a licence asks for do not fit in the description. Use fewer pictures from other people, or shorten the text")
			}
			break
		}
		text += "\n" + line
	}
	return text, nil
}

// named are licences under which the author has to be named.
var named = regexp.MustCompile(`\bCC[ -]BY|\bFAL\b|FREE ART|GFDL|ATTRIBUTION`)

// credits lists the work of others: first what a licence says must be named.
func credits(pl *plan.Plan) (must, others []string) {
	giphy := false
	for _, a := range used(pl) {
		l := strings.ToUpper(a.License)
		switch {
		case a.Source == "own" || a.Kind == "character" || a.SourceURL == "" || strings.Contains(l, "TRADEMARK"):
			continue // a logo names its owner itself
		case a.Source == "giphy":
			giphy = true
			continue
		}
		who := a.Author
		if who == "" {
			who = "unknown author"
		}
		what := map[string]string{"audio": "Sound", "video": "Video", "gif": "GIF"}[a.Kind]
		if what == "" {
			what = "Picture"
		}
		line := plain(fmt.Sprintf("%s: %s", what, who))
		if a.Verified() {
			line += ", " + a.License
		}
		line += ", " + a.SourceURL
		if named := named.MatchString(l); named && !slices.Contains(must, line) {
			must = append(must, line)
		} else if !named && !slices.Contains(others, line) {
			others = append(others, line)
		}
	}
	if giphy {
		others = append(others, "GIFs found on GIPHY")
	}
	return must, others
}

// used are the files the video really shows or plays.
func used(pl *plan.Plan) []plan.Asset {
	ids := map[string]bool{pl.Audio.Music: true}
	if pl.Background != nil {
		ids[pl.Background.Asset] = true
	}
	for _, b := range pl.Beats {
		for _, id := range b.Assets() {
			ids[id] = true
		}
		for _, o := range b.Overlays {
			ids[o.Asset] = true
		}
		for _, s := range b.Sounds {
			ids[s.Asset] = true
		}
	}
	var names []string
	for id := range ids {
		if _, ok := pl.Assets[id]; ok {
			names = append(names, id)
		}
	}
	sort.Strings(names)
	var out []plan.Asset
	for _, id := range names {
		out = append(out, pl.Assets[id])
	}
	return out
}

func notes(pl *plan.Plan) []string {
	n := 0
	for _, a := range used(pl) {
		if a.Source != "own" && a.Kind != "character" && !a.Verified() {
			n++
		}
	}
	var out []string
	if n > 0 {
		out = append(out, fmt.Sprintf("%d pictures or clips belong to others and nobody has cleared them (memes, GIFs, video). Decide for yourself whether your use of them is allowed. They are marked in the credits next to the exported video.", n))
	}
	return out
}

// Subtitles writes the words as an SRT file: at most two lines of 42
// characters, together no longer than 6 seconds.
func Subtitles(words []transcript.Word) string {
	const line = 42
	type cue struct {
		from, to float64
		words    []string
	}
	var cues []cue
	for i, w := range words {
		text := strings.TrimSpace(w.Text)
		if text == "" {
			continue
		}
		if n := len(cues) - 1; n >= 0 {
			c := &cues[n]
			soFar := strings.Join(c.words, " ")
			long := utf8.RuneCountInString(soFar) + 1 + utf8.RuneCountInString(text)
			before := words[i-1].Text
			end := transcript.EndsSentence(before) && utf8.RuneCountInString(soFar) >= 15
			if long <= 2*line-4 && w.End-c.from <= 6 && w.Start-c.to < 0.8 && !end {
				c.words, c.to = append(c.words, text), w.End
				continue
			}
		}
		cues = append(cues, cue{w.Start, w.End, []string{text}})
	}
	var b strings.Builder
	for i, c := range cues {
		// Long enough to read, never into the next one.
		to := max(c.to+0.2, c.from+1)
		if i+1 < len(cues) {
			to = min(to, cues[i+1].from)
		}
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, stamp(c.from), stamp(max(to, c.from+0.1)), fold(c.words, line))
	}
	return b.String()
}

// fold breaks a subtitle into two lines of about the same length.
func fold(words []string, line int) string {
	all := strings.Join(words, " ")
	if utf8.RuneCountInString(all) <= line {
		return all
	}
	best, at := 1<<30, 0
	for i := 1; i < len(words); i++ {
		a, b := utf8.RuneCountInString(strings.Join(words[:i], " ")), utf8.RuneCountInString(strings.Join(words[i:], " "))
		if longer := max(a, b); longer < best {
			best, at = longer, i
		}
	}
	return strings.Join(words[:at], " ") + "\n" + strings.Join(words[at:], " ")
}

func stamp(s float64) string {
	ms := int(s*1000 + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

func clock(s float64, hours bool) string {
	n := int(s)
	if hours {
		return fmt.Sprintf("%d:%02d:%02d", n/3600, n/60%60, n%60)
	}
	return fmt.Sprintf("%d:%02d", n/60, n%60)
}
