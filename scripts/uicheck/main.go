// uicheck uses the desktop editor like a person would, in an invisible
// browser, and saves pictures: go run ./scripts/uicheck <project> <out-dir>
// A third argument "media" checks the voices, keys and online search instead,
// "background" the backgrounds, "character" making and using a character, "ask" the AI about one item, "own" a person's own pictures and clips, "record" filming something from the app, "update" the note about a newer version, "publish" the kit and the thumbnails, "extend" adding parts to a video and carrying on with a stopped one, and "create" checks how a new video is made, with a pretend draft.
//
// It works on a temporary copy of the project and its own settings folder,
// and never opens a window. Build the frontend first (scripts/quick-build.sh).
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/draft"
	"github.com/wrenlyte/mascut/internal/gui"
	"github.com/wrenlyte/mascut/internal/project"
	"github.com/wrenlyte/mascut/internal/run"
)

// Stands in for the bindings Wails adds to the page.
const shim = `<script>
window.go={main:{App:new Proxy({},{get:(_,name)=>async(...a)=>{
  const r=await fetch("/rpc/"+String(name),{method:"POST",body:JSON.stringify(a)});
  if(!r.ok) throw new Error(await r.text());
  return r.json();
}})}};
window.__on={};new EventSource("/events").onmessage=m=>{const e=JSON.parse(m.data);(__on[e.name]??[]).forEach(f=>f(e.data))};
window.runtime=new Proxy({},{get:(_,k)=>k==="EventsOnMultiple"?(n,f)=>{(__on[n]??=[]).push(f);return()=>{__on[n]=__on[n].filter(x=>x!==f)}}:()=>()=>{}});
window.__errors=[];
// The browser sends this notice when a size settles one frame late. Nothing is wrong.
addEventListener("error",e=>{if(!e.message.startsWith("ResizeObserver loop"))__errors.push(e.message)});
addEventListener("unhandledrejection",e=>__errors.push(String(e.reason)));
</script>`

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// Live events for the page, as Wails would send them.
var events = make(chan string, 100)

func emit(name string, data any) {
	b, err := json.Marshal(map[string]any{"name": name, "data": data})
	check(err)
	events <- string(b)
}

func stream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	for {
		select {
		case <-r.Context().Done():
			return
		case e := <-events:
			fmt.Fprintf(w, "data: %s\n\n", e)
			w.(http.Flusher).Flush()
		}
	}
}

// pretend stands in for making a video, which takes minutes and an AI.
var pretend func(name string, r *http.Request) (any, error)

// pretendDraft plays a draft that has to ask for a source. The finished video
// is a copy of the project under test.
func pretendDraft(svc *gui.Service, from, to string) {
	answers := make(chan string, 1)
	decisions := make(chan draft.Decision, 1)
	review := func(r draft.Review) draft.Decision {
		emit("create:event", draft.ReviewEvent(r))
		d := <-decisions
		emit("create:event", agent.Event{Kind: "reviewed"})
		return d
	}
	event := func(kind, text string) { emit("create:event", agent.Event{Kind: kind, Text: text}) }
	pretend = func(name string, r *http.Request) (any, error) {
		if name == "AnswerCreate" {
			var a []string
			check(json.NewDecoder(r.Body).Decode(&a))
			answers <- a[0]
			return nil, nil
		}
		if name == "ReviewCreate" {
			var d []draft.Decision
			check(json.NewDecoder(r.Body).Decode(&d))
			decisions <- d[0]
			return nil, nil
		}
		if _, _, err := project.Create(to, "the chip news", "landscape", ""); err != nil {
			return nil, err
		}
		event("project", to)
		event("step", "Looking for the newest articles about chips")
		time.Sleep(2 * time.Second)
		event("ask", "I could not find an article about “chips” that really opens. Paste a link to the story, or skip it.")
		link := <-answers
		event("answered", "")
		event("step", "Opening "+link)
		script := "A chip maker just lost its perfect score. Nobody saw it coming."
		event("script", script)
		for {
			d := review(draft.Review{Stage: "script", Script: script, Cost: "about ₹1.80"})
			script = d.Script + map[bool]string{true: " (" + d.Change + ")"}[d.Change != ""]
			event("script", script)
			if d.Change == "" {
				break
			}
			event("step", "Changing the script")
		}
		event("step", "Reading it aloud")
		time.Sleep(2500 * time.Millisecond)
		check(exec.Command("cp", "-r", from+"/.", to).Run())
		emit("plan:changed", to)
		event("plan", "0.0\tA chip maker just lost its perfect score.\tthe real article on AP → a falling chart\n3.2\tNobody saw it coming.\ta surprised face\n")
		review(draft.Review{Stage: "shots", Shots: "9 shots with 3 GIFs and memes, 2 cutouts, 1 video clips, 2 photos and 1 logos"})
		event("step", "Found 3 of 9 photos, GIFs and clips")
		time.Sleep(4 * time.Second)
		event("step", "Passed the Fireship check")
		return svc.OpenProject(to)
	}
}

// newVideo makes a video from the home screen.
func newVideo(u *user, url string) {
	check(u.c.Navigate(url + "/?new#projects"))
	u.click(button("Create"))
	u.click(`document.querySelector(".create-idea textarea")`)
	u.write("the chip news in 20 seconds")
	time.Sleep(200 * time.Millisecond)
	u.js(`(()=>{const s=document.querySelector("dialog select[aria-label=Pictures]");Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype,"value").set.call(s,"own");s.dispatchEvent(new Event("change",{bubbles:true}))})()`)
	time.Sleep(200 * time.Millisecond)
	u.expect("a video without anything from the internet can be asked for", strings.Contains(u.js(`document.querySelector("dialog").innerText`), "Only text, code, diagrams"))
	u.shot("own-material")
	u.click(`document.querySelector("dialog .np-foot button")`)
	time.Sleep(900 * time.Millisecond)
	u.expect("the editor opens at once", u.js(`!!document.querySelector(".editor .build") && !document.querySelector("dialog[open]")`) == "true")
	u.shot("editor-opens")
	time.Sleep(1500 * time.Millisecond)
	u.click(`document.querySelector(".build-ask input")`)
	u.write("https://apnews.com/article/x")
	u.shot("asks-for-a-source")
	u.click(button("Use this link"))
	time.Sleep(700 * time.Millisecond)
	u.expect("the answer arrives", strings.Contains(u.js(`document.querySelector(".build").innerText`), "Opening https://apnews.com/article/x"))
	u.expect("the question goes away", u.js(`!document.querySelector(".build-ask:not(.build-review)")`) == "true")
	u.expect("the script can be read", strings.Contains(u.js(`document.querySelector(".build-stage").innerText`), "perfect score"))
	u.click(`document.querySelector(".build-change input")`)
	u.write("funnier ending")
	u.shot("approve-the-script")
	u.click(button("Change it"))
	nap(500 * time.Millisecond)
	u.expect("a change to the script comes back for approval", strings.Contains(u.js(`document.querySelector(".build-review textarea").value`), "coming. (funnier ending)"))
	u.click(button("Approve the script"))
	u.expect("and it goes on when approved", u.js(`!document.querySelector(".build-review")`) == "true")
	u.shot("script")
	u.at(`document.querySelector(".tl-block")`)
	time.Sleep(1200 * time.Millisecond)
	u.expect("the plan and the timeline are there while it is made", u.js(`document.querySelectorAll(".build-part li").length`) == "2")
	u.expect("nothing can be changed yet", u.js(`document.querySelector(".side").inert && [...document.querySelectorAll(".lib-tabs [role=tab]")].filter(b=>!b.disabled&&b.getAttribute("aria-disabled")!=="true").length===1`) == "true")
	u.expect("the plan waits for approval", strings.Contains(u.js(`document.querySelector(".build-review").innerText`), "Nothing is downloaded yet"))
	u.shot("approve-the-plan")
	u.click(button("Approve and make the video"))
	u.shot("timeline-fills")
	u.wait(`(document.querySelector(".chat")?.innerText??"").includes("first draft is ready")`)
	u.expect("the chat takes over when it is done", strings.Contains(u.js(`document.querySelector(".chat").innerText`), "first draft is ready"))
	u.expect("and everything can be changed", u.js(`document.querySelector(".side").inert`) == "false")
	u.shot("done")
}

// folder is what a person would choose in the native dialog.
var folder string

func rpc(svc *gui.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/rpc/")
		if pretend != nil && (name == "CreateVideo" || name == "AnswerCreate" || name == "ReviewCreate") {
			out, err := pretend(name, r)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			check(json.NewEncoder(w).Encode(out))
			return
		}
		if name == "ProposeEdits" { // the app's name for it
			name = "Propose"
		}
		if name == "PickBackground" || name == "PickDrawing" { // a native dialog; the check chose the file
			check(json.NewEncoder(w).Encode(os.Getenv("UICHECK_FILE")))
			return
		}
		if name == "PickFolder" {
			check(json.NewEncoder(w).Encode(folder))
			return
		}
		m := reflect.ValueOf(svc).MethodByName(name)
		var out any
		if m.IsValid() { // the rest are native dialogs and the speed test
			var raw []json.RawMessage
			check(json.NewDecoder(r.Body).Decode(&raw))
			var in []reflect.Value
			for i := range m.Type().NumIn() {
				if m.Type().In(i) == reflect.TypeFor[context.Context]() {
					in, raw = append(in, reflect.ValueOf(r.Context())), append([]json.RawMessage{nil}, raw...)
					continue
				}
				if m.Type().In(i) == reflect.TypeFor[func(agent.Event)]() {
					in = append(in, reflect.ValueOf(func(e agent.Event) {
						if name == "ExtendVideo" || name == "CarryOn" {
							emit("create:event", e)
							return
						}
						if name == "NewCharacter" || name == "ChangeMood" || name == "DrawCharacter" {
							emit("character:event", e)
							return
						}
						emit("agent:event", e)
					}))
					continue
				}
				if m.Type().In(i) == reflect.TypeFor[func(string)]() {
					in = append(in, reflect.ValueOf(func(s string) { emit("record:event", s) }))
					continue
				}
				v := reflect.New(m.Type().In(i))
				if i < len(raw) {
					if err := json.Unmarshal(raw[i], v.Interface()); err != nil {
						http.Error(w, err.Error(), 400)
						return
					}
				}
				in = append(in, v.Elem())
			}
			for _, v := range m.Call(in) {
				if err, ok := v.Interface().(error); ok && err != nil {
					http.Error(w, err.Error(), 500)
					return
				}
				if v.Type() != reflect.TypeFor[error]() {
					out = v.Interface()
				}
			}
		}
		check(json.NewEncoder(w).Encode(out))
	}
}

// newScreens checks the voice picker, the keys and the online search. The
// search is live: it uses the free sources, and Giphy when there is a key.
func newScreens(u *user, url string) {
	u.click(button("Audio"))
	u.click(button("Script & voice"))
	time.Sleep(1500 * time.Millisecond)
	voices := `document.querySelector(".setup select[aria-label=Voice]")`
	u.expect("the free voices are listed", u.js(voices+`.options.length>3`) == "true")
	u.expect("a recording can be cleaned in three ways", u.js(`document.querySelector(".setup select[aria-label='Clean the recording']").options.length`) == "3")
	u.expect("one line can be recorded again", u.js(`document.querySelector(".setup select[aria-label='What you recorded']").options.length>1`) == "true")
	u.shot("script-voice")
	choose := func(sel, v string) {
		u.js(`(()=>{const s=` + sel + `;Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype,"value").set.call(s,"` + v + `");s.dispatchEvent(new Event("change",{bubbles:true}))})()`)
		time.Sleep(900 * time.Millisecond)
	}
	choose(`document.querySelector(".setup select[aria-label=Language]")`, "hi")
	u.expect("Hindi has its own voices", strings.Contains(u.js(voices+`.textContent`), "Omega"))
	choose(`document.querySelector(".setup select[aria-label='Voice service']")`, "sarvam")
	u.expect("a service without a key says so", strings.Contains(u.js(`document.querySelector(".setup .voice").innerText`), "needs your own key"))
	u.shot("voice-no-key")
	sarvam := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"status":"success","data":{"voices":[{"id":"svc-1","name":"My own voice","status":"active"}],"total":1}}`)
	}))
	defer sarvam.Close()
	check(os.Setenv("MASCUT_SARVAM_URL", sarvam.URL))
	check(os.Setenv("SARVAM_API_KEY", "not-a-real-key"))
	check(u.c.Navigate(url + "/?again#editor"))
	u.click(button("Audio"))
	u.click(button("Script & voice"))
	time.Sleep(1500 * time.Millisecond)
	u.expect("the voice used last is remembered, with its price", strings.Contains(u.js(`document.querySelector(".setup .voice").innerText`), "of your Sarvam credit"))
	u.expect("a cloned voice is chosen first", u.js(voices+`.value`) == "svc-1")
	u.shot("voice-sarvam")
	check(os.Unsetenv("SARVAM_API_KEY"))

	check(u.c.Navigate(url + "/?keys#settings"))
	u.at(`document.querySelector(".conn")`)
	row := `[...document.querySelectorAll(".conn")].find(c=>c.innerText.includes("Sarvam"))`
	u.click(row + `.querySelector("button")`)
	u.click(row + `.querySelector("input")`)
	u.write("made-up-key")
	u.shot("key-typing")
	u.click(row + `.querySelector("button[type=submit]")`)
	time.Sleep(600 * time.Millisecond)
	u.expect("a key can be saved", strings.Contains(u.js(row+`.innerText`), "Change key"))
	u.expect("and never comes back to the page", !strings.Contains(u.js(`document.documentElement.outerHTML`), "made-up-key"))
	u.shot("connections")

	check(u.c.Navigate(url + "/?find#editor"))
	u.click(button("Find online"))
	u.click(`document.querySelector(".find input")`)
	u.write("red fox")
	u.shot("find-empty")
	u.click(button("Search"))
	tiles := func() bool {
		for range 200 {
			if u.js(`document.querySelectorAll(".find .bin-tile").length>3`) == "true" {
				time.Sleep(1500 * time.Millisecond) // pictures load
				return true
			}
			time.Sleep(100 * time.Millisecond)
		}
		return false
	}
	if !tiles() {
		u.expect("photos are found online", false)
		u.shot("find-nothing")
		return
	}
	u.shot("find-photos")
	was := u.js(`document.querySelectorAll(".tl-block").length`)
	u.click(`document.querySelector(".find .bin-thumb")`)
	for range 200 {
		if u.js(`!!document.querySelector("[data-adding]")`) == "false" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(800 * time.Millisecond)
	u.shot("find-added")
	u.expect("one click puts a photo on the video", u.js(`document.querySelectorAll(".tl-block").length`) != was)
	if os.Getenv("GIPHY_API_KEY") != "" {
		u.click(button("Stickers") + ` && [...document.querySelectorAll(".find-kinds button")].find(b=>b.textContent==="Stickers")`)
		u.expect("stickers are found, with Giphy's mark", tiles() && strings.Contains(u.js(`document.querySelector(".find").innerText`), "Powered by GIPHY"))
		u.shot("find-stickers")
	}
}

type user struct {
	c   *run.Chrome
	out string
	n   int
	bad bool
}

func (u *user) js(expr string) string {
	v, err := u.c.Eval(expr)
	check(err)
	return strings.Trim(string(v), `"`)
}

func (u *user) mouse(kind string, x, y float64, clicks int) {
	b := 1
	if kind == "mouseReleased" {
		b = 0
	}
	check(u.c.Call("Input.dispatchMouseEvent", map[string]any{
		"type": kind, "x": x, "y": y, "button": "left", "buttons": b, "clickCount": clicks}, nil))
}

func (u *user) at(sel string) (x, y float64) {
	var p []float64
	for range 50 {
		v, err := u.c.Eval(`(()=>{const e=` + sel + `;if(!e)return null;const r=e.getBoundingClientRect();return r.width?[r.left+r.width/2,r.top+r.height/2]:null})()`)
		check(err)
		if json.Unmarshal(v, &p) == nil && len(p) == 2 {
			return p[0], p[1]
		}
		time.Sleep(100 * time.Millisecond)
	}
	u.expect("found "+sel, false)
	return 0, 0
}

// nap waits for the screen to follow. UICHECK_SLOW=3 waits three times as long,
// for a computer where saving takes more than a moment.
func nap(d time.Duration) {
	if k, err := strconv.ParseFloat(os.Getenv("UICHECK_SLOW"), 64); err == nil && k > 1 {
		d = time.Duration(float64(d) * k)
	}
	time.Sleep(d)
}

// wait gives a slow computer up to 10 seconds, and says how long it took.
func (u *user) wait(expr string) {
	t := time.Now()
	for time.Since(t) < 10*time.Second && u.js(expr) != "true" {
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Println("     waited", time.Since(t).Round(10*time.Millisecond))
}

func (u *user) click(sel string) {
	x, y := u.at(sel)
	for range 20 { // not while it is still moving
		time.Sleep(50 * time.Millisecond)
		x2, y2 := u.at(sel)
		if x2 == x && y2 == y {
			break
		}
		x, y = x2, y2
	}
	u.mouse("mousePressed", x, y, 1)
	u.mouse("mouseReleased", x, y, 1)
	nap(350 * time.Millisecond)
}

func (u *user) drag(x0, y0, x1, y1 float64) {
	u.mouse("mousePressed", x0, y0, 1)
	for i := 1; i <= 20; i++ {
		k := float64(i) / 20
		u.mouse("mouseMoved", x0+(x1-x0)*k, y0+(y1-y0)*k, 0)
	}
	u.mouse("mouseReleased", x1, y1, 1)
	nap(700 * time.Millisecond)
}

func (u *user) key(name string) {
	for _, kind := range []string{"keyDown", "keyUp"} {
		check(u.c.Call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": name, "code": name}, nil))
	}
}

func (u *user) write(s string) {
	check(u.c.Call("Input.insertText", map[string]any{"text": s}, nil))
}

func (u *user) shot(name string) {
	u.n++
	f, err := os.Create(filepath.Join(u.out, fmt.Sprintf("%02d-%s.png", u.n, name)))
	check(err)
	defer f.Close()
	check(u.c.ScreenshotPNG(f, nil))
}

func (u *user) expect(what string, ok bool) {
	word := "ok  "
	if !ok {
		word, u.bad = "FAIL", true
	}
	fmt.Println(word, what)
	if v, err := u.c.Eval(`JSON.stringify(window.__errors??[])`); !ok && err == nil {
		fmt.Println("     page errors:", string(v))
	}
}

func button(text string) string {
	return `[...document.querySelectorAll("button,[role=tab]")].find(b=>b.textContent.trim()===` + fmt.Sprintf("%q", text) + `)`
}

func main() {
	var u *user
	// Stopped in the middle, it closes its Chrome. The next step then fails, and
	// everything below cleans up on the way out. A second request ends it at once.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	context.AfterFunc(ctx, stop)
	defer func() {
		if ctx.Err() != nil {
			_ = recover()
			fmt.Println("stopped")
			os.Exit(130)
		}
		if u != nil && u.bad {
			os.Exit(1)
		}
	}()
	work, err := os.MkdirTemp("", "uicheck-")
	check(err)
	defer os.RemoveAll(work)
	dir := filepath.Join(work, "project")
	check(exec.Command("cp", "-r", os.Args[1], dir).Run())
	mode := ""
	if len(os.Args) > 3 {
		mode = os.Args[3]
	}
	if mode == "" {
		diagramProject(dir)
	}
	if mode == "ask" {
		askProject(dir)
	}
	if mode == "extend" {
		extendProject(dir)
	}
	check(os.MkdirAll(filepath.Join(work, "config"), 0o755))
	check(os.Setenv("XDG_CONFIG_HOME", filepath.Join(work, "config")))
	check(os.MkdirAll(os.Args[2], 0o755))

	// A pretend agent, so the check never sends anything to a real one.
	bin := filepath.Join(work, "bin")
	check(os.MkdirAll(bin, 0o755))
	const program = `#!/bin/sh
if [ "$1" = auth ]; then echo '{"loggedIn":true,"subscriptionType":"pro"}'; exit; fi
cat >/dev/null
say() { printf '%s\n' '{"type":"stream_event","event":{"delta":{"thinking":"'"$1"'"}}}'; sleep 0.6; }
say 'The first shot holds for a second with nothing new on it, so the opening feels slow.\n\n'
say 'A red sticker at 0.2 seconds gives the eye something to land on without cutting the clip.\n\n'
printf '%s\n' '{"type":"result","result":"{\"summary\":\"I would put a red sticker on the opening.\",\"edits\":[{\"op\":\"insert\",\"start\":0.2,\"end\":1,\"overlay\":{\"type\":\"sticker\",\"text\":\"NEW\",\"style\":\"red\"}}]}"}'
`
	check(os.WriteFile(filepath.Join(bin, "claude"), []byte(program), 0o755))
	check(os.WriteFile(filepath.Join(bin, "codex"), []byte("#!/bin/sh\nexit 1\n"), 0o755)) // signed out
	if mode != "serve" {                                                                   // to look at or to film: with the AI that is really there
		check(os.Setenv("PATH", bin+":"+os.Getenv("PATH")))
	}

	if mode == "character" {
		check(os.Setenv("XDG_DATA_HOME", filepath.Join(work, "data")))
		characterAgent(bin)
	}

	// No real question to GitHub: the answer of the day is already there.
	check(os.MkdirAll(filepath.Join(work, "config", "mascut"), 0o755))
	latest := ""
	if mode == "update" {
		latest = `,"latest":{"version":"99.1.0","url":"https://github.com/binit2-1/mascut/releases/tag/v99.1.0","news":["Your own media","Any AI agent"]}`
	}
	check(os.WriteFile(filepath.Join(work, "config", "mascut", "update.json"), []byte(`{"checked":"`+time.Now().Format(time.RFC3339)+`"`+latest+`}`), 0o644))

	if mode == "audio" || mode == "own" || mode == "record" { // not into the person's own library
		check(os.Setenv("MASCUT_LIBRARY", filepath.Join(work, "library")))
	}

	svc := gui.New()
	_, err = svc.OpenProject(dir)
	check(err)
	dist := "gui/frontend/dist"
	mux := http.NewServeMux()
	mux.Handle("/studio/", svc.Handler())
	mux.HandleFunc("/rpc/", rpc(svc))
	mux.HandleFunc("/events", stream)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.FileServer(http.Dir(dist)).ServeHTTP(w, r)
			return
		}
		b, err := os.ReadFile(dist + "/index.html")
		check(err)
		fmt.Fprint(w, strings.Replace(string(b), "<head>", "<head>"+shim, 1))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	// Only the app with a copy of the project, to look at or to film:
	// mascut capture web <address> --mine --do "..."
	if mode == "serve" {
		fmt.Println(srv.URL + "/#editor")
		<-ctx.Done()
		return
	}
	c, err := run.StartChromeContext(ctx, 1440, 860)
	check(err)
	defer c.Close()
	context.AfterFunc(ctx, c.Close)
	u = &user{c: c, out: os.Args[2]}
	plan := func() string { b, _ := os.ReadFile(dir + "/plan.json"); return string(b) }
	text := func() map[string]any { // the newest free text layer
		var p struct {
			Beats []struct{ Overlays []map[string]any }
		}
		check(json.Unmarshal([]byte(plan()), &p))
		for _, b := range p.Beats {
			for _, o := range b.Overlays {
				if o["type"] == "text" {
					return o
				}
			}
		}
		return nil
	}

	if mode == "update" {
		newerVersion(u, srv.URL)
		u.finish()
		return
	}
	if mode == "create" {
		pretendDraft(svc, dir, filepath.Join(work, "new-video"))
		newVideo(u, srv.URL)
		u.finish()
		return
	}
	check(c.Navigate(srv.URL + "/#editor"))
	u.at(`document.querySelector(".tl-block")`)
	nap(1200 * time.Millisecond)
	if mode == "media" {
		newScreens(u, srv.URL)
		u.finish()
		return
	}
	if mode == "ask" {
		asking(u, dir, work)
		u.finish()
		return
	}
	if mode == "character" {
		characters(u, dir)
		u.finish()
		return
	}
	if mode == "record" {
		recordings(u, dir, work, srv.URL)
		u.finish()
		return
	}
	if mode == "own" {
		ownFiles(u, svc, dir, work, bin, srv.URL)
		u.finish()
		return
	}
	if mode == "audio" {
		hearing(u, dir, work, srv.URL)
		u.finish()
		return
	}
	if mode == "publish" {
		publishing(u, dir, work)
		u.finish()
		return
	}
	if mode == "extend" {
		extending(u, dir, work)
		u.finish()
		return
	}
	if mode == "background" {
		backgrounds(u, dir)
		u.finish()
		return
	}
	u.shot("open")
	for _, t := range []string{"Text", "Stickers", "Captions", "Audio", "AI", "Media"} {
		u.click(button(t))
		if t != "Media" {
			u.shot("tab-" + strings.ToLower(t))
		}
	}

	// Chat with the pretend agent and apply what it suggests.
	u.click(button("AI"))
	u.click(`document.querySelector(".chat-box textarea")`)
	u.write("Make the opening punchier")
	nap(200 * time.Millisecond)
	u.click(`document.querySelector(".chat-send")`)
	nap(700 * time.Millisecond)
	u.shot("chat-working")
	u.click(button("Apply change"))
	u.wait(`!!document.querySelector(".chat-applied")`)
	u.expect("the chat's change is in the video", strings.Contains(plan(), `"NEW"`))
	u.shot("chat-applied")
	u.click(`document.querySelector(".cot-head")`)
	u.expect("its thinking can be opened again", strings.Contains(u.js(`document.querySelector(".cot").innerText`), "red sticker"))
	u.shot("chat-thinking")

	u.expect("clicking the message box draws no second border", strings.Contains(u.js(`(()=>{const t=document.querySelector(".chat-box textarea");t.focus();return getComputedStyle(t).outlineStyle})()`), "none"))
	u.click(`document.querySelector(".chat-tools .agent-select")`)
	u.wait(`document.querySelectorAll("[role=menuitemradio][data-engine=claude]").length>4`)
	u.shot("models")
	u.expect("the models of Claude are Auto, Fable, Opus, Sonnet, Haiku, with its mark", u.js(`(()=>{const l=[...document.querySelectorAll("[role=menuitemradio][data-engine=claude]")];return l.map(i=>i.innerText.trim()).join()==="Auto,Fable,Opus,Sonnet,Haiku"&&l.every(i=>i.querySelector("img.ai-logo"))})()`) == "true")
	u.click(`document.querySelector("[role=menuitem][data-engine=codex]")`)
	nap(200 * time.Millisecond)
	u.expect("a signed-out AI offers to sign in", u.js(`!!document.querySelector(".chat-account button")`) == "true")
	u.shot("chat-signed-out")

	// Add text, type, and click away.
	shots := u.js(`document.querySelectorAll(".tl-shots").length`)
	texts, _ := strconv.Atoi(u.js(`document.querySelectorAll(".tl-text").length`))
	u.click(button("Text"))
	u.click(button("Add text"))
	u.wait(`document.activeElement.isContentEditable`)
	u.expect("the cursor is in the new text", u.js(`document.activeElement.isContentEditable`) == "true")
	u.write("Hello world")
	u.shot("typing")
	u.click(`document.querySelector(".tl-bar")`)
	nap(500 * time.Millisecond)
	u.expect("typed words are saved", text() != nil && text()["text"] == "Hello world")
	u.expect("no clip was cut", u.js(`document.querySelectorAll(".tl-shots").length`) == shots)
	u.expect("text has its own row", u.js(`document.querySelectorAll(".tl-text").length`) == strconv.Itoa(texts+1))

	// Drag it, resize it, rewrap it.
	sel := `document.querySelector(".pm-sel")`
	x, y := u.at(sel)
	u.js(`(()=>{window.__f=[];let l=performance.now();const s=n=>{__f.push(n-l);l=n;requestAnimationFrame(s)};requestAnimationFrame(s)})()`)
	u.drag(x, y, x-170, y-90)
	x2, y2 := u.at(sel)
	u.expect(fmt.Sprintf("drag moves it with the pointer (%.0f, %.0f)", x2-x, y2-y), abs(x2-x+170) < 8 && abs(y2-y+90) < 8)
	fmt.Println("     longest frame while dragging:", u.js(`Math.round(Math.max(...__f))`), "ms")
	size := text()["size"].(float64)
	hx, hy := u.at(`document.querySelector(".pm-h-se")`)
	u.drag(hx, hy, hx+80, hy+20)
	u.expect(fmt.Sprintf("a corner makes it bigger (%v → %v)", size, text()["size"]), text()["size"].(float64) > size)
	hx, hy = u.at(`document.querySelector(".pm-h-e")`)
	u.drag(hx, hy, hx-90, hy)
	u.expect(fmt.Sprintf("a side sets the wrap width (%v%%)", text()["w"]), text()["w"] != nil)
	u.shot("text-selected")
	u.click(`document.querySelector('.side .insp-swatch[aria-label="#ffd400"]')`)
	nap(400 * time.Millisecond)
	u.expect("a swatch changes the colour", text()["color"] == "#ffd400")
	u.shot("text-yellow")
	// Nudge with the arrow keys, turn it, and snap it to the middle.
	was, _ := text()["x"].(float64)
	x, y = u.at(sel)
	u.mouse("mousePressed", x, y, 1)
	u.mouse("mouseReleased", x, y, 1)
	for range 3 {
		u.key("ArrowRight")
	}
	nap(900 * time.Millisecond)
	now, _ := text()["x"].(float64)
	u.expect(fmt.Sprintf("arrow keys nudge it (%.2f → %.2f)", was, now), now > was && now < was+5)
	rx, ry := u.at(`document.querySelector(".pm-h-rotate")`)
	u.drag(rx, ry, rx+70, ry+30)
	u.expect(fmt.Sprintf("the round handle turns it (%v°)", text()["rot"]), text()["rot"] != nil)
	fx, _ := u.at(`document.querySelector(".player-frame")`)
	x, y = u.at(sel)
	u.drag(x, y, fx+3, y)
	u.expect(fmt.Sprintf("it snaps to the middle (%v%%)", text()["x"]), text()["x"] == 50.0)
	x, y = u.at(sel)
	u.mouse("mousePressed", x, y, 1)
	u.mouse("mouseReleased", x, y, 1)
	u.mouse("mousePressed", x, y, 2)
	u.mouse("mouseReleased", x, y, 2)
	nap(400 * time.Millisecond)
	u.expect("double-click edits on the video", u.js(`document.activeElement.isContentEditable`) == "true")
	u.click(`document.querySelector(".tl-bar")`)

	// A diagram has normal fields, not code.
	u.click(`[...document.querySelectorAll(".tl-block")].find(b=>b.title.includes("diagram")||b.textContent.includes("BORR"))`)
	u.click(button("Add box"))
	nap(500 * time.Millisecond)
	u.expect("a box is added to the diagram", strings.Contains(plan(), `"New box"`))
	u.click(`[...document.querySelectorAll(".insp-list summary")].find(b=>b.textContent.includes("New box"))`)
	u.shot("diagram-fields")
	u.expect("no field shows raw code", u.js(`[...document.querySelectorAll(".side textarea")].some(t=>/^\s*[\[{]/.test(t.value))`) == "false")

	// No two items may cover each other.
	u.expect("nothing overlaps in the timeline", u.js(`(()=>{const b=[...document.querySelectorAll(".tl-block")].map(e=>[e.offsetLeft,e.offsetTop,e.offsetWidth,e.offsetHeight]);
		return !b.some((p,i)=>b.some((q,j)=>j>i&&p[0]<q[0]+q[2]-1&&q[0]<p[0]+p[2]-1&&p[1]<q[1]+q[3]&&q[1]<p[1]+p[3]))})()`) == "true")
	tools(u, dir)
	u.click(`document.querySelector("[data-back]")`)
	nap(500 * time.Millisecond)
	u.expect("← Projects goes back", u.js(`!!document.querySelector(".home")`) == "true")
	u.shot("projects")
	u.click(button("Create"))
	u.expect("Create a video opens", u.js(`!!document.querySelector(".create[open]")`) == "true")
	u.shot("create")
	u.finish()
}

// finish reports errors on the page. main still has to clean up, so it only
// sets the exit code last.
func (u *user) finish() {
	if e := u.js(`JSON.stringify(__errors)`); e != "[]" {
		u.expect("no page errors: "+e, false)
	}
	fmt.Println("done, failed:", u.bad)
}

func abs(v float64) float64 { return max(v, -v) }
