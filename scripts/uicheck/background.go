package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/wrenlyte/mascut/internal/plan"
)

func read(dir string) *plan.Plan {
	b, err := os.ReadFile(filepath.Join(dir, "plan.json"))
	check(err)
	var p plan.Plan
	check(json.Unmarshal(b, &p))
	return &p
}

// label is a button found by its aria-label, inside the settings panel.
func label(name string) string { return `document.querySelector('.side [aria-label="` + name + `"]')` }

// backgrounds changes what is behind the whole video and behind one shot.
func backgrounds(u *user, dir string) {
	file := filepath.Join(filepath.Dir(dir), "loop.mp4")
	check(exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc2=s=640x360:d=2:r=30", "-pix_fmt", "yuv420p", file).Run())
	check(os.Setenv("UICHECK_FILE", file))
	back := `document.querySelector(".player [data-mr] > :first-child, [data-mr] > :first-child")`
	u.shot("background-choices")
	u.click(label("Black"))
	u.wait(back + `?.innerHTML.includes("rgb(0, 0, 0)")||` + back + `?.innerHTML.includes("#000000")`)
	b := read(dir).Background
	u.expect("the video gets a black background", b != nil && b.Color == "#000000")
	u.shot("black")
	u.click(label("White"))
	nap(600 * time.Millisecond)
	u.shot("white")
	u.click(`document.querySelector(".side .bg-picker > button")`)
	u.wait(`!!document.querySelector(".side .bg-dim")`)
	b = read(dir).Background
	u.expect("a video of your own goes behind it", b != nil && b.Asset != "" && b.Dim == 0.3)
	u.expect("and it shows in the preview", u.js(`!!`+back+`.querySelector("video,canvas")`) == "true")
	u.shot("own-video")
	u.click(`document.querySelector(".tl-block")`)
	u.click(`document.querySelector(".side .insp-more > summary")`)
	u.click(label("Yellow"))
	u.wait(`!!document.querySelector('.side .bg-swatch[aria-label="Yellow"][aria-pressed="true"]')`)
	own := false
	for _, b := range read(dir).Beats {
		for _, s := range b.Visuals() {
			own = own || s.Visual.Backdrop != nil && s.Visual.Backdrop.Color == "#ffd400"
		}
	}
	u.expect("one shot has its own background", own)
	u.shot("one-shot")
	u.click(button("As the video"))
	u.wait(`!document.querySelector('.side .bg-swatch[aria-pressed="true"]')`)
	u.key("Escape")
	nap(300 * time.Millisecond)
	nap(300 * time.Millisecond)
	u.click(label("Grid"))
	u.wait(`!!document.querySelector('.side .bg-swatch[aria-label="Grid"][aria-pressed="true"]')`)
	u.expect("the grid comes back", read(dir).Background == nil)
}
