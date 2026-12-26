package capture

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wrenlyte/mascut/internal/assets"
	"github.com/wrenlyte/mascut/internal/media"
	"github.com/wrenlyte/mascut/internal/plan"
	"github.com/wrenlyte/mascut/internal/proc"
	"github.com/wrenlyte/mascut/internal/run"
)

// Web says what to film.
type Web struct {
	URL    string
	Local  bool // it may be on this computer: the person's own project
	Width  int  // of the clip, in pixels
	Height int
	Steps  []Step // none: a slow look down the page
	Still  bool   // one picture instead of a clip
	Dark   bool   // ask the page for its dark design
	Soft   bool   // a step that cannot be done ends the clip instead of failing
	On     func(string)
}

// Film is what was made.
type Film struct {
	Clip   string   // an MP4, or empty
	Stills []string // PNG files
	Title  string   // of the page
	URL    string   // where it ended
	Spots  []plan.Spot
}

const fps = 30

// longest is how long a clip may get, in seconds.
const longest = 40.0

// clock replaces the page's own time. Until freeze it runs as usual, so the
// page loads; then only step moves it on, by exactly one frame of the clip,
// however long the computer needs for a frame.
const clock = `(() => {
  const real = {timeout: setTimeout.bind(window), clear: clearTimeout.bind(window), raf: requestAnimationFrame.bind(window), now: performance.now.bind(performance), Date};
  let frozen = false, at = 0, skew = 0, next = 1;
  const timers = new Map(), frames = new Map(), now = () => frozen ? at : real.now() - skew, day = real.Date.now() - real.now();
  const fire = (id, t) => {
    if (t.every !== undefined) { t.due = now() + Math.max(4, t.every); arm(id, t); } else timers.delete(id);
    try { typeof t.f === "function" ? t.f(...t.args) : (0, eval)(String(t.f)); } catch (e) { console.error(e); }
  };
  const arm = (id, t) => { if (!frozen) t.real = real.timeout(() => { if (!frozen && timers.has(id)) fire(id, t); }, t.due - now()); };
  const add = (f, ms, every, args) => { const id = next++, t = {f, args, due: now() + Math.max(0, +ms || 0), every}; timers.set(id, t); arm(id, t); return id; };
  window.setTimeout = (f, ms, ...args) => add(f, ms, undefined, args);
  window.setInterval = (f, ms, ...args) => add(f, ms, +ms || 0, args);
  window.clearTimeout = window.clearInterval = id => { const t = timers.get(id); if (t) { real.clear(t.real); timers.delete(id); } };
  const draw = id => { const f = frames.get(id); if (f) { frames.delete(id); try { f(now()); } catch (e) { console.error(e); } } };
  window.requestAnimationFrame = f => { const id = next++; frames.set(id, f); if (!frozen) real.raf(() => { if (!frozen) draw(id); }); return id; };
  window.cancelAnimationFrame = id => frames.delete(id);
  performance.now = now;
  window.Date = class extends real.Date { constructor(...a) { a.length ? super(...a) : super(day + now()); } static now() { return Math.round(day + now()); } };
  // Video and sound have a clock of their own. Once the page's clock stands
  // still, one that plays is really paused and moves along frame by frame. A
  // live stream cannot be moved like that and keeps playing.
  const media = HTMLMediaElement.prototype, played = new Set();
  const own = {play: media.play, pause: media.pause, paused: Object.getOwnPropertyDescriptor(media, "paused").get};
  const movable = e => Number.isFinite(e.duration) && e.seekable.length > 0;
  const tell = (e, ...kinds) => { for (const k of kinds) e.dispatchEvent(new Event(k)); };
  Object.defineProperty(media, "paused", {configurable: true, enumerable: true, get() { return !played.has(this) && own.paused.call(this); }});
  media.play = function () {
    if (!frozen || Number.isFinite(this.duration) && !movable(this) || this.duration === Infinity) return own.play.call(this);
    if (played.has(this)) return Promise.resolve();
    if (this.ended) this.currentTime = 0;
    if (!this.readyState) this.preload = "auto";
    played.add(this); tell(this, "play", "playing");
    return Promise.resolve();
  };
  media.pause = function () { if (played.delete(this)) tell(this, "pause"); own.pause.call(this); };
  const take = () => { for (const e of document.querySelectorAll("video,audio")) if (!own.paused.call(e) && movable(e)) { own.pause.call(e); played.add(e); } };
  const move = async ms => {
    take();
    const waits = [];
    for (const e of [...played]) {
      if (!movable(e)) continue; // still loading
      let to = e.currentTime + ms / 1000 * e.playbackRate;
      if (to >= e.duration) {
        if (!e.loop) { played.delete(e); e.currentTime = e.duration; tell(e, "pause", "ended"); continue; }
        to %= e.duration;
      }
      waits.push(new Promise(ok => { const t = real.timeout(ok, 400); e.addEventListener("seeked", () => { real.clear(t); ok(); }, {once: true}); }));
      e.currentTime = to;
    }
    await Promise.all(waits);
  };
  window.__clock = {
    freeze() { if (!frozen) { at = now(); frozen = true; take(); } },
    async step(ms) {
      await move(ms);
      const end = at + ms;
      for (let n = 0; n < 500; n++) {
        let first = null;
        for (const [id, t] of timers) if (t.due <= end && (!first || t.due < first[1].due)) first = [id, t];
        if (!first) break;
        at = Math.max(at, first[1].due); fire(...first);
      }
      at = end;
      for (const id of [...frames.keys()]) draw(id);
    },
  };
  addEventListener("beforeunload", () => { window.__leaving = 1; });
  window.open = u => { if (u) location.href = u; return window; };
  document.addEventListener("click", e => { const a = e.target.closest && e.target.closest("a[target]"); if (a) a.removeAttribute("target"); }, true);
})()`

// helpers find things on the page, draw the mouse pointer and step animations.
const helpers = `(() => {
  if (window.__film) return;
  const shown = e => { const r = e.getBoundingClientRect(), s = getComputedStyle(e); return r.width > 2 && r.height > 2 && s.visibility !== "hidden" && s.display !== "none" && +s.opacity > 0.05; };
  const say = e => [e.innerText, e.value && /^(submit|button)$/.test(e.type) ? e.value : "", e.getAttribute("aria-label"), e.getAttribute("placeholder"), e.getAttribute("title"), e.getAttribute("alt"), e.name, ...[...(e.labels || [])].map(l => l.innerText)].filter(Boolean).map(t => String(t).replace(/\s+/g, " ").trim().toLowerCase());
  const find = (t, kind) => {
    if (/^[#.\[]/.test(t) || /^[a-z]+[#.\[]/.test(t)) { try { const e = [...document.querySelectorAll(t)].find(shown); if (e) return e; } catch {} }
    const want = t.toLowerCase().replace(/\s+/g, " ").trim();
    if (kind === "click") { // an open list comes first
      const all = [...document.querySelectorAll("#__list > div")], is = e => e.textContent.toLowerCase().trim();
      const hit = all.find(e => is(e) === want) || all.find(e => is(e).startsWith(want));
      if (hit) { hit.scrollIntoView({block: "nearest"}); return hit; }
    }
    const sets = kind === "type" ? ["input,textarea,select,[contenteditable=true]"] : kind === "click" ? ["button,a,[role=button],[role=tab],[role=menuitem],[role=link],input[type=submit],input[type=button],summary,label", "*"] : ["h1,h2,h3,h4,button,a,[role=button],label", "*"];
    for (const set of sets) {
      const all = [...document.querySelectorAll(set)].filter(e => !e.closest("#__film") && shown(e));
      for (const same of [s => s === want, s => s.startsWith(want), s => s.includes(want)]) {
        const hit = all.filter(e => say(e).some(same)).sort((a, b) => (say(a)[0] || "").length - (say(b)[0] || "").length)[0];
        if (hit) return hit;
      }
    }
    if (kind === "type") { const l = [...document.querySelectorAll("label")].find(l => l.innerText.toLowerCase().includes(want)); if (l) return l.control || l.parentElement.querySelector("input,textarea"); }
  };
  const box = document.createElement("div");
  box.id = "__film";
  box.style.cssText = "all:initial;position:fixed;inset:0;pointer-events:none;z-index:2147483647";
  // The pointer is made of pixels, tip first. A click throws out eight rays.
  const pixels = ["X", "XX", "X.X", "X..X", "X...X", "X....X", "X.....X", "X......X", "X...XXXXX", "X.X..X", "XX X..X", "X   X..X", "     XX"];
  const dots = pixels.flatMap((l, y) => [...l].map((c, x) => c === " " ? "" : '<rect x="' + x + '" y="' + y + '" width="1.02" height="1.02" fill="' + (c === "X" ? "#000" : "#fff") + '"/>')).join("");
  box.innerHTML = '<svg width="33" height="42" viewBox="-1 -1 11 14" style="position:absolute;left:0;top:0;overflow:visible;filter:drop-shadow(0 0 .7px #fff) drop-shadow(0 0 .7px #fff) drop-shadow(0 2px 3px #0009);display:none"><g transform="rotate(-13)" shape-rendering="geometricPrecision">' + dots + '</g></svg><svg width="90" height="90" viewBox="-45 -45 90 90" style="position:absolute;margin:-45px;overflow:visible;opacity:0" stroke="#4a8cff" stroke-width="5" stroke-linecap="round">' + '<line/>'.repeat(8) + '</svg>';
  document.documentElement.append(box);
  const [arrow, ring] = box.children;
  // The list of a <select> is drawn by the system and never in a picture. This
  // one stands in for it, in the colours of the page.
  let list = null;
  const shut = () => { if (list) list.remove(); list = null; };
  addEventListener("mousedown", e => {
    const t = e.target.closest && e.target.closest("select, #__list > div");
    if (!t || t.tagName !== "SELECT") {
      if (t && list) { const s = list.of; Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, "value").set.call(s, t.dataset.value); for (const k of ["input", "change"]) s.dispatchEvent(new Event(k, {bubbles: true})); }
      if (list) { e.preventDefault(); e.stopPropagation(); } return shut();
    }
    e.preventDefault(); t.focus();
    const was = list && list.of; shut(); if (was === t || t.disabled || t.multiple) return;
    const r = t.getBoundingClientRect(), c = getComputedStyle(t), solid = x => x !== "transparent" && !(/^rgba|\//.test(x) && parseFloat(x.split(/[,\/]/).pop()) < 1);
    let back = t; while (back && !solid(getComputedStyle(back).backgroundColor)) back = back.parentElement;
    list = document.createElement("div"); list.id = "__list"; list.of = t;
    const down = innerHeight - r.bottom, room = Math.max(down, r.top) - 12;
    list.style.cssText = "all:initial;position:fixed;box-sizing:border-box;z-index:2147483646;overflow:hidden auto;scrollbar-width:none;padding:4px;border-radius:8px;border:1px solid color-mix(in srgb," + c.color + " 25%,transparent);box-shadow:0 10px 30px #0007;font:" + c.font + ";color:" + c.color + ";background:" + (back ? getComputedStyle(back).backgroundColor : "#fff") + ";left:" + r.left + "px;min-width:" + r.width + "px;max-height:" + room + "px;" + (down >= room ? "top:" + (r.bottom + 4) : "bottom:" + (innerHeight - r.top + 4)) + "px";
    for (const o of t.options) {
      if (o.hidden) continue;
      const d = document.createElement("div"); d.textContent = o.label; d.dataset.value = o.value;
      d.style.cssText = "display:block;padding:5px 10px;border-radius:5px;white-space:nowrap;cursor:default" + (o.selected ? ";background:color-mix(in srgb," + c.color + " 18%,transparent)" : "");
      list.append(d);
    }
    document.documentElement.append(list);
  }, true);
  const seen = new WeakSet();
  window.__film = {
    find,
    spot(t, kind) {
      const e = find(t, kind); if (!e) return null;
      const r = e.getBoundingClientRect(), y = scrollY + r.top + r.height / 2;
      const top = Math.max(0, document.documentElement.scrollHeight - innerHeight);
      const inView = r.top > innerHeight * 0.08 && r.bottom < innerHeight * 0.92;
      return {x: r.left + Math.min(r.width / 2, 260), scroll: inView || getComputedStyle(e).position === "fixed" ? scrollY : Math.min(top, Math.max(0, y - innerHeight * 0.45)), y: r.top + r.height / 2};
    },
    mouse(x, y, press) {
      if (!box.isConnected) document.documentElement.append(box);
      arrow.style.display = x < 0 ? "none" : "block"; arrow.style.transformOrigin = "3px 3px"; arrow.style.transform = "translate(" + (x - 3) + "px," + (y - 3) + "px) scale(" + (1 - 0.2 * Math.sin(Math.PI * Math.min(1, press * 1.4))) + ")";
      ring.style.left = x + "px"; ring.style.top = y + "px"; ring.style.opacity = press > 0 && press < 1 ? Math.min(1, (1 - press) * 2.5) : 0;
      const out = 1 - (1 - press) ** 2, from = 13 + 20 * out, to = from + 15 * Math.sin(Math.PI * Math.min(1, 0.25 + press * 0.75));
      [...ring.children].forEach((l, i) => { const a = i * Math.PI / 4, c = Math.cos(a), s = Math.sin(a); for (const [k, v] of [["x1", c * from], ["y1", s * from], ["x2", c * to], ["y2", s * to]]) l.setAttribute(k, v); });
    },
    // mark finds words on the page and says where they are. With draw it lays a
    // yellow marker over them, line by line, and says how long that takes.
    mark(t, draw) {
      const want = t.toLowerCase().replace(/[\u2018\u2019]/g, "'").replace(/[\u201c\u201d]/g, '"').replace(/\s+/g, " ").trim();
      let best = null;
      for (const e of document.querySelectorAll("h1,h2,h3,h4,h5,h6,p,li,blockquote,td,th,dd,dt,figcaption,pre,a,span,div")) {
        if (e.closest("#__film") || !shown(e) || best && !best.e.contains(e)) continue;
        // The text as it reads, and where each letter of it is.
        let text = "", spots = [];
        const walk = document.createTreeWalker(e, NodeFilter.SHOW_TEXT);
        for (let n; (n = walk.nextNode()); ) for (let i = 0; i < n.data.length; i++) {
          let c = n.data[i].toLowerCase(); if (/\s/.test(c)) c = " "; else if (/[\u2018\u2019]/.test(c)) c = "'"; else if (/[\u201c\u201d]/.test(c)) c = '"';
          if (c === " " && (!text || text.endsWith(" ")) || c.length !== 1) continue;
          text += c; spots.push([n, i]);
        }
        const from = text.indexOf(want);
        if (from >= 0) best = {e, a: spots[from], b: spots[from + want.length - 1]};
      }
      if (!best) return null;
      const range = document.createRange(); range.setStart(...best.a); range.setEnd(best.b[0], best.b[1] + 1);
      const lines = [];
      for (const r of range.getClientRects()) {
        if (r.width < 1) continue;
        const l = lines.find(l => Math.abs(l.top + l.bottom - r.top - r.bottom) < r.height * 0.8);
        if (l) { l.left = Math.min(l.left, r.left); l.right = Math.max(l.right, r.right); l.top = Math.min(l.top, r.top); l.bottom = Math.max(l.bottom, r.bottom); }
        else lines.push({left: r.left, right: r.right, top: r.top, bottom: r.bottom});
      }
      if (!lines.length) return null;
      const top = lines[0].top, bottom = lines.at(-1).bottom, seen = top > innerHeight * 0.08 && bottom < innerHeight * 0.92;
      if (!draw) return {scroll: seen ? scrollY : Math.max(0, scrollY + (top + bottom) / 2 - innerHeight * 0.45), now: scrollY};
      // Light writing on a dark page is turned around first: a marker needs dark ink.
      const ink = getComputedStyle(best.a[0].parentElement).color.match(/[\d.]+/g) || [0, 0, 0], light = +ink[0] * 0.3 + +ink[1] * 0.6 + +ink[2] * 0.1 > 128;
      const size = parseFloat(getComputedStyle(best.a[0].parentElement).fontSize) || 16;
      let at = 0;
      for (const l of lines) {
        const mid = (l.top + l.bottom) / 2, high = Math.min(l.bottom - l.top, size * 1.25), wide = l.right - l.left + size * 0.3, ms = Math.max(160, Math.min(450, wide * 0.7));
        for (const look of [...(light ? ["backdrop-filter:invert(1) grayscale(1) contrast(1.6)"] : []), "background:#ffe000;mix-blend-mode:multiply"]) {
          const d = document.createElement("div"); d.className = "__mark";
          d.style.cssText = "all:initial;position:absolute;pointer-events:none;z-index:2147483645;border-radius:3px;left:" + (scrollX + l.left - size * 0.15) + "px;top:" + (scrollY + mid - high / 2) + "px;width:" + wide + "px;height:" + high + "px;" + look;
          document.documentElement.append(d);
          d.animate([{clipPath: "inset(0 100% 0 0)"}, {clipPath: "inset(0 0 0 0)"}], {duration: ms, delay: at, fill: "both", easing: "ease-in-out"});
        }
        at += ms * 0.85;
      }
      return {seconds: at / 1000 + 0.15};
    },
    async step(ms) {
      if (window.__clock) await __clock.step(ms);
      for (const a of document.getAnimations()) {
        if (a.playState !== "running" && !seen.has(a) || a.playState === "finished") continue;
        try { if (!seen.has(a)) { seen.add(a); a.pause(); }
          const end = a.effect.getComputedTiming().endTime, t = (a.currentTime || 0) + ms;
          if (t >= end) a.finish(); else a.currentTime = t; } catch {}
      }
      for (const v of document.querySelectorAll("video")) if (v.duration === Infinity) v.playbackRate = 0.4; // live
    },
  };
  history.scrollRestoration = "manual";
  document.documentElement.style.setProperty("scroll-behavior", "auto", "important");
})()`

// uncover takes away questions about cookies and boxes that cover the page,
// without agreeing to anything. The page's own bars stay.
const uncover = `(() => {
  let gone = false;
  for (const e of document.querySelectorAll("body *")) {
    if (e.closest("#__film") || !/^(fixed|sticky)$/.test(getComputedStyle(e).position)) continue;
    const r = e.getBoundingClientRect(), all = innerWidth * innerHeight, t = (e.innerText || "").slice(0, 2000);
    if (/cookie|consent|gdpr|we value your privacy|subscribe to|newsletter|sign up for/i.test(t + " " + e.id + " " + e.className) || r.width * r.height > all * 0.45 && getComputedStyle(e).position === "fixed") { e.style.setProperty("display", "none", "important"); gone = true; }
  }
  if (gone) for (const e of [document.documentElement, document.body]) e.style.setProperty("overflow", "auto", "important");
})()`

// Missing is something a step names that is not on the page.
type Missing struct{ What string }

func (m *Missing) Error() string { return fmt.Sprintf("nothing on the page says %q", m.What) }

type camera struct {
	ctx    context.Context
	c      *run.Chrome
	w      Web
	in     io.Writer // of FFmpeg; nil for a still
	frames int
	x, y   float64
	stills []string
	dir    string
	cssW   int
	cssH   int
	spots  []plan.Spot
}

// spot remembers what the pointer does now.
func (k *camera) spot(click bool) {
	if k.in != nil {
		k.spots = append(k.spots, plan.Spot{At: cents(float64(k.frames) / fps), X: cents(k.x / float64(k.cssW) * 100), Y: cents(k.y / float64(k.cssH) * 100), Click: click})
	}
}

func cents(f float64) float64 { return math.Round(f*100) / 100 }

// Film records a page into dir.
func (w Web) Film(ctx context.Context, dir string) (*Film, error) {
	if w.On == nil {
		w.On = func(string) {}
	}
	if w.Width == 0 || w.Height == 0 {
		w.Width, w.Height = 1920, 1080
	}
	if !strings.Contains(w.URL, "://") {
		w.URL = map[bool]string{true: "http://", false: "https://"}[w.Local] + w.URL
	}
	// Pages arrange themselves for about this width, and stay readable.
	css := 1280
	if w.Height > w.Width {
		css = 480
	} else if w.Height == w.Width {
		css = 900
	}
	// Where something is clicked the video goes closer: film it finer.
	if !w.Still && slices.ContainsFunc(w.Steps, func(s Step) bool { return s.Do == "click" || s.Do == "point" || s.Do == "type" || s.Do == "mark" }) {
		w.Width, w.Height = w.Width*3/2, w.Height*3/2
	}
	scale := float64(w.Width) / float64(css)
	cssH := int(math.Round(float64(w.Height) / scale))
	w.On("Opening " + w.URL)
	c, title, err := assets.OpenPage(ctx, w.URL, css, cssH, scale, clock, w.Local)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if w.Dark {
		_ = c.Call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "dark"}}}, nil)
	}
	k := &camera{ctx: ctx, c: c, w: w, dir: dir, cssW: css, cssH: cssH, x: -100, y: float64(cssH) * 0.7}
	if err := k.prepare(); err != nil {
		return nil, err
	}
	f := &Film{Title: title}
	if w.Still {
		k.in = nil
		if len(w.Steps) > 0 {
			if err := k.act(w.Steps); err != nil {
				return nil, err
			}
		}
		if len(k.stills) == 0 {
			if err := k.still(); err != nil {
				return nil, err
			}
		}
		f.Stills = k.stills
		return f, k.where(f)
	}
	f.Clip = filepath.Join(dir, "film.mp4")
	cmd := proc.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-f", "image2pipe", "-framerate", fmt.Sprint(fps), "-c:v", "png", "-i", "-",
		"-vf", fmt.Sprintf("scale=%d:%d:flags=lanczos,format=yuv420p", w.Width/2*2, w.Height/2*2), "-c:v", "libx264", "-preset", "veryfast", "-crf", "16", "-movflags", "+faststart", f.Clip)
	var said strings.Builder
	cmd.Stderr = &said
	pipe, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	k.in = pipe
	w.On("Filming it")
	steps := w.Steps
	if len(steps) == 0 {
		steps = []Step{{Do: "wait", Num: 1}, {Do: "scroll", Num: float64(cssH) * 1.6}, {Do: "wait", Num: 0.6}}
	}
	err = k.act(steps)
	if missing := (*Missing)(nil); w.Soft && errors.As(err, &missing) {
		w.On("Stopped early: " + err.Error())
		err = nil
		if k.frames < 2*fps { // show at least the page
			err = k.act([]Step{{Do: "wait", Num: 0.5}, {Do: "scroll", Num: float64(cssH)}})
		}
	}
	if err == nil {
		err = k.hold(0.7)
	}
	pipe.Close()
	if e := cmd.Wait(); err == nil && e != nil {
		err = fmt.Errorf("writing the clip: %s", strings.TrimSpace(said.String()))
	}
	if err != nil {
		return nil, err
	}
	f.Stills, f.Spots = k.stills, k.spots
	if err := media.Remember(f.Clip, f.Spots); err != nil {
		return nil, err
	}
	return f, k.where(f)
}

func (k *camera) where(f *Film) error {
	v, err := k.c.Eval("location.href")
	if err == nil {
		err = json.Unmarshal(v, &f.URL)
	}
	return err
}

// prepare gets a page ready that has just loaded, and stops its clock.
func (k *camera) prepare() error {
	for _, js := range []string{helpers, map[bool]string{true: "0", false: uncover}[k.w.Local]} {
		if _, err := k.c.Eval(js); err != nil {
			return err
		}
	}
	if _, err := k.c.Eval(fmt.Sprintf("__film.mouse(%f,%f,0)", k.x, k.y)); err != nil {
		return err
	}
	_, err := k.c.Eval("window.__clock && __clock.freeze()")
	return err
}

// frame lets the page live for one thirtieth of a second, and films it.
func (k *camera) frame() error {
	if err := k.ctx.Err(); err != nil {
		return err
	}
	const ms = 1000.0 / fps
	if _, err := k.c.Eval(fmt.Sprintf("window.__film && __film.step(%f)", ms)); err != nil {
		return err
	}
	if k.in == nil || !k.ready() {
		return nil
	}
	if k.frames++; float64(k.frames)/fps > longest {
		return fmt.Errorf("the clip is over %.0f seconds: use fewer steps, or film it in parts", longest)
	}
	data, err := k.picture()
	if err != nil {
		return err
	}
	if !k.ready() { // it left while the picture was taken
		return nil
	}
	_, err = k.in.Write(data)
	return err
}

// ready is false between two pages: nothing is filmed then.
func (k *camera) ready() bool {
	v, err := k.c.Eval("!!window.__film && !window.__leaving")
	return err == nil && string(v) == "true"
}

func (k *camera) picture() ([]byte, error) {
	var r struct{ Data string }
	if err := k.c.Call("Page.captureScreenshot", map[string]any{"format": "png", "optimizeForSpeed": true}, &r); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(r.Data)
}

func (k *camera) still() error {
	if _, err := k.c.Eval("__film.mouse(-100,-100,0)"); err != nil {
		return err
	}
	data, err := k.picture()
	if err != nil {
		return err
	}
	file := filepath.Join(k.dir, fmt.Sprintf("still-%d.png", len(k.stills)+1))
	k.stills = append(k.stills, file)
	if err := os.WriteFile(file, data, 0o644); err != nil {
		return err
	}
	_, err = k.c.Eval(fmt.Sprintf("__film.mouse(%f,%f,0)", k.x, k.y))
	return err
}

func (k *camera) hold(seconds float64) error {
	for range int(math.Round(seconds * fps)) {
		if err := k.frame(); err != nil {
			return err
		}
	}
	return nil
}

// ease starts and stops softly.
func ease(t float64) float64 { return t * t * (3 - 2*t) }

func (k *camera) glide(from, to, x, y float64) error {
	far := math.Max(math.Abs(to-from), math.Hypot(x-k.x, y-k.y)*1.5)
	seconds := min(4, max(0.35, far/900+0.25))
	if k.in == nil {
		seconds = 0.1
	}
	n := max(1, int(seconds*fps))
	x0, y0 := k.x, k.y
	for i := range n {
		t := ease(float64(i+1) / float64(n))
		k.x, k.y = x0+(x-x0)*t, y0+(y-y0)*t
		if _, err := k.c.Eval(fmt.Sprintf("scrollTo(0,%f);__film.mouse(%f,%f,0)", from+(to-from)*t, k.x, k.y)); err != nil {
			return err
		}
		if err := k.c.Call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": k.x, "y": k.y}, nil); err != nil {
			return err
		}
		if err := k.frame(); err != nil {
			return err
		}
	}
	return nil
}

func (k *camera) act(steps []Step) error {
	for _, s := range steps {
		if err := k.do(s); err != nil {
			return err
		}
	}
	return nil
}

func (k *camera) do(s Step) error {
	at := func() (y float64, err error) {
		v, err := k.c.Eval("scrollY")
		if err == nil {
			err = json.Unmarshal(v, &y)
		}
		return y, err
	}
	switch s.Do {
	case "wait":
		return k.hold(s.Num)
	case "shot":
		return k.still()
	case "scroll":
		if s.Target != "" {
			break
		}
		y, err := at()
		if err != nil {
			return err
		}
		return k.glide(y, k.reach(y+s.Num), k.x, k.y)
	case "press":
		return k.press(s.Text)
	case "mark":
		return k.mark(s.Target)
	}
	if s.Do == "scroll" && (strings.EqualFold(s.Target, "bottom") || strings.EqualFold(s.Target, "top")) {
		y, err := at()
		if err != nil {
			return err
		}
		to := 0.0
		if strings.EqualFold(s.Target, "bottom") {
			to = k.reach(1e9)
		}
		return k.glide(y, to, k.x, k.y)
	}
	var spot *struct{ X, Y, Scroll float64 }
	name, _ := json.Marshal(s.Target)
	if s.Target == "" {
		return errors.New(`on a website, say where: type "words" into "the field"`)
	}
	for try := range 5 { // it may still be on its way
		v, err := k.c.Eval(fmt.Sprintf("__film.spot(%s,%q)", name, s.Do))
		if err != nil {
			return err
		}
		if err := json.Unmarshal(v, &spot); err != nil {
			return err
		}
		if spot != nil || try == 4 {
			break
		}
		if err := k.hold(0.3); err != nil {
			return err
		}
	}
	if spot == nil {
		return &Missing{s.Target}
	}
	y, err := at()
	if err != nil {
		return err
	}
	if s.Do == "scroll" {
		return k.glide(y, spot.Scroll, k.x, k.y)
	}
	if k.x < 0 { // the pointer comes in from the side
		k.x, k.y = float64(k.cssW)*0.92, float64(k.cssH)*0.8
	}
	if err := k.glide(y, spot.Scroll, spot.X, spot.Y-(spot.Scroll-y)); err != nil {
		return err
	}
	if s.Do == "point" {
		k.spot(false)
		return k.hold(0.5)
	}
	if err := k.click(); err != nil {
		return err
	}
	if s.Do != "type" {
		return nil
	}
	for _, r := range s.Text {
		if err := k.c.Call("Input.insertText", map[string]any{"text": string(r)}, nil); err != nil {
			return err
		}
		for range 2 {
			if err := k.frame(); err != nil {
				return err
			}
		}
	}
	if n := len(k.spots); n > 0 {
		k.spots[n-1].Until = cents(float64(k.frames) / fps)
	}
	return k.hold(0.3)
}

// reach keeps a scroll position on the page.
func (k *camera) reach(y float64) float64 {
	v, err := k.c.Eval("Math.max(0, document.documentElement.scrollHeight - innerHeight)")
	top := y
	if err == nil {
		_ = json.Unmarshal(v, &top)
	}
	return min(max(0, y), top)
}

// mark scrolls to words of the page and draws a marker over them.
func (k *camera) mark(words string) error {
	name, _ := json.Marshal(words)
	var at *struct{ Scroll, Now, Seconds float64 }
	find := func(draw bool) error {
		v, err := k.c.Eval(fmt.Sprintf("__film.mark(%s,%t)", name, draw))
		if err != nil {
			return err
		}
		if err := json.Unmarshal(v, &at); err != nil {
			return err
		}
		if at == nil {
			return &Missing{words}
		}
		return nil
	}
	if err := find(false); err != nil {
		return err
	}
	if to := k.reach(at.Scroll); math.Abs(to-at.Now) > 1 {
		if err := k.glide(at.Now, to, k.x, k.y); err != nil {
			return err
		}
	}
	if err := find(true); err != nil {
		return err
	}
	return k.hold(at.Seconds)
}

func (k *camera) click() error {
	if err := k.hold(0.15); err != nil {
		return err
	}
	if _, err := k.c.Eval("window.__here = 1"); err != nil {
		return err
	}
	k.spot(true)
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		if err := k.c.Call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": k.x, "y": k.y, "button": "left", "clickCount": 1}, nil); err != nil {
			return err
		}
	}
	const burst = 11 // frames
	for i := range burst {
		if _, err := k.c.Eval(fmt.Sprintf("window.__film && __film.mouse(%f,%f,%f)", k.x, k.y, float64(i+1)/burst)); err != nil {
			return err
		}
		if err := k.frame(); err != nil {
			return err
		}
	}
	return k.arrive()
}

var keys = map[string][3]any{"enter": {"Enter", 13, "\r"}, "escape": {"Escape", 27, ""}, "tab": {"Tab", 9, ""}, "space": {" ", 32, " "},
	"down": {"ArrowDown", 40, ""}, "up": {"ArrowUp", 38, ""}, "left": {"ArrowLeft", 37, ""}, "right": {"ArrowRight", 39, ""}}

func (k *camera) press(name string) error {
	key, ok := keys[name]
	if !ok {
		return fmt.Errorf("the key %q is not known", name)
	}
	if _, err := k.c.Eval("window.__here = 1"); err != nil {
		return err
	}
	for _, kind := range []string{"keyDown", "keyUp"} {
		p := map[string]any{"type": kind, "key": key[0], "code": key[0], "windowsVirtualKeyCode": key[1]}
		if key[0] == " " {
			p["code"] = "Space"
		}
		if kind == "keyDown" && key[2] != "" {
			p["text"] = key[2]
		}
		if err := k.c.Call("Input.dispatchKeyEvent", p, nil); err != nil {
			return err
		}
	}
	if err := k.hold(0.3); err != nil {
		return err
	}
	return k.arrive()
}

// arrive waits when a click opens another page. The wait is not in the clip:
// nobody wants to watch a page load. On the same page the clip just goes on.
func (k *camera) arrive() error {
	const here = `(document.readyState === "complete" ? 1 : 0) + (window.__here ? 2 : 0) + (window.__leaving ? 4 : 0)`
	if v, err := k.c.Eval(here); err == nil && string(v) == "3" {
		return nil
	}
	quiet := 0
	for t := time.Now(); time.Since(t) < 15*time.Second && quiet < 8; time.Sleep(100 * time.Millisecond) {
		if err := k.ctx.Err(); err != nil {
			return err
		}
		if v, err := k.c.Eval(here); err == nil && string(v) == "1" {
			quiet++
		} else { // between two pages
			quiet = 0
		}
	}
	if v, err := k.c.Eval("location.href"); err == nil && !k.w.Local {
		var to string
		if json.Unmarshal(v, &to) != nil || assets.PublicPage(k.ctx, to) != nil {
			return fmt.Errorf("the click leads to %q, which is not on the public internet", to)
		}
	}
	if err := k.prepare(); err != nil {
		return errors.New("the page that opened could not be filmed")
	}
	return nil
}

// OnThisComputer reports whether an address is on this computer.
func OnThisComputer(url string) bool {
	host := strings.TrimPrefix(strings.TrimPrefix(url, "http://"), "https://")
	for _, h := range []string{"localhost", "127.0.0.1", "[::1]"} {
		if rest, ok := strings.CutPrefix(host, h); ok && (rest == "" || strings.ContainsAny(rest[:1], ":/?#")) {
			return true
		}
	}
	return false
}
