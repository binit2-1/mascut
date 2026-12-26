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

func effects(p *plan.Plan) (all []plan.Sound) {
	for _, b := range p.Beats {
		all = append(all, b.Sounds...)
	}
	return all
}

// hearing uses the library, and drops audio files on every place that takes them.
func hearing(u *user, dir, work, url string) {
	file := func(name string, args ...string) string {
		out := filepath.Join(work, name)
		check(exec.Command("ffmpeg", append(append([]string{"-v", "error"}, args...), out)...).Run())
		return out
	}
	boom := file("my boom.wav", "-f", "lavfi", "-i", "sine=180:d=0.6")
	song := file("my song.mp3", "-f", "lavfi", "-i", "sine=220:d=40,volume=3")
	voice := file("me talking.wav", "-i", filepath.Join(dir, "audio", "narration.wav"))
	broken := filepath.Join(work, "broken.mp3")
	check(os.WriteFile(broken, []byte("not a sound"), 0o644))
	drop := func(sel, f string) {
		x, y := u.at(sel)
		q, _ := json.Marshal([]string{f})
		u.js(fmt.Sprintf(`__drop(%f,%f,%s)`, x, y, q))
		nap(400 * time.Millisecond)
	}
	dialog := `document.querySelector(".audio-drop[open]")`
	chosen := `(document.querySelector('.audio-uses [aria-pressed="true"] strong')?.textContent??"")`
	add := func() {
		u.click(button("Add to the video"))
		for range 12 { // a voice is listened to first
			u.wait(`!` + dialog + `||!!` + dialog + `.querySelector("[role=alert]")`)
			if u.js(`!`+dialog+`||!!`+dialog+`.querySelector("[role=alert]")`) == "true" {
				break
			}
		}
		nap(500 * time.Millisecond)
	}
	undo := func() {
		u.click(`document.querySelector('.tl-bar button[aria-label="Undo"], .tl-bar button[title^="Undo"]')`)
		nap(1200 * time.Millisecond)
	}
	see := func(sel string) { u.js(sel + `.scrollIntoView({block:"center"})`) }
	player := `document.querySelector(".player-frame")`

	// The library.
	u.click(button("Audio"))
	u.wait(`document.querySelectorAll(".audio-list li").length>20`)
	u.expect("the library is listed by use", u.js(`document.querySelectorAll(".audio-panel h4").length>=6`) == "true")
	u.shot("library")
	u.click(`document.querySelector('.audio-panel input[type=search]')`)
	u.write("wrong")
	nap(500 * time.Millisecond)
	u.expect("“wrong” finds the buzzer", strings.Contains(u.js(`document.querySelector(".audio-list").innerText`), "uzzer"))
	u.js(`window.__played=0;HTMLMediaElement.prototype.play=function(){__played++;return Promise.resolve()}`)
	see(`document.querySelector(".audio-play")`)
	u.click(`document.querySelector(".audio-play")`)
	u.expect("it can be listened to", u.js(`__played`) == "1")
	was := len(effects(read(dir)))
	u.click(`document.querySelector(".audio-add")`)
	u.wait(`!!document.querySelector(".tl-sounds")`)
	now := effects(read(dir))
	u.expect("one click puts it on the video", len(now) == was+1)
	u.shot("added")
	undo()
	u.expect("and undo takes it back", len(effects(read(dir))) == was)

	// Music by mood.
	u.click(button("Music"))
	nap(500 * time.Millisecond)
	u.expect("songs are suggested", u.js(`document.querySelectorAll(".audio-list li").length>3`) == "true")
	u.click(`[...document.querySelectorAll(".audio-moods button")].find(b=>b.textContent==="chill")`)
	nap(400 * time.Millisecond)
	u.expect("and sorted by mood", strings.Contains(u.js(`document.querySelector(".audio-list li small").innerText`), "chill"))
	u.shot("music")

	// Dropped on the video: a sound, a song, a voice, and something broken.
	drop(player, boom)
	u.wait(chosen + `!==""`)
	u.expect("a short file is taken for a sound effect: "+u.js(chosen), u.js(chosen) == "Sound effect")
	u.shot("drop-sound")
	u.click(dialog + `.querySelector("[role=checkbox]")`)
	add()
	now = effects(read(dir))
	u.expect("it is on the video", len(now) == was+1)
	see(button("Sound effects"))
	u.click(button("Sound effects"))
	nap(500 * time.Millisecond)
	u.expect("and in the library", strings.Contains(u.js(`document.querySelector(".audio-panel").innerText`), "my boom"))

	drop(player, song)
	u.wait(chosen + `!==""`)
	u.expect("a long steady file is taken for music: "+u.js(chosen), u.js(chosen) == "Music")
	add()
	a := read(dir).Audio
	u.expect("it plays quietly", a.Music != "" && a.MusicGain != nil && *a.MusicGain < 0.3)

	before := read(dir)
	drop(player, voice)
	u.wait(chosen + `!==""`)
	u.expect("speech is taken for the voice: "+u.js(chosen), u.js(chosen) == "Your voice")
	u.shot("drop-voice")
	add()
	after := read(dir)
	u.expect("the voice is replaced and the video stays as long as the recording", after.Audio.Narration != before.Audio.Narration && abs(after.Duration()-before.Duration()) < 1.5)
	u.shot("new-voice")
	undo()
	u.expect("undo brings the old voice back", read(dir).Audio.Narration == before.Audio.Narration)

	drop(player, broken)
	u.wait(`!!` + dialog + `?.querySelector("[role=alert]")`)
	u.expect("a broken file says so: "+u.js(dialog+`?.querySelector("[role=alert]")?.textContent??""`), u.js(`!!`+dialog+`?.querySelector("[role=alert]")`) == "true")
	u.shot("broken")
	u.click(dialog + `.querySelector("[aria-label=Close]")`)

	// The voice: one sentence as a shout, and shorter pauses.
	u.click(`document.querySelector(".tl-beat")`)
	u.at(`document.querySelector("select[aria-label=\"Normal or shouted\"]")`)
	loudness := func(n string) {
		was := read(dir).Audio.Narration
		u.js(`(()=>{const s=document.querySelector("select[aria-label=\"Normal or shouted\"]");Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype,"value").set.call(s,"` + n + `");s.dispatchEvent(new Event("change",{bubbles:true}))})()`)
		for range 60 {
			if nap(100 * time.Millisecond); read(dir).Audio.Narration != was {
				return
			}
		}
	}
	loudness("3")
	u.expect("a sentence can be shouted", read(dir).Beats[0].Voices == 3)
	u.shot("shout")
	loudness("1")
	u.expect("and be normal again", read(dir).Beats[0].Voices == 0)
	u.click(button("Audio"))
	long := read(dir).Beats
	u.click(button("Shorten the pauses in the voice"))
	for range 600 {
		if nap(100 * time.Millisecond); read(dir).Beats[len(long)-1].End < long[len(long)-1].End {
			break
		}
	}
	u.expect("the pauses get shorter", read(dir).Beats[len(long)-1].End < long[len(long)-1].End)

	// In the chat a file joins the message.
	answer := func(a string) {
		line, _ := json.Marshal(map[string]string{"type": "result", "result": a})
		check(os.WriteFile(filepath.Join(work, "answer"), append(line, '\n'), 0o644))
		check(os.WriteFile(filepath.Join(work, "bin", "claude"), []byte("#!/bin/sh\nif [ \"$1\" = auth ]; then echo '{\"loggedIn\":true}'; exit; fi\ncat >"+filepath.Join(work, "asked")+"\ncat "+filepath.Join(work, "answer")+"\n"), 0o755))
	}
	send := func(text string) {
		u.click(`document.querySelector(".chat-box textarea")`)
		u.write(text)
		nap(200 * time.Millisecond)
		u.click(`document.querySelector(".chat-send")`)
		u.wait(`!document.querySelector('.chat-send[aria-label="Stop"]')`)
	}
	u.click(button("AI"))
	drop(`document.querySelector(".chat-view")`, boom)
	chip := `[...document.querySelectorAll(".chat-context")].map(e=>e.textContent).join()`
	u.expect("over the chat it is attached", strings.Contains(u.js(chip), "my boom.wav") && u.js(`!!`+dialog) == "false")
	answer(`{"summary":"Is this your voice, music or a sound effect?","edits":[]}`)
	send("here")
	u.expect("after a question back it stays attached", strings.Contains(u.js(chip), "my boom.wav"))
	q, _ := os.ReadFile(filepath.Join(work, "asked"))
	u.expect("the AI is told what it is", strings.Contains(string(q), `Attached file:1 is "my boom.wav"`) && strings.Contains(string(q), "sfx:"))
	word := strings.Fields(before.Beats[1].Text)[1]
	answer(fmt.Sprintf(`{"summary":"It plays after “%s”.","edits":[{"op":"insert","ref":{"beat":%q},"word":%q,"sound":{"asset":"file:1","gain":0.2}}]}`, word, before.Beats[1].ID, word))
	send("play it after " + word)
	u.shot("chat-sound")
	n := len(effects(read(dir)))
	u.click(`[...document.querySelectorAll(".chat-changes > button")].at(-1)`)
	u.wait(`!!document.querySelector(".chat-applied")`)
	u.expect("the AI puts it after the word", len(effects(read(dir))) == n+1 && len(read(dir).Beats[1].Sounds) > 0)
	u.expect("and it is no longer attached", !strings.Contains(u.js(chip), "my boom"))
	u.shot("chat-applied")

	// On the start screen a recording starts a video.
	check(u.c.Navigate(url + "/?drop#projects"))
	u.at(button("Create"))
	nap(500 * time.Millisecond)
	drop(`document.querySelector(".shell")`, voice)
	u.expect("on the start screen a recording starts a video", strings.Contains(u.js(`document.querySelector(".create[open]")?.innerText??""`), "me talking.wav"))
	u.shot("start-from-recording")
}
