// Mascut's renderer: draws a render document (doc.json) at any time t. The
// desktop app uses it for the live preview, and `mascut render` loads it in
// headless Chrome and grabs one frame per seek. Time is the only input, so a
// frame looks the same however you got to it.
//
// A beat (one narrated sentence) holds one or more shots (cuts) and a layer
// of overlays that stays over all of its shots.

import { cssFor } from "./css";
import { esc } from "./highlight";
import { layoutFor } from "./layout";
import { overlaysScene } from "./overlays";
import { type Ctx, shotScene, type Timeline } from "./scenes";
import type { Doc, MountOptions, Player } from "./types";

export type { Doc, MountOptions, Player } from "./types";

declare const gsap: { timeline(o: object): Timeline };

let mounts = 0;

interface VideoRef {
  el: HTMLVideoElement;
  t0: number; // absolute time the element's clock starts
  from: number; // seconds into the file at t0 (trim start)
  loop: boolean;
  unmuted: boolean;
}

interface View {
  el: HTMLElement;
  start: number;
  end: number;
  tl: Timeline;
  videos: VideoRef[];
}

export function mount(host: HTMLElement, doc: Doc, opts: MountOptions): Player {
  const scope = `m${++mounts}`;
  const L = layoutFor(doc.width, doc.height);
  const url = (u: string) => (/^(https?:|data:|blob:|\/)/.test(u) ? u : (opts.base ?? "") + u);
  const exporting = opts.mode === "export";

  const style = document.createElement("style");
  style.textContent = cssFor(scope, doc, L);
  const root = document.createElement("div");
  root.dataset.mr = scope;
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
  }

  const views: View[] = [];
  const build = (
    cls: string,
    html: string,
    start: number,
    end: number,
    fill: (v: View) => void,
    t0: number,
  ) => {
    const el = document.createElement("div");
    el.className = cls;
    el.innerHTML = html;
    root.append(el);
    const tl = gsap.timeline({ paused: true });
    const view: View = { el, start, end, tl, videos: [] };
    fill(view);
    for (const v of el.querySelectorAll<HTMLVideoElement>("video")) {
      if ("loop" in v.dataset) v.loop = true;
      view.videos.push({ el: v, t0, from: Number(v.dataset.from ?? 0), loop: v.loop, unmuted: false });
    }
    views.push(view);
    return view;
  };

  let seed = 1;
  doc.beats.forEach((b) => {
    const shots = [{ at: 0, visual: b.visual }, ...(b.shots ?? [])];
    shots.forEach((sh, i) => {
      const start = b.start + sh.at;
      const end = i + 1 < shots.length ? b.start + shots[i + 1].at : b.end;
      const ctx: Ctx = { doc, L, url, dur: end - start, seed: seed++ };
      const scene = shotScene(ctx, sh.visual);
      const view = build(
        "shot",
        scene.html,
        start,
        end,
        (v) => {
          v.el.dataset.beat = b.id;
          v.el.dataset.ref = `${b.id}:shot:${i}`;
          scene.animate(
            (sel) => v.el.querySelector(sel),
            v.tl,
            (sel) => [...v.el.querySelectorAll(sel)],
          );
        },
        start,
      );
      const main = view.videos.find((r) => r.el.classList.contains("fg"));
      if (main) main.unmuted = sh.visual.muted === false;
    });
    const ovs = b.overlays ?? [];
    if (ovs.length > 0) {
      const ctx: Ctx = { doc, L, url, dur: b.end - b.start, seed: seed++ };
      const scene = overlaysScene(ctx, ovs, b.end - b.start);
      const view = build(
        "ovl",
        scene.html,
        b.start,
        b.end,
        (v) =>
          scene.animate(
            (sel) => v.el.querySelector(sel),
            v.tl,
            (sel) => [...v.el.querySelectorAll(sel)],
          ),
        b.start,
      );
      for (const el of view.el.querySelectorAll<Element>("[data-ov]")) {
        el.setAttribute("data-ref", `${b.id}:overlay:${el.getAttribute("data-ov")}`);
      }
      // Overlay videos (meme stickers) start with their overlay.
      for (const r of view.videos) {
        const i = Number(r.el.closest<HTMLElement>("[data-ov]")?.dataset.ov ?? 0);
        r.t0 = b.start + (ovs[i]?.at ?? 0);
      }
    }
  });

  // Captions: a pure function of time, no timeline needed.
  const capLines: { el: HTMLElement; start: number; end: number; words: HTMLElement[]; times: number[][] }[] =
    [];
  if (doc.captions) {
    const band = document.createElement("div");
    band.className = "band";
    for (const ln of doc.captions.lines) {
      const el = document.createElement("div");
      el.className = "line";
      el.innerHTML = ln.words.map((w) => `<span class="w">${esc(w.text)}</span>`).join(" ");
      band.append(el);
      capLines.push({
        el,
        start: ln.start,
        end: ln.end,
        words: [...el.querySelectorAll<HTMLElement>(".w")],
        times: ln.words.map((w) => [w.start, w.end]),
      });
    }
    root.append(band);
  }

  let narration: HTMLAudioElement | null = null;
  if (!exporting && doc.narration) {
    narration = new Audio(url(doc.narration));
    narration.preload = "auto";
  }
  // Sound effects play in the preview only; the exporter mixes them itself.
  const sfx = exporting
    ? []
    : (doc.sfx ?? []).map((c) => {
        const a = new Audio(url(c.url));
        a.preload = "auto";
        a.volume = 0.45;
        return { at: c.at, a };
      });

  let time = 0;
  let playing = false;
  let raf = 0;
  let clock0 = 0; // performance.now() at t=0 when there is no narration
  const last = doc.duration;

  const isActive = (v: View, t: number) => t >= v.start && (t < v.end || (v.end >= last && t <= v.end));

  // draw updates the DOM for time t and returns the videos that must seek.
  function draw(t: number): Promise<void>[] {
    if (playing) {
      for (const c of sfx) {
        if (c.at > time && c.at <= t) {
          c.a.currentTime = 0;
          void c.a.play().catch(() => {});
        }
      }
    }
    time = t;
    const waits: Promise<void>[] = [];
    for (const v of views) {
      const on = isActive(v, t);
      v.el.style.visibility = on ? "visible" : "hidden";
      if (on) v.tl.seek(t - v.start, false);
      for (const r of v.videos) {
        if (!on || t < r.t0) {
          if (!r.el.paused) r.el.pause();
          continue;
        }
        let want = r.from + (t - r.t0);
        if (r.loop && r.el.duration > 0) want %= r.el.duration;
        if (exporting) {
          waits.push(seekVideo(r.el, want));
        } else if (playing) {
          r.el.muted = !r.unmuted;
          r.el.volume = 0.6;
          if (r.el.paused) {
            r.el.currentTime = want;
            void r.el.play().catch(() => {});
          } else if (Math.abs(r.el.currentTime - want) > 0.2) {
            r.el.currentTime = want;
          }
        } else {
          if (!r.el.paused) r.el.pause();
          if (Math.abs(r.el.currentTime - want) > 0.01) r.el.currentTime = want;
        }
      }
    }
    if (doc.captions) {
      const st = doc.captions.style;
      for (const ln of capLines) {
        const on = t >= ln.start && t < ln.end;
        ln.el.style.visibility = on ? "visible" : "hidden";
        if (!on) continue;
        ln.words.forEach((w, i) => {
          const [s, e] = ln.times[i];
          const active = t >= s && t < e;
          w.style.color = active ? st.active : st.fill;
          w.style.transform = active ? `scale(${st.activeScale})` : "none";
        });
      }
    }
    player.onTime?.(t);
    return waits;
  }

  function tick() {
    if (!playing) return;
    // The wall clock drives the picture; the narration follows it. (Using
    // the audio as the clock froze playback wherever audio cannot play.)
    let t = (performance.now() - clock0) / 1000;
    if (
      narration &&
      !narration.paused &&
      narration.readyState >= 2 &&
      Math.abs(narration.currentTime - t) > 0.15
    ) {
      narration.currentTime = t;
    }
    if (t >= doc.duration) {
      t = doc.duration;
      draw(t);
      pause();
      return;
    }
    draw(t);
    raf = requestAnimationFrame(tick);
  }

  function pause() {
    playing = false;
    cancelAnimationFrame(raf);
    narration?.pause();
    for (const v of views) for (const r of v.videos) r.el.pause();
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
      const imgs = [...root.querySelectorAll("img")].map((im) => im.decode().catch(() => {}));
      const vids = views.flatMap((v) => v.videos.map((r) => loaded(r.el)));
      await Promise.all([...imgs, ...vids]);
    },
    async seek(t: number) {
      t = Math.max(0, Math.min(t, doc.duration));
      if (narration) narration.currentTime = t;
      clock0 = performance.now() - t * 1000;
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
      if (narration) {
        narration.currentTime = time;
        void narration.play().catch(() => {});
      }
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
      for (const el of root.querySelectorAll<HTMLElement>("[data-ref]")) {
        if (el.dataset.ref !== ref) continue;
        if (getComputedStyle(el).visibility === "hidden") continue;
        const inner = el.querySelector<HTMLElement>(":scope > .ovk") ?? el;
        if (el.tagName.toLowerCase() === "svg") {
          // An arrow's svg covers the frame: box its drawn paths instead.
          const paths = [...el.querySelectorAll("path")].map((p) => p.getBoundingClientRect());
          if (paths.length === 0) return null;
          const l = Math.min(...paths.map((r) => r.left));
          const t = Math.min(...paths.map((r) => r.top));
          return new DOMRect(
            l,
            t,
            Math.max(...paths.map((r) => r.right)) - l,
            Math.max(...paths.map((r) => r.bottom)) - t,
          );
        }
        return inner.getBoundingClientRect();
      }
      return null;
    },
    element(ref: string) {
      return root.querySelector<HTMLElement>(`[data-ref="${ref}"]`);
    },
    destroy() {
      playing = false;
      cancelAnimationFrame(raf);
      narration?.pause();
      for (const v of views) {
        v.tl.kill();
        for (const r of v.videos) r.el.pause();
      }
      for (const f of faces) document.fonts.delete(f);
      root.remove();
      style.remove();
    },
  };
  draw(0);
  return player;
}

function loaded(v: HTMLVideoElement): Promise<void> {
  if (v.readyState >= 2) return Promise.resolve();
  return new Promise((res) => {
    const done = () => res();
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
