package character

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/wrenlyte/mascut"
	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/run"
)

// Sheet is the picture of all moods, next to character.json.
const Sheet = "sheet.png"

// Home is where the person's characters live.
func Home() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "mascut", "characters")
}

var idName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Dir is the folder of a saved character.
func Dir(id string) (string, error) {
	if !idName.MatchString(id) {
		return "", fmt.Errorf("there is no character %q", id)
	}
	return filepath.Join(Home(), id), nil
}

// List returns the saved characters by name.
func List() ([]*Character, error) {
	entries, err := os.ReadDir(Home())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []*Character
	for _, e := range entries {
		if c, err := Load(filepath.Join(Home(), e.Name(), "character.json")); err == nil {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b *Character) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out, nil
}

// Open loads a saved character and its folder.
func Open(id string) (*Character, string, error) {
	dir, err := Dir(id)
	if err != nil {
		return nil, "", err
	}
	c, err := Load(filepath.Join(dir, "character.json"))
	return c, dir, err
}

// Remove deletes a saved character. Videos keep their own copy.
func Remove(id string) error {
	_, dir, err := Open(id)
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

// Rename gives a character another name; its id stays.
func Rename(id, name string) (*Character, error) {
	c, dir, err := Open(id)
	if err != nil {
		return nil, err
	}
	if name = strings.TrimSpace(name); name == "" {
		return nil, errors.New("the character needs a name")
	}
	c.Name = name
	return c, c.Save(dir)
}

// Sample saves the character that comes with Mascut, and returns it.
func Sample() (*Character, error) {
	const id = "milo"
	if c, _, err := Open(id); err == nil {
		return c, nil
	}
	dir, err := Dir(id)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	for _, f := range []string{"character.json", Sheet} {
		data, err := mascut.Files.ReadFile("assets/characters/" + id + "/" + f)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, f), data, 0o644); err != nil {
			return nil, err
		}
	}
	c, _, err := Open(id)
	return c, err
}

func slug(name string) string {
	id := strings.Trim(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(name), "-"), "-")
	if id == "" {
		id = "character"
	}
	return id
}

func newID(name string) string {
	id := slug(name)
	for n, base := 2, id; ; n++ {
		if _, err := os.Stat(filepath.Join(Home(), id)); errors.Is(err, os.ErrNotExist) {
			return id
		}
		id = fmt.Sprintf("%s-%d", base, n)
	}
}

// New makes a character with all its moods from an SVG or a picture, and
// saves it. Nothing is saved when it fails.
func New(ctx context.Context, file, name, engine string, redraw bool, on func(agent.Event)) (*Character, error) {
	if name = strings.TrimSpace(name); name == "" {
		name = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}
	work, err := os.MkdirTemp("", "mascut-new-character-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	c := &Character{ID: newID(name), Name: name, Ink: "#1e1e2e", Skin: "#f2c29b"}
	vector := strings.EqualFold(filepath.Ext(file), ".svg")
	if vector {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		if err := c.vector(data); err != nil {
			return nil, err
		}
	} else {
		on(agent.Event{Kind: "step", Text: "Clearing the background"})
		c.Art = "art.png"
		w, h, err := portrait(file, filepath.Join(work, c.Art))
		if err != nil {
			return nil, err
		}
		c.View = [4]float64{0, 0, float64(w), float64(h)}
		if redraw {
			on(agent.Event{Kind: "step", Text: "Drawing it again from shapes"})
			svg, err := trace(ctx, engine, filepath.Join(work, c.Art), w, h, on)
			if err != nil {
				return nil, err
			}
			c.Art = ""
			if err := c.vector([]byte(svg)); err != nil {
				return nil, err
			}
		}
	}
	if err := Make(ctx, c, work, engine, filepath.Join(work, Sheet), on); err != nil {
		return nil, err
	}
	return c, c.keep(work)
}

func (c *Character) vector(data []byte) (err error) {
	c.View, c.Defs, c.Units, err = Clean(data, c.ID+"-")
	return err
}

// keep copies the finished character from its work folder to its own.
func (c *Character) keep(work string) error {
	dir, err := Dir(c.ID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range append(c.Files(), Sheet) {
		if err := copyFile(filepath.Join(work, f), filepath.Join(dir, f)); err != nil {
			return err
		}
	}
	return c.Save(dir)
}

// Change redoes one mood of a saved character with a remark.
func Change(ctx context.Context, id, mood, remark, engine string, on func(agent.Event)) (*Character, error) {
	c, dir, err := Open(id)
	if err != nil {
		return nil, err
	}
	if m := c.Moods[mood]; m.Art != "" { // back from the person's own picture
		m.Art = ""
		c.Moods[mood] = m
	}
	if err := Redo(ctx, c, dir, engine, mood, remark, filepath.Join(dir, Sheet), on); err != nil {
		return nil, err
	}
	return c, c.Save(dir)
}

// Picture shows a picture of the person's own for one mood. An empty file
// goes back to the drawn mood.
func Picture(ctx context.Context, id, mood, file string) (*Character, error) {
	c, dir, err := Open(id)
	if err != nil {
		return nil, err
	}
	m, ok := c.Moods[mood]
	if !ok {
		return nil, fmt.Errorf("there is no mood %q", mood)
	}
	if file == "" {
		m.Art = ""
	} else {
		art := "mood-" + mood + ".png"
		if _, _, err := portrait(file, filepath.Join(dir, art)); err != nil {
			return nil, err
		}
		m.Art = art
	}
	c.Moods[mood] = m
	e, err := newEasel(ctx)
	if err != nil {
		return nil, err
	}
	defer e.close()
	if err := c.drawSheet(e, dir, filepath.Join(dir, Sheet)); err != nil {
		return nil, err
	}
	return c, c.Save(dir)
}

// Use copies a saved character into a project, so a later change to it does
// not change old videos, and lists it in the plan. It returns its id there.
func Use(id, project string, pl *plan.Plan) (string, error) {
	c, dir, err := Open(id)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	name := "character-" + id
	for n := 2; ; n++ {
		a, taken := pl.Assets[name]
		if !taken {
			break
		}
		if a.Kind == "character" {
			if old, err := Load(filepath.Join(project, a.File)); err == nil {
				if was, _ := json.Marshal(old); string(was) == string(raw) {
					return name, nil // the same one is there already
				}
			}
		}
		name = fmt.Sprintf("character-%s-%d", id, n)
	}
	rel := filepath.Join("media", "characters", name)
	to := filepath.Join(project, rel)
	if err := c.Save(to); err != nil {
		return "", err
	}
	for _, f := range c.Files() {
		if err := copyFile(filepath.Join(dir, f), filepath.Join(to, f)); err != nil {
			return "", err
		}
	}
	if pl.Assets == nil {
		pl.Assets = map[string]plan.Asset{}
	}
	pl.Assets[name] = plan.Asset{File: filepath.ToSlash(filepath.Join(rel, "character.json")), Kind: "character", Source: "own", License: "your own character", Fetched: time.Now().Format("2006-01-02")}
	return name, nil
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}

// ---- pictures ----

// portrait turns any picture into a PNG with a clear background and no empty
// margins, and returns its size.
func portrait(file, out string) (int, int, error) {
	work, err := os.MkdirTemp("", "mascut-portrait-")
	if err != nil {
		return 0, 0, err
	}
	defer os.RemoveAll(work)
	tmp := filepath.Join(work, "in.png")
	if err := run.FFmpeg("-i", file, "-vf", "scale='min(1400,iw)':'min(1400,ih)':force_original_aspect_ratio=decrease,format=rgba", "-frames:v", "1", tmp); err != nil {
		return 0, 0, fmt.Errorf("this picture cannot be read. Use an SVG, PNG, JPEG or WebP file: %w", err)
	}
	img, err := readPNG(tmp)
	if err != nil {
		return 0, 0, err
	}
	if !clear(img) && !clearEdges(img) { // a photo, or a busy background
		lib, err := assets.Open(filepath.Join(work, "lib"))
		if err != nil {
			return 0, 0, err
		}
		e, err := lib.AddFile(tmp, assets.AddOptions{ID: "in"})
		if err == nil {
			e, err = lib.Cutout(e.ID, assets.AddOptions{ID: "out"})
		}
		if err != nil {
			return 0, 0, err
		}
		if img, err = readPNG(lib.Path(e)); err != nil {
			return 0, 0, err
		}
	}
	box := visible(img)
	if box.Dx() < 20 || box.Dy() < 20 {
		return 0, 0, errors.New("nothing is left of this picture without its background. Use one with a clear background")
	}
	f, err := os.Create(out)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	return box.Dx(), box.Dy(), png.Encode(f, img.SubImage(box))
}

func readPNG(file string) (*image.NRGBA, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), src, b.Min, draw.Src)
	return out, nil
}

// clear reports whether the picture already has a transparent background.
func clear(img *image.NRGBA) bool {
	n, all := 0, len(img.Pix)/4
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] < 20 {
			n++
		}
	}
	return n > all/25
}

// clearEdges removes a background of one colour, starting from the edges, so
// the same colour inside the figure, such as the white of its eyes, stays. It
// reports false when the edges do not have one colour.
func clearEdges(img *image.NRGBA) bool {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	bg := img.NRGBAAt(0, 0)
	near := func(c color.NRGBA, limit int) bool {
		d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
		return d(c.R, bg.R)+d(c.G, bg.G)+d(c.B, bg.B) < limit
	}
	var todo [][2]int
	same, edge := 0, 0
	add := func(x, y int) {
		edge++
		if near(img.NRGBAAt(x, y), 48) {
			same++
			todo = append(todo, [2]int{x, y})
		}
	}
	for x := range w {
		add(x, 0)
		add(x, h-1)
	}
	for y := range h {
		add(0, y)
		add(w-1, y)
	}
	if same*10 < edge*6 { // a figure may touch some of the edges
		return false
	}
	gone := make([]bool, w*h)
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		x, y := p[0], p[1]
		if x < 0 || y < 0 || x >= w || y >= h || gone[y*w+x] || !near(img.NRGBAAt(x, y), 48) {
			continue
		}
		gone[y*w+x] = true
		todo = append(todo, [2]int{x + 1, y}, [2]int{x - 1, y}, [2]int{x, y + 1}, [2]int{x, y - 1})
	}
	for y := range h {
		for x := range w {
			if gone[y*w+x] {
				img.SetNRGBA(x, y, color.NRGBA{})
				continue
			}
			// The soft rim still has some of the background in it.
			rim := x > 0 && gone[y*w+x-1] || x < w-1 && gone[y*w+x+1] || y > 0 && gone[(y-1)*w+x] || y < h-1 && gone[(y+1)*w+x]
			if rim {
				c := img.NRGBAAt(x, y)
				c.A = uint8(int(c.A) * 45 / 100)
				img.SetNRGBA(x, y, c)
			}
		}
	}
	return true
}

func visible(img *image.NRGBA) image.Rectangle {
	b := image.Rectangle{Min: img.Rect.Max, Max: img.Rect.Min}
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if img.NRGBAAt(x, y).A > 24 {
				b.Min.X, b.Min.Y = min(b.Min.X, x), min(b.Min.Y, y)
				b.Max.X, b.Max.Y = max(b.Max.X, x+1), max(b.Max.Y, y+1)
			}
		}
	}
	if b.Min.X >= b.Max.X {
		return image.Rectangle{}
	}
	return b
}

// trace has the AI draw a picture again as an SVG with separate pieces.
func trace(ctx context.Context, engine, file string, w, h int, on func(agent.Event)) (string, error) {
	answer, err := agent.Ask(ctx, agent.Request{Engine: engine, Images: []string{file}, Prompt: fmt.Sprintf(`Draw this character again as an SVG, so that it can be animated. The picture is %d by %d pixels: use viewBox="0 0 %d %d" and keep every feature at its place in the picture, with its colours, outline width and proportions. It has to be recognised at once.
Use separate shapes for everything that can move, in this order from back to front, each in a <g> with a clear id: arm-left, arm-right (each from the shoulder to the hand, not joined with the body), body, neck, head, ears, hair, eye-left, eye-right, brow-left, brow-right, nose, mouth, and whatever else it wears. Left is the left side of the picture. Where one thing covers another, draw the covered part whole.
Only path, rect, circle, ellipse, line, polyline, polygon, g and gradients. Answer with only the SVG.`, w, h, w, h)}, quiet(on))
	if err != nil {
		return "", err
	}
	i, j := strings.Index(answer, "<svg"), strings.LastIndex(answer, "</svg>")
	if i < 0 || j < i {
		return "", errors.New("the AI sent no drawing. Try again, or use the picture as it is")
	}
	return answer[i : j+6], nil
}

// measureSkin finds the colour around the eyes and the mouth of a picture. They
// may differ: a fox is orange around its eyes and white around its mouth.
func (c *Character) measureSkin(dir string) {
	if c.Art == "" {
		return
	}
	img, err := readPNG(filepath.Join(dir, c.Art))
	if err != nil {
		return
	}
	for _, name := range []string{"eyeL", "eyeR", "mouth"} {
		p := c.Parts[name]
		if p.Box == nil {
			continue
		}
		count, best := map[[3]uint8]int{}, 0
		for i := range 72 {
			a := float64(i) * math.Pi / 36
			for _, k := range []float64{0.6, 0.68, 0.76} {
				x, y := int(p.Box[0]+math.Cos(a)*p.Box[2]*k), int(p.Box[1]+math.Sin(a)*p.Box[3]*k)
				if !(image.Point{X: x, Y: y}).In(img.Rect) {
					continue
				}
				q := img.NRGBAAt(x, y)
				if q.A < 200 {
					continue
				}
				key := [3]uint8{q.R >> 3, q.G >> 3, q.B >> 3}
				if count[key]++; count[key] > best {
					best = count[key]
					p.Skin = fmt.Sprintf("#%02x%02x%02x", q.R, q.G, q.B)
				}
			}
		}
		c.Parts[name] = p
	}
}
