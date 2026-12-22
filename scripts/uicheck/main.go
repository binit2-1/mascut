// uicheck uses the desktop editor like a person would, in an invisible
// browser, and saves pictures: go run ./scripts/uicheck <project> <out-dir>
// A third argument "media" checks the voices, keys and online search instead.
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
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/agent"
	"github.com/wrenlyte/mascut/internal/gui"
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

func rpc(svc *gui.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/rpc/")
		if name == "ProposeEdits" { // the app's name for it
			name = "Propose"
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
					in = append(in, reflect.ValueOf(func(e agent.Event) { emit("agent:event", e) }))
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
	check(os.Setenv("SARVAM_API_KEY", "not-a-real-key"))
	check(u.c.Navigate(url + "/?again#editor"))
	u.click(button("Audio"))
	u.click(button("Script & voice"))
	time.Sleep(1500 * time.Millisecond)
	u.expect("the voice used last is remembered, with its price", strings.Contains(u.js(`document.querySelector(".setup .voice").innerText`), "of your Sarvam credit"))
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

func (u *user) click(sel string) {
	x, y := u.at(sel)
	u.mouse("mousePressed", x, y, 1)
	u.mouse("mouseReleased", x, y, 1)
	time.Sleep(350 * time.Millisecond)
}

func (u *user) drag(x0, y0, x1, y1 float64) {
	u.mouse("mousePressed", x0, y0, 1)
	for i := 1; i <= 20; i++ {
		k := float64(i) / 20
		u.mouse("mouseMoved", x0+(x1-x0)*k, y0+(y1-y0)*k, 0)
	}
	u.mouse("mouseReleased", x1, y1, 1)
	time.Sleep(700 * time.Millisecond)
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
}

func button(text string) string {
	return `[...document.querySelectorAll("button,[role=tab]")].find(b=>b.textContent.trim()===` + fmt.Sprintf("%q", text) + `)`
}

func main() {
	var u *user
	defer func() {
		if u != nil && u.bad {
			os.Exit(1)
		}
	}()
	work, err := os.MkdirTemp("", "uicheck-")
	check(err)
	defer os.RemoveAll(work)
	dir := filepath.Join(work, "project")
	check(exec.Command("cp", "-r", os.Args[1], dir).Run())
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
	check(os.Setenv("PATH", bin+":"+os.Getenv("PATH")))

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
	c, err := run.StartChrome(1440, 860)
	check(err)
	defer c.Close()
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

	check(c.Navigate(srv.URL + "/#editor"))
	u.at(`document.querySelector(".tl-block")`)
	time.Sleep(1200 * time.Millisecond)
	if len(os.Args) > 3 && os.Args[3] == "media" {
		newScreens(u, srv.URL)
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
	time.Sleep(200 * time.Millisecond)
	u.click(`document.querySelector(".chat-send")`)
	time.Sleep(700 * time.Millisecond)
	u.shot("chat-working")
	u.click(button("Apply change"))
	time.Sleep(600 * time.Millisecond)
	u.expect("the chat's change is in the video", strings.Contains(plan(), `"NEW"`))
	u.shot("chat-applied")
	u.click(`document.querySelector(".cot-head")`)
	u.expect("its thinking can be opened again", strings.Contains(u.js(`document.querySelector(".cot").innerText`), "red sticker"))
	u.shot("chat-thinking")

	u.js(`(()=>{const s=document.querySelector(".chat-tools select");Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype,"value").set.call(s,"codex");s.dispatchEvent(new Event("change",{bubbles:true}))})()`)
	time.Sleep(200 * time.Millisecond)
	u.expect("a signed-out AI offers to sign in", u.js(`!!document.querySelector(".chat-account button")`) == "true")
	u.shot("chat-signed-out")

	// Add text, type, and click away.
	shots := u.js(`document.querySelectorAll(".tl-shots").length`)
	u.click(button("Text"))
	u.click(button("Add text"))
	time.Sleep(600 * time.Millisecond)
	u.expect("the cursor is in the new text", u.js(`document.activeElement.isContentEditable`) == "true")
	u.write("Hello world")
	u.shot("typing")
	u.click(`document.querySelector(".tl-bar")`)
	time.Sleep(500 * time.Millisecond)
	u.expect("typed words are saved", text() != nil && text()["text"] == "Hello world")
	u.expect("no clip was cut", u.js(`document.querySelectorAll(".tl-shots").length`) == shots)
	u.expect("text has its own row", u.js(`document.querySelectorAll(".tl-text").length`) == "1")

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
	time.Sleep(400 * time.Millisecond)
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
	time.Sleep(900 * time.Millisecond)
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
	time.Sleep(400 * time.Millisecond)
	u.expect("double-click edits on the video", u.js(`document.activeElement.isContentEditable`) == "true")
	u.click(`document.querySelector(".tl-bar")`)

	// A diagram has normal fields, not code.
	u.click(`[...document.querySelectorAll(".tl-block")].find(b=>b.title.includes("diagram")||b.textContent.includes("BORR"))`)
	u.click(button("Add box"))
	time.Sleep(500 * time.Millisecond)
	u.expect("a box is added to the diagram", strings.Contains(plan(), `"New box"`))
	u.click(`[...document.querySelectorAll(".insp-list summary")].find(b=>b.textContent.includes("New box"))`)
	u.shot("diagram-fields")
	u.expect("no field shows raw code", u.js(`[...document.querySelectorAll(".side textarea")].some(t=>/^\s*[\[{]/.test(t.value))`) == "false")

	// No two items may cover each other.
	u.expect("nothing overlaps in the timeline", u.js(`(()=>{const b=[...document.querySelectorAll(".tl-block")].map(e=>[e.offsetLeft,e.offsetTop,e.offsetWidth,e.offsetHeight]);
		return !b.some((p,i)=>b.some((q,j)=>j>i&&p[0]<q[0]+q[2]-1&&q[0]<p[0]+p[2]-1&&p[1]<q[1]+q[3]&&q[1]<p[1]+p[3]))})()`) == "true")
	u.click(`document.querySelector("[data-back]")`)
	time.Sleep(500 * time.Millisecond)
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
