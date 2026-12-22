package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
)

// Box is where something really is on screen, in % of the frame.
type Box struct {
	Beat    string  `json:"beat"`
	Overlay int     `json:"overlay"` // index in the beat, -1 for a part of the shot
	Kind    string  `json:"kind"`    // text | card | picture | figure
	X       float64 `json:"x"`       // left edge
	Y       float64 `json:"y"`       // top edge
	W       float64 `json:"w"`
	H       float64 `json:"h"`
}

// Only the renderer knows how wide a word is or how high a picture gets, so
// the boxes are read from the drawn frame, not guessed.
const boxesJS = `(() => {
  const frame = document.getElementById("stage").getBoundingClientRect(), out = [];
  const shown = (el) => { for (let e = el; e; e = e.parentElement) { const s = getComputedStyle(e); if (s.visibility === "hidden" || s.display === "none" || +s.opacity < 0.05) return false; } return true; };
  const add = (el, beat, overlay, kind, words) => {
    if (!el || !shown(el)) return;
    let r = el.getBoundingClientRect();
    if (words) { const g = document.createRange(); g.selectNodeContents(el); r = g.getBoundingClientRect(); } // only as wide as its words
    if (r.width < 2 || r.height < 2) return;
    out.push({ beat, overlay, kind, x: (r.left - frame.left) / frame.width * 100, y: (r.top - frame.top) / frame.height * 100, w: r.width / frame.width * 100, h: r.height / frame.height * 100 });
  };
  for (const el of document.querySelectorAll("[data-ref]")) {
    const [beat, layer, i] = el.dataset.ref.split(":");
    if (layer === "overlay") {
      if (el.matches(".arrow, .pointer")) continue;
      if (el.matches(".ov-figure")) { add(el.querySelector(".figure"), beat, +i, "figure"); continue; }
      const pic = el.querySelector(".ovm");
      add(pic || el.querySelector("span") || el, beat, +i, pic ? "picture" : "text");
    } else {
      for (const t of el.querySelectorAll(".title, .subtitle, .kinetic, .kw, .label, .cnum, .clabel, .logoname, .dlabel, .dcap, .dtitlebar, .ln, .htitle, .outlet, .dek, .ttext, .dtext, .who, .dtitle")) add(t, beat, -1, "text", true);
      for (const t of el.querySelectorAll(".dbox, .logo")) add(t, beat, -1, "card");
      for (const t of el.querySelectorAll(".cut-img")) add(t, beat, -1, "picture");
    }
  }
  return JSON.stringify(out);
})()`

// Boxes draws the video at each time and measures what is on screen.
func Boxes(ctx context.Context, pr *project.Project, pl *plan.Plan, ts []float64) ([][]Box, error) {
	out, doc, err := StudioBundle(pr, pl)
	if err != nil {
		return nil, err
	}
	base, stop, err := Serve(out)
	if err != nil {
		return nil, err
	}
	defer stop()
	c, err := run.StartChromeContext(ctx, doc.Width, doc.Height)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if err := c.Navigate(base + "index.html"); err != nil {
		return nil, err
	}
	if err := run.WaitReady(c, 60*time.Second); err != nil {
		return nil, err
	}
	all := make([][]Box, len(ts))
	for i, t := range ts {
		if _, err := c.Eval(fmt.Sprintf("window.__mascut.seek(%.6f)", max(0, min(t, doc.Duration)))); err != nil {
			return nil, err
		}
		v, err := c.Eval(boxesJS)
		if err != nil {
			return nil, err
		}
		var text string
		if err := json.Unmarshal(v, &text); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(text), &all[i]); err != nil {
			return nil, err
		}
	}
	return all, nil
}
