package character

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// recipe is figure.json, which may lie in the folder of a character with a
// face. Everything in it has a default.
type recipe struct {
	Name  string `json:"name"`
	Poses map[string]struct {
		Face [4]float64 `json:"face"` // where the middle of the face goes (x, y), its width, degrees
		Move [2]float64 `json:"move"` // moves the whole drawing, to line it up with the others
	} `json:"poses"`
	Moods map[string]struct {
		Body string `json:"body"`
		Look *Look  `json:"look"`
	} `json:"moods"`
}

// Build makes a character that acts with its face from a folder:
//
//	poses/*.svg   the body, one drawing per pose, with an empty layer "face"
//	face.svg      one face with named layers
//	figure.json   optional: places and moods
//
// No AI is needed. Building again takes over what was changed in the files.
func Build(ctx context.Context, folder, name string) (*Character, error) {
	var r recipe
	if data, err := os.ReadFile(filepath.Join(folder, "figure.json")); err == nil {
		if err := json.Unmarshal(data, &r); err != nil {
			return nil, fmt.Errorf("figure.json: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	for _, s := range []string{r.Name, filepath.Base(filepath.Clean(folder))} {
		if name = strings.TrimSpace(name); name == "" {
			name = s
		}
	}
	files, _ := filepath.Glob(filepath.Join(folder, "poses", "*.svg"))
	if len(files) == 0 {
		return nil, fmt.Errorf("there are no drawings in %s", filepath.Join(folder, "poses"))
	}
	c := &Character{ID: slug(name), Name: name, Units: []Unit{}, Parts: map[string]Part{}, Moods: map[string]Mood{}, Bodies: map[string]Body{}}
	old, _, err := Open(c.ID)
	if err == nil && old.Face == nil {
		c.ID = newID(name) // never over another kind of character
	}
	svg, defs, err := layers(filepath.Join(folder, "face.svg"))
	if err != nil {
		return nil, err
	}
	e, err := newEasel(ctx)
	if err != nil {
		return nil, err
	}
	defer e.close()
	whole, err := e.readFace(c, svg, defs)
	if err != nil {
		return nil, fmt.Errorf("face.svg: %w", err)
	}

	union := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, file := range files {
		pose := strings.TrimSuffix(filepath.Base(file), ".svg")
		if !idName.MatchString(pose) {
			return nil, fmt.Errorf("%s: name it with small letters, digits and dashes", file)
		}
		want := r.Poses[pose]
		b, box, err := e.readBody(file, c.ID+"-"+pose+"-", whole, want.Face)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		b.At = want.Move
		c.Bodies[pose] = b
		union[0], union[1] = min(union[0], box[0]+b.At[0]), min(union[1], box[1]+b.At[1])
		union[2], union[3] = max(union[2], box[0]+box[2]+b.At[0]), max(union[3], box[1]+box[3]+b.At[1])
	}
	c.View = [4]float64{math.Floor(union[0]), math.Floor(union[1]), math.Ceil(union[2] - union[0]), math.Ceil(union[3] - union[1])}

	for id := range r.Moods {
		if _, ok := looks[id]; !ok {
			return nil, fmt.Errorf("figure.json: there is no mood %q", id)
		}
	}
	for _, m := range Moods {
		look, body := looks[m.ID], ""
		// A drawing named after the mood itself always wins.
		for _, p := range append([]string{r.Moods[m.ID].Body, m.ID}, bodyOf[m.ID]...) {
			if _, ok := c.Bodies[p]; ok {
				body = p
				break
			}
			if p != "" && p == r.Moods[m.ID].Body {
				return nil, fmt.Errorf("figure.json: %s wants the pose %q, which is not in the folder", m.ID, p)
			}
		}
		if body == "" {
			body = strings.TrimSuffix(filepath.Base(files[0]), ".svg")
		}
		if own := r.Moods[m.ID].Look; own != nil {
			look = *own
		}
		c.Moods[m.ID] = Mood{Body: body, Look: &look}
	}
	if err := c.Check(); err != nil {
		return nil, err
	}
	work := e.work
	if err := c.drawSheet(e, work, filepath.Join(work, Sheet)); err != nil {
		return nil, err
	}
	return c, c.keep(work)
}

// layers reads a drawing and returns its named layers, in order. Groups around
// everything, as Figma writes them for a frame, are opened.
func layers(file string) (*node, []*node, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	if len(data) > maxSVG {
		return nil, nil, fmt.Errorf("%s is larger than 3 MB. Simplify it first", file)
	}
	root, err := parse(data)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", file, err)
	}
	i := slices.IndexFunc(root.kids, func(n *node) bool { return n.tag == "svg" })
	if i < 0 {
		return nil, nil, fmt.Errorf("%s is not an SVG drawing", file)
	}
	svg := root.kids[i]
	ids := map[string]*node{}
	var index func(n *node)
	index = func(n *node) {
		if id := n.attrs["id"]; id != "" && ids[id] == nil {
			ids[id] = n
		}
		for _, k := range n.kids {
			index(k)
		}
	}
	index(svg)
	expandUses(svg, ids, 0)
	var defs []*node
	var collect func(n *node)
	collect = func(n *node) {
		n.kids = slices.DeleteFunc(n.kids, func(k *node) bool {
			if paints[k.tag] && k.tag != "stop" {
				defs = append(defs, k)
				return true
			}
			collect(k)
			return k.tag == "defs"
		})
	}
	collect(svg)
	return svg, defs, nil
}

func written(prefix string, nodes ...*node) string {
	var b strings.Builder
	for _, n := range nodes {
		n.write(&b, prefix)
	}
	return b.String()
}

// around is what a layer inherits from the groups it lies in.
func around(svg *node, path []*node, kids ...*node) *node {
	out := kids
	for _, p := range slices.Backward(path) {
		g := &node{tag: "g", attrs: map[string]string{}, kids: out}
		for k, v := range p.attrs {
			if k == "id" || k == "x" || k == "y" || k == "width" || k == "height" || k == "viewBox" {
				continue
			}
			g.attrs[k] = v
		}
		out = []*node{g}
	}
	if len(out) == 1 {
		return out[0]
	}
	return &node{tag: "g", attrs: map[string]string{}, kids: out}
}

// find returns the way to the layer with this id, the layer last.
func find(n *node, id string) []*node {
	for _, k := range n.kids {
		if strings.EqualFold(k.attrs["id"], id) {
			return []*node{n, k}
		}
		if p := find(k, id); p != nil {
			return append([]*node{n}, p...)
		}
	}
	return nil
}

// in the browser: boxes and points in the coordinates of the drawing.
const measuring = `const s=document.querySelector("#s"),inv=s.getScreenCTM().inverse();
const pt=(m,x,y)=>{const p=new DOMPoint(x,y).matrixTransform(m);return [Math.round(p.x*100)/100,Math.round(p.y*100)/100]};
const box=g=>{const X=[],Y=[];for(const e of g.querySelectorAll("path,rect,circle,ellipse,line,polyline,polygon")){const b=e.getBBox(),m=inv.multiply(e.getScreenCTM());for(const [x,y] of [[0,0],[1,0],[0,1],[1,1]]){const p=pt(m,b.x+x*b.width,b.y+y*b.height);X.push(p[0]);Y.push(p[1])}}
if(!X.length)return null;const x=Math.min(...X),y=Math.min(...Y);return [x,y,Math.max(...X)-x,Math.max(...Y)-y]};
const lid=g=>{let best=null,len=0;for(const e of g.querySelectorAll("path,line,polyline")){const l=e.getTotalLength();if(l>len){len=l;best=e}}
if(!best)return [];const m=inv.multiply(best.getScreenCTM()),out=[];for(let i=0;i<=36;i++){const p=best.getPointAtLength(len*i/36);out.push(pt(m,p.x,p.y))}
if(out[0][0]>out[36][0])out.reverse();return out};
`

func (e *easel) readFace(c *Character, svg *node, defs []*node) (whole [4]float64, err error) {
	if len(defs) > 0 {
		return whole, errors.New("a face can have plain colours only, no gradients or masks")
	}
	f := &Face{Eyes: map[string]Eye{}, Brows: map[string]Brow{}, Mouths: map[string]map[string]string{}}
	part := func(id string, need bool) (string, error) {
		p := find(svg, id)
		if p == nil {
			if need {
				return "", fmt.Errorf("the layer %q is missing. It needs browL, browR, eyeL-top, eyeL-bottom, eyeR-top, eyeR-bottom, irisL, irisR and at least one mouth, such as mouth-smile-open", id)
			}
			return "", nil
		}
		n := around(svg, p[:len(p)-1], p[len(p)-1])
		return written("", n), nil
	}
	parts := map[string]string{}
	for _, s := range []string{"L", "R"} {
		for _, id := range []string{"brow" + s, "eye" + s + "-top", "eye" + s + "-bottom", "iris" + s, "pupil" + s} {
			if parts[id], err = part(id, id != "pupil"+s); err != nil {
				return whole, err
			}
		}
	}
	for _, feeling := range feelings {
		for _, shape := range shapeIDs {
			id := "mouth-" + feeling + "-" + shape
			if parts[id], err = part(id, false); err != nil {
				return whole, err
			}
			if parts[id] != "" {
				if f.Mouths[feeling] == nil {
					f.Mouths[feeling] = map[string]string{}
				}
				f.Mouths[feeling][shape] = parts[id]
			}
		}
	}
	if len(f.Mouths) == 0 {
		return whole, errors.New("there is no mouth. Name its layers mouth-smile-closed, mouth-smile-open and so on")
	}
	v := viewBox(svg)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg id="s" viewBox="%g %g %g %g" width="1000">`, v[0], v[1], v[2], v[3])
	for id, p := range parts {
		if p != "" {
			fmt.Fprintf(&b, `<g class="p" data-id="%s">%s</g>`, id, p)
		}
	}
	b.WriteString("</svg>")
	raw, err := e.page(b.String(), measuring+`const r={};for(const g of document.querySelectorAll(".p")){const id=g.dataset.id;r[id]={box:box(g),line:/^eye/.test(id)?lid(g):null,w:0};
if(/^eye/.test(id)){const p=g.querySelector("path,line,polyline");if(p){const m=inv.multiply(p.getScreenCTM());r[id].w=parseFloat(getComputedStyle(p).strokeWidth)*Math.hypot(m.a,m.b)}}}return r`)
	if err != nil {
		return whole, err
	}
	var seen map[string]struct {
		Box  *[4]float64
		Line [][2]float64
		W    float64
	}
	if err := json.Unmarshal(raw, &seen); err != nil {
		return whole, err
	}
	mid := func(id string) [2]float64 {
		b := seen[id].Box
		if b == nil {
			return [2]float64{}
		}
		return [2]float64{math.Round(b[0] + b[2]/2), math.Round(b[1] + b[3]/2)}
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	widest := map[string]float64{}
	for id, p := range seen {
		if p.Box == nil {
			return whole, fmt.Errorf("the layer %q is empty", id)
		}
		if strings.HasPrefix(id, "mouth-") {
			widest[id] = p.Box[2]
			continue
		}
		x0, y0, x1, y1 = min(x0, p.Box[0]), min(y0, p.Box[1]), max(x1, p.Box[0]+p.Box[2]), max(y1, p.Box[1]+p.Box[3])
	}
	var mouth string // the widest one is where the mouth is
	for id, w := range widest {
		if mouth == "" || w > widest[mouth] || w == widest[mouth] && id < mouth {
			mouth = id
		}
	}
	m := seen[mouth].Box
	x0, y0, x1, y1 = min(x0, m[0]), min(y0, m[1]), max(x1, m[0]+m[2]), max(y1, m[1]+m[3])
	f.Mid = mid(mouth)
	for _, s := range []string{"L", "R"} {
		pupil := "pupil" + s
		if parts[pupil] == "" {
			pupil = "iris" + s
		}
		f.Eyes[s] = Eye{Top: seen["eye"+s+"-top"].Line, Bottom: seen["eye"+s+"-bottom"].Line, Iris: parts["iris"+s], Pupil: parts["pupil"+s], Mid: mid(pupil)}
		f.Brows[s] = Brow{SVG: parts["brow"+s], Mid: mid("brow" + s)}
		f.Line = max(f.Line, math.Round(seen["eye"+s+"-top"].W*10)/10)
	}
	c.Face = f
	return [4]float64{x0, y0, x1 - x0, y1 - y0}, nil
}

// readBody splits a pose at its empty face. It returns the box of the drawing.
func (e *easel) readBody(file, prefix string, face, want [4]float64) (b Body, box [4]float64, err error) {
	svg, defs, err := layers(file)
	if err != nil {
		return b, box, err
	}
	way := find(svg, "face")
	if way == nil {
		return b, box, errors.New(`it needs a layer "face": the empty skin of the face. What lies over it, such as hair or a hand, has to come after it`)
	}
	parent, empty := way[len(way)-2], way[len(way)-1]
	outer := way[:len(way)-1]
	i := slices.Index(parent.kids, empty)
	// Layers further out than the face's own group belong to the same sides.
	var before, after []*node
	for d := range outer[:len(outer)-1] {
		j := slices.Index(outer[d].kids, outer[d+1])
		before = append(before, around(svg, outer[:d+1], outer[d].kids[:j]...))
		after = append([]*node{around(svg, outer[:d+1], outer[d].kids[j+1:]...)}, after...)
	}
	before = append(before, around(svg, outer, parent.kids[:i+1]...))
	after = append([]*node{around(svg, outer, parent.kids[i+1:]...)}, after...)
	b.Back, b.Front, b.Defs = written(prefix, before...), written(prefix, after...), written(prefix, defs...)

	v := viewBox(svg)
	raw, err := e.page(fmt.Sprintf(`<svg id="s" viewBox="%g %g %g %g" width="1000"><defs>%s</defs><g id="all">%s%s</g><g id="empty">%s</g></svg>`, v[0], v[1], v[2], v[3], b.Defs, b.Back, b.Front, written(prefix, around(svg, outer, empty))),
		measuring+`const q=document.querySelector("#empty");let clip="";for(const p of q.querySelectorAll("path,rect,circle,ellipse,polygon")){const m=inv.multiply(p.getScreenCTM());const k=p.cloneNode();k.removeAttribute("id");k.removeAttribute("clip-path");k.setAttribute("transform","matrix("+[m.a,m.b,m.c,m.d,m.e,m.f].map(v=>Math.round(v*1e4)/1e4).join(" ")+")");clip+=k.outerHTML.replace(/ xmlns="[^"]*"/,"")}return {all:box(document.querySelector("#all")),face:box(q),clip}`)
	if err != nil {
		return b, box, err
	}
	var seen struct {
		All, Face *[4]float64
		Clip      string
	}
	if err := json.Unmarshal(raw, &seen); err != nil {
		return b, box, err
	}
	if seen.All == nil || seen.Face == nil || seen.Clip == "" {
		return b, box, errors.New(`its layer "face" is empty: it has to hold the skin of the face`)
	}
	b.Clip = seen.Clip
	if want[2] <= 0 { // in the middle, a little below the hair
		q := seen.Face
		want = [4]float64{q[0] + q[2]/2, q[1] + q[3]*0.56, q[2] * 0.72, want[3]}
	}
	k := want[2] / face[2]
	r := want[3] * math.Pi / 180
	cos, sin := math.Cos(r)*k, math.Sin(r)*k
	mx, my := face[0]+face[2]/2, face[1]+face[3]/2
	b.Face = [6]float64{cos, sin, -sin, cos, want[0] - cos*mx + sin*my, want[1] - sin*mx - cos*my}
	for i := range b.Face {
		b.Face[i] = math.Round(b.Face[i]*1e4) / 1e4
	}
	return b, *seen.All, nil
}
