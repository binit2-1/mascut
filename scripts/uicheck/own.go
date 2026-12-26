package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/gui"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/run"
)

// ownFiles gives Mascut pictures and clips the way a person would.
func ownFiles(u *user, svc *gui.Service, dir, work, bin, url string) {
	shots := filepath.Join(work, "holiday shots")
	check(os.MkdirAll(shots, 0o755))
	at := func(name string) string { return filepath.Join(shots, name) }
	check(run.FFmpeg("-f", "lavfi", "-i", "testsrc2=s=640x1100:d=1", "-frames:v", "1", at("login page.png")))
	check(run.FFmpeg("-f", "lavfi", "-i", "color=orange:s=800x500:d=1", "-frames:v", "1", at("secret.jpg")))
	check(run.FFmpeg("-f", "lavfi", "-i", "testsrc=s=640x360:d=3", at("demo.mp4")))
	check(os.WriteFile(at("list.txt"), []byte("x"), 0o644))
	asked := filepath.Join(work, "asked.txt")
	// The pretend agent describes the files, then places one of them.
	check(os.WriteFile(filepath.Join(bin, "claude"), []byte(`#!/bin/sh
if [ "$1" = auth ]; then echo '{"loggedIn":true,"subscriptionType":"pro"}'; exit; fi
prompt=$(cat)
printf '%s\n=====\n' "$prompt" >> '`+asked+`'
case "$prompt" in
*"An editor who cannot see them"*) printf '%s\n' '{"type":"result","result":"{\"files\":{\"my-login-page\":{\"shows\":\"the sign-in page of an app\",\"parts\":[{\"shows\":\"the button\",\"x\":50,\"y\":80,\"closer\":2}]},\"my-demo\":{\"shows\":\"a counter runs\"}}}"}';;
*) printf '%s\n' '{"type":"result","result":"{\"summary\":\"Your sign-in page now shows there.\",\"edits\":[{\"op\":\"insert\",\"start\":1,\"end\":2.5,\"visual\":{\"type\":\"image\",\"asset\":\"@my-login-page\",\"focusX\":50,\"focusY\":80,\"closer\":2}}]}"}';;
esac
`), 0o755))
	drop := func(x, y float64, files ...string) {
		q, _ := json.Marshal(files)
		u.js(fmt.Sprintf(`__drop(%f,%f,%s)`, x, y, q))
	}
	var made gui.NewVideo
	pretend = func(name string, r *http.Request) (any, error) {
		if name != "CreateVideo" {
			return nil, fmt.Errorf("not here")
		}
		var a []gui.NewVideo
		check(json.NewDecoder(r.Body).Decode(&a))
		made = a[0]
		return nil, fmt.Errorf("enough for this check")
	}

	check(u.c.Navigate(url + "/?own#projects"))
	time.Sleep(700 * time.Millisecond)
	drop(700, 400, shots)
	u.wait(`document.querySelectorAll(".own-media li").length===3`)
	u.expect("a folder dropped on the start screen opens a new video with its files", u.js(`document.querySelectorAll(".own-media li").length`) == "3")
	u.expect("it says where the pictures go", strings.Contains(u.js(`document.querySelector(".own-media").innerText`), "Small copies go to Claude"))
	u.click(`document.querySelector("[aria-label='When to show login page.png']")`)
	u.write("when I talk about signing in")
	u.click(`document.querySelector("[aria-label=\"Don't show secret.jpg to the AI\"]")`)
	u.shot("new-video")
	drop(700, 400, at("list.txt"))
	time.Sleep(500 * time.Millisecond)
	u.expect("a file that is no picture is named", strings.Contains(u.js(`document.querySelector("dialog .error")?.innerText ?? ""`), "list.txt"))
	u.click(`document.querySelector(".create-idea textarea")`)
	u.write("my app in 20 seconds")
	time.Sleep(200 * time.Millisecond)
	u.click(`document.querySelector("dialog .np-foot button")`)
	time.Sleep(600 * time.Millisecond)
	got := map[string]string{}
	for _, m := range made.Mine {
		got[filepath.Base(m.Path)] = fmt.Sprintf("%s|%v|%v", m.Use, m.Must, m.Hidden)
	}
	u.expect("the files and what was said about them reach the planner", len(got) == 3 && got["login page.png"] == "when I talk about signing in|true|false" && got["secret.jpg"] == "|false|true")
	pretend = nil

	check(u.c.Navigate(url + "/?own2#editor"))
	u.wait(`!!document.querySelector(".tl-block")`)
	u.click(`[...document.querySelectorAll(".lib-tabs [role=tab]")].find(b=>/media/i.test(b.textContent+b.title+(b.getAttribute("aria-label")??"")))`)
	drop(700, 300, at("login page.png"), at("secret.jpg"))
	u.wait(`document.querySelectorAll(".bin-note").length===2`)
	u.expect("files dropped on the editor are listed", u.js(`document.querySelectorAll(".bin-note").length`) == "2")
	u.click(`[...document.querySelectorAll(".bin-note")].find(b=>b.textContent.includes("secret"))`)
	u.click(`document.querySelector("#note-shows")`)
	u.write("my new office")
	u.click(`[...document.querySelectorAll(".media-note-check input")][1]`)
	u.shot("note")
	u.click(button("Save"))
	time.Sleep(400 * time.Millisecond)
	l, err := media.Load(dir)
	check(err)
	f := l.Find("secret.jpg")
	u.expect("a note is saved", f != nil && f.Shows == "my new office" && f.Hidden)

	u.click(`[...document.querySelectorAll("[role=tab]")].find(b=>b.textContent.trim()==="AI")`)
	time.Sleep(300 * time.Millisecond)
	x, y := u.at(`document.querySelector(".chat-box")`)
	drop(x, y, at("demo.mp4"))
	u.wait(`document.querySelector(".chat").innerText.includes("demo.mp4")`)
	u.click(`document.querySelector(".chat-box textarea")`)
	u.write("put my screenshot where he says login")
	u.shot("chat")
	u.key("Enter")
	u.wait(`document.querySelector(".chat").innerText.includes("Your sign-in page now shows there")`)
	text, _ := os.ReadFile(asked)
	parts := strings.Split(string(text), "=====")
	u.expect("the AI is told what the files show, once", strings.Count(string(text), "An editor who cannot see them") == 1 && strings.Contains(parts[1], "the sign-in page of an app") && strings.Contains(parts[1], "my new office"))
	u.expect("a private file is never shown to it", !strings.Contains(parts[0], "secret"))
	u.expect("it hears which file belongs to the message", strings.Contains(parts[1], "Attached to this message: @my-demo"))
	u.click(button("Apply change"))
	time.Sleep(900 * time.Millisecond)
	b, _ := os.ReadFile(dir + "/plan.json")
	u.expect("the picture is placed, close up", strings.Contains(string(b), `"closer": 2`) && strings.Contains(string(b), `"asset": "my-login-page"`))
	u.click(`[...document.querySelectorAll(".tl-block")].find(b=>b.textContent.includes("login"))??document.querySelector(".tl-block")`)
	time.Sleep(700 * time.Millisecond)
	u.shot("placed")
}
