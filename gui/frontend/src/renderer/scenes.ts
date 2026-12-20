// One builder per visual type. Each returns the beat's HTML and fills a
// paused GSAP timeline whose time 0 is the start of the beat. Motion follows
// DESIGNS.md: fast ease-out entrances, no slow fades.

import { esc, highlight } from "./highlight";
import type { Layout } from "./layout";
import type { Beat, Doc } from "./types";

// biome-ignore lint/suspicious/noExplicitAny: GSAP is loaded as a global script.
export type Timeline = any;

export interface Scene {
  html: string;
  // Called after the HTML is in the DOM.
  animate(q: (sel: string) => Element | null, tl: Timeline): void;
}

export function sceneFor(doc: Doc, L: Layout, b: Beat, url: (u: string) => string): Scene {
  const v = b.visual;
  const dur = b.end - b.start;
  let s: Scene;
  switch (v.type) {
    case "title":
      s = {
        html: `<div class="stage"><div class="bar"></div><h1 class="title">${esc(v.text ?? "")}</h1>${
          v.subtitle ? `<p class="subtitle">${esc(v.subtitle)}</p>` : ""
        }</div>`,
        animate(q, tl) {
          tl.from(q(".bar"), { scaleX: 0, duration: 0.25, ease: "power3.out" }, 0);
          tl.from(q(".title"), { y: 60, opacity: 0, duration: 0.3, ease: "power3.out" }, 0.05);
          if (v.subtitle)
            tl.from(q(".subtitle"), { y: 30, opacity: 0, duration: 0.25, ease: "power3.out" }, 0.2);
        },
      };
      break;
    case "keyword":
      s = {
        html: `<div class="stage">${v.emoji ? `<div class="emoji kw-emoji">${esc(v.emoji)}</div>` : ""}<h1 class="kw">${esc(
          v.text ?? "",
        )}</h1></div>`,
        animate(q, tl) {
          tl.from(q(".kw"), { scale: 0.7, opacity: 0, duration: 0.25, ease: "back.out(2)" }, 0);
          if (v.emoji)
            tl.from(
              q(".emoji"),
              { y: -80, rotation: -20, opacity: 0, duration: 0.3, ease: "back.out(2)" },
              0.08,
            );
        },
      };
      break;
    case "emoji":
      s = {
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
      break;
    case "code":
      s = codeScene(L, b, dur);
      break;
    case "image":
    case "clip":
    case "screen":
      s = mediaScene(doc, b, dur, url);
      break;
    default:
      s = {
        html: `<div class="stage"><div class="label missing">unknown visual “${esc(v.type)}”</div></div>`,
        animate() {},
      };
  }
  const overlays = b.overlays ?? [];
  if (overlays.length === 0) return s;
  return {
    html:
      s.html +
      overlays
        .map(
          (o, i) =>
            `<div class="overlay ${o.type === "label" ? "label-o" : "emoji-o"}" data-ov="${i}">${esc(o.text)}</div>`,
        )
        .join(""),
    animate(q, tl) {
      s.animate(q, tl);
      overlays.forEach((o, i) => {
        tl.fromTo(
          q(`[data-ov="${i}"]`),
          { scale: 0, opacity: 0 },
          { scale: 1, opacity: 1, duration: 0.2, ease: "back.out(3)", immediateRender: true },
          o.at ?? 0,
        );
      });
    },
  };
}

function codeScene(L: Layout, b: Beat, dur: number): Scene {
  const v = b.visual;
  const lines = (v.code ?? "").replace(/\n+$/, "").split("\n");
  const hl = new Set(v.highlight ?? []);
  // Largest font that fits the longest line (mono glyphs are ~0.6em wide).
  const avail = L.w - 2 * L.side - 80;
  const longest = Math.max(0, ...lines.map((l) => l.length));
  const font =
    longest > 0 ? Math.max(22, Math.min(L.codeFont, Math.floor(avail / (0.6 * longest)))) : L.codeFont;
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
        const step = Math.min((dur * 0.6) / lines.length, 0.6);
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

function mediaScene(doc: Doc, b: Beat, dur: number, url: (u: string) => string): Scene {
  const v = b.visual;
  const m = v.asset ? doc.media[v.asset] : undefined;
  if (!m) {
    return {
      html: `<div class="stage"><div class="label missing">missing asset “${esc(v.asset ?? "")}”</div></div>`,
      animate() {},
    };
  }
  if (v.type === "image" || m.kind !== "video") {
    return {
      html: `<div class="frame"><img class="media img" src="${esc(url(m.url))}" alt="" /></div>`,
      animate(q, tl) {
        tl.from(q(".media"), { scale: 0.85, opacity: 0, duration: 0.25, ease: "power3.out" }, 0);
        tl.to(q(".media"), { scale: 1.06, duration: Math.max(dur - 0.25, 0.1), ease: "none" }, 0.25);
      },
    };
  }
  return {
    html: `<div class="frame"><video class="media" src="${esc(url(m.url))}" playsinline muted preload="auto"></video></div>`,
    animate(q, tl) {
      tl.from(q(".media"), { scale: 0.9, opacity: 0, duration: 0.2, ease: "power3.out" }, 0);
    },
  };
}
