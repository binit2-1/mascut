// Mascut's renderer: draws a render document (doc.json) at any time t. The
// desktop app uses it for the live preview, and `mascut render` loads it in
// headless Chrome and grabs one frame per seek. Time is the only input, so a
// frame looks the same however you got to it.

import { cssFor } from "./css";
import { esc } from "./highlight";
import { layoutFor } from "./layout";
import { sceneFor, type Timeline } from "./scenes";
import type { Doc, MountOptions, Player } from "./types";

export type { Doc, MountOptions, Player } from "./types";

declare const gsap: { timeline(o: object): Timeline };

let mounts = 0;

interface BeatView {
  el: HTMLElement;
  start: number;
  end: number;
  tl: Timeline;
  video: HTMLVideoElement | null;
  from: number; // clip trim start
  unmuted: boolean;
  loop: boolean; // converted GIF: wrap time around its length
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

  // Beats.
  const beats: BeatView[] = doc.beats.map((b) => {
    const el = document.createElement("div");
    el.className = "beat";
    el.dataset.beat = b.id;
    const scene = sceneFor(doc, L, b, url);
    el.innerHTML = scene.html;
    root.append(el);
    const tl = gsap.timeline({ paused: true });
    scene.animate((sel) => el.querySelector(sel), tl);
    const video = el.querySelector("video");
    if (video && b.visual.asset && doc.media[b.visual.asset]?.loop) video.loop = true;
    return {
      el,
      start: b.start,
      end: b.end,
      tl,
      video,
      from: b.visual.trim?.[0] ?? 0,
      unmuted: b.visual.muted === false,
      loop: !!(b.visual.asset && doc.media[b.visual.asset]?.loop),
    };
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

  let time = 0;
  let playing = false;
  let raf = 0;
  let clock0 = 0; // performance.now() at t=0 when there is no narration

  const isActive = (b: BeatView, t: number, i: number) =>
    t >= b.start && (t < b.end || (i === beats.length - 1 && t <= b.end));

  // draw updates the DOM for time t and returns the videos that must seek.
  function draw(t: number): Promise<void>[] {
    time = t;
    const waits: Promise<void>[] = [];
    beats.forEach((b, i) => {
      const on = isActive(b, t, i);
      b.el.style.visibility = on ? "visible" : "hidden";
      if (on) b.tl.seek(t - b.start, false);
      if (!b.video) return;
      let want = b.from + (t - b.start);
      if (b.loop && b.video.duration > 0) want %= b.video.duration;
      if (!on) {
        if (!b.video.paused) b.video.pause();
        return;
      }
      if (exporting) {
        waits.push(seekVideo(b.video, want));
      } else if (playing) {
        b.video.muted = !b.unmuted;
        b.video.volume = 0.6;
        if (b.video.paused) {
          b.video.currentTime = want;
          void b.video.play().catch(() => {});
        } else if (Math.abs(b.video.currentTime - want) > 0.2) {
          b.video.currentTime = want;
        }
      } else {
        if (!b.video.paused) b.video.pause();
        if (Math.abs(b.video.currentTime - want) > 0.01) b.video.currentTime = want;
      }
    });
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
    let t = narration ? narration.currentTime : (performance.now() - clock0) / 1000;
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
    for (const b of beats) b.video?.pause();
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
      const vids = beats.filter((b) => b.video).map((b) => loaded(b.video as HTMLVideoElement));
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
    destroy() {
      playing = false;
      cancelAnimationFrame(raf);
      narration?.pause();
      for (const b of beats) {
        b.tl.kill();
        b.video?.pause();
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
