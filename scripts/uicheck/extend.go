package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/plan"
)

// extendProject makes the video one that a machine reads, with nothing from
// the internet, so parts can be added without asking anybody.
func extendProject(dir string) {
	p := read(dir)
	p.OwnOnly, p.Audio.Voice = true, &plan.Reader{Engine: "espeak"}
	check(plan.Save(filepath.Join(dir, "plan.json"), p))
}

// extending asks the AI for scenes, adds one of them, adds another by hand,
// stops it, and carries on. The voice and the joining are real, only the AI
// is not.
func extending(u *user, dir, work string) {
	put := func(name string, v any) {
		a, err := json.Marshal(v)
		check(err)
		line, _ := json.Marshal(map[string]string{"type": "result", "result": string(a)})
		check(os.WriteFile(filepath.Join(work, name), append(line, '\n'), 0o644))
	}
	put("chat", map[string]any{"summary": "Here are two scenes that would fit. Which one do you want?", "edits": []any{},
		"extend": []any{
			map[string]any{"title": "What the borrow checker sees", "request": "Show how the checker reads one line of code and says no.", "after": "b03", "seconds": 8},
			map[string]any{"title": "A calmer ending", "request": "End with why people love it anyway.", "after": "", "seconds": 8}}})
	put("script", map[string]string{"title": "x", "script": "The checker reads one single line. Then it simply says no."})
	beat := func(id string) map[string]any {
		return map[string]any{"id": id, "visual": map[string]any{"type": "code", "text": "let a = b;", "lang": "rust"},
			"overlays": []any{map[string]any{"type": "sticker", "text": "NO", "style": "red", "at": 0.8}}}
	}
	put("board", map[string]any{"title": "x", "beats": []any{beat("b01"), beat("b02")}, "media": []any{}})
	// It takes a moment for the shots, so it can be stopped then.
	check(os.WriteFile(filepath.Join(work, "bin", "claude"), []byte(`#!/bin/sh
if [ "$1" = auth ]; then echo '{"loggedIn":true}'; exit; fi
q=$(cat)
case "$q" in
*"User request:"*) cat '`+work+`/chat' ;;
*"Write only the new part"*) if [ -e '`+work+`/fail' ]; then echo "limit reached" >&2; exit 1; fi; cat '`+work+`/script' ;;
*) sleep 1; cat '`+work+`/board' ;;
esac
`), 0o755))
	was := read(dir)
	u.js(`localStorage.setItem("approve","yes")`)

	u.click(button("AI"))
	u.click(button("Suggest scenes to add"))
	u.wait(`document.querySelectorAll(".chat-parts li").length===2`)
	nap(300 * time.Millisecond)
	u.shot("suggestions")
	u.expect("suggestions change nothing", len(read(dir).Beats) == len(was.Beats))
	u.click(`document.querySelector(".chat-parts li button")`)
	u.wait(`!!document.querySelector(".build-review textarea")`)
	nap(300 * time.Millisecond)
	u.shot("approve-the-words")
	u.click(button("Approve the script"))
	u.wait(`[...document.querySelectorAll("button")].some(b=>b.textContent.includes("Approve and make"))`)
	u.shot("approve-the-shots")
	u.click(button("Approve and make the video"))
	long := func(expr string) {
		for range 6 {
			if strings.Contains(u.js(`String(!!(`+expr+`))`), "true") {
				return
			}
			nap(4 * time.Second)
		}
		u.wait(expr)
	}
	long(`document.querySelector(".chat")?.innerText.includes("The new part is in the video")`)
	now := read(dir)
	at := -1
	for i, b := range now.Beats {
		if strings.HasPrefix(b.Text, "The checker reads") {
			at = i
		}
	}
	u.expect(fmt.Sprintf("the part is in the middle (%d of %d sentences)", at+1, len(now.Beats)), at == 3 && len(now.Beats) > len(was.Beats))
	same := func(a, b plan.Beat) bool {
		a.Start, a.End, b.Start, b.End = 0, 0, 0, 0
		x, _ := json.Marshal(a)
		y, _ := json.Marshal(b)
		return string(x) == string(y)
	}
	grown := len(now.Beats) - len(was.Beats)
	kept := true
	for i, b := range was.Beats {
		j := i
		if i > 2 {
			j += grown
		}
		kept = kept && same(b, now.Beats[j])
	}
	u.expect("everything that was there is as it was", kept)
	u.expect(fmt.Sprintf("it is longer (%.1f → %.1f s)", was.Duration(), now.Duration()), now.Duration() > was.Duration()+3)
	nap(1200 * time.Millisecond)
	u.shot("the-part-is-in")
	u.expect("the other suggestion can still be added", strings.Contains(u.js(`String([...document.querySelectorAll(".chat-parts li button")].every(b=>!b.disabled))`), "true"))

	// By hand, with an AI that has reached its limit.
	check(os.WriteFile(filepath.Join(work, "fail"), nil, 0o644))
	u.click(`document.querySelector(".chat-tools [aria-label='Add something']")`)
	u.click(`[...document.querySelectorAll("[role=menuitem]")].find(b=>b.textContent.includes("Add a part"))`)
	u.wait(`!!document.querySelector("dialog.create[open] #part-title")`)
	u.write("Say why people love it anyway")
	nap(500 * time.Millisecond)
	u.shot("by-hand")
	u.click(button("Add it to the video"))
	u.wait(`[...document.querySelectorAll(".notice button")].some(b=>b.textContent.includes("Carry on"))`)
	nap(300 * time.Millisecond)
	u.shot("stopped")
	u.expect("a part that failed changes nothing", len(read(dir).Beats) == len(now.Beats))
	check(os.Remove(filepath.Join(work, "fail")))
	u.js(`localStorage.setItem("approve","no")`)
	u.click(button("Carry on"))
	long(`(document.querySelector(".chat")?.innerText.match(/The new part is in the video/g)??[]).length===2`)
	end := read(dir)
	u.expect("carried on to the end", len(end.Beats) > len(now.Beats) && strings.HasPrefix(end.Beats[len(end.Beats)-1].Text, "Then it simply"))
	u.wait(`![...document.querySelectorAll(".notice button")].some(b=>b.textContent.includes("Carry on"))`)
	nap(1200 * time.Millisecond)
	u.shot("done")
	_, err := os.Stat(filepath.Join(dir, ".mascut", "new-part"))
	u.expect("nothing is left lying around", os.IsNotExist(err))
}
