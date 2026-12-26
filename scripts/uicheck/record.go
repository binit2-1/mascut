package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
)

// recordings films the person's own project from the app, as they would.
func recordings(u *user, dir, work, url string) {
	site := filepath.Join(work, "my shop")
	check(os.MkdirAll(site, 0o755))
	check(os.WriteFile(filepath.Join(site, "index.html"), []byte(`<!doctype html><title>Corner shop</title><body style="font:40px sans-serif;background:#fde68a"><h1>Corner shop</h1>
<button style="font:inherit" onclick="n.textContent=+n.textContent+1">Buy bread</button> <b id=n>0</b>`), 0o644))
	folder = site
	check(u.c.Navigate(url + "/?record#editor"))
	u.wait(`!!document.querySelector(".tl-block")`)
	u.click(`[...document.querySelectorAll(".lib-tabs [role=tab]")].find(b=>/media/i.test(b.textContent+b.title+(b.getAttribute("aria-label")??"")))`)
	u.click(`[...document.querySelectorAll(".bin button")].find(b=>b.textContent.trim()==="Record")`)
	u.wait(`!!document.querySelector(".record[open]")`)
	u.expect("a website needs an address first", u.js(`String(document.querySelector(".record .pill").disabled)`) == "true")
	u.shot("website")
	u.click(`[...document.querySelectorAll(".record-ways button")].find(b=>b.textContent.includes("My screen"))`)
	time.Sleep(200 * time.Millisecond)
	u.expect("it says what is seen of the screen", strings.Contains(u.js(`document.querySelector(".record").innerText`), "is recorded"))
	u.shot("screen")
	u.click(`[...document.querySelectorAll(".record-ways button")].find(b=>b.textContent.includes("My project"))`)
	u.click(button("Choose the folder"))
	u.wait(`document.querySelector(".record-folder").innerText.includes("my shop")`)
	u.click(`document.querySelector("#record-steps")`)
	u.write("click Sell the shop")
	u.click(`document.querySelector(".record .pill")`)
	u.wait(`!!document.querySelector(".record .error")`)
	u.expect("a step that cannot be done is named", strings.Contains(u.js(`document.querySelector(".record .error").innerText`), "Sell the shop"))
	u.js(`document.querySelector("#record-steps").select()`)
	u.write("click \"Buy bread\"; wait 0.3")
	u.shot("project")
	u.click(`document.querySelector(".record .pill")`)
	u.wait(`document.querySelector(".record")===null`) // filming takes its time
	u.wait(`document.querySelector(".record")===null&&document.querySelectorAll(".bin-note").length===1`)
	l, err := media.Load(dir)
	check(err)
	u.expect("the recording is one of the person's own clips", len(l) == 1 && l[0].Kind == "video" && strings.HasPrefix(l[0].Name, "Corner shop"))
	if len(l) == 1 {
		pl, err := os.ReadFile(filepath.Join(dir, "plan.json"))
		check(err)
		u.expect("it is in the project", strings.Contains(string(pl), l[0].ID))
		file := filepath.Join(dir, "media", "files", l[0].ID+".mp4")
		_, _, d, err := run.Probe(file)
		u.expect(fmt.Sprintf("it plays (%.1f s)", d), err == nil && d > 1)
	}
	u.shot("added")
	// The camera goes to the click by itself, and the click can be heard.
	if len(l) == 1 {
		pr, err := project.Open(dir)
		check(err)
		pl, err := pr.Plan()
		check(err)
		spots := pl.Assets[l[0].ID].Spots
		u.expect("it remembers the click", len(spots) == 1 && spots[0].Click)
		b := &pl.Beats[0]
		from := max(0, spots[0].At-1) // the click falls into this short sentence
		b.Shots, b.Visual = nil, plan.Visual{Type: "screen", Asset: l[0].ID, Trim: []float64{from, from + b.End - b.Start}}
		check(pr.Save(pl))
		check(u.c.Navigate(url + "/?zoom#editor"))
		u.wait(`!!document.querySelector(".tl-block")`)
		u.click(`[...document.querySelectorAll(".lib-tabs [role=tab]")].find(b=>/audio/i.test(b.textContent+b.title+(b.getAttribute("aria-label")??"")))`)
		u.wait(`!!(` + button("Click sounds for the recordings") + `)`)
		u.click(button("Click sounds for the recordings"))
		time.Sleep(time.Second)
		pl, err = pr.Plan()
		check(err)
		u.expect("one button adds the click sounds", len(pl.Beats[0].Sounds) == 1 && pl.Beats[0].Sounds[0].Asset == "sfx-mouse")
		u.click(`document.querySelector(".tl-block")`)
		u.wait(button("Add point") + `!==undefined`)
		u.click(button("Add point"))
		time.Sleep(time.Second)
		pl, err = pr.Plan()
		check(err)
		u.expect("the camera can be set by hand", len(pl.Beats[0].Visual.Camera) == 1 && pl.Beats[0].Visual.Camera[0].Closer == 1.8)
		u.shot("zoom")
	}
}
