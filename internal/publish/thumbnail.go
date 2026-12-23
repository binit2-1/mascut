package publish

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/character"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/pipeline"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
)

// A thumbnail is a small project of its own with one still picture in it. It
// is drawn by the same renderer as the video and can be changed in the same
// editor, by hand, with `mascut edit`, or by asking the AI.

// Idea is what a thumbnail says. How it is laid out is the program's work.
type Idea struct {
	Words   string     `json:"words"`
	Mood    string     `json:"mood,omitempty"`
	Face    *plan.Face `json:"face,omitempty"`
	Picture string     `json:"picture,omitempty"` // an asset of the video
	Colour  string     `json:"colour,omitempty"`
}

// Thumb is a finished one.
type Thumb struct {
	Dir     string `json:"dir"`     // its project
	Picture string `json:"picture"` // the file to upload
	Words   string `json:"words"`
}

// ThumbOptions are what the person may decide.
type ThumbOptions struct {
	Engine    string
	Words     string // instead of the AI's; then no AI is needed
	Picture   string // a file of the person, or an asset of the video
	Character string // a saved character, when the video has none; "none" for no character
	Change    string // what should be different from the last ones
}

const versions = 3

// colours behind the words. Dark enough for white and yellow letters.
var colours = map[string]string{"red": "#8f1018", "blue": "#0b2f8a", "green": "#0b5a34", "purple": "#45128a", "orange": "#9a3a06", "teal": "#07525c", "black": "#0b0b0f"}

func thumbDir(pr *project.Project, n int) string {
	return filepath.Join(Dir(pr), fmt.Sprintf("thumbnail-%d", n))
}

// IsThumbnail reports whether a folder is the project of a thumbnail.
func IsThumbnail(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".mascut", "thumbnail.json"))
	return err == nil
}

// Thumbnails makes three versions, over those made before.
func Thumbnails(ctx context.Context, pr *project.Project, pl *plan.Plan, o ThumbOptions, on func(agent.Event)) ([]Thumb, error) {
	if on == nil {
		on = func(agent.Event) {}
	}
	figure, err := figureOf(pl, o.Character)
	if err != nil {
		return nil, err
	}
	if o.Picture != "" && pl.Assets[o.Picture].File == "" { // checked before anything is thought up or replaced
		tmp, err := os.MkdirTemp("", "mascut-picture-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(tmp)
		if o.Picture, err = readable(tmp, o.Picture); err != nil {
			return nil, err
		}
	}
	ideas := make([]Idea, versions)
	if strings.TrimSpace(o.Words) == "" {
		on(agent.Event{Kind: "step", Text: "Thinking of three thumbnails"})
		if ideas, err = think(ctx, pr, pl, o, figure != "", on); err != nil {
			return nil, err
		}
	} else {
		moods, colour := []string{"surprised", "angry", "worried"}, []string{"blue", "red", "purple"}
		pics := pictures(pr, pl)
		for i := range ideas {
			ideas[i] = Idea{Words: o.Words, Mood: moods[i], Colour: colour[i]}
			if len(pics) > 0 {
				ideas[i].Picture = pics[i%len(pics)].id
			}
		}
	}
	var out []Thumb
	for i, idea := range ideas {
		on(agent.Event{Kind: "step", Text: fmt.Sprintf("Drawing thumbnail %d: %s", i+1, idea.Words)})
		t, err := draw(ctx, pr, pl, i, idea, o, figure)
		if err != nil {
			return nil, fmt.Errorf("thumbnail %d: %w", i+1, err)
		}
		out = append(out, *t)
	}
	return out, nil
}

// readable gives back a picture file as Mascut can show it: turned into a PNG
// or JPEG if needed, and not bigger than useful.
func readable(tmp, file string) (string, error) {
	p := &plan.Plan{Assets: map[string]plan.Asset{}}
	added, skipped, err := media.Add(tmp, p, []string{file}, media.Options{Own: true})
	if err != nil {
		return "", err
	}
	if len(added) == 0 {
		why := "it is not a picture"
		if len(skipped) > 0 {
			why = skipped[0].Why
		}
		return "", fmt.Errorf("%s: %s", filepath.Base(file), why)
	}
	if f := p.Assets[added[0].ID].File; filepath.IsAbs(f) {
		return f, nil
	} else {
		return filepath.Join(tmp, f), nil
	}
}

// figureOf is the character to show: "" for none, an asset of the video, or
// "saved:<name>".
func figureOf(pl *plan.Plan, want string) (string, error) {
	if want == "none" {
		return "", nil
	}
	if want != "" {
		if _, _, err := character.Open(want); err != nil {
			return "", err
		}
		return "saved:" + want, nil
	}
	var ids []string
	for id, a := range pl.Assets {
		if a.Kind == "character" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		return "", nil
	}
	return ids[0], nil
}

type picture struct{ id, shows string }

// pictures are what the video shows and a thumbnail may use, the person's own
// first. Private ones are left to the person.
func pictures(pr *project.Project, pl *plan.Plan) []picture {
	shows := map[string]string{}
	var board struct {
		Media []struct{ Show, Asset string }
	}
	if data, err := os.ReadFile(pr.Path(".mascut", "storyboard.json")); err == nil {
		_ = json.Unmarshal(data, &board)
	}
	for _, m := range board.Media {
		shows[m.Asset] = m.Show
	}
	hidden := map[string]bool{}
	if mine, err := media.Load(pr.Dir); err == nil {
		for _, f := range mine {
			shows[f.ID] = f.Shows
			hidden[f.ID] = f.Hidden
		}
	}
	var own, rest []picture
	seen := map[string]bool{}
	for _, b := range pl.Beats {
		ids := b.Assets()
		for _, o := range b.Overlays {
			ids = append(ids, o.Asset)
		}
		for _, id := range ids {
			a, ok := pl.Assets[id]
			if !ok || seen[id] || hidden[id] || a.Kind == "audio" || a.Kind == "character" {
				continue
			}
			seen[id] = true
			p := picture{id, strings.TrimSpace(a.Kind + ". " + shows[id])}
			if a.Source == "own" {
				own = append(own, p)
			} else {
				rest = append(rest, p)
			}
		}
	}
	return append(own, rest...)
}

func think(ctx context.Context, pr *project.Project, pl *plan.Plan, o ThumbOptions, figure bool, on func(agent.Event)) ([]Idea, error) {
	var list strings.Builder
	for _, p := range pictures(pr, pl) {
		fmt.Fprintf(&list, "- %s: %s\n", p.id, p.shows)
	}
	who := `There is no character: the picture is what people see, so choose a face or one clear thing.`
	fields := `"picture":"id","colour":"red"`
	if figure {
		var moods strings.Builder
		for _, m := range character.Moods {
			fmt.Fprintf(&moods, "%s (%s); ", m.ID, m.About)
		}
		who = fmt.Sprintf(`The channel's drawn character stands big on every one, with a strong, honest feeling about the topic: never explaining, neutral or just happy. A different mood each time. "mood" is one of: %s
"face" may push it further: brows (%s), eyes (%s), mouth (%s).`, moods.String(), strings.Join(plan.FaceWords["brows"], ", "), strings.Join(plan.FaceWords["eyes"], ", "), strings.Join(plan.FaceWords["mouth"], ", "))
		fields = `"mood":"surprised","face":{"brows":"up","eyes":"wide"},` + fields
	}
	kit := ""
	if k, err := Load(pr); err == nil {
		kit = "The titles it may get, so do not repeat them, add to them:\n- " + strings.Join(k.Titles, "\n- ") + "\n"
	}
	if o.Change != "" {
		var old []Idea
		for i := range versions {
			var x Idea
			if data, err := os.ReadFile(filepath.Join(thumbDir(pr, i+1), ".mascut", "thumbnail.json")); err == nil && json.Unmarshal(data, &x) == nil {
				old = append(old, x)
			}
		}
		data, _ := json.Marshal(old)
		kit += fmt.Sprintf("The thumbnails now:\n%s\nThe person wants this changed, and the rest kept: %s\n", data, o.Change)
	}
	prompt := fmt.Sprintf(`Think of three different thumbnails for this video, "%s". They are seen as small as a stamp, next to twenty others.
<narration>
%s</narration>
%s
"words": 2 to 4 words, at most 22 characters, in the language of the narration. A feeling, a contradiction or a number that makes one curious, true to the video. Never the title, never a whole sentence. No emoji.
%s
"picture": the one thing it is about, from this list, by its id. A logo or a single object reads best, never a page full of text. Leave it empty if none is strong.
%s
"colour" behind it: %s. Three different ones.
Answer with only JSON: {"thumbnails":[{"words":"IT BLOCKED ME",%s},{...},{...}]}`, pl.Title, narration(pl), kit, who, list.String(), strings.Join(names(colours), ", "), fields)
	var last error
	for range 3 {
		answer, err := agent.Ask(ctx, agent.Request{Engine: o.Engine, Prompt: prompt, Effort: "low"}, func(e agent.Event) {
			if e.Kind != "text" {
				on(e)
			}
		})
		if err != nil {
			return nil, err
		}
		var r struct {
			Thumbnails []Idea `json:"thumbnails"`
		}
		if last = agent.Read(answer, &r); last == nil {
			if last = checkIdeas(r.Thumbnails, pl); last == nil {
				return r.Thumbnails[:versions], nil
			}
		}
		prompt += fmt.Sprintf("\n\nYour last answer could not be used: %v. Send the whole JSON again.", last)
	}
	return nil, last
}

func names(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// checkIdeas mends what can be mended and refuses the rest.
func checkIdeas(list []Idea, pl *plan.Plan) error {
	if len(list) < versions {
		return fmt.Errorf("there are %d thumbnails, not %d", len(list), versions)
	}
	for i := range list {
		t := &list[i]
		t.Words = strings.TrimSpace(t.Words)
		if n := len(strings.Fields(t.Words)); n < 1 || n > 5 || utf8.RuneCountInString(t.Words) > 28 {
			return fmt.Errorf("%q is not 2 to 4 short words", t.Words)
		}
		t.Picture = strings.TrimPrefix(t.Picture, "@")
		if a, ok := pl.Assets[t.Picture]; !ok || a.Kind == "audio" || a.Kind == "character" {
			t.Picture = ""
		}
		if !slices.Contains(plan.Moods, t.Mood) || t.Mood == "neutral" {
			t.Mood = "surprised"
		}
		if colours[t.Colour] == "" {
			t.Colour = []string{"blue", "red", "purple"}[i%3]
		}
		if f := t.Face; f != nil {
			for key, v := range map[string]*string{"brows": &f.Brows, "eyes": &f.Eyes, "gaze": &f.Gaze, "mouth": &f.Mouth, "mark": &f.Mark} {
				if *v != "" && !slices.Contains(plan.FaceWords[key], *v) {
					*v = ""
				}
			}
		}
	}
	return nil
}

// zone is a part of the frame in %, from its left top corner.
type zone struct{ x, y, w, h float64 }

// layouts place the words, the character and the picture without overlap. The
// corner at the bottom right stays free in wide ones: sites put the length of
// the video there.
type layout struct {
	words, figure, picture zone
	behind                 bool // the picture fills the frame instead
}

func layouts(wide, figure bool) []layout {
	switch {
	case wide && figure:
		return []layout{
			{words: zone{4, 8, 54, 52}, picture: zone{12, 62, 34, 33}, figure: zone{58, 4, 40, 96}},
			{words: zone{42, 6, 54, 50}, figure: zone{1, 4, 40, 96}, behind: true},
			{words: zone{4, 5, 92, 30}, picture: zone{54, 40, 34, 54}, figure: zone{6, 35, 40, 65}},
		}
	case wide:
		return []layout{
			{words: zone{4, 14, 50, 72}, picture: zone{56, 10, 40, 80}},
			{words: zone{5, 52, 80, 42}, behind: true},
			{words: zone{4, 5, 92, 34}, picture: zone{28, 42, 44, 54}},
		}
	case figure:
		return []layout{
			{words: zone{6, 8, 88, 26}, picture: zone{30, 35, 40, 14}, figure: zone{12, 49, 76, 51}},
			{words: zone{6, 10, 88, 30}, figure: zone{12, 46, 76, 54}, behind: true},
			{words: zone{6, 34, 88, 16}, picture: zone{12, 6, 76, 26}, figure: zone{12, 51, 76, 49}},
		}
	}
	return []layout{
		{words: zone{6, 10, 88, 32}, picture: zone{12, 46, 76, 40}},
		{words: zone{6, 54, 88, 32}, behind: true},
		{words: zone{6, 56, 88, 30}, picture: zone{12, 12, 76, 40}},
	}
}

// draw makes the project of one thumbnail and its picture.
func draw(ctx context.Context, pr *project.Project, pl *plan.Plan, i int, idea Idea, o ThumbOptions, figure string) (*Thumb, error) {
	dir := thumbDir(pr, i+1)
	// Only what an earlier run made is replaced, never the project folder of
	// something else.
	if IsThumbnail(dir) {
		if err := os.RemoveAll(dir); err != nil {
			return nil, err
		}
	}
	tpr, tpl, err := project.Create(dir, fmt.Sprintf("%s, thumbnail %d", pl.Title, i+1), pl.Format, "")
	if err != nil {
		return nil, err
	}
	// Marked at once, so that one that fails halfway can be replaced too.
	if err := os.MkdirAll(tpr.Path(".mascut"), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(tpr.Path(".mascut", "thumbnail.json"), []byte("{}"), 0o644); err != nil {
		return nil, err
	}
	tpl.Assets, tpl.Theme, tpl.Fonts = map[string]plan.Asset{}, pl.Theme, pl.Fonts
	if err := copyFolder(pr.Path("fonts"), tpr.Path("fonts")); err != nil {
		return nil, err
	}
	w, h := tpl.Size()
	wide := w > h
	l := layouts(wide, figure != "")[i%versions]
	b := plan.Beat{ID: "b01", End: 3, Visual: plan.Visual{Type: "plain", Backdrop: &plan.Background{Color: colours[idea.Colour]}}}

	shown, clear := "", false
	switch {
	case o.Picture != "" && pl.Assets[o.Picture].File == "":
		lib, err := assets.ForProject(tpr.Dir, tpl)
		if err != nil {
			return nil, err
		}
		e, err := lib.AddFile(o.Picture, assets.AddOptions{ID: "picture", Own: true})
		if err != nil {
			return nil, fmt.Errorf("your picture: %w", err)
		}
		assets.Keep(tpl, e)
		shown = e.ID
	default:
		if o.Picture != "" {
			idea.Picture = o.Picture
		}
		if shown = idea.Picture; shown != "" {
			if err := borrow(pr, pl, tpr, tpl, shown); err != nil {
				return nil, err
			}
		}
	}
	if shown != "" {
		file := tpr.Abs(tpl.Assets[shown].File)
		ext := strings.ToLower(filepath.Ext(file))
		clear = ext == ".svg" || ext != ".jpg" && ext != ".jpeg" && ext != ".mp4" && assets.CleanCut(file) == nil
	}
	if shown != "" && l.behind && !clear {
		b.Visual = plan.Visual{Type: "plain", Backdrop: &plan.Background{Asset: shown, Dim: 0.6}}
	} else if shown != "" {
		if z := &l.picture; *z == (zone{}) { // something without a background cannot fill the frame
			*z = zone{l.words.x + l.words.w*0.2, l.words.y + l.words.h + 4, l.words.w * 0.6, 92 - l.words.y - l.words.h}
			if z.h < 20 {
				*z = zone{25, 4, 50, l.words.y - 6}
			}
		}
		z := l.picture
		p := plan.Overlay{Type: "image", Asset: shown, X: math.Round(z.x + z.w/2), Y: math.Round(z.y + z.h/2), Scale: math.Round(z.w / 2), Enter: "none"}
		if !clear {
			p.Rot = -3
		}
		b.Overlays = append(b.Overlays, p)
	}
	if figure != "" {
		id := figure
		if name, ok := strings.CutPrefix(figure, "saved:"); ok {
			if id, err = character.Use(name, tpr.Dir, tpl); err != nil {
				return nil, err
			}
		} else if err := borrow(pr, pl, tpr, tpl, figure); err != nil {
			return nil, err
		}
		z := l.figure
		b.Overlays = append(b.Overlays, plan.Overlay{Type: "character", Asset: id, Mood: idea.Mood, Face: idea.Face, X: z.x + z.w/2, Y: z.y + z.h/2,
			Scale: z.w, Flip: wide && z.x > 50, Enter: "none"})
	}
	words := strings.ToUpper(idea.Words)
	b.Overlays = append(b.Overlays, plan.Overlay{Type: "text", Text: words, Typeface: "condensed", Weight: 900, Color: "white", Outline: "#000000", Align: "center",
		X: l.words.x + l.words.w/2, Y: l.words.y + l.words.h/2, W: l.words.w, Size: 300, Rot: []float64{-3, 0, -2}[i%3], Enter: "none"})
	if i%2 == 0 {
		b.Overlays[len(b.Overlays)-1].Color = "yellow"
	}
	tpl.Beats = []plan.Beat{b}
	if err := fitAll(ctx, tpr, tpl, l); err != nil {
		return nil, err
	}
	note, err := json.Marshal(idea)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(tpr.Path(".mascut"), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(tpr.Path(".mascut", "thumbnail.json"), note, 0o644); err != nil {
		return nil, err
	}
	if err := tpr.Save(tpl); err != nil {
		return nil, err
	}
	file, err := Picture(ctx, dir)
	if err != nil {
		return nil, err
	}
	return &Thumb{Dir: dir, Picture: file, Words: idea.Words}, nil
}

// fitAll makes the words and the character as big as their place allows. Only
// the renderer knows how big they really come out, so it is asked.
func fitAll(ctx context.Context, pr *project.Project, pl *plan.Plan, l layout) error {
	for range 4 {
		all, err := pipeline.Boxes(ctx, pr, pl, []float64{1.5})
		if err != nil {
			return err
		}
		good := true
		for _, x := range all[0] {
			if x.Overlay < 0 {
				continue
			}
			o := &pl.Beats[0].Overlays[x.Overlay]
			var z zone
			switch o.Type {
			case "text":
				z = l.words
			case "character":
				z = l.figure
			case "image":
				z = l.picture
			default:
				continue
			}
			k := min(z.w/x.W, z.h/x.H)
			switch o.Type {
			case "image":
				o.Scale = math.Round(o.Scale*k*10) / 10
			case "text":
				k = math.Sqrt(k) // more or fewer lines change the height as well
				if x.W <= z.w && x.H <= z.h && k < 1.08 {
					k = 1
				}
				o.Size = math.Round(o.Size * k)
			default:
				o.Scale *= k
				// Its feet stand on the lower edge of its place.
				o.X = z.x + z.w/2 + (o.X-(x.X+x.W/2))*k
				o.Y = z.y + z.h - x.H*k/2 + (o.Y-(x.Y+x.H/2))*k
			}
			good = good && k > 0.98 && k < 1.02
		}
		if good {
			break
		}
	}
	return nil
}

// Picture draws a thumbnail's file again when its project has changed since.
func Picture(ctx context.Context, dir string) (string, error) {
	if !IsThumbnail(dir) {
		return "", errors.New("this is not a thumbnail made by Mascut")
	}
	out := dir + ".jpg"
	pr, err := project.Open(dir)
	if err != nil {
		return "", err
	}
	made, err := os.Stat(out)
	now, err2 := os.Stat(pr.PlanPath())
	if err == nil && err2 == nil && made.ModTime().After(now.ModTime()) {
		return out, nil
	}
	pl, err := pr.Plan()
	if err != nil {
		return "", err
	}
	png := pr.Path(".mascut", "still.png")
	if err := pipeline.StillsContext(ctx, pr, pl, []float64{1.5}, []string{png}); err != nil {
		return "", err
	}
	// 1280 pixels wide is what YouTube asks for, and well below its 2 MB.
	w, h := pl.Size()
	scale := "scale=1280:-2"
	if h > w {
		scale = "scale=1080:-2"
	}
	return out, run.FFmpeg("-i", png, "-vf", scale, "-q:v", "2", out)
}

// Made lists the thumbnails there are, with their pictures up to date.
func Made(ctx context.Context, pr *project.Project) ([]Thumb, error) {
	var out []Thumb
	for i := range versions {
		dir := thumbDir(pr, i+1)
		if !IsThumbnail(dir) {
			continue
		}
		file, err := Picture(ctx, dir)
		if err != nil {
			return nil, err
		}
		var idea Idea
		if data, err := os.ReadFile(filepath.Join(dir, ".mascut", "thumbnail.json")); err == nil {
			_ = json.Unmarshal(data, &idea)
		}
		out = append(out, Thumb{Dir: dir, Picture: file, Words: idea.Words})
	}
	return out, nil
}

// borrow copies an asset of the video into the thumbnail, so that each can be
// moved or changed without the other.
func borrow(pr *project.Project, pl *plan.Plan, to *project.Project, tpl *plan.Plan, id string) error {
	a, ok := pl.Assets[id]
	if !ok {
		return fmt.Errorf("the video has no picture %q", id)
	}
	from := pr.Abs(a.File)
	if a.Kind == "character" {
		rel := filepath.Dir(a.File)
		if filepath.IsAbs(rel) {
			rel = filepath.Join("media", "characters", id)
		}
		if err := copyFolder(filepath.Dir(from), to.Path(rel)); err != nil {
			return err
		}
		a.File = filepath.ToSlash(filepath.Join(rel, filepath.Base(a.File)))
	} else {
		data, err := os.ReadFile(from)
		if err != nil {
			return err
		}
		a.File = "media/" + id + filepath.Ext(from)
		if err := os.MkdirAll(to.Path("media"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(to.Abs(a.File), data, 0o644); err != nil {
			return err
		}
	}
	tpl.Assets[id] = a
	return nil
}

func copyFolder(from, to string) error {
	if _, err := os.Stat(from); os.IsNotExist(err) {
		return nil
	}
	return filepath.WalkDir(from, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		if e.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), data, 0o644)
	})
}
