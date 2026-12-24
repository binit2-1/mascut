package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// characterAgent pretends to be the AI that finds the parts of a drawing and
// thinks up its moods: it answers with those of the sample character.
func characterAgent(bin string) {
	b, err := os.ReadFile("assets/characters/milo/character.json")
	check(err)
	var c map[string]any
	check(json.Unmarshal(b, &c))
	answer := func(name string, v any) {
		text, err := json.Marshal(v)
		check(err)
		line, err := json.Marshal(map[string]string{"type": "result", "result": string(text)})
		check(err)
		check(os.WriteFile(filepath.Join(bin, name), line, 0o644))
	}
	art, err := os.ReadFile("assets/characters/milo/milo.svg")
	check(err)
	line, err := json.Marshal(map[string]string{"type": "result", "result": strings.Replace(string(art), ">", "><title>Dot</title>", 1)})
	check(err)
	check(os.WriteFile(filepath.Join(bin, "sketch"), line, 0o644))
	answer("make", map[string]any{"ink": c["ink"], "skin": c["skin"], "parts": c["parts"], "moods": c["moods"]})
	sad := c["moods"].(map[string]any)["sad"].(map[string]any)
	sad["mouth"] = -0.21
	answer("redo", map[string]any{"moods": map[string]any{"sad": sad}})
	check(os.WriteFile(filepath.Join(bin, "claude"), []byte(`#!/bin/sh
if [ "$1" = auth ]; then echo '{"loggedIn":true,"subscriptionType":"pro"}'; exit; fi
sleep 0.5
q=$(cat)
case "$q" in
*"wants this mood changed"*) cat `+bin+`/redo ;;
*"as an SVG"*) cat `+bin+`/sketch ;;
*) cat `+bin+`/make ;;
esac
echo
`), 0o755))
}

// characters uploads a drawing, changes a mood, and puts the figure on the video.
func characters(u *user, dir string) {
	svg, err := filepath.Abs("assets/characters/milo/milo.svg")
	check(err)
	check(os.Setenv("UICHECK_FILE", svg))
	in := func(sel string) string { return `document.querySelector('dialog.chars ` + sel + `')` }
	u.click(button("Stickers"))
	u.click(`document.querySelector(".lib-panel .char-pick button:last-child")`)
	u.wait(`!!` + in(".create-file"))
	u.shot("characters-empty")
	u.click(in(".chars-describe textarea"))
	u.write("a small ink blot with glasses")
	u.click(button("Draw it for me"))
	u.wait(`!!` + in(".chars-describe img") + ` && !` + in(".chars-busy"))
	nap(300 * time.Millisecond)
	u.shot("characters-described")
	u.expect("a description becomes a drawing with a name", u.js(in(".chars-new > .chars-name input")+".value") == "Dot")
	u.click(in(".chars-describe textarea"))
	u.write("a red scarf")
	u.click(button("Change the drawing"))
	u.wait(in(".chars-describe textarea") + `.value==="" && !` + in(".chars-busy"))
	u.expect("and can be changed before it is used", true)
	u.click(button("Start over"))
	photo := filepath.Join(filepath.Dir(dir), "own.png")
	check(exec.Command("ffmpeg", "-nostdin", "-v", "error", "-y", "-f", "lavfi", "-i", "color=white:s=300x400,drawbox=80:60:140:280:orange:fill", "-frames:v", "1", photo).Run())
	check(os.Setenv("UICHECK_FILE", photo))
	u.click(in(".create-file"))
	u.wait(`!!` + in(".chars-flat"))
	nap(200 * time.Millisecond)
	u.shot("characters-picture")
	u.click(button("Draw it again so it can move"))
	u.wait(`!!` + in(".chars-describe img") + ` && !` + in(".chars-busy"))
	u.expect("a flat picture is drawn again from pieces", u.js(in(".chars-new > .chars-name input")+".value") == "Dot")
	u.click(button("Start over"))
	check(os.Setenv("UICHECK_FILE", svg))
	u.click(in(".create-file"))
	u.wait(`!!` + in(".chars-name"))
	u.shot("characters-chosen")
	u.click(button("Make its moods"))
	u.wait(`document.querySelectorAll("dialog.chars .chars-moods svg.figure").length===13`)
	nap(700 * time.Millisecond)
	u.shot("characters-moods")
	u.expect("an uploaded drawing gets all moods", true)
	before := u.js(`document.querySelector('dialog.chars .chars-moods [data-mouth]').innerHTML`)
	moved := false
	for range 12 {
		nap(90 * time.Millisecond)
		moved = moved || u.js(`document.querySelector('dialog.chars .chars-moods [data-mouth]').innerHTML`) != before
	}
	u.expect("and talks", moved)
	home := filepath.Join(os.Getenv("XDG_DATA_HOME"), "mascut", "characters", "milo", "character.json")
	was, err := os.ReadFile(home)
	check(err)
	u.click(`[...document.querySelectorAll("dialog.chars .chars-moods button")].find(b=>b.textContent.includes("Sad"))`)
	u.click(in(`input[aria-label="What should change?"]`))
	u.write("less sad")
	u.click(button("Redo"))
	u.wait(`!document.querySelector("dialog.chars .chars-busy") && !!` + in(".chars-moods"))
	now, err := os.ReadFile(home)
	check(err)
	u.expect("a remark changes one mood", string(now) != string(was))
	u.shot("characters-redone")
	u.click(in(`[aria-label="Close"]`))
	u.wait(`!document.querySelector("dialog.chars").open`)
	u.click(`document.querySelector('.char-pick [aria-label="Add milo"]')`)
	u.wait(`!!document.querySelector("[data-mr] .ov-figure svg")`)
	u.shot("character-on-video")
	n := 0
	for _, b := range read(dir).Beats {
		for _, o := range b.Overlays {
			if o.Type == "character" {
				n++
				u.expect("its files are copied into the project", read(dir).Assets[o.Asset].File != "")
			}
		}
	}
	u.expect("the character is on the video once", n == 1)
	u.expect("its mood can be chosen", u.js(`document.querySelector(".side").innerText.includes("Mood")`) == "true")
	drawn := `document.querySelector("[data-mr] .ov-figure svg").innerHTML`
	was2 := u.js(drawn)
	u.js(`(()=>{const s=[...document.querySelectorAll(".side select")].find(s=>[...s.options].some(o=>o.value==="squint"));Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype,"value").set.call(s,"happy");s.dispatchEvent(new Event("change",{bubbles:true}))})()`)
	nap(900 * time.Millisecond)
	face := ""
	for _, b := range read(dir).Beats {
		for _, o := range b.Overlays {
			if o.Face != nil {
				face = o.Face.Eyes
			}
		}
	}
	u.expect("a face menu is saved in the plan", face == "happy")
	u.expect("and changes the drawing", u.js(drawn) != was2)
	u.shot("character-face")
	u.key("Escape")
	nap(200 * time.Millisecond)
}
