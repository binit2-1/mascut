package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/plan"
)

// diagramProject gives the video a diagram, so its fields can be checked.
func diagramProject(dir string) {
	p := read(dir)
	p.Beats[3].Visual = plan.Visual{Type: "diagram",
		Items:  []plan.DiagramItem{{ID: "a", Text: "Owner", X: 25, Y: 50}, {ID: "b", Text: "Value", X: 70, Y: 50}},
		Arrows: []plan.DiagramArrow{{From: "a", To: "b"}}}
	check(plan.Save(filepath.Join(dir, "plan.json"), p))
}

// tools checks what people know from other editors: the tools over the
// timeline, their keys, the list of keys and the video on the whole screen.
func tools(u *user, dir string) {
	aria := func(name string) string { return `document.querySelector('[aria-label="` + name + `"]')` }
	is := func(expr string) bool { return u.js(`String(!!(`+expr+`))`) == `true` }
	on := func(name string) bool { return is(aria(name) + `.getAttribute("aria-pressed")==="true"`) }

	u.click(`document.querySelector(".tl-bar")`)
	u.key("b")
	nap(100 * time.Millisecond)
	u.expect("B is the blade", on("Blade") && !on("Select"))
	u.key("a")
	nap(100 * time.Millisecond)
	u.expect("A selects again", on("Select"))
	snap := on("Snap to cuts and words")
	u.key("n")
	nap(100 * time.Millisecond)
	u.expect("N switches the snapping", on("Snap to cuts and words") != snap)
	u.key("n")

	// The end of the fifth clip goes to the playhead, and comes back.
	was := read(dir).Beats[5].Start
	x, _ := u.at(`document.querySelectorAll(".tl-shots")[4]`)
	_, y := u.at(`document.querySelector(".tl-ruler")`)
	u.mouse("mousePressed", x, y, 1)
	u.mouse("mouseReleased", x, y, 1)
	nap(300 * time.Millisecond)
	u.key("Escape") // nothing is selected: the clip that shows is meant
	u.click(aria("Trim the end to the playhead"))
	nap(500 * time.Millisecond)
	now := read(dir).Beats[5].Start
	u.expect(fmt.Sprintf("a clip is trimmed to the playhead (%.2f → %.2f)", was, now), now < was-0.2)
	u.click(aria("Undo"))
	nap(500 * time.Millisecond)
	u.expect("and undo takes it back", read(dir).Beats[5].Start == was)

	wide := `document.querySelector(".tl-canvas").offsetWidth`
	before := u.js(wide)
	u.click(aria("Zoom in"))
	u.expect("the timeline zooms", u.js(wide) != before)
	u.click(button("Fit"))
	u.expect("the clips show their pictures", is(`document.querySelector(".tl-strip")`))
	u.shot("timeline")

	u.click(aria("Keyboard shortcuts"))
	u.expect("the keys are listed", strings.Contains(u.js(`document.querySelector("dialog.keys").innerText`), "Split at the playhead"))
	u.shot("shortcuts")
	u.click(`document.querySelector('dialog.keys [aria-label="Close"]')`)
	u.expect("and the list closes", !is(`document.querySelector("dialog.keys")`))

	u.click(aria("Full screen"))
	nap(300 * time.Millisecond)
	u.expect("the video fills the window", is(`document.querySelector(".player").offsetWidth===innerWidth&&document.querySelector(".player-frame").offsetWidth>innerWidth*0.8`))
	u.shot("full-screen")
	u.key("Escape")
	nap(300 * time.Millisecond)
	u.expect("Esc brings the editor back", is(`document.querySelector(".player").offsetWidth<innerWidth`))

	u.click(aria("Video size"))
	u.shot("sizes")
	u.key("Escape")
	nap(200 * time.Millisecond)
	u.click(aria("Other ways to export"))
	u.expect("a quick draft can be exported", is(`[...document.querySelectorAll("[role=menuitem]")].some(b=>b.textContent.includes("Quick draft"))`))
	u.shot("export")
	u.key("Escape")
	nap(200 * time.Millisecond)
}
