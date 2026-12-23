// Overlays sit above whatever shot is showing in a beat: stickers, name
// tags, hand-drawn arrows, pointing hands, meme and cutout images. Positions
// are % of the frame (centre); 0 means the type's default place.

import { figureSVG, type Mouth, poseFigure } from "./character";
import { esc } from "./highlight";
import type { Layout } from "./layout";
import { type Ctx, mediaTag, palette, rng, type Scene, type Timeline } from "./scenes";
import type { Beat, Doc, Overlay } from "./types";

declare const gsap: { set(t: Element, v: object): void };

const vertical = (L: Layout) => L.h > L.w * 1.15;

// Default spots that stay clear of each format's platform UI.
function spot(L: Layout, o: Overlay, i: number): [number, number] {
  if (o.x && o.y) return [o.x, o.y];
  const v = vertical(L);
  const def: Record<string, [number, number]> = {
    text: [50, 50],
    sticker: v ? [50, 17] : [50, 16],
    emoji: v ? [76, 20] : [86, 20],
    label: v ? [30, 17] : [18, 14],
    pointer: [62, 55],
    image: v ? [72, 64] : [80, 68],
  };
  const [x, y] = def[o.type] ?? [50, 50];
  return [o.x || x, o.y || y + (o.type === "sticker" ? (i % 3) * 7 : 0)];
}

// ---- talking figures ----

interface Stand {
  o: Overlay;
  from: number; // seconds of the video
  to: number;
}

function stands(d: Doc): Stand[] {
  return d.beats
    .flatMap((b) =>
      (b.overlays ?? [])
        .filter((o) => o.type === "character")
        .map((o) => {
          const from = b.start + (o.at ?? 0);
          return { o, from, to: o.dur ? Math.min(b.end, from + o.dur) : b.end };
        }),
    )
    .sort((a, b) => a.from - b.from);
}

/** Since when a figure has been there, and since when in this mood. */
function since(d: Doc, asset: string | undefined, mood: string | undefined, from: number) {
  const list = stands(d).filter((s) => s.o.asset === asset);
  let [there, inMood] = [from, from];
  let same = true;
  for (let i = list.length - 1; i >= 0; i--) {
    const s = list[i];
    if (s.from >= there - 1e-3 || Math.abs(s.to - there) > 0.07) continue;
    there = s.from;
    same = same && s.o.mood === mood;
    if (same) inMood = s.from;
  }
  return { there, inMood };
}

// The eyes are at the next thing this long before the pose follows.
const GLANCE = 0.14;

/** What a figure does right after this, when it stays on the screen. */
function follows(d: Doc, o: Overlay, from: number) {
  const list = stands(d).filter((s) => s.o.asset === o.asset);
  const me = list.find((s) => s.o === o || Math.abs(s.from - from) < 1e-3);
  const next = me && list.find((s) => s.from > from + 1e-3 && Math.abs(s.from - me.to) <= 0.07);
  return next && { from: next.from, mood: next.o.mood ?? "explaining", face: next.o.face };
}

/** How far a stressed word lifts the brows at time t: quickly up, slowly back. */
function stress(d: Doc, t: number): number {
  for (const at of d.stress ?? []) {
    const k = t - at;
    if (k >= 0 && k < 0.4) return k < 0.1 ? 1 : k < 0.27 ? 0.6 : 0.3;
  }
  return 0;
}

const mouthAt = (d: Doc, t: number): Mouth => {
  const cues = d.mouth ?? [];
  let [lo, hi] = [0, cues.length];
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (cues[mid].t <= t + 1e-4) lo = mid + 1;
    else hi = mid;
  }
  return cues[lo - 1]?.s ?? 0;
};

/** What the look of a sentence's figures depends on besides its overlays. */
export function figuresIn(d: Doc, b: Beat, overlays: Overlay[]) {
  const own = overlays.filter((o) => o.type === "character");
  if (own.length === 0) return null;
  return [
    own.map((o) => [
      d.characters?.[o.asset ?? ""]?.rev,
      since(d, o.asset, o.mood, b.start + (o.at ?? 0)),
      follows(d, o, b.start + (o.at ?? 0)),
    ]),
    d.stress?.filter((t) => t >= b.start - 1 && t <= b.end),
    (d.mouth ?? []).filter((c) => c.t >= b.start - 1 && c.t <= b.end),
  ];
}

export function overlaysScene(c: Ctx, overlays: Overlay[], beat: Beat): Scene {
  const beatDur = beat.end - beat.start;
  const r = rng(c.seed + 101);
  const parts = overlays.map((o, i) => overlayHTML(c, o, i, r, beat.start));
  const ticks = parts.some((p) => p.tick);
  return {
    html: parts.map((p) => p.html).join(""),
    animate(q, tl, qa) {
      overlays.forEach((o, i) => {
        const el = q(`[data-ov="${i}"]`);
        if (!el) return;
        const at = o.at ?? 0;
        // Centre on (x, y) through GSAP: a CSS translate would be dropped
        // as soon as a tween moves the element.
        if (o.type !== "nametag" && o.type !== "arrow") gsap.set(el, { xPercent: -50, yPercent: -50 });
        tl.set(el, { autoAlpha: 1 }, at);
        parts[i].animate(el, tl, at, qa);
        const end = o.dur ? Math.min(at + o.dur, beatDur) : beatDur;
        idle(c, o, el, tl, at + 0.32, end);
        if (o.exit) leave(c, o.exit, el, tl, end);
        if (o.dur && at + o.dur < beatDur) tl.set(el, { autoAlpha: 0 }, at + o.dur);
      });
    },
    tick: ticks
      ? (root, t) => {
          overlays.forEach((o, i) => {
            const at = t - beat.start - (o.at ?? 0);
            if (!parts[i].tick || at < -0.05 || (o.dur && at > o.dur + 0.05)) return;
            const el = root.querySelector(`[data-ov="${i}"]`);
            if (el) parts[i].tick?.(el, t);
          });
        }
      : undefined,
  };
}

interface Part {
  html: string;
  animate(el: Element, tl: Timeline, at: number, qa: (s: string) => Element[]): void;
  tick?(el: Element, t: number): void;
}

function pop(el: Element, tl: Timeline, at: number, rot: number) {
  tl.fromTo(
    el,
    { scale: 0.6, rotation: rot - 8 },
    { scale: 1, rotation: rot, duration: 0.22, ease: "back.out(2.2)", immediateRender: false },
    at,
  );
}

// How a picture or free text arrives.
function arrive(c: Ctx, enter: string, el: Element, tl: Timeline, at: number, rot: number) {
  const { w, h } = c.L;
  if (enter === "pop") return pop(el, tl, at, rot);
  tl.set(el, { rotation: rot }, at);
  const go = (from: object, duration: number, ease: string, to: object = {}) =>
    tl.fromTo(el, from, { x: 0, y: 0, ...to, duration, ease, immediateRender: false }, at);
  switch (enter) {
    case "left":
      return go({ x: -w }, 0.3, "power3.out");
    case "right":
      return go({ x: w }, 0.3, "power3.out");
    case "top":
      return go({ y: -h }, 0.3, "power3.out");
    case "bottom":
      return go({ y: h }, 0.3, "power3.out");
    case "drop":
      return go({ y: -h, rotation: rot - 14 }, 0.5, "bounce.out", { rotation: rot });
    case "slam":
      return go({ scale: 2.6, opacity: 0 }, 0.16, "power3.in", { scale: 1, opacity: 1 });
    case "spin":
      return go({ scale: 0.1, rotation: rot - 270 }, 0.38, "back.out(1.5)", { scale: 1, rotation: rot });
    case "fade":
      return go({ opacity: 0 }, 0.3, "power3.out", { opacity: 1 });
  }
}

// Leaving is quicker than arriving, and speeds up.
function leave(c: Ctx, exit: string, el: Element, tl: Timeline, end: number) {
  const to: Record<string, object> = {
    left: { x: -c.L.w },
    right: { x: c.L.w },
    top: { y: -c.L.h },
    bottom: { y: c.L.h },
    pop: { scale: 0 },
    fade: { opacity: 0 },
  };
  if (to[exit]) tl.to(el, { ...to[exit], duration: 0.18, ease: "power2.in" }, end - 0.18);
}

// What an item keeps doing while it is on screen. It moves an inner box, so
// it never fights how the item arrives or where it was put.
function idle(c: Ctx, o: Overlay, el: Element, tl: Timeline, from: number, end: number) {
  const box = el.querySelector(".ovk > *");
  const len = end - from;
  if (!o.move || !box || len <= 0.1) return;
  const s = c.L.scale;
  const swing = (a: object, b: object, half: number, ease = "sine.inOut") =>
    tl.fromTo(
      box,
      a,
      { ...b, duration: half, ease, yoyo: true, repeat: Math.ceil(len / half), immediateRender: false },
      from,
    );
  switch (o.move) {
    case "float":
      return swing({ y: 0, rotation: 0 }, { y: -16 * s, rotation: 1.5 }, 0.9);
    case "bob":
      return swing({ y: 0 }, { y: -34 * s }, 0.24, "power2.out");
    case "wiggle":
      return swing({ rotation: -5 }, { rotation: 5 }, 0.13);
    case "shake":
      return swing({ x: -7 * s }, { x: 7 * s }, 0.04, "none");
    case "spin":
      return tl.fromTo(
        box,
        { rotation: 0 },
        { rotation: len * 180, duration: len, ease: "none", immediateRender: false },
        from,
      );
    case "grow":
      return tl.fromTo(
        box,
        { scale: 1 },
        { scale: 1.18, duration: len, ease: "none", immediateRender: false },
        from,
      );
  }
}

function overlayHTML(c: Ctx, o: Overlay, i: number, r: () => number, beatStart: number): Part {
  const L = c.L;
  const [x, y] = spot(L, o, i);
  const pos = `left:${x}%;top:${y}%`;
  const rot = o.rot ?? (o.type === "sticker" ? (r() * 2 - 1) * 4 : 0);
  // scale is a size in % for text overlays (images use it as width). It sits
  // on an inner box so it never fights the GSAP pop on the outer one.
  const k = o.type === "image" || o.type === "character" ? 1 : (o.scale ?? 100) / 100;
  const wrap = (cls: string, inner: string, style = "") =>
    `<div class="ov ${cls}" data-ov="${i}" style="${pos};${style}"><div class="ovk" style="transform:scale(${k})">${inner}</div></div>`;
  switch (o.type) {
    case "sticker":
      return {
        html: wrap(`stk stk-${o.style ?? "red"}`, `<span>${esc(o.text ?? "")}</span>`),
        animate: (el, tl, at) => pop(el, tl, at, rot),
      };
    case "text": {
      const css = [
        `font-size:${(o.size ?? 90) * L.scale}px`,
        `font-weight:${o.weight ?? 800}`,
        `color:${palette[o.color ?? "white"] ?? o.color}`,
        `text-align:${o.align ?? "center"}`,
        `width:${o.w ? `${(o.w / 100) * L.w}px` : "max-content"}`,
        o.outline
          ? `-webkit-text-stroke:${Math.max(2, (o.size ?? 90) * 0.12) * L.scale}px ${palette[o.outline] ?? o.outline}`
          : "",
        o.fill ? `background:${palette[o.fill] ?? o.fill};padding:0.12em 0.32em;border-radius:0.12em` : "",
      ];
      const enter = o.enter ?? "pop";
      return {
        html: wrap("txt", `<span style="${esc(css.filter(Boolean).join(";"))}">${esc(o.text ?? "")}</span>`),
        animate(el, tl, at) {
          arrive(c, enter, el, tl, at, rot);
        },
      };
    }
    case "label":
      return {
        html: wrap("stk stk-yellow", `<span>${esc(o.text ?? "")}</span>`),
        animate: (el, tl, at) => pop(el, tl, at, -3),
      };
    case "emoji":
      return {
        html: wrap("ov-emoji", esc(o.text ?? "")),
        animate: (el, tl, at) => pop(el, tl, at, rot),
      };
    case "nametag":
      return {
        html: `<div class="ov nametag" data-ov="${i}"><span>${esc(o.text ?? "")}</span></div>`,
        animate(el, tl, at) {
          tl.fromTo(
            el,
            { xPercent: -120 },
            { xPercent: 0, duration: 0.25, ease: "power3.out", immediateRender: false },
            at,
          );
        },
      };
    case "pointer":
      return {
        html: wrap("pointer", esc(o.text || "👉")),
        animate(el, tl, at) {
          pop(el, tl, at, rot);
          tl.to(
            el,
            { x: 24 * L.scale, duration: 0.25, ease: "sine.inOut", yoyo: true, repeat: 5 },
            at + 0.25,
          );
        },
      };
    case "image": {
      if (!o.asset || !c.doc.media[o.asset]) return { html: "", animate() {} };
      const w = o.scale ?? 30;
      const enter = o.enter ?? "pop";
      return {
        html: wrap(`ov-img im-${o.style ?? "none"}`, mediaTag(c, o.asset, "ovm"), `width:${w}%`),
        animate(el, tl, at) {
          arrive(c, enter, el, tl, at, rot);
        },
      };
    }
    case "character": {
      const fig = c.doc.characters?.[o.asset ?? ""];
      if (!fig) return { html: "", animate() {} };
      const w = o.scale || (vertical(L) ? 62 : 32);
      const [, , vw, vh] = fig.view;
      // Without a height it stands on the lower edge, a little cut off.
      const tall = ((w / 100) * L.w * (vh / vw) * 100) / L.h;
      const top = o.y || 101.5 - tall / 2;
      const left = o.x || (vertical(L) ? 50 : 21); // its open arm points to the content
      const mood = o.mood ?? "explaining";
      const from = beatStart + (o.at ?? 0);
      const { there, inMood } = since(c.doc, o.asset, o.mood, from);
      const svg = figureSVG(
        fig,
        mood,
        Object.fromEntries(Object.entries(fig.urls ?? {}).map(([k, u]) => [k, c.url(u)])),
        `fig${Math.round(from * 1000)}-${i}`,
      );
      const next = follows(c.doc, o, from);
      return {
        html: `<div class="ov ov-figure" data-ov="${i}" style="left:${left}%;top:${top.toFixed(3)}%;width:${w}%"><div class="ovk"><div><div style="transform:scaleX(${o.flip ? -1 : 1})">${svg}</div></div></div></div>`,
        animate(el, tl, at) {
          // A figure that was there a moment ago only changes its mood.
          arrive(c, there < from - 1e-3 ? "none" : (o.enter ?? "bottom"), el, tl, at, o.rot ?? 0);
        },
        tick(el, t) {
          const s = el.querySelector(".figure");
          if (!s) return;
          poseFigure(s, fig, mood, Math.max(0, t - inMood), mouthAt(c.doc, t), t, {
            face: o.face,
            next: next && t >= next.from - GLANCE ? next : undefined,
            lift: stress(c.doc, t),
          });
        },
      };
    }
    case "arrow": {
      const W = L.w;
      const H = L.h;
      const [x1, y1, x2, y2] = [
        (x / 100) * W,
        (y / 100) * H,
        ((o.tx ?? 50) / 100) * W,
        ((o.ty ?? 50) / 100) * H,
      ];
      // A hand-drawn bow: the control point sits off the middle of the line.
      const mx = (x1 + x2) / 2 - (y2 - y1) * 0.25;
      const my = (y1 + y2) / 2 + (x2 - x1) * 0.25;
      const ang = Math.atan2(y2 - my, x2 - mx);
      const hd = 46 * L.scale;
      const hp = (k: number) =>
        `${(x2 - hd * Math.cos(ang + k)).toFixed(1)},${(y2 - hd * Math.sin(ang + k)).toFixed(1)}`;
      const col = palette[o.color ?? "red"] ?? o.color ?? palette.red;
      const d = `M${x1.toFixed(1)},${y1.toFixed(1)} Q${mx.toFixed(1)},${my.toFixed(1)} ${x2.toFixed(1)},${y2.toFixed(1)}`;
      const head = `M${hp(0.5)} L${x2.toFixed(1)},${y2.toFixed(1)} L${hp(-0.5)}`;
      const sw = 14 * L.scale;
      return {
        html: `<svg class="ov arrow" data-ov="${i}" viewBox="0 0 ${W} ${H}"><g fill="none" stroke-linecap="round" stroke-linejoin="round"><path class="ash" pathLength="1" d="${d}" stroke="#000" stroke-width="${sw + 10 * L.scale}"/><path class="aln" pathLength="1" d="${d}" stroke="${col}" stroke-width="${sw}"/><path class="ahd" d="${head}" stroke="#000" stroke-width="${sw + 10 * L.scale}"/><path class="ahd" d="${head}" stroke="${col}" stroke-width="${sw}"/></g></svg>`,
        animate(el, tl, at) {
          tl.fromTo(
            el.querySelectorAll(".ash, .aln"),
            { strokeDashoffset: 1 },
            { strokeDashoffset: 0, duration: 0.3, ease: "power2.out", immediateRender: false },
            at,
          );
          tl.fromTo(
            el.querySelectorAll(".ahd"),
            { opacity: 0 },
            { opacity: 1, duration: 0.05, immediateRender: false },
            at + 0.28,
          );
        },
      };
    }
    default:
      return { html: "", animate() {} };
  }
}
