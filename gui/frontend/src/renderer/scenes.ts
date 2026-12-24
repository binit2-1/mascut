// One builder per visual type. Each returns HTML and fills a paused GSAP
// timeline whose time 0 is the start of the shot. shotScene wraps the visual
// in a camera (.cam) that carries the zoom and the incoming transition.
// Values follow templates/skill/references/motion.md.

import { esc, highlight } from "./highlight";
import type { Layout } from "./layout";
import { lens } from "./lens";
import type { Card, Doc, Visual } from "./types";

// biome-ignore lint/suspicious/noExplicitAny: GSAP is loaded as a global script.
export type Timeline = any;

declare const gsap: { set(t: Element, v: object): void };

export interface Scene {
  html: string;
  // Called after the HTML is in the DOM. q finds one element, qa all of them.
  animate(q: (sel: string) => Element | null, tl: Timeline, qa: (sel: string) => Element[]): void;
  // For what is computed instead of animated; t is in seconds of the video.
  tick?(el: Element, t: number): void;
}

export interface Ctx {
  doc: Doc;
  L: Layout;
  url: (u: string) => string;
  dur: number; // seconds this shot is on screen
  start?: number; // of this shot, in seconds of the video
  seed: number; // for deterministic "random" (glitch bands, tilts)
}

// Deterministic PRNG (mulberry32): the same seed gives the same frame.
export function rng(seed: number) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const vertical = (L: Layout) => L.h > L.w * 1.15;

export const palette: Record<string, string> = {
  red: "#e6243a",
  green: "#2ecc71",
  cyan: "#26bede",
  purple: "#7e57d6",
  orange: "#ff7e36",
  yellow: "#ffd400",
  cream: "#faf4de",
  white: "#ffffff",
};

// Text shots can be moved, scaled and turned as a whole. The wrapper keeps
// that apart from the animations on the elements inside.
export const MOVABLE = new Set(["title", "kinetic", "keyword", "emoji", "counter", "logo", "code"]);
export const placeStyle = (v: { dx?: number; dy?: number; scale?: number; rot?: number }) =>
  `translate(${v.dx ?? 0}%, ${v.dy ?? 0}%) rotate(${v.rot ?? 0}deg) scale(${(v.scale ?? 100) / 100})`;

export function shotScene(c: Ctx, v: Visual): Scene {
  const inner = visualScene(c, v);
  const media = ["image", "footage", "clip", "screen", "cutout"].includes(v.type);
  const zoom = v.camera?.length
    ? "none"
    : (v.zoom ?? (media && v.type !== "clip" && v.type !== "screen" ? "push" : "none"));
  const fx = transitionFx(c, v.transition ?? "cut");
  const way = v.camera?.length ? lens(v.camera) : undefined;
  const body = MOVABLE.has(v.type)
    ? `<div class="place" style="transform:${placeStyle(v)}">${inner.html}</div>`
    : inner.html;
  return {
    html: `<div class="cam">${way ? `<div class="lens">${body}</div>` : body}</div>${fx.html}`,
    tick:
      way || inner.tick
        ? (el, t) => {
            inner.tick?.(el, t);
            const box = el.querySelector<HTMLElement>(".lens");
            if (box && way) box.style.transform = way(t - (c.start ?? 0));
          }
        : undefined,
    animate(q, tl, qa) {
      inner.animate(q, tl, qa);
      const cam = q(".cam");
      if (zoom === "push") tl.fromTo(cam, { scale: 1 }, { scale: 1.08, duration: c.dur, ease: "none" }, 0);
      if (zoom === "out") tl.fromTo(cam, { scale: 1.12 }, { scale: 1, duration: c.dur, ease: "none" }, 0);
      if (zoom === "punch")
        tl.fromTo(cam, { scale: 1 }, { scale: 1.18, duration: 0.18, ease: "power3.out" }, v.zoomAt ?? 0);
      fx.animate(q, tl, qa);
    },
  };
}

// The incoming transition plays over the first few frames of the shot.
function transitionFx(c: Ctx, kind: string): Scene {
  const r = rng(c.seed * 7919 + 17);
  switch (kind) {
    case "glitch": {
      const bands = Array.from({ length: 8 }, () => {
        const top = Math.floor(r() * 92);
        const h = 2 + Math.floor(r() * 7);
        const col = r() < 0.5 ? "rgba(255,0,80,0.55)" : "rgba(0,240,255,0.55)";
        return `<div class="gband" style="top:${top}%;height:${h}%;background:${col}" data-dx="${Math.round(
          (r() * 2 - 1) * 12,
        )}"></div>`;
      }).join("");
      return {
        html: `<div class="fx glitch">${bands}</div>`,
        animate(q, tl, qa) {
          const cam = q(".cam");
          const fr = 1 / 30;
          const shifts = [0.06, -0.04, 0.025].map((k) => k * c.L.w);
          shifts.forEach((x, i) => {
            tl.set(cam, { x, filter: `hue-rotate(${(i + 1) * 70}deg) saturate(2.4)` }, i * fr);
            for (const b of qa(".gband")) {
              const dx = Number((b as HTMLElement).dataset.dx) * (i % 2 ? -1 : 1);
              tl.set(b, { xPercent: dx, autoAlpha: 1 }, i * fr);
            }
          });
          tl.set(cam, { x: 0, filter: "none" }, 3 * fr);
          tl.set(qa(".gband"), { autoAlpha: 0 }, 3 * fr);
        },
      };
    }
    case "bulge":
      return {
        html: "",
        animate(q, tl) {
          tl.fromTo(
            q(".cam"),
            { clipPath: "circle(0% at 50% 50%)", scale: 1.35 },
            { clipPath: "circle(80% at 50% 50%)", scale: 1, duration: 0.3, ease: "back.out(1.6)" },
            0,
          );
        },
      };
    case "wipe":
      return {
        html: `<div class="fx wipebar"></div>`,
        animate(q, tl) {
          tl.fromTo(
            q(".cam"),
            { clipPath: "polygon(0% 0%, 0% 0%, -25% 100%, -25% 100%)" },
            {
              clipPath: "polygon(0% 0%, 125% 0%, 100% 100%, -25% 100%)",
              duration: 0.25,
              ease: "power2.inOut",
            },
            0,
          );
          tl.fromTo(
            q(".wipebar"),
            { xPercent: -160 },
            { xPercent: 160, duration: 0.25, ease: "power2.inOut" },
            0,
          );
          tl.set(q(".wipebar"), { autoAlpha: 0 }, 0.26);
        },
      };
    case "smear":
      return {
        html: "",
        animate(q, tl) {
          tl.fromTo(
            q(".cam"),
            { xPercent: -28, skewX: 22, filter: "blur(16px)" },
            { xPercent: 0, skewX: 0, filter: "blur(0px)", duration: 0.35, ease: "power3.out" },
            0,
          );
        },
      };
    case "flash":
      return {
        html: `<div class="fx flash"></div>`,
        animate(q, tl) {
          tl.fromTo(q(".flash"), { autoAlpha: 1 }, { autoAlpha: 0, duration: 0.1, ease: "none" }, 0);
        },
      };
    default:
      return { html: "", animate() {} };
  }
}

function visualScene(c: Ctx, v: Visual): Scene {
  switch (v.type) {
    case "title":
      return titleScene(v);
    case "kinetic":
      return kineticScene(c, v);
    case "keyword":
      return keywordScene(v);
    case "emoji":
      return emojiScene(v);
    case "code":
      return codeScene(c, v);
    case "image":
    case "clip":
    case "screen":
    case "footage":
      return mediaScene(c, v);
    case "cutout":
      return cutoutScene(c, v);
    case "cards":
      return cardsScene(c, v);
    case "diagram":
      return diagramScene(c, v);
    case "counter":
      return counterScene(c, v);
    case "logo":
      return logoScene(c, v);
    case "plain": // an empty stage for a collage of overlays
      return { html: `<div class="full"></div>`, animate() {} };
    default:
      return {
        html: `<div class="stage"><div class="label missing">unknown visual “${esc(v.type)}”</div></div>`,
        animate() {},
      };
  }
}

function titleScene(v: Visual): Scene {
  return {
    html: `<div class="stage"><div class="tcard"><h1 class="title">${esc(v.text ?? "")}</h1></div>${
      v.subtitle ? `<p class="subtitle">${esc(v.subtitle)}</p>` : ""
    }<div class="sweep"></div></div>`,
    animate(q, tl) {
      tl.from(q(".tcard"), { scale: 0.6, opacity: 0, duration: 0.35, ease: "back.out(1.8)" }, 0);
      if (v.subtitle) tl.from(q(".subtitle"), { y: 30, opacity: 0, duration: 0.25, ease: "power3.out" }, 0.2);
      tl.fromTo(
        q(".sweep"),
        { xPercent: -150 },
        { xPercent: 150, duration: 1.2, ease: "power1.inOut" },
        0.15,
      );
    },
  };
}

function kineticScene(c: Ctx, v: Visual): Scene {
  const font = v.font === "pixel" ? "pixel" : v.font === "condensed" ? "condensed" : "comic";
  const words = (v.text ?? "").split(/\s+/).filter(Boolean);
  const r = rng(c.seed);
  return {
    html: `<div class="stage"><h1 class="kinetic f-${font}">${words
      .map((w) => `<span class="kword">${esc(w)}</span>`)
      .join(" ")}</h1></div>`,
    animate(q, tl, qa) {
      const ws = qa(".kword");
      const step = Math.min(0.12, (c.dur * 0.5) / Math.max(ws.length, 1));
      ws.forEach((w, i) => {
        tl.from(w, { scale: 1.8, opacity: 0, duration: 0.16, ease: "power4.out" }, i * step);
      });
      // A small shake as the last word lands.
      const t = ws.length * step;
      [0, 1, 2].forEach((k) => {
        tl.set(
          q(".kinetic"),
          { x: (r() * 2 - 1) * 10 * c.L.scale, y: (r() * 2 - 1) * 6 * c.L.scale },
          t + k / 30,
        );
      });
      tl.set(q(".kinetic"), { x: 0, y: 0 }, t + 0.1);
    },
  };
}

function keywordScene(v: Visual): Scene {
  return {
    html: `<div class="stage">${v.emoji ? `<div class="emoji kw-emoji">${esc(v.emoji)}</div>` : ""}<h1 class="kw">${esc(
      v.text ?? "",
    )}</h1></div>`,
    animate(q, tl) {
      tl.from(q(".kw"), { scale: 0.7, opacity: 0, duration: 0.25, ease: "back.out(2)" }, 0);
      if (v.emoji)
        tl.from(q(".emoji"), { y: -80, rotation: -20, opacity: 0, duration: 0.3, ease: "back.out(2)" }, 0.08);
    },
  };
}

function emojiScene(v: Visual): Scene {
  return {
    html: `<div class="stage"><div class="emoji big-emoji">${esc(v.emoji ?? "")}</div>${
      v.text ? `<div class="label">${esc(v.text)}</div>` : ""
    }</div>`,
    animate(q, tl) {
      tl.from(
        q(".emoji"),
        { scale: 0.3, rotation: -25, opacity: 0, duration: 0.3, ease: "back.out(2.5)" },
        0,
      );
      tl.to(q(".emoji"), { y: -18, duration: 0.5, ease: "sine.inOut", yoyo: true, repeat: 3 }, 0.35);
      if (v.text) tl.from(q(".label"), { y: 30, opacity: 0, duration: 0.25, ease: "power3.out" }, 0.15);
    },
  };
}

function codeScene(c: Ctx, v: Visual): Scene {
  const L = c.L;
  const lines = (v.code ?? "").replace(/\n+$/, "").split("\n");
  const hl = new Set(v.highlight ?? []);
  // Largest font that fits the longest line (mono glyphs are ~0.6em wide).
  const avail = L.w - 2 * L.side - 80;
  const longest = Math.max(0, ...lines.map((l) => l.length));
  const font =
    longest > 0
      ? Math.max(
          22,
          Math.min(
            c.doc.captions ? L.codeFont : Math.round(L.codeFont * 1.7),
            Math.floor(avail / (0.6 * longest)),
          ),
        )
      : L.codeFont;
  const body = lines
    .map((ln, i) => `<span class="ln${hl.has(i + 1) ? " hl" : ""}" data-ln="${i}">${highlight(ln)}</span>`)
    .join("");
  return {
    html: `<div class="stage"><div class="card"><div class="cbar"><span class="dot" style="background: var(--danger)"></span><span class="dot" style="background: var(--warning)"></span><span class="dot" style="background: var(--success)"></span>${
      v.lang ? `<span class="lang">${esc(v.lang)}</span>` : ""
    }</div><pre style="font-size: ${font}px">${body}</pre></div></div>`,
    animate(q, tl) {
      tl.from(q(".card"), { y: 80, opacity: 0, duration: 0.3, ease: "power3.out" }, 0);
      if (v.reveal !== "all" && lines.length > 1) {
        const step = Math.min((c.dur * 0.6) / lines.length, 0.6);
        lines.forEach((_, i) => {
          tl.from(
            q(`[data-ln="${i}"]`),
            { x: -30, opacity: 0, duration: 0.18, ease: "power2.out" },
            0.2 + step * i,
          );
        });
      }
    },
  };
}

function missing(id?: string): Scene {
  return {
    html: `<div class="stage"><div class="label missing">missing asset “${esc(id ?? "")}”</div></div>`,
    animate() {},
  };
}

// mediaTag renders an asset as <img> or <video>. Videos carry data-from (trim
// start) so the player can keep them in sync with the timeline.
export function mediaTag(c: Ctx, id: string, cls: string, from = 0): string {
  const m = c.doc.media[id];
  if (!m) return "";
  const src = esc(c.url(m.url));
  if (m.kind === "video" && m.strip) {
    return `<canvas class="${cls}" width="${m.strip.w}" height="${m.strip.h}" data-clip="${esc(id)}" data-from="${from}"></canvas>`;
  }
  if (m.kind === "video")
    return `<video class="${cls}" src="${src}" playsinline muted preload="auto" data-from="${from}"${
      m.loop ? " data-loop" : ""
    }></video>`;
  return `<img class="${cls}" src="${src}" alt="" />`;
}

const clamp = (n: number, low: number, high: number) => Math.min(high, Math.max(low, n));

// closeUp shows the part of a picture that matters: that point stays in the
// frame when the edges are cut off, and is centred when it is shown bigger.
function closeUp(v: Visual, near: boolean, tag: string): string {
  if (!near) return tag;
  const x = clamp(v.focusX ?? 50, 0, 100);
  const y = clamp(v.focusY ?? 50, 0, 100);
  const k = clamp(v.closer || 1, 1, 6);
  // The origin that puts the point in the middle, without showing an edge.
  const from = (p: number) => (k > 1 ? clamp((p / 100 - 0.5 / k) / (1 - 1 / k), 0, 1) * 100 : 50);
  return `<div class="near" style="--at: ${x}% ${y}%; transform-origin: ${from(x)}% ${from(y)}%; transform: scale(${k})">${tag}</div>`;
}

function mediaScene(c: Ctx, v: Visual): Scene {
  const m = v.asset ? c.doc.media[v.asset] : undefined;
  if (!m || !v.asset) return missing(v.asset);
  // Real footage fills a 16:9 frame; everything else is shown whole over a
  // blurred copy of itself (or the theme background for video).
  const near = v.focusX !== undefined || v.focusY !== undefined || (v.closer ?? 1) > 1;
  const fit = v.fit || (near || (v.type === "footage" && !vertical(c.L)) ? "cover" : "contain");
  const from = v.trim?.[0] ?? 0;
  const blur =
    fit !== "contain" || m.kind !== "image"
      ? ""
      : m.blur
        ? `<img class="bgblur soft" src="${esc(c.url(m.blur))}" alt="" />`
        : mediaTag(c, v.asset, "bgblur");
  return {
    html: `<div class="full">${blur}${closeUp(v, near, mediaTag(c, v.asset, `fg fit-${fit}`, from))}</div>`,
    animate(q, tl) {
      if (v.type === "clip") tl.from(q(".fg"), { scale: 0.92, duration: 0.15, ease: "power3.out" }, 0);
    },
  };
}

function cutoutScene(c: Ctx, v: Visual): Scene {
  if (!v.asset || !c.doc.media[v.asset]) return missing(v.asset);
  const bg = v.bg && c.doc.media[v.bg] ? mediaTag(c, v.bg, "fg fit-cover") : "";
  const enter = v.enter ?? "bottom";
  return {
    html: `<div class="full">${bg}<div class="cutout">${mediaTag(c, v.asset, "cut-img")}</div></div>`,
    animate(q, tl) {
      const el = q(".cutout");
      const from: Record<string, object> = {
        left: { xPercent: -120 },
        right: { xPercent: 120 },
        bottom: { yPercent: 110 },
        pop: { scale: 0.4, opacity: 0 },
      };
      tl.from(el, { ...(from[enter] ?? from.bottom), duration: 0.3, ease: "power3.out" }, 0);
    },
  };
}

const verifiedBadge = `<svg class="badge" viewBox="0 0 24 24"><path fill="#1d9bf0" d="M22.5 12.5c0-1.6-.9-2.9-2.2-3.6.2-.5.2-1 .2-1.5 0-2.5-2-4.5-4.4-4.5-.6 0-1.1.1-1.6.3C13.9 1.8 12.6 1 11 1S8.1 1.8 7.5 3.2c-.5-.2-1-.3-1.6-.3-2.5 0-4.4 2-4.4 4.5 0 .5.1 1 .2 1.5C.4 9.6-.5 10.9-.5 12.5s.9 2.9 2.2 3.6c-.2.5-.2 1-.2 1.5 0 2.5 2 4.5 4.4 4.5.6 0 1.1-.1 1.6-.3.6 1.4 1.9 2.2 3.5 2.2s2.9-.8 3.5-2.2c.5.2 1 .3 1.6.3 2.5 0 4.4-2 4.4-4.5 0-.5-.1-1-.2-1.5 1.3-.7 2.2-2 2.2-3.6z"/><path fill="#fff" d="M9.8 16.6 6 12.8l1.4-1.4 2.4 2.4 6.3-6.3 1.4 1.4z"/></svg>`;

function marked(text: string, marks: string[] | undefined): string {
  let html = esc(text);
  for (const [i, m] of (marks ?? []).entries()) {
    const e = esc(m);
    const at = html.indexOf(e);
    if (at < 0) continue;
    html = `${html.slice(0, at)}<span class="mark" data-mark="${i}">${e}</span>${html.slice(at + e.length)}`;
  }
  return html;
}

function cardHTML(c: Ctx, card: Card, i: number): string {
  const n = (s?: string) => esc(s ?? "");
  switch (card.style) {
    case "tweet": {
      const avatar =
        card.avatar && c.doc.media[card.avatar]
          ? mediaTag(c, card.avatar, "avatar")
          : `<div class="avatar ph">${n((card.name ?? "?").slice(0, 1))}</div>`;
      return `<div class="xcard tweet" data-card="${i}"><div class="thead">${avatar}<div class="who"><div class="name">${n(
        card.name,
      )}${verifiedBadge}</div><div class="handle">${n(card.handle)}</div></div><div class="xmark">𝕏</div></div><div class="ttext">${marked(
        card.text ?? "",
        card.mark,
      )}</div>${
        card.stats
          ? `<div class="stats"><span>💬 1.2K</span><span>🔁 4.8K</span><span>♥ 38K</span><span>📊 2.1M</span></div>`
          : ""
      }</div>`;
    }
    case "headline":
      return `<div class="xcard headline" data-card="${i}">${
        card.outlet ? `<div class="outlet">${n(card.outlet)}</div>` : ""
      }<div class="htitle">${marked(card.title ?? "", card.mark)}</div>${
        card.text ? `<div class="dek">${n(card.text)}</div>` : ""
      }</div>`;
    default:
      return `<div class="xcard doc" data-card="${i}">${
        card.title ? `<div class="dtitle">${n(card.title)}</div>` : ""
      }<div class="dtext">${marked(card.text ?? "", card.mark)}</div></div>`;
  }
}

function cardsScene(c: Ctx, v: Visual): Scene {
  const cards = v.cards ?? [];
  const r = rng(c.seed + 3);
  const n = cards.length;
  return {
    html: `<div class="stage cards">${cards
      .map((card, i) => {
        const dx = (i - (n - 1) / 2) * 4;
        const dy = (i - (n - 1) / 2) * 7;
        const rot = (i % 2 ? 1 : -1) * (1.5 + r() * 2);
        return `<div class="cslot" style="transform: translate(${dx}%, ${dy}%) rotate(${rot.toFixed(2)}deg)">${cardHTML(
          c,
          card,
          i,
        )}</div>`;
      })
      .join("")}</div>`,
    animate(q, tl, qa) {
      cards.forEach((card, i) => {
        const at = card.at ?? i * 0.6;
        tl.from(
          q(`[data-card="${i}"]`),
          { y: 140, scale: 0.85, opacity: 0, duration: 0.28, ease: "back.out(1.6)" },
          at,
        );
        const marks = qa(`[data-card="${i}"] .mark`);
        marks.forEach((m, k) => {
          tl.fromTo(
            m,
            { backgroundSize: "0% 100%" },
            { backgroundSize: "100% 100%", duration: 0.4, ease: "power1.inOut" },
            at + 0.35 + k * 0.45,
          );
        });
      });
    },
  };
}

function diagramScene(c: Ctx, v: Visual): Scene {
  const items = v.items ?? [];
  const byId = new Map(items.map((it) => [it.id, it]));
  const W = c.L.w;
  const H = c.L.h;
  const r = rng(c.seed + 11);
  const html = items
    .map((it) => {
      const w = it.w ?? 18;
      const h = it.h ?? 16;
      const col = palette[it.color ?? "white"] ?? it.color ?? "#fff";
      const kind = it.kind ?? "box";
      const pos = `left:${it.x - w / 2}%;top:${it.y - h / 2}%;width:${w}%;height:${h}%;--c:${col}`;
      if (kind === "label")
        return `<div class="ditem dlabel" data-item="${esc(it.id)}" style="left:${it.x}%;top:${it.y}%;--c:${col}">${esc(
          it.text ?? "",
        )}</div>`;
      let cells = "";
      if (kind === "grid") {
        const cols = ["#e6243a", "#2ecc71", "#26bede", "#7e57d6", "#ff7e36", "#ffd400", "#ff96be"];
        cells = `<div class="dgrid">${Array.from(
          { length: 24 },
          () => `<i style="background:${cols[Math.floor(r() * cols.length)]}"></i>`,
        ).join("")}</div>`;
      }
      return `<div class="ditem dbox" data-item="${esc(it.id)}" style="${pos}">${
        it.text ? `<div class="dcap">${esc(it.text)}</div>` : ""
      }${cells}</div>`;
    })
    .join("");
  const arrows = (v.arrows ?? [])
    .map((a, i) => {
      const f = byId.get(a.from);
      const t = byId.get(a.to);
      if (!f || !t) return "";
      // From edge to edge along the line between the centres.
      const [x1, y1, x2, y2] = [(f.x / 100) * W, (f.y / 100) * H, (t.x / 100) * W, (t.y / 100) * H];
      const dx = x2 - x1;
      const dy = y2 - y1;
      const len = Math.hypot(dx, dy) || 1;
      const trim = (it: typeof f) =>
        Math.min(
          (((it.w ?? 18) / 200) * W) / Math.max(Math.abs(dx / len), 1e-3),
          (((it.h ?? 16) / 200) * H) / Math.max(Math.abs(dy / len), 1e-3),
        ) +
        18 * c.L.scale;
      const a1 = trim(f);
      const a2 = trim(t);
      const sx = x1 + (dx / len) * a1;
      const sy = y1 + (dy / len) * a1;
      const ex = x2 - (dx / len) * a2;
      const ey = y2 - (dy / len) * a2;
      // White turns dark on a light background (css.ts).
      const col = !a.color || a.color === "white" ? "var(--line, #fff)" : (palette[a.color] ?? a.color);
      const head = 26 * c.L.scale;
      const ang = Math.atan2(ey - sy, ex - sx);
      const hx = (k: number) => ex - head * Math.cos(ang + k);
      const hy = (k: number) => ey - head * Math.sin(ang + k);
      return `<g data-arrow="${i}"><path pathLength="1" d="M${sx.toFixed(1)},${sy.toFixed(1)} L${ex.toFixed(1)},${ey.toFixed(
        1,
      )}" stroke="${col}" /><polygon points="${ex.toFixed(1)},${ey.toFixed(1)} ${hx(0.45).toFixed(1)},${hy(0.45).toFixed(1)} ${hx(
        -0.45,
      ).toFixed(1)},${hy(-0.45).toFixed(1)}" fill="${col}" /></g>`;
    })
    .join("");
  return {
    html: `<div class="full diagram">${v.title ? `<div class="dtitlebar">${esc(v.title)}</div>` : ""}${html}<svg class="darrows" viewBox="0 0 ${W} ${H}">${arrows}</svg></div>`,
    animate(q, tl) {
      if (v.title) tl.from(q(".dtitlebar"), { y: -40, opacity: 0, duration: 0.25, ease: "power3.out" }, 0);
      for (const it of items) {
        const el = q(`[data-item="${CSS.escape(it.id)}"]`);
        if (it.kind === "label" && el) gsap.set(el, { xPercent: -50, yPercent: -50 });
        tl.from(el, { scale: 0.85, opacity: 0, duration: 0.25, ease: "back.out(1.8)" }, it.at ?? 0);
        if (it.kind === "grid") {
          const cells = el?.querySelectorAll("i");
          if (cells)
            tl.from(
              cells,
              { scale: 0, duration: 0.12, stagger: 0.015, ease: "back.out(2)" },
              (it.at ?? 0) + 0.15,
            );
        }
      }
      (v.arrows ?? []).forEach((a, i) => {
        const g = q(`[data-arrow="${i}"]`);
        if (!g) return;
        tl.fromTo(
          g.querySelector("path"),
          { strokeDashoffset: 1 },
          { strokeDashoffset: 0, duration: 0.3, ease: "power2.out" },
          a.at ?? 0,
        );
        tl.from(g.querySelector("polygon"), { opacity: 0, duration: 0.05 }, (a.at ?? 0) + 0.27);
      });
    },
  };
}

function counterScene(c: Ctx, v: Visual): Scene {
  const from = v.from ?? 0;
  const to = v.to ?? 0;
  const dec = v.decimals ?? 0;
  const fmtN = (x: number) =>
    `${v.prefix ?? ""}${x.toLocaleString("en-US", { minimumFractionDigits: dec, maximumFractionDigits: dec })}${v.suffix ?? ""}`;
  return {
    html: `<div class="stage"><div class="cnum">${esc(fmtN(from))}</div>${v.text ? `<div class="clabel">${esc(v.text)}</div>` : ""}</div>`,
    animate(q, tl) {
      const el = q(".cnum") as HTMLElement | null;
      const o = { n: from };
      tl.from(el, { scale: 0.7, opacity: 0, duration: 0.25, ease: "back.out(2)" }, 0);
      tl.to(
        o,
        {
          n: to,
          duration: Math.max(c.dur * 0.7, 0.3),
          ease: "power2.out",
          onUpdate: () => {
            if (el) el.textContent = fmtN(o.n);
          },
        },
        0.1,
      );
      if (v.text) tl.from(q(".clabel"), { y: 30, opacity: 0, duration: 0.25, ease: "power3.out" }, 0.15);
    },
  };
}

function logoScene(c: Ctx, v: Visual): Scene {
  if (!v.asset || !c.doc.media[v.asset]) return missing(v.asset);
  const vs = v.vs && c.doc.media[v.vs] ? v.vs : "";
  return {
    html: `<div class="stage"><div class="logorow"><div class="logo">${mediaTag(c, v.asset, "logo-img")}</div>${
      vs ? `<div class="vsword">VS</div><div class="logo">${mediaTag(c, vs, "logo-img")}</div>` : ""
    }</div>${v.text ? `<div class="logoname">${esc(v.text)}</div>` : ""}</div>`,
    animate(q, tl, qa) {
      const logos = qa(".logo");
      tl.from(
        logos[0],
        { x: vs ? -200 : 0, scale: vs ? 1 : 0.5, opacity: 0, duration: 0.3, ease: "back.out(1.8)" },
        0,
      );
      if (logos[1]) {
        tl.from(logos[1], { x: 200, opacity: 0, duration: 0.3, ease: "back.out(1.8)" }, 0.12);
        tl.from(q(".vsword"), { scale: 2.5, opacity: 0, duration: 0.2, ease: "power4.out" }, 0.3);
      }
      if (v.text) tl.from(q(".logoname"), { y: 40, opacity: 0, duration: 0.25, ease: "power3.out" }, 0.2);
    },
  };
}
