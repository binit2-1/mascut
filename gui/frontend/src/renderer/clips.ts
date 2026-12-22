// Video in the editor's preview. A clip is drawn from its frame strip (one
// picture holding small frames) while the playhead moves, and swapped for the
// real <video> once it rests or plays. A <video> costs a decoder, threads and
// file handles, so a few are kept and reused rather than opened per scene.

import type { Media } from "./types";

const IDLE_VIDEOS = 3;
const STRIPS = 12;

interface Strip {
  bitmap: ImageBitmap | null;
  ready: Promise<void>;
}

export class ClipPool {
  private idle: HTMLVideoElement[] = [];
  private strips = new Map<string, Strip>();

  // A strip's picture, loading it on first use. The least used go first.
  // It is kept as a bitmap: the web view throws an <img>'s pixels away and
  // would unpack them again in the middle of a drag.
  strip(url: string): Strip {
    let s = this.strips.get(url);
    if (s) this.strips.delete(url);
    else {
      const made: Strip = { bitmap: null, ready: Promise.resolve() };
      made.ready = fetch(url)
        .then((r) => r.blob())
        .then((b) => createImageBitmap(b))
        .then((b) => {
          if (this.strips.get(url) === made) made.bitmap = b;
          else b.close();
        })
        .catch(() => {}); // the clip stays empty until its video shows
      s = made;
    }
    this.strips.set(url, s);
    if (this.strips.size > STRIPS) {
      const oldest = this.strips.keys().next().value;
      if (oldest) this.forget(oldest);
    }
    return s;
  }

  private forget(url: string) {
    this.strips.get(url)?.bitmap?.close();
    this.strips.delete(url);
  }

  take(url: string): HTMLVideoElement {
    const i = this.idle.findIndex((v) => v.dataset.url === url);
    if (i >= 0) return this.idle.splice(i, 1)[0];
    const v = document.createElement("video");
    v.playsInline = true;
    v.muted = true;
    v.preload = "auto";
    v.dataset.url = url;
    v.src = url;
    return v;
  }

  give(v: HTMLVideoElement) {
    v.pause();
    v.remove();
    this.idle.push(v);
    while (this.idle.length > IDLE_VIDEOS) shut(this.idle.shift());
  }

  close() {
    for (const v of this.idle) shut(v);
    this.idle = [];
    for (const url of [...this.strips.keys()]) this.forget(url);
  }
}

// Emptying the source is what makes the web view let go of the decoder.
function shut(v: HTMLVideoElement | undefined) {
  if (!v) return;
  v.pause();
  v.removeAttribute("src");
  v.load();
}

export class Clip {
  video: HTMLVideoElement | null = null;
  unmuted = false;
  private from: number;
  private shown = -1; // the strip frame on the canvas
  private swapped = false;
  private wanted = 0;
  private waiting: Strip | null = null;

  constructor(
    private pool: ClipPool,
    readonly canvas: HTMLCanvasElement,
    private url: string,
    private stripUrl: string,
    private media: Media,
    public t0: number,
  ) {
    this.from = Number(canvas.dataset.from ?? 0);
    pool.strip(stripUrl);
  }

  private at(t: number) {
    const dur = this.media.strip?.dur ?? 0;
    const want = this.from + Math.max(0, t - this.t0);
    return this.media.loop && dur > 0 ? want % dur : Math.min(want, Math.max(0, dur - 0.05));
  }

  private paint(want: number) {
    const st = this.media.strip;
    if (!st) return;
    const n = Math.max(0, Math.min(st.count - 1, Math.floor(want * st.fps)));
    if (n === this.shown) return;
    const strip = this.pool.strip(this.stripUrl);
    if (!strip.bitmap) {
      this.canvas.dataset.wait = "";
      this.wanted = want;
      if (this.waiting !== strip) {
        this.waiting = strip;
        void strip.ready.then(() => {
          if (this.waiting === strip) this.waiting = null;
          if (strip.bitmap && !this.swapped) this.paint(this.wanted);
        });
      }
      return;
    }
    delete this.canvas.dataset.wait;
    this.shown = n;
    const sx = (n % st.cols) * st.w;
    const sy = Math.floor(n / st.cols) * st.h;
    const g = this.canvas.getContext("2d");
    if (this.media.clear) g?.clearRect(0, 0, st.w, st.h);
    g?.drawImage(strip.bitmap, sx, sy, st.w, st.h, 0, 0, st.w, st.h);
  }

  private swap(toVideo: boolean) {
    if (toVideo === this.swapped || !this.video) return;
    this.swapped = toVideo;
    if (toVideo) {
      this.video.className = this.canvas.className;
      this.video.style.cssText = this.canvas.style.cssText;
      this.canvas.replaceWith(this.video);
    } else this.video.replaceWith(this.canvas);
  }

  // The playhead is being dragged: strip only, no decoding.
  scrub(t: number) {
    this.video?.pause();
    this.swap(false);
    this.paint(this.at(t));
  }

  // The playhead rests at t: bring in the real frame when it is ready. A
  // transparent clip stays a strip: web views differ on see-through video.
  settle(t: number) {
    if (this.media.clear) return this.paint(this.at(t));
    const want = this.at(t);
    const v = this.open();
    const ready = () => {
      if (this.video === v && Math.abs(v.currentTime - want) < 0.05 && v.readyState >= 2) this.swap(true);
    };
    if (v.readyState >= 1) {
      if (Math.abs(v.currentTime - want) > 0.01) v.currentTime = want;
      else ready();
    } else v.addEventListener("loadedmetadata", () => (v.currentTime = want), { once: true });
    v.addEventListener("seeked", ready, { once: true });
    v.addEventListener("loadeddata", ready, { once: true });
  }

  play(t: number) {
    if (this.media.clear) return this.paint(this.at(t));
    const v = this.open();
    const want = this.at(t);
    if (t < this.t0) return;
    v.muted = !this.unmuted;
    v.volume = 0.6;
    if (!this.swapped) this.paint(want);
    if (v.readyState < 1 || v.seeking) return;
    if (Math.abs(v.currentTime - want) > 0.25) v.currentTime = want;
    else if (v.readyState >= 2) this.swap(true);
    if (v.paused) void v.play().catch(() => {});
  }

  // Open the clip at its first frame ahead of a cut.
  prepare() {
    if (this.video || this.media.clear) return;
    const v = this.open();
    const start = this.at(this.t0);
    const go = () => {
      if (v.paused && Math.abs(v.currentTime - start) > 0.01) v.currentTime = start;
    };
    if (v.readyState >= 1) go();
    else v.addEventListener("loadedmetadata", go, { once: true });
  }

  private open(): HTMLVideoElement {
    this.video ??= this.pool.take(this.url);
    return this.video;
  }

  release() {
    if (!this.video) return;
    this.swap(false);
    this.pool.give(this.video);
    this.video = null;
  }
}
