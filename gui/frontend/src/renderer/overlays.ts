// Overlays sit above whatever shot is showing in a beat: stickers, name
// tags, hand-drawn arrows, pointing hands, meme and cutout images. Positions
// are % of the frame (centre); 0 means the type's default place.

import { esc } from "./highlight";
import type { Layout } from "./layout";
import { type Ctx, mediaTag, palette, rng, type Scene, type Timeline } from "./scenes";
import type { Overlay } from "./types";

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

export function overlaysScene(c: Ctx, overlays: Overlay[], beatDur: number): Scene {
  const r = rng(c.seed + 101);
  const parts = overlays.map((o, i) => overlayHTML(c, o, i, r));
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
        if (o.dur && at + o.dur < beatDur) tl.set(el, { autoAlpha: 0 }, at + o.dur);
      });
    },
  };
}

interface Part {
  html: string;
  animate(el: Element, tl: Timeline, at: number, qa: (s: string) => Element[]): void;
}

function pop(el: Element, tl: Timeline, at: number, rot: number) {
  tl.fromTo(
    el,
    { scale: 0.6, rotation: rot - 8 },
    { scale: 1, rotation: rot, duration: 0.22, ease: "back.out(2.2)", immediateRender: false },
    at,
  );
}

function overlayHTML(c: Ctx, o: Overlay, i: number, r: () => number): Part {
  const L = c.L;
  const [x, y] = spot(L, o, i);
  const pos = `left:${x}%;top:${y}%`;
  const rot = o.rot ?? (o.type === "sticker" ? (r() * 2 - 1) * 4 : 0);
  // scale is a size in % for text overlays (images use it as width). It sits
  // on an inner box so it never fights the GSAP pop on the outer one.
  const k = o.type === "image" ? 1 : (o.scale ?? 100) / 100;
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
          if (enter === "pop") return pop(el, tl, at, rot);
          tl.set(el, { rotation: rot }, at);
          const from: Record<string, object> = {
            left: { x: -L.w },
            right: { x: L.w },
            bottom: { y: L.h },
            fade: { opacity: 0 },
          };
          if (from[enter])
            tl.fromTo(
              el,
              from[enter],
              { x: 0, y: 0, opacity: 1, duration: 0.3, ease: "power3.out", immediateRender: false },
              at,
            );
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
        html: wrap("ov-img", mediaTag(c, o.asset, "ovm"), `width:${w}%`),
        animate(el, tl, at) {
          if (enter === "pop") return pop(el, tl, at, rot);
          const from: Record<string, object> = { left: { x: -L.w }, right: { x: L.w }, bottom: { y: L.h } };
          tl.fromTo(
            el,
            from[enter] ?? from.bottom,
            { x: 0, y: 0, duration: 0.3, ease: "power3.out", immediateRender: false },
            at,
          );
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
