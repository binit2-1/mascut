// Mascut's renderer: draws a render document (doc.json) at any time t. The
// desktop app uses it for the live preview, and `mascut render` loads it in
// headless Chrome and grabs one frame per seek. Time is the only input, so a
// frame looks the same however you got to it.
//
// A beat (one narrated sentence) holds one or more shots (cuts) and a layer
// of overlays that stays over all of its shots.

import { backdropHTML, backgroundOf, darkText, isLight, stretches } from "./background";
import { Clip, ClipPool } from "./clips";
import { cssFor } from "./css";
import { esc } from "./highlight";
import { layoutFor } from "./layout";
import { figuresIn, overlaysScene } from "./overlays";
import { type Ctx, shotScene, type Timeline } from "./scenes";
import { hushAt, SoundPlayer } from "./sounds";
import type { Doc, MountOptions, Player } from "./types";

export { type Character, figureSVG, type Mouth, poseFigure } from "./character";
export type { Doc, MountOptions, Player } from "./types";

declare const gsap: { timeline(o: object): Timeline };

let mounts = 0;

interface VideoRef {
  el: HTMLVideoElement;
  t0: number; // absolute time the element's clock starts
  from: number; // seconds into the file at t0 (trim start)
  loop: boolean;
  unmuted: boolean;
  want: number | null; // preview: where to go when the running seek ends
}

type Layer = "back" | "shot" | "ovl";

// What a scene needs to be built. Every scene has a spec; only the ones near
// the playhead have a view (elements, animation, media).
interface Spec {
  key: string; // changes whenever the scene would look different
  layer: Layer;
  start: number;
  end: number;
  build: () => View;
  view?: View;
}

interface View {
  el: HTMLElement;
  start: number;
  end: number;
  tl: Timeline;
  tick?: (t: number) => void;
  videos: VideoRef[];
  clips: Clip[]; // preview: frame strips that turn into video at rest
}

interface CapLine {
  start: number;
  end: number;
  words: Doc["captions"] extends infer C ? (C extends { lines: { words: infer W }[] } ? W : never) : never;
}

// A long video has hundreds of clips, and every <video> costs a decoder,
// threads and file handles. So scenes are built when the playhead gets near
// and dropped when it leaves. AHEAD and BEHIND are how many scenes per layer
// stay ready around the current one.
const AHEAD = 3;
const BEHIND = 2;
// Scenes without a <video> of their own are cheap to keep, so going back over
// a section does not rebuild it.
const KEEP = 40;

export function mount(host: HTMLElement, first: Doc, opts: MountOptions): Player {
  let doc = first;
  const scope = `m${++mounts}`;
  const L = layoutFor(doc.width, doc.height);
  const url = (u: string) => (/^(https?:|data:|blob:|\/)/.test(u) ? u : (opts.base ?? "") + u);
  const exporting = opts.mode === "export";

  const style = document.createElement("style");
  style.textContent = cssFor(scope, doc, L);
  const root = document.createElement("div");
  root.dataset.mr = scope;
  // Shots sit under overlays, whatever order they are built in.
  const layers = {
    back: document.createElement("div"),
    shot: document.createElement("div"),
    ovl: document.createElement("div"),
  };
  root.append(layers.back, layers.shot, layers.ovl);
  host.append(style, root);

  // Fonts: register the bundled or project font files under their family name.
  const faces: FontFace[] = [];
  const seen = new Set<string>();
  for (const f of Object.values(doc.fonts)) {
    if (!f.url || seen.has(f.family)) continue;
    seen.add(f.family);
    const face = new FontFace(f.family, `url("${url(f.url)}")`, { weight: "100 900", display: "block" });
    document.fonts.add(face);
    faces.push(face);
    if (!exporting) void face.load().catch(() => opts.onError?.(`Could not load ${f.family}.`));
  }
  // Hindi letters: every family borrows them from one face, so any style works.
  // The poster faces are heavy at their normal weight, so they borrow a heavy cut.
  const hindi = doc.fonts.devanagari;
  const heavy = doc.fonts.devanagariHeavy;
  if (hindi?.url && heavy?.url) {
    const posters = ["condensed", "comic", "comic2", "chunky"].map((role) => doc.fonts[role]?.family);
    for (const family of [...seen, ...Object.values(doc.fonts).map((f) => f.family)].filter(
      (f, i, all) => f !== hindi.family && f !== heavy.family && all.indexOf(f) === i,
    )) {
      const face = new FontFace(family, `url("${url(posters.includes(family) ? heavy.url : hindi.url)}")`, {
        weight: "100 900",
        display: "block",
        unicodeRange: "U+0900-097F, U+1CD0-1CF9, U+200C-200D, U+20B9, U+25CC, U+A8E0-A8FF",
      });
      document.fonts.add(face);
      faces.push(face);
    }
  }

  const pool = new ClipPool();

  const applyFont = (el: HTMLElement, id: string | undefined, selectors?: string) => {
    if (!id || !Object.hasOwn(doc.fonts, id)) return;
    const family = JSON.stringify(doc.fonts[id].family);
    if (selectors) {
      for (const child of el.querySelectorAll<HTMLElement>(selectors)) child.style.fontFamily = family;
    } else {
      el.style.fontFamily = family;
    }
  };

  const build = (
    layer: Layer,
    html: string,
    start: number,
    end: number,
    fill: (v: View) => void,
    t0: number,
  ) => {
    const el = document.createElement("div");
    el.className = layer;
    el.style.visibility = "hidden";
    el.innerHTML = html;
    layers[layer].append(el);
    const tl = gsap.timeline({ paused: true });
    const view: View = { el, start, end, tl, videos: [], clips: [] };
    fill(view);
    if (!exporting) for (const img of el.querySelectorAll("img")) img.decoding = "async";
    for (const c of el.querySelectorAll<HTMLCanvasElement>("canvas[data-clip]")) {
      const m = doc.media[c.dataset.clip ?? ""];
      if (m?.strip) {
        const loop = m.loop || layer === "back";
        view.clips.push(new Clip(pool, c, url(m.url), url(m.strip.url), { ...m, loop }, t0));
      }
    }
    for (const v of el.querySelectorAll<HTMLVideoElement>("video")) {
      const ref: VideoRef = {
        el: v,
        t0,
        from: Number(v.dataset.from ?? 0),
        loop: "loop" in v.dataset || v.loop || layer === "back",
        unmuted: false,
        want: null,
      };
      v.loop = ref.loop;
      if (!exporting) {
        v.preload = "auto";
        v.addEventListener("error", () => {
          if (v.getAttribute("src"))
            opts.onError?.("A preview clip could not play. Check the media file and codec.");
        });
        // One seek at a time: when it lands, go straight to the newest place.
        const next = () => {
          const want = ref.want;
          ref.want = null;
          if (want !== null && Math.abs(v.currentTime - want) > 0.02) chase(ref, want);
        };
        v.addEventListener("seeked", next);
        v.addEventListener("loadedmetadata", next);
      }
      view.videos.push(ref);
    }
    return view;
  };

  function chase(r: VideoRef, want: number) {
    if (r.el.seeking || r.el.readyState === 0) {
      r.want = want;
    } else {
      r.want = null;
      if (Math.abs(r.el.currentTime - want) > 0.01) r.el.currentTime = want;
    }
  }

  function specsOf(d: Doc): { backs: Spec[]; shots: Spec[]; overlays: Spec[] } {
    const backs = stretches(d).map(({ start, end, background: b }): Spec => {
      const ctx: Ctx = { doc: d, L, url, dur: end - start, seed: 0 };
      return {
        key: JSON.stringify([start, end, b, b.asset ? d.media[b.asset] : null]),
        layer: "back",
        start,
        end,
        build: () => build("back", backdropHTML(ctx, b, start), start, end, () => {}, start),
      };
    });
    const shots: Spec[] = [];
    const overlays: Spec[] = [];
    let seed = 1;
    const files = (ids: (string | undefined)[]) => ids.map((id) => (id ? d.media[id] : null));
    for (const b of d.beats) {
      const list = [{ at: 0, visual: b.visual }, ...(b.shots ?? [])];
      list.forEach((sh, i) => {
        const start = b.start + sh.at;
        const end = i + 1 < list.length ? b.start + list[i + 1].at : b.end;
        const ctx: Ctx = { doc: d, L, url, dur: end - start, start, seed: seed++ };
        const v = sh.visual;
        const avatars = (v.cards ?? []).map((c) => c.avatar);
        const light = isLight(d, backgroundOf(d, v));
        shots.push({
          key: JSON.stringify([
            b.id,
            i,
            start,
            end,
            ctx.seed,
            v,
            light,
            files([v.asset, v.bg, v.vs, ...avatars]),
          ]),
          layer: "shot",
          start,
          end,
          build: () => {
            const scene = shotScene(ctx, v);
            const view = build(
              "shot",
              scene.html,
              start,
              end,
              (w) => {
                w.el.dataset.beat = b.id;
                if (light) w.el.classList.add("onlight");
                w.el.dataset.ref = `${b.id}:shot:${i}`;
                applyFont(
                  w.el,
                  v.typeface,
                  ".title, .subtitle, .kinetic, .kw, .label, pre, .lang, .cnum, .clabel, .logoname",
                );
                scene.animate(
                  (sel) => w.el.querySelector(sel),
                  w.tl,
                  (sel) => [...w.el.querySelectorAll(sel)],
                );
              },
              start,
            );
            const main = view.videos.find((r) => r.el.classList.contains("fg"));
            if (main) main.unmuted = v.muted === false;
            const clip = view.clips.find((c) => c.canvas.classList.contains("fg"));
            if (clip) clip.unmuted = v.muted === false;
            if (scene.tick) view.tick = (t) => scene.tick?.(view.el, t);
            return view;
          },
        });
      });
      const ovs = (b.overlays ?? []).map((o) => (darkText(d, b, o) ? { ...o, color: "#111111" } : o));
      if (ovs.length === 0) continue;
      const ctx: Ctx = { doc: d, L, url, dur: b.end - b.start, seed: seed++ };
      overlays.push({
        key: JSON.stringify([
          b.id,
          b.start,
          b.end,
          ctx.seed,
          ovs,
          files(ovs.map((o) => o.asset)),
          figuresIn(d, b, ovs),
        ]),
        layer: "ovl",
        start: b.start,
        end: b.end,
        build: () => {
          const scene = overlaysScene(ctx, ovs, b);
          const view = build(
            "ovl",
            scene.html,
            b.start,
            b.end,
            (w) =>
              scene.animate(
                (sel) => w.el.querySelector(sel),
                w.tl,
                (sel) => [...w.el.querySelectorAll(sel)],
              ),
            b.start,
          );
          if (scene.tick) view.tick = (t) => scene.tick?.(view.el, t);
          for (const el of view.el.querySelectorAll<Element>("[data-ov]")) {
            const index = Number(el.getAttribute("data-ov"));
            el.setAttribute("data-ref", `${b.id}:overlay:${index}`);
            if (el instanceof HTMLElement) applyFont(el, ovs[index]?.typeface, "span");
          }
          // Overlay videos (meme stickers) start with their overlay.
          for (const r of view.videos) {
            const i = Number(r.el.closest<HTMLElement>("[data-ov]")?.dataset.ov ?? 0);
            r.t0 = b.start + (ovs[i]?.at ?? 0);
          }
          for (const c of view.clips) {
            const i = Number(c.canvas.closest<HTMLElement>("[data-ov]")?.dataset.ov ?? 0);
            c.t0 = b.start + (ovs[i]?.at ?? 0);
          }
          return view;
        },
      });
    }
    return { backs, shots, overlays };
  }

  let { backs, shots, overlays } = specsOf(doc);
  const live = new Set<Spec>();
  const viewOf = (s: Spec): View => {
    if (!s.view) s.view = s.build();
    // Newest last, so the least recently shown scene is dropped first.
    live.delete(s);
    live.add(s);
    return s.view;
  };
  const drop = (s: Spec) => {
    live.delete(s);
    const v = s.view;
    s.view = undefined;
    if (!v) return;
    v.tl.kill();
    for (const c of v.clips) c.release();
    for (const r of v.videos) {
      // Without this the web view keeps the decoder and its files open.
      r.want = null;
      r.el.pause();
      r.el.removeAttribute("src");
      r.el.load();
    }
    v.el.remove();
  };
  // Keep the scenes around the playhead ready and drop the rest.
  const near = (list: Spec[], t: number): Spec[] => {
    const i = indexAt(list, t);
    return list.slice(Math.max(0, i - BEHIND), i + 1 + AHEAD);
  };
  let tidy = 0;
  const warm = () => {
    tidy = 0;
    const keep = [...near(shots, time), ...near(overlays, time), ...near(backs, time)];
    let spare = live.size - KEEP;
    for (const s of [...live]) {
      if (keep.includes(s) || activeSpecs.includes(s)) continue;
      if (spare-- > 0 || (s.view?.videos.length ?? 0) > 0) drop(s);
    }
    // One new scene per turn, so building never blocks a frame for long.
    const next = keep.find((s) => !s.view);
    if (next) {
      viewOf(next);
      tidy = window.setTimeout(warm, 16);
    } else if (playing) {
      // Have the next clip decoding before its cut comes.
      const i = indexAt(shots, time) + 1;
      for (const c of shots[i]?.view?.clips ?? []) c.prepare();
    }
  };
  const later = (ms: number) => {
    if (exporting) return;
    clearTimeout(tidy);
    tidy = window.setTimeout(warm, ms);
  };

  // Captions: a pure function of time. Only the current line has elements.
  let band: HTMLElement | null = null;
  let capLines: CapLine[] = [];
  let lineEl: HTMLElement | null = null;
  let wordEls: HTMLElement[] = [];
  const setCaptions = () => {
    band?.remove();
    band = lineEl = null;
    wordEls = [];
    activeLine = undefined;
    activeWord = -1;
    capLines = (doc.captions?.lines ?? []) as CapLine[];
    if (!doc.captions) return;
    band = document.createElement("div");
    band.className = "band";
    root.append(band);
  };
  const showLine = (ln: CapLine | undefined) => {
    lineEl?.remove();
    lineEl = null;
    wordEls = [];
    if (!ln || !band || !doc.captions) return;
    lineEl = document.createElement("div");
    lineEl.className = "line";
    applyFont(lineEl, doc.captions.style.typeface);
    lineEl.style.visibility = "visible";
    lineEl.innerHTML = ln.words.map((w) => `<span class="w">${esc(w.text)}</span>`).join(" ");
    band.append(lineEl);
    wordEls = [...lineEl.querySelectorAll<HTMLElement>(".w")];
  };

  let narration: HTMLAudioElement | null = null;
  if (!exporting && doc.narration) {
    narration = new Audio(url(doc.narration));
    narration.preload = "auto";
    narration.volume = doc.narrationGain ?? 1;
    narration.addEventListener("error", () =>
      opts.onError?.("Narration could not play. Try importing the recording again."),
    );
  }
  const music = !exporting && doc.music ? new Audio(url(doc.music)) : null;
  if (music) {
    music.loop = true;
    music.volume = doc.musicGain ?? 0.141254;
    music.addEventListener("error", () => opts.onError?.("The background music could not play."));
  }
  const effects = exporting ? null : new SoundPlayer(doc.sounds ?? [], url);
  const seekMusic = (t: number) => {
    if (music && Number.isFinite(music.duration) && music.duration > 0) {
      music.currentTime = t % music.duration;
    }
  };
  music?.addEventListener("loadedmetadata", () => seekMusic(time));
  let time = 0;
  let playing = false;
  let raf = 0;
  let clock0 = 0; // performance.now() at t=0 when there is no narration
  let voiceAt = 0; // the voice's last known place
  let holdUntil = 0; // the picture waits this long for the voice to start
  let audioTimer = 0;
  let restTimer = 0;
  // The playhead stopped: show the real clip instead of its strip.
  const rest = () => {
    delete root.dataset.moving;
    if (!playing) for (const s of activeSpecs) for (const c of s.view?.clips ?? []) c.settle(time);
  };

  let activeSpecs: Spec[] = [];
  let activeLine: CapLine | undefined;
  let activeWord = -1;
  setCaptions();

  // The last entry that starts at or before t.
  function indexAt(entries: { start: number }[], t: number) {
    let lo = 0;
    let hi = entries.length;
    while (lo < hi) {
      const mid = (lo + hi) >>> 1;
      if (entries[mid].start <= t) lo = mid + 1;
      else hi = mid;
    }
    return lo - 1;
  }
  function at<T extends { start: number; end: number }>(entries: T[], t: number, includeEnd = false) {
    const entry = entries[indexAt(entries, t)];
    const last = doc.duration;
    return entry && (t < entry.end || (includeEnd && entry.end === last && t === last)) ? entry : undefined;
  }

  function draw(t: number): Promise<void>[] {
    time = t;
    const waits: Promise<void>[] = [];
    const next = [at(backs, t, true), at(shots, t, true), at(overlays, t, true)].filter(
      (v) => v !== undefined,
    );
    const moved = next.length !== activeSpecs.length || next.some((s) => !activeSpecs.includes(s));
    for (const s of activeSpecs) {
      if (next.includes(s) || !s.view) continue;
      s.view.el.style.visibility = "hidden";
      for (const c of s.view.clips) c.release();
      for (const r of s.view.videos) {
        r.want = null;
        if (!r.el.paused) r.el.pause();
      }
    }
    for (const s of next) {
      const fresh = !s.view;
      const v = viewOf(s);
      if (fresh && exporting) {
        waits.push(...v.videos.map((r) => loaded(r.el)));
        waits.push(...[...v.el.querySelectorAll("img")].map((im) => im.decode().catch(() => {})));
      }
      if (fresh || !activeSpecs.includes(s)) v.el.style.visibility = "visible";
      // A hair past t: GSAP draws nothing at exactly 0, and rounding must not
      // hide what starts right at the playhead.
      v.tl.seek(t - v.start + 1e-4, false);
      v.tick?.(t);
      for (const c of v.clips) {
        if (playing) c.play(t);
        else c.scrub(t);
      }
      for (const r of v.videos) {
        if (t < r.t0) {
          if (!r.el.paused) r.el.pause();
          continue;
        }
        let want = r.from + (t - r.t0);
        if (r.loop && r.el.duration > 0) want %= r.el.duration;
        if (exporting) {
          waits.push(
            loaded(r.el).then(() => {
              const d = r.el.duration;
              return seekVideo(r.el, r.loop && d > 0 ? (r.from + (t - r.t0)) % d : want);
            }),
          );
        } else if (playing) {
          r.el.muted = !r.unmuted;
          r.el.volume = 0.6;
          if (r.el.paused) {
            chase(r, want);
            void r.el.play().catch(() => {});
          } else if (!r.el.seeking && Math.abs(r.el.currentTime - want) > 0.2) {
            chase(r, want);
          }
        } else {
          if (!r.el.paused) r.el.pause();
          chase(r, want);
        }
      }
    }
    activeSpecs = next;
    if (moved) {
      if (exporting) {
        for (const s of [...live]) if (!next.includes(s)) drop(s);
      } else later(playing ? 60 : 120);
    }
    if (doc.captions) {
      const line = at(capLines, t);
      const word = line?.words.findIndex((w) => t >= w.start && t < w.end) ?? -1;
      const st = doc.captions.style;
      if (line !== activeLine || word !== activeWord) {
        if (line !== activeLine) showLine(line);
        else if (wordEls[activeWord]) {
          wordEls[activeWord].style.color = st.fill;
          wordEls[activeWord].style.transform = "none";
        }
        const current = wordEls[word];
        if (current) {
          current.style.color = st.active;
          current.style.transform = `scale(${st.activeScale})`;
        }
        activeLine = line;
        activeWord = word;
      }
    }
    player.onTime?.(t);
    return waits;
  }

  function tick() {
    if (!playing) return;
    // The picture follows the voice. The wall clock only fills in between the
    // voice's reports, and carries on alone wherever audio cannot play. Moving
    // the voice to the picture instead made it late: every jump costs time.
    const now = performance.now();
    if (narration && !narration.seeking && narration.currentTime !== voiceAt) {
      voiceAt = narration.currentTime;
      const off = voiceAt - (now - clock0) / 1000;
      clock0 -= off * 1000 * (holdUntil || Math.abs(off) > 0.12 ? 1 : 0.15);
      holdUntil = 0;
    } else if (holdUntil) {
      clock0 = now - time * 1000;
      if (now > holdUntil) holdUntil = 0;
    }
    let t = Math.max(0, (now - clock0) / 1000);
    if (t >= doc.duration) {
      t = doc.duration;
      draw(t);
      pause();
      return;
    }
    draw(t);
    effects?.play(t);
    if (music) music.volume = (doc.musicGain ?? 0.141254) * hushAt(doc.sounds ?? [], t);
    raf = requestAnimationFrame(tick);
  }

  function startVoice(t: number) {
    if (!narration) return;
    narration.currentTime = t;
    voiceAt = narration.currentTime;
    holdUntil = performance.now() + 600;
  }

  function pause() {
    playing = false;
    cancelAnimationFrame(raf);
    clearTimeout(restTimer);
    restTimer = window.setTimeout(rest, 60);
    narration?.pause();
    music?.pause();
    effects?.stop();
    player.onPlaying?.(false);
    for (const s of live) for (const c of s.view?.clips ?? []) c.video?.pause();
    for (const s of live) for (const r of s.view?.videos ?? []) r.el.pause();
    draw(time);
  }

  const player: Player = {
    get duration() {
      return doc.duration;
    },
    get time() {
      return time;
    },
    get playing() {
      return playing;
    },
    async ready() {
      await Promise.all(faces.map((f) => f.load().catch(() => {})));
      await document.fonts.ready;
      await Promise.all(draw(time));
    },
    update(next: Doc) {
      // Anything the stylesheet, fonts or sound depend on needs a new player.
      const base = (d: Doc) =>
        JSON.stringify([
          d.width,
          d.height,
          d.colors,
          d.fonts,
          d.captions?.style,
          d.narration,
          d.music,
          !!d.captions,
        ]);
      if (exporting || base(doc) !== base(next)) return false;
      if (JSON.stringify(doc.sounds) !== JSON.stringify(next.sounds)) effects?.set(next.sounds ?? []);
      const lines = JSON.stringify(doc.captions?.lines) !== JSON.stringify(next.captions?.lines);
      doc = next;
      const fresh = specsOf(doc);
      const byKey = new Map(
        [...fresh.backs, ...fresh.shots, ...fresh.overlays].map((s) => [s.layer + s.key, s]),
      );
      const wasActive = activeSpecs;
      activeSpecs = [];
      for (const s of [...live]) {
        const same = byKey.get(s.layer + s.key);
        if (same && s.view) {
          same.view = s.view;
          live.delete(s);
          live.add(same);
          if (wasActive.includes(s)) activeSpecs.push(same);
        } else drop(s);
      }
      ({ backs, shots, overlays } = fresh);
      if (lines) setCaptions();
      if (narration) narration.volume = doc.narrationGain ?? 1;
      if (music) music.volume = doc.musicGain ?? 0.141254;
      draw(Math.min(time, doc.duration));
      later(60);
      clearTimeout(restTimer);
      restTimer = window.setTimeout(rest, 60);
      return true;
    },
    async seek(t: number) {
      t = Math.max(0, Math.min(t, doc.duration));
      clock0 = performance.now() - t * 1000;
      // Sound follows once the playhead rests; seeking it on every step is
      // what made scrubbing slow. play() puts it in the right place anyway.
      if (!exporting) {
        if (!exporting) root.dataset.moving = "";
        clearTimeout(restTimer);
        restTimer = window.setTimeout(rest, 140);
        effects?.stop();
        if (playing) startVoice(t);
        clearTimeout(audioTimer);
        audioTimer = window.setTimeout(() => {
          if (playing) return;
          if (narration && Math.abs(narration.currentTime - time) > 0.1) narration.currentTime = time;
          seekMusic(time);
        }, 150);
      }
      const waits = draw(t);
      if (exporting) {
        await Promise.all(waits);
        await nextPaint();
      }
    },
    play() {
      if (playing) return;
      if (time >= doc.duration) time = 0;
      playing = true;
      clock0 = performance.now() - time * 1000;
      seekMusic(time);
      void music?.play().catch(() => {});
      if (narration) {
        startVoice(time);
        void narration.play().catch(() => {});
      }
      player.onPlaying?.(true);
      raf = requestAnimationFrame(tick);
    },
    pause,
    hit(x: number, y: number) {
      for (const el of document.elementsFromPoint(x, y)) {
        if (!root.contains(el)) continue;
        const ref = el.closest<HTMLElement>("[data-ref]");
        if (ref && root.contains(ref)) return ref.dataset.ref ?? null;
      }
      return null;
    },
    box(ref: string) {
      // Browsers disagree on whether client rects inside a zoomed element are
      // zoomed, so measure against the host, whose real size is known.
      const from = root.getBoundingClientRect();
      const to = (host.parentElement ?? host).getBoundingClientRect();
      const k = exporting || !from.width ? 1 : to.width / from.width;
      const rect = (els: Element[]) => {
        const rs = els.map((e) => e.getBoundingClientRect()).filter((r) => r.width > 0 || r.height > 0);
        if (rs.length === 0) return null;
        const l = Math.min(...rs.map((r) => r.left));
        const t = Math.min(...rs.map((r) => r.top));
        const w = Math.max(...rs.map((r) => r.right)) - l;
        const h = Math.max(...rs.map((r) => r.bottom)) - t;
        return new DOMRect(to.left + (l - from.left) * k, to.top + (t - from.top) * k, w * k, h * k);
      };
      for (const el of root.querySelectorAll<HTMLElement>(`[data-ref="${ref}"]`)) {
        if (getComputedStyle(el).visibility === "hidden") continue;
        // An arrow's svg covers the frame: box its drawn paths instead.
        if (el.tagName.toLowerCase() === "svg") return rect([...el.querySelectorAll("path")]);
        // A text shot is as big as its text, not the whole frame.
        const stage = el.querySelector(":scope .place > .stage");
        if (stage) return rect([...stage.children]);
        return rect([el.querySelector(":scope > .ovk") ?? el]);
      }
      return null;
    },
    element(ref: string) {
      return root.querySelector<HTMLElement>(`[data-ref="${ref}"]`);
    },
    destroy() {
      playing = false;
      cancelAnimationFrame(raf);
      clearTimeout(tidy);
      clearTimeout(audioTimer);
      clearTimeout(restTimer);
      for (const a of [narration, music]) {
        a?.pause();
        a?.removeAttribute("src");
        a?.load();
      }
      effects?.close();
      for (const s of [...live]) drop(s);
      pool.close();
      for (const f of faces) document.fonts.delete(f);
      root.remove();
      style.remove();
    },
  };
  draw(0);
  return player;
}

function loaded(v: HTMLVideoElement): Promise<void> {
  if (v.readyState >= 2 || v.error) return Promise.resolve();
  return new Promise((res) => {
    const done = () => {
      clearTimeout(timer);
      v.removeEventListener("loadeddata", done);
      v.removeEventListener("error", done);
      res();
    };
    const timer = setTimeout(done, 5000);
    v.addEventListener("loadeddata", done, { once: true });
    v.addEventListener("error", done, { once: true });
  });
}

function seekVideo(v: HTMLVideoElement, t: number): Promise<void> {
  const target = Math.min(Math.max(t, 0), Number.isFinite(v.duration) ? Math.max(v.duration - 0.001, 0) : t);
  if (Math.abs(v.currentTime - target) < 0.0005 && v.readyState >= 2) return Promise.resolve();
  return new Promise((res) => {
    const timer = setTimeout(res, 3000);
    v.addEventListener(
      "seeked",
      () => {
        clearTimeout(timer);
        res();
      },
      { once: true },
    );
    v.currentTime = target;
  });
}

function nextPaint(): Promise<void> {
  return new Promise((res) => requestAnimationFrame(() => requestAnimationFrame(() => res())));
}
