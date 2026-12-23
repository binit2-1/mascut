// Package character turns one drawing of a person's character into a figure
// with moods that can talk. An SVG is taken apart into its shapes; a coding
// agent says which shapes are the head, the arms, the eyes and so on, and how
// they stand in every mood. It answers with data, never with code.
package character

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Limits keep a figure light enough to draw thirty times a second.
const (
	maxSVG      = 3 << 20
	maxElements = 6000
	maxUnits    = 90 // more numbers than this cannot be read in a picture
)

// Unit is one piece of the drawing that can be moved, bottom to top.
type Unit struct {
	SVG   string `json:"svg"`
	Label string `json:"label,omitempty"` // the name its maker gave it
}

type node struct {
	tag   string
	attrs map[string]string
	kids  []*node
}

// shapes may be drawn. Everything else in a file is left out: scripts, event
// handlers, links, style sheets, text, animation and foreign content.
var shapes = map[string]bool{"path": true, "rect": true, "circle": true, "ellipse": true, "line": true, "polyline": true, "polygon": true, "image": true}

var containers = map[string]bool{"svg": true, "g": true, "a": true, "switch": true, "symbol": true}

// paints are looked up by id from an attribute.
var paints = map[string]bool{"linearGradient": true, "radialGradient": true, "clipPath": true, "mask": true, "stop": true, "pattern": true}

// inherited attributes are handed down to the shapes when a group is opened.
var inherited = []string{"fill", "stroke", "stroke-width", "stroke-linecap", "stroke-linejoin", "stroke-miterlimit", "stroke-dasharray",
	"stroke-dashoffset", "fill-rule", "clip-rule", "fill-opacity", "stroke-opacity", "color"}

// own attributes stay on the element that has them.
var own = map[string]bool{"d": true, "x": true, "y": true, "width": true, "height": true, "rx": true, "ry": true, "cx": true, "cy": true, "r": true,
	"x1": true, "y1": true, "x2": true, "y2": true, "points": true, "opacity": true, "transform": true, "id": true, "clip-path": true, "mask": true,
	"offset": true, "stop-color": true, "stop-opacity": true, "gradientUnits": true, "gradientTransform": true, "spreadMethod": true, "fx": true, "fy": true, "fr": true,
	"clipPathUnits": true, "maskUnits": true, "maskContentUnits": true, "patternUnits": true, "patternContentUnits": true, "patternTransform": true,
	"viewBox": true, "preserveAspectRatio": true, "href": true, "paint-order": true, "vector-effect": true, "pathLength": true, "mix-blend-mode": false}

var (
	plain   = regexp.MustCompile(`^[\w\s#%.,()+\-/:]*$`)
	local   = regexp.MustCompile(`url\(\s*["']?#([\w.:\-]+)["']?\s*\)`)
	picture = regexp.MustCompile(`^data:image/(png|jpeg|webp);base64,[A-Za-z0-9+/=\s]+$`)
	numbers = regexp.MustCompile(`-?(?:\d+\.?\d*|\.\d+)(?:e-?\d+)?`)
	rule    = regexp.MustCompile(`(?s)([^{}]+)\{([^{}]*)\}`)
)

func allowed(name string) bool { return own[name] || slices.Contains(inherited, name) }

// value returns a safe attribute value, or false.
func value(name, v string) (string, bool) {
	v = strings.TrimSpace(v)
	switch {
	case name == "href":
		if strings.HasPrefix(v, "#") && plain.MatchString(v) || picture.MatchString(v) {
			return v, true
		}
		return "", false
	case name == "d" || name == "points":
		return v, !strings.ContainsAny(v, `<>"'&;(){}`)
	case strings.Contains(strings.ToLower(v), "url"):
		m := local.FindStringSubmatch(v)
		if m == nil {
			return "", false
		}
		return "url(#" + m[1] + ")", true
	}
	return v, plain.MatchString(v) && !strings.Contains(strings.ToLower(v), "script")
}

// parse reads an SVG into a tree of allowed elements.
func parse(data []byte) (*node, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	root := &node{tag: "root", attrs: map[string]string{}}
	stack := []*node{root}
	css := ""
	count := 0
	for {
		t, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("this SVG cannot be read: %w", err)
		}
		switch t := t.(type) {
		case xml.StartElement:
			tag := t.Name.Local
			if tag == "style" {
				var s string
				if err := d.DecodeElement(&s, &t); err == nil {
					css += s
				}
				continue
			}
			if !shapes[tag] && !containers[tag] && !paints[tag] && tag != "defs" && tag != "use" {
				if err := d.Skip(); err != nil {
					return nil, fmt.Errorf("this SVG cannot be read: %w", err)
				}
				continue
			}
			if count++; count > maxElements {
				return nil, fmt.Errorf("this SVG has more than %d shapes. Simplify it first, or use a PNG", maxElements)
			}
			n := &node{tag: tag, attrs: map[string]string{}}
			for _, a := range t.Attr {
				switch name := a.Name.Local; name {
				case "style", "class", "label", "display", "visibility":
					n.attrs[name] = a.Value // read below, never written out
				default:
					if allowed(name) {
						if v, ok := value(name, a.Value); ok {
							n.attrs[name] = v
						}
					}
				}
			}
			top := stack[len(stack)-1]
			top.kids = append(top.kids, n)
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	applyCSS(root, css)
	return root, nil
}

// applyCSS turns style sheets and style attributes into plain attributes. A
// style sheet inside the page would reach far beyond the drawing.
func applyCSS(root *node, css string) {
	type style struct{ sel, body string }
	var rules []style
	css = regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(css, "")
	css = regexp.MustCompile(`@[^;{]*;`).ReplaceAllString(css, "") // @import and the like
	for _, m := range rule.FindAllStringSubmatch(css, -1) {
		for _, sel := range strings.Split(m[1], ",") {
			rules = append(rules, style{strings.TrimSpace(sel), m[2]})
		}
	}
	set := func(n *node, body string) {
		for _, d := range strings.Split(body, ";") {
			k, v, ok := strings.Cut(d, ":")
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v), "!important"))
			if !ok {
				continue
			}
			if k == "display" || k == "visibility" {
				n.attrs[k] = v
				continue
			}
			if k == "transform" || !allowed(k) { // CSS transforms have other units
				continue
			}
			if v, ok := value(k, strings.TrimSuffix(v, "px")); ok {
				n.attrs[k] = v
			}
		}
	}
	var walk func(n *node)
	walk = func(n *node) {
		classes := strings.Fields(n.attrs["class"])
		for _, r := range rules {
			if r.sel == n.tag || strings.HasPrefix(r.sel, "#") && r.sel[1:] == n.attrs["id"] ||
				strings.HasPrefix(r.sel, ".") && slices.Contains(classes, r.sel[1:]) {
				set(n, r.body)
			}
		}
		set(n, n.attrs["style"])
		delete(n.attrs, "style")
		delete(n.attrs, "class")
		for _, k := range n.kids {
			walk(k)
		}
	}
	walk(root)
}

func (n *node) hidden() bool {
	return n.attrs["display"] == "none" || n.attrs["visibility"] == "hidden"
}

// shapesIn counts what is drawn.
func (n *node) shapesIn() int {
	if n.hidden() || paints[n.tag] || n.tag == "defs" {
		return 0
	}
	if shapes[n.tag] || n.tag == "use" {
		return 1
	}
	c := 0
	for _, k := range n.kids {
		c += k.shapesIn()
	}
	return c
}

// write prints the tree again, from the allowed parts only.
func (n *node) write(b *strings.Builder, prefix string) {
	if n.hidden() {
		return
	}
	tag := n.tag
	if containers[tag] {
		tag = "g"
	}
	b.WriteString("<" + tag)
	names := make([]string, 0, len(n.attrs))
	for k := range n.attrs {
		if allowed(k) {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	for _, k := range names {
		v := n.attrs[k]
		switch {
		case k == "id":
			v = prefix + v
		case k == "href" && strings.HasPrefix(v, "#"):
			v = "#" + prefix + v[1:]
		case strings.HasPrefix(v, "url(#"):
			v = "url(#" + prefix + v[5:]
		}
		b.WriteString(" " + k + `="` + escape(v) + `"`)
	}
	if len(n.kids) == 0 {
		b.WriteString("/>")
		return
	}
	b.WriteString(">")
	for _, k := range n.kids {
		k.write(b, prefix)
	}
	b.WriteString("</" + tag + ">")
}

func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// expandUses replaces every <use> by a copy of what it points at.
func expandUses(n *node, ids map[string]*node, depth int) {
	for i, k := range n.kids {
		if k.tag == "use" {
			g := &node{tag: "g", attrs: map[string]string{}}
			for name, v := range k.attrs {
				if name != "href" && name != "x" && name != "y" && name != "width" && name != "height" {
					g.attrs[name] = v
				}
			}
			if x, y := k.attrs["x"], k.attrs["y"]; x != "" || y != "" {
				g.attrs["transform"] = strings.TrimSpace(g.attrs["transform"] + fmt.Sprintf(" translate(%s,%s)", orZero(x), orZero(y)))
			}
			if to := ids[strings.TrimPrefix(k.attrs["href"], "#")]; to != nil && depth < 6 {
				g.kids = []*node{to.copy()}
			}
			n.kids[i] = g
			k = g
			depth++
		}
		expandUses(k, ids, depth)
	}
}

func orZero(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

func (n *node) copy() *node {
	c := &node{tag: n.tag, attrs: map[string]string{}}
	for k, v := range n.attrs {
		if k != "id" {
			c.attrs[k] = v
		}
	}
	if c.tag == "symbol" {
		c.tag = "g"
	}
	for _, k := range n.kids {
		c.kids = append(c.kids, k.copy())
	}
	return c
}

// layer is a unit on its way: an element with everything its parents gave it.
type layer struct {
	n      *node
	down   map[string]string
	moves  string
	label  string
	closed bool // cannot be opened without changing how it looks
}

// Clean reads an SVG file into its view box, shared paints and movable
// pieces. Ids get the prefix, so two figures in one page do not mix.
func Clean(data []byte, prefix string) (view [4]float64, defs string, units []Unit, err error) {
	if len(data) > maxSVG {
		return view, "", nil, errors.New("this SVG is larger than 3 MB. Simplify it first, or use a PNG")
	}
	root, err := parse(data)
	if err != nil {
		return view, "", nil, err
	}
	i := slices.IndexFunc(root.kids, func(n *node) bool { return n.tag == "svg" })
	if i < 0 {
		return view, "", nil, errors.New("this is not an SVG drawing")
	}
	svg := root.kids[i]
	view = viewBox(svg)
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

	var d strings.Builder
	var collect func(n *node)
	collect = func(n *node) {
		for _, k := range n.kids {
			if paints[k.tag] && k.tag != "stop" {
				k.write(&d, prefix)
			} else {
				collect(k)
			}
		}
	}
	collect(svg)

	total := svg.shapesIn()
	if total == 0 {
		return view, "", nil, errors.New("nothing to draw was found in this SVG. Text has to be turned into outlines first")
	}
	open := func(l layer) []layer {
		down := map[string]string{}
		for k, v := range l.down {
			down[k] = v
		}
		for _, k := range inherited {
			if v, ok := l.n.attrs[k]; ok {
				down[k] = v
			}
		}
		moves := strings.TrimSpace(l.moves + " " + l.n.attrs["transform"])
		var out []layer
		for _, k := range l.n.kids {
			if k.shapesIn() == 0 {
				continue
			}
			label := l.label
			for _, s := range []string{k.attrs["label"], k.attrs["id"]} {
				if s != "" && len(s) < 40 {
					label = strings.Trim(label+"/"+s, "/")
					break
				}
			}
			// A clip around nearly everything is only the edge of the page.
			page := k.shapesIn()*10 > total*6 && k.attrs["mask"] == "" && (k.attrs["opacity"] == "" || k.attrs["opacity"] == "1")
			closed := shapes[k.tag] || !page && (k.attrs["opacity"] != "" || k.attrs["clip-path"] != "" || k.attrs["mask"] != "")
			out = append(out, layer{k, down, moves, label, closed})
		}
		return out
	}
	svg.attrs["transform"] = ""
	list := open(layer{n: svg})
	for { // open the biggest group while the numbers stay readable
		best := -1
		for i, l := range list {
			if !l.closed && (best < 0 || l.n.shapesIn() > list[best].n.shapesIn()) {
				best = i
			}
		}
		if best < 0 {
			break
		}
		kids := open(list[best])
		if len(list)-1+len(kids) > maxUnits {
			list[best].closed = true
			continue
		}
		list = slices.Replace(list, best, best+1, kids...)
	}
	for _, l := range list {
		var b strings.Builder
		wrap := &node{tag: "g", attrs: map[string]string{}, kids: []*node{l.n}}
		for k, v := range l.down {
			wrap.attrs[k] = v
		}
		if l.moves != "" {
			wrap.attrs["transform"] = l.moves
		}
		strip(l.n)
		wrap.write(&b, prefix)
		units = append(units, Unit{SVG: b.String(), Label: l.label})
	}
	return view, d.String(), units, nil
}

// strip removes ids that nothing looks up any more, and paints that were
// already collected.
func strip(n *node) {
	delete(n.attrs, "id")
	n.kids = slices.DeleteFunc(n.kids, func(k *node) bool { return paints[k.tag] || k.tag == "defs" })
	for _, k := range n.kids {
		strip(k)
	}
}

// Fragment cleans a few shapes an AI has drawn.
func Fragment(svg string) (string, error) { return fragment(svg, 20000) }

func fragment(svg string, most int) (string, error) {
	if len(svg) > most {
		return "", errors.New("an extra drawing is too large")
	}
	root, err := parse([]byte("<svg>" + svg + "</svg>"))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, s := range root.kids {
		for _, k := range s.kids {
			if shapes[k.tag] && k.tag != "image" || k.tag == "g" {
				strip(k)
				k.write(&b, "")
			}
		}
	}
	return b.String(), nil
}

func viewBox(svg *node) (v [4]float64) {
	read := func(s string) (out []float64) {
		for _, m := range numbers.FindAllString(s, -1) {
			var f float64
			fmt.Sscan(m, &f)
			out = append(out, f)
		}
		return out
	}
	if n := read(svg.attrs["viewBox"]); len(n) == 4 && n[2] > 0 && n[3] > 0 {
		return [4]float64(n)
	}
	w, h := read(svg.attrs["width"]), read(svg.attrs["height"])
	if len(w) > 0 && len(h) > 0 && w[0] > 0 && h[0] > 0 {
		return [4]float64{0, 0, w[0], h[0]}
	}
	return [4]float64{0, 0, 300, 150}
}

// rewrite cleans markup that was already taken apart, keeping its ids.
func rewrite(svg string) (string, error) {
	if svg == "" {
		return "", nil
	}
	root, err := parse([]byte("<svg>" + svg + "</svg>"))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, s := range root.kids {
		for _, k := range s.kids {
			k.write(&b, "")
		}
	}
	return b.String(), nil
}
