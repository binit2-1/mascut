package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/plan"
)

// askProject gives the copied project music and a voice that can read again.
func askProject(dir string) {
	p := read(dir)
	song := filepath.Join(dir, "audio", "song.wav")
	check(exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=220:d=5", song).Run())
	p.Assets["song"] = plan.Asset{File: song, Kind: "audio", Source: "own", License: "own"}
	p.Audio.Music, p.Audio.Voice = "song", &plan.Reader{Engine: "local"}
	for _, i := range []int{0, 4} { // two sentences with a second shot
		if b := &p.Beats[i]; len(b.Shots) == 0 {
			b.Shots = []plan.Shot{{At: 1, Visual: plan.Visual{Type: "kinetic", Text: "SECOND"}}}
		}
	}
	check(plan.Save(filepath.Join(dir, "plan.json"), p))
}

// asking points at things and asks the AI to change only them.
func asking(u *user, dir, work string) {
	claude := filepath.Join(work, "bin", "claude")
	asked := filepath.Join(work, "asked")
	answer := func(a string) {
		line, _ := json.Marshal(map[string]string{"type": "result", "result": a})
		check(os.WriteFile(filepath.Join(work, "answer"), append(line, '\n'), 0o644))
		check(os.WriteFile(claude, []byte("#!/bin/sh\nif [ \"$1\" = auth ]; then echo '{\"loggedIn\":true}'; exit; fi\ncat >"+asked+"\ncat "+filepath.Join(work, "answer")+"\n"), 0o755))
	}
	chip := `(document.querySelector(".chat-context span")?.textContent??"")`
	send := func(text string) {
		u.wait(`document.activeElement===document.querySelector(".chat-box textarea")`)
		u.write(text)
		nap(200 * time.Millisecond)
		u.click(`document.querySelector(".chat-send")`)
		u.wait(`!document.querySelector('.chat-send[aria-label="Stop"]')`)
	}
	last := `[...document.querySelectorAll(".chat-ai")].at(-1)`
	apply := func() {
		u.click(last + `.querySelector(".chat-changes > button")`)
		u.wait(`!!` + last + `.querySelector(".chat-applied")`)
	}
	right := func(sel string) {
		x, y := u.at(sel)
		for _, kind := range []string{"mousePressed", "mouseReleased"} {
			check(u.c.Call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": x, "y": y, "button": "right", "clickCount": 1}, nil))
		}
		nap(300 * time.Millisecond)
	}
	menu := `[...document.querySelectorAll("[role=menuitem]")].find(b=>b.textContent.trim()==="Ask AI")`

	// A shot, from the right-click menu.
	was := read(dir)
	right(`document.querySelectorAll(".tl-shots")[1]`)
	u.shot("menu")
	u.click(menu)
	u.expect("the chat says what it is about: "+u.js(chip), strings.Contains(u.js(chip), "0:01"))
	answer(`{"summary":"Big words instead.","edits":[{"op":"set","ref":{"beat":"b01","kind":"shot","index":1},"value":{"type":"kinetic","text":"BANNED","cards":null}}]}`)
	send("just big words")
	u.shot("suggestion")
	apply()
	now := read(dir)
	u.expect("only that shot changed", now.Beats[0].Shots[0].Visual.Text == "BANNED" && was.Within(now, []plan.Ref{{Beat: "b01", Kind: "shot", Index: 1}}) == nil)
	q, _ := os.ReadFile(asked)
	u.expect("the AI got only the part around it", strings.Contains(string(q), was.Beats[0].Text) && !strings.Contains(string(q), was.Beats[5].Text))

	// An AI that does not listen.
	other := 3 // another sentence with a shot to delete
	for i := range was.Beats {
		if i > 0 && len(was.Beats[i].Shots) > 0 {
			other = i
			break
		}
	}
	answer(fmt.Sprintf(`{"summary":"Everything!","edits":[{"op":"delete","ref":{"beat":%q,"kind":"shot","index":1}}]}`, was.Beats[other].ID))
	u.click(`document.querySelector(".chat-box textarea")`)
	send("make it better")
	u.expect("a change somewhere else is refused", strings.Contains(u.js(last+`.innerText`), "another shot") && len(read(dir).Beats[other].Shots) == len(was.Beats[other].Shots))
	u.shot("refused")

	// The music, from its settings.
	u.js(`document.querySelector(".tl-music").scrollIntoView({block:"end"})`)
	u.click(`document.querySelector(".tl-music")`)
	u.click(`document.querySelector(".side .ask-ai")`)
	u.expect("the chat is about the music: "+u.js(chip), strings.Contains(u.js(chip), "Music"))
	answer(`{"summary":"Quieter now.","edits":[{"op":"mix","field":"musicGain","value":0.05}]}`)
	send("quieter")
	apply()
	g := read(dir).Audio.MusicGain
	u.expect("the music is quieter", g != nil && *g == 0.05)
	u.shot("music")

	// A sentence, from the voice row, read again by the free voice.
	x, _ := u.at(`document.querySelector(".tl-beat[data-pick=b02]")`)
	_, vy := u.at(`document.querySelector(".tl-wave")`)
	u.mouse("mousePressed", x, vy, 1)
	u.mouse("mouseReleased", x, vy, 1)
	nap(300 * time.Millisecond)
	u.click(`document.querySelector(".side .ask-ai")`)
	if u.expect("the chat is about the sentence: "+u.js(chip), strings.Contains(u.js(chip), "Sentence")); u.bad {
		return
	}
	answer(`{"summary":"Shorter.","edits":[],"say":[{"beat":"b02","text":"Very fast."}]}`)
	send("make it shorter")
	u.shot("new-words")
	before := read(dir)
	u.click(last + `.querySelector(".chat-changes > button")`)
	for range 5 { // the real voice takes a while
		if read(dir).Audio.Narration != before.Audio.Narration {
			break
		}
		u.wait(`!!` + last + `.querySelector(".chat-applied")`)
	}
	after := read(dir)
	grown := after.Duration() - before.Duration()
	u.expect(fmt.Sprintf("the sentence is read again and the video is %.2fs longer", grown), after.Beats[1].Text == "Very fast." && grown < -0.5 && after.Audio.Narration == "audio/narration-2.wav")
	u.expect("the first sentence keeps its place", after.Beats[0].End == before.Beats[0].End)
	u.shot("read-again")
	if out := os.Getenv("UICHECK_KEEP"); out != "" { // to listen to
		check(exec.Command("cp", filepath.Join(dir, after.Audio.Narration), filepath.Join(dir, after.Audio.Transcript), out).Run())
	}
	u.click(`document.querySelector('.tl-bar button[aria-label="Undo"], .tl-bar button[title^="Undo"]')`)
	nap(1500 * time.Millisecond)
	u.expect("undo brings the old sentence and its sound back", read(dir).Beats[1].Text == before.Beats[1].Text && read(dir).Audio.Narration == before.Audio.Narration)

	// Without the chip it is about the whole video.
	u.js(`document.querySelector(".tl-beat[data-pick=b01]").scrollIntoView({block:"end"})`)
	u.click(`document.querySelector(".tl-beat[data-pick=b01]")`)
	u.click(`document.querySelector(".chat-context button")`)
	u.expect("the chip can be removed", u.js(chip) == "")

	// It wants a picture of an app: a card asks first, and no is no. Xvfb is
	// only pretended, so nothing can open.
	check(os.WriteFile(filepath.Join(work, "bin", "Xvfb"), []byte("#!/bin/sh\nexit 1\n"), 0o755))
	apps := filepath.Join(work, "share", "applications")
	check(os.MkdirAll(apps, 0o755))
	check(os.WriteFile(filepath.Join(apps, "calc.desktop"), []byte("[Desktop Entry]\nType=Application\nName=Test Calculator\nExec=false\n"), 0o644))
	check(os.Setenv("XDG_DATA_HOME", filepath.Join(work, "share")))
	args := filepath.Join(work, "args")
	turns := func(texts ...string) {
		check(os.RemoveAll(filepath.Join(work, "turn")))
		for i, a := range texts {
			line, _ := json.Marshal(map[string]string{"type": "result", "result": a})
			check(os.WriteFile(filepath.Join(work, fmt.Sprint("turn", i)), append(line, '\n'), 0o644))
		}
		check(os.WriteFile(claude, []byte("#!/bin/sh\nif [ \"$1\" = auth ]; then echo '{\"loggedIn\":true}'; exit; fi\ncd "+work+"\necho \"$@\" >"+args+"\ncat >"+asked+
			"\nn=$(cat turn 2>/dev/null || echo 0)\necho $((n+1)) >turn\necho '{\"type\":\"assistant\",\"message\":{\"content\":[{\"type\":\"tool_use\",\"name\":\"Bash\",\"input\":{\"command\":\"ls charts\"}}]}}'\ncat turn$n\n"), 0o755))
	}
	write := func(text string) {
		u.click(`document.querySelector(".chat-box textarea")`)
		u.write(text)
		nap(200 * time.Millisecond)
		u.click(`document.querySelector(".chat-send")`)
	}
	turns(`{"summary":"x","media":[{"key":"c","show":"the calculator","how":"app","query":"Test Calculator","do":"type \"2+2\"; press Enter"}],"edits":[{"op":"set","ref":{"beat":"b01","kind":"shot","index":0},"value":{"type":"image","asset":"@c"}}]}`,
		`{"summary":"Then I leave it as it is.","edits":[]}`)
	write("show the calculator")
	u.wait(`!!document.querySelector(".allow")`)
	card := u.js(`document.querySelector(".allow").innerText`)
	u.expect("it asks before it opens an app, and says what it does there", strings.Contains(card, "Test Calculator") && strings.Contains(card, "2+2"))
	u.shot("allow-app")
	u.click(`document.querySelector(".allow button:last-child")`)
	u.wait(`!document.querySelector(".allow")&&!document.querySelector('.chat-send[aria-label="Stop"]')`)
	u.expect("no is no", strings.Contains(u.js(last+`.innerText`), "leave it as it is"))
	given, _ := os.ReadFile(args)
	u.expect("it has no access to files and commands", strings.Contains(string(given), "--restricted") && !strings.Contains(string(given), "Bash"))

	turns(`{"summary":"x","media":[{"key":"s","show":"your screen","how":"screen"}],"edits":[{"op":"set","ref":{"beat":"b01","kind":"shot","index":0},"value":{"type":"image","asset":"@s"}}]}`,
		`{"summary":"Fine, without it.","edits":[]}`)
	write("show my screen")
	u.wait(`!!document.querySelector(".allow")`)
	u.shot("allow-screen")
	u.click(`document.querySelector(".allow button:last-child")`)
	u.wait(`!document.querySelector('.chat-send[aria-label="Stop"]')`)

	// Files and commands: asked for, and given for one request only.
	for _, yes := range []bool{false, true} {
		turns(`{"need":{"access":"Read sales.csv in your Documents and draw a chart from it"}}`, `{"summary":"That was it.","edits":[]}`)
		write("a chart of my sales")
		u.wait(`!!document.querySelector(".allow")`)
		card = u.js(`document.querySelector(".allow").innerText`)
		u.expect("it asks before it uses files and commands, and says what for", strings.Contains(card, "sales.csv") && strings.Contains(card, "for this request"))
		u.shot("allow-computer")
		u.click(`document.querySelector(".allow button:` + map[bool]string{true: "first", false: "last"}[yes] + `-child")`)
		u.wait(`!document.querySelector(".allow")&&!document.querySelector('.chat-send[aria-label="Stop"]')`)
		given, _ = os.ReadFile(args)
		u.expect("it gets them only after a yes", strings.Contains(string(given), "--allowedTools Bash") == yes)
	}

	// Full access: off, until somebody reads what it means and turns it on.
	entry := `[...document.querySelectorAll("[role=menuitem]")].find(b=>b.textContent.includes("full access"))`
	open := func() {
		u.click(`document.querySelector('.chat-tools button[aria-label="Add something"]')`)
		u.wait(`!!` + entry)
		u.click(entry)
		u.wait(`!!document.querySelector(".full-access[open]")`)
	}
	open()
	u.shot("full-access")
	u.click(`document.querySelector(".full-access footer button:first-child")`)
	nap(300 * time.Millisecond)
	u.expect("it stays off", u.js(`String(!document.querySelector(".chat-context[data-full]"))`) == "true")
	open()
	u.click(`document.querySelector(".full-access footer button:last-child")`)
	u.wait(`!!document.querySelector(".chat-context[data-full]")&&!document.querySelector(".full-access")`)
	turns(`{"summary":"There are two charts.","edits":[]}`)
	write("which charts do I have?")
	u.wait(`!document.querySelector('.chat-send[aria-label="Stop"]')`)
	given, _ = os.ReadFile(args)
	u.expect("now it may use the computer", strings.Contains(string(given), "--allowedTools Bash") && !strings.Contains(string(given), "--restricted"))
	u.click(last + `.querySelector(".cot-head")`)
	nap(400 * time.Millisecond)
	u.expect("the steps show what it ran", strings.Contains(u.js(last+`.innerText`), "Ran ls charts"))
	u.shot("full-access-on")
	u.click(`document.querySelector(".chat-context[data-full] button")`)
	u.expect("one press turns it off", u.js(`String(!document.querySelector(".chat-context[data-full]"))`) == "true")
}
