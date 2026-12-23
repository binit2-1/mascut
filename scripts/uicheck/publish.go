package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// publishing makes thumbnails and the texts for a video, changes both by hand,
// and goes back to the video.
func publishing(u *user, dir, work string) {
	answer := func(a string) {
		line, _ := json.Marshal(map[string]string{"type": "result", "result": a})
		check(os.WriteFile(filepath.Join(work, "answer"), append(line, '\n'), 0o644))
		check(os.WriteFile(filepath.Join(work, "bin", "claude"), []byte("#!/bin/sh\nif [ \"$1\" = auth ]; then echo '{\"loggedIn\":true}'; exit; fi\ncat >/dev/null\ncat "+filepath.Join(work, "answer")+"\n"), 0o755))
	}
	slow := func(expr string) { // drawing three pictures takes a while
		for range 4 {
			if strings.Contains(u.js(`String(!!(`+expr+`))`), "true") {
				return
			}
			nap(4 * time.Second)
		}
		u.wait(expr)
	}
	u.click(button("Publish kit"))
	u.wait(`!!document.querySelector("dialog.publish[open]")`)
	answer(`{"titles":["Why does Rust fight you?","Rust has no garbage collector","Rust: the compiler that says no"],"description":"What ownership means, in one minute.\nWhich rule annoyed you most?","tags":["rust","ownership"]}`)
	u.click(button("Let Claude write them"))
	u.wait(`document.querySelectorAll(".kit input[aria-label^=Title]").length===3`)
	kit := func(name string) string { b, _ := os.ReadFile(filepath.Join(dir, "publish", name)); return string(b) }
	u.expect("the texts are files too", strings.Contains(kit("titles.txt"), "garbage collector") && strings.Contains(kit("description.txt"), "Which rule"))
	u.click(`document.querySelector("#kit-tags")`)
	u.key("End")
	u.write(", borrow checker")
	u.click(`document.querySelector("#publish-title")`)
	nap(600 * time.Millisecond)
	u.expect("a change by hand is kept", strings.Contains(kit("tags.txt"), "ownership, borrow checker"))

	u.click(`document.querySelector("[aria-label='Words on the thumbnail']")`)
	u.write("IT SAID NO")
	u.click(button("Make three"))
	slow(`document.querySelectorAll(".thumbs img").length===3`)
	nap(500 * time.Millisecond)
	u.shot("kit")
	u.click(`document.querySelector(".thumbs button")`)
	u.wait(`document.querySelector(".editor-bar")?.innerText.includes("Back to the video")`)
	u.at(`document.querySelector(".tl-block")`)
	nap(1500 * time.Millisecond)
	u.shot("editing-a-thumbnail")
	u.expect("a thumbnail is not exported as a video", u.js(`String(!`+button("Export")+`)`) == "true" || strings.Contains(u.js(`String(!`+button("Export")+`)`), "true"))
	first := filepath.Join(dir, "publish", "thumbnail-1")
	before, _ := os.Stat(first + ".jpg")
	p := read(first)
	n := len(p.Beats[0].Overlays) - 1
	p.Beats[0].Overlays[n].Text = "NOPE"
	data, err := json.MarshalIndent(p, "", "  ")
	check(err)
	nap(1100 * time.Millisecond)
	check(os.WriteFile(filepath.Join(first, "plan.json"), data, 0o644))
	u.click(`document.querySelector("[data-back]")`)
	u.wait(`!document.querySelector(".editor-bar")?.innerText.includes("Back to the video")`)
	u.at(`document.querySelector(".tl-block")`)
	u.click(button("Publish kit"))
	slow(`document.querySelectorAll(".thumbs img").length===3`)
	after, _ := os.Stat(first + ".jpg")
	u.expect("the picture is drawn again after an edit", before != nil && after != nil && after.ModTime().After(before.ModTime()))
	nap(400 * time.Millisecond)
	u.shot("after-the-edit")
	fmt.Println("     ", kit("tags.txt"))
}
