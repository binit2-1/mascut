package character

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut"
	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/run"
)

// easel is a hidden browser that draws figures with the video's own renderer,
// so a sheet shows exactly what a video will show.
type easel struct {
	ctx  context.Context
	c    *run.Chrome
	work string
	n    int
}

func newEasel(ctx context.Context) (*easel, error) {
	work, err := os.MkdirTemp("", "mascut-character-")
	if err != nil {
		return nil, err
	}
	c, err := run.StartChromeContext(ctx, 1500, 1100)
	if err != nil {
		os.RemoveAll(work)
		return nil, err
	}
	return &easel{ctx: ctx, c: c, work: work}, nil
}

func (e *easel) close() {
	e.c.Close()
	os.RemoveAll(e.work)
}

// page shows a page with the renderer in it and waits until script is done.
func (e *easel) page(body, script string) (json.RawMessage, error) {
	js, err := fs.ReadFile(mascut.Files, "assets/renderer/mascut-render.js")
	if err != nil {
		return nil, err
	}
	e.n++
	file := filepath.Join(e.work, fmt.Sprintf("page%d.html", e.n))
	page := `<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:">
<style>body{margin:0;background:#8d93a5;font:700 20px sans-serif;color:#fff}svg{display:block}</style>` + body +
		"<script>" + string(js) + "</script><script>window.__r=null;(async()=>{" + script + "})().then(r=>{window.__r={ok:r??1}},e=>{window.__r={err:String(e)}})</script>"
	if err := os.WriteFile(file, []byte(page), 0o600); err != nil {
		return nil, err
	}
	if err := e.c.Navigate(proc.FileURL(file)); errors.Is(err, run.ErrLost) && e.ctx.Err() == nil {
		// The AI thinks for minutes, and the computer may have slept meanwhile.
		c, err := run.StartChromeContext(e.ctx, 1500, 1100)
		if err != nil {
			return nil, err
		}
		e.c.Close()
		e.c = c
		if err := c.Navigate(proc.FileURL(file)); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	for range 200 {
		raw, err := e.c.Eval(`window.__r`)
		if err == nil && len(raw) > 0 && string(raw) != "null" {
			var r struct {
				OK  json.RawMessage
				Err string
			}
			if err := json.Unmarshal(raw, &r); err != nil {
				return nil, err
			}
			if r.Err != "" {
				return nil, fmt.Errorf("drawing the character: %s", r.Err)
			}
			return r.OK, nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil, fmt.Errorf("drawing the character took too long")
}

func (e *easel) save(w, h int, name string) (string, error) {
	file := filepath.Join(e.work, name)
	f, err := os.Create(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return file, e.c.ScreenshotPNG(f, &run.Rect{W: float64(w), H: float64(h)})
}

// Pictures are its files as data addresses, by name.
func (c *Character) Pictures(dir string) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range c.Files() {
		data, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			return nil, err
		}
		out[f] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	}
	return out, nil
}

// measure returns where every piece lies: x, y, width, height.
func (e *easel) measure(c *Character) ([][4]float64, error) {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg id="s" viewBox="%g %g %g %g" width="800"><defs>%s</defs>`, c.View[0], c.View[1], c.View[2], c.View[3], c.Defs)
	for _, u := range c.Units {
		b.WriteString("<g class=u>" + u.SVG + "</g>")
	}
	b.WriteString("</svg>")
	raw, err := e.page(b.String(), `return [...document.querySelectorAll(".u")].map(g=>{const b=g.getBBox();return [b.x,b.y,b.width,b.height].map(v=>Math.round(v*10)/10)})`)
	if err != nil {
		return nil, err
	}
	var out [][4]float64
	return out, json.Unmarshal(raw, &out)
}

// ruled is the figure with a grid of coordinates on it.
func (e *easel) ruled(c *Character, dir string) (string, error) {
	v := c.View
	art := ""
	if c.Art != "" {
		all, err := c.Pictures(dir)
		if err != nil {
			return "", err
		}
		art = all[c.Art]
	}
	var b strings.Builder
	h := 1000.0
	w := h * v[2] / v[3]
	if w > 1300 {
		w, h = 1300, 1300*v[3]/v[2]
	}
	fmt.Fprintf(&b, `<svg viewBox="%g %g %g %g" width="%.0f" height="%.0f"><defs>%s</defs>`, v[0], v[1], v[2], v[3], w, h, c.Defs)
	for _, u := range c.Units {
		b.WriteString(u.SVG)
	}
	if art != "" {
		fmt.Fprintf(&b, `<image href="%s" x="%g" y="%g" width="%g" height="%g"/>`, art, v[0], v[1], v[2], v[3])
	}
	size := max(v[2], v[3])
	for i := 1; i < 20; i++ {
		d := size * float64(i) / 20
		op := map[bool]string{true: ".75", false: ".28"}[i%2 == 0]
		if d < v[2] {
			fmt.Fprintf(&b, `<path d="M%g %gV%g" stroke="#00e5ff" stroke-width="%g" opacity="%s"/>`, v[0]+d, v[1], v[1]+v[3], size/700, op)
			if i%2 == 0 {
				fmt.Fprintf(&b, `<text x="%g" y="%g" font-size="%g" fill="#003a8c">%.0f</text>`, v[0]+d+size/300, v[1]+size/45, size/45, v[0]+d)
			}
		}
		if d < v[3] {
			fmt.Fprintf(&b, `<path d="M%g %gH%g" stroke="#00e5ff" stroke-width="%g" opacity="%s"/>`, v[0], v[1]+d, v[0]+v[2], size/700, op)
			if i%2 == 0 {
				fmt.Fprintf(&b, `<text x="%g" y="%g" font-size="%g" fill="#003a8c">%.0f</text>`, v[0]+size/300, v[1]+d-size/300, size/45, v[1]+d)
			}
		}
	}
	b.WriteString("</svg>")
	if _, err := e.page(b.String(), `await Promise.all([...document.images].map(i=>i.decode()));await new Promise(r=>setTimeout(r,100))`); err != nil {
		return "", err
	}
	return e.save(int(w), int(h), "figure.png")
}

// pieces shows every piece by itself with its number, over a faint figure.
func (e *easel) pieces(c *Character) (string, error) {
	v := c.View
	const w, cols = 148, 10
	h := min(220, w*v[3]/v[2])
	var b, faint strings.Builder
	for _, u := range c.Units {
		faint.WriteString(u.SVG)
	}
	fmt.Fprintf(&b, `<svg width="0" height="0" style="position:absolute"><defs>%s<g id="all" opacity=".16">%s</g></defs></svg><div style="display:grid;grid-template-columns:repeat(%d,%dpx);gap:2px;width:1500px">`, c.Defs, faint.String(), cols, w)
	for i, u := range c.Units {
		fmt.Fprintf(&b, `<div style="background:#aab0c2;position:relative"><svg viewBox="%g %g %g %g" width="%d" height="%.0f"><use href="#all"/>%s</svg><b style="position:absolute;left:2px;top:0;background:#000;padding:0 5px">%d</b></div>`, v[0], v[1], v[2], v[3], w, h, u.SVG, i)
	}
	b.WriteString("</div>")
	rows := (len(c.Units) + cols - 1) / cols
	height := rows * (int(h) + 3)
	if _, err := e.page(b.String(), ``); err != nil {
		return "", err
	}
	return e.save(1500, min(height, 2200), "pieces.png")
}

// Cell is one figure on a sheet.
type cell struct {
	mood  string
	mouth int
	t     float64
	name  string
}

// sheet draws figures next to each other, five in a row.
func (e *easel) sheet(c *Character, dir, name string, cells []cell, cols int) (string, error) {
	art, err := c.Pictures(dir)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	w := 1500 / cols
	v := c.View
	inner := float64(w) * 0.62
	h := int(inner*v[3]/v[2]*1.22) + 30
	var b strings.Builder
	fmt.Fprintf(&b, `<div style="display:grid;grid-template-columns:repeat(%d,%dpx)">`, cols, w)
	for i, x := range cells {
		fmt.Fprintf(&b, `<div class=c data-i="%d" style="height:%dpx;overflow:hidden;position:relative;background:%s"><div style="position:absolute;left:19%%;bottom:0;width:62%%" class=f></div><span style="position:absolute;left:8px;top:4px;text-shadow:0 0 4px #000">%s</span></div>`,
			i, h, map[bool]string{true: "#8d93a5", false: "#7d8395"}[(i+i/cols)%2 == 0], html.EscapeString(x.name))
	}
	b.WriteString("</div>")
	type js struct {
		Mood  string  `json:"mood"`
		Mouth int     `json:"mouth"`
		T     float64 `json:"t"`
	}
	var list []js
	for _, x := range cells {
		list = append(list, js{x.mood, x.mouth, x.t})
	}
	what, _ := json.Marshal(list)
	url, _ := json.Marshal(art)
	script := fmt.Sprintf(`const c=%s,l=%s,u=%s;document.querySelectorAll(".f").forEach((d,i)=>{d.innerHTML=MascutRender.figureSVG(c,l[i].mood,u);MascutRender.poseFigure(d.firstChild,c,l[i].mood,l[i].t,l[i].mouth)});await Promise.all([...document.querySelectorAll("image")].map(i=>new Promise(r=>{const x=new Image;x.onload=x.onerror=r;x.src=i.getAttribute("href")})));await new Promise(r=>setTimeout(r,150))`, data, what, url)
	if _, err := e.page(b.String(), script); err != nil {
		return "", err
	}
	rows := (len(cells) + cols - 1) / cols
	return e.save(1500, rows*h, name)
}
