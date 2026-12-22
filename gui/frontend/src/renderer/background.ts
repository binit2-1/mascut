// The background: what shows wherever a shot leaves the stage empty. It is a
// layer of its own under all shots, so a looping video runs on through cuts.
// Without one, the root's own tinted grid shows (css.ts).

import { esc } from "./highlight";
import { type Ctx, mediaTag } from "./scenes";
import type { Background, Doc, Overlay, Visual } from "./types";

const plain = (b?: Background) => !b || (!b.asset && (!b.color || b.color === "grid"));

/** The background a shot has, or undefined for the built-in stage. */
export function backgroundOf(doc: Doc, v: Visual): Background | undefined {
  const b = v.backdrop ?? doc.background;
  return plain(b) ? undefined : b;
}

/** Whether the background is so light that words on it must be dark. */
export function isLight(doc: Doc, b?: Background): boolean {
  if (!b) return false;
  const m = b.asset ? doc.media[b.asset] : undefined;
  if (m) return (m.luma ?? 0) * (1 - (b.dim ?? 0)) > 0.5;
  const n = Number.parseInt((b.color ?? "").slice(1), 16);
  if (Number.isNaN(n)) return false;
  const lin = [n >> 16, (n >> 8) & 255, n & 255].map((c) => {
    const s = c / 255;
    return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  });
  // Above this, black has more contrast than white.
  return 0.2126 * lin[0] + 0.7152 * lin[1] + 0.0722 * lin[2] > 0.179;
}

export interface Stretch {
  start: number;
  end: number;
  background: Background;
}

/** Neighbouring shots with the same background, joined into one stretch. */
export function stretches(doc: Doc): Stretch[] {
  const out: Stretch[] = [];
  let last = "";
  for (const b of doc.beats) {
    const list = [{ at: 0, visual: b.visual }, ...(b.shots ?? [])];
    list.forEach((sh, i) => {
      const background = backgroundOf(doc, sh.visual);
      const key = background ? JSON.stringify(background) : "";
      const start = b.start + sh.at;
      const end = i + 1 < list.length ? b.start + list[i + 1].at : b.end;
      const run = out[out.length - 1];
      if (key && key === last && run && Math.abs(run.end - start) < 0.05) run.end = end;
      else if (background) out.push({ start, end, background });
      last = key;
    });
  }
  return out;
}

export function backdropHTML(c: Ctx, b: Background, start: number): string {
  const colour = b.color && b.color !== "grid" ? b.color : "#000000";
  const media = b.asset ? mediaTag(c, b.asset, "fg fit-cover", start) : "";
  const dim = media && b.dim ? `<div class="full" style="background:#000;opacity:${b.dim}"></div>` : "";
  return `<div class="full" style="background:${esc(colour)}">${media}${dim}</div>`;
}

// Shots that leave the background visible behind their words.
const OPEN = new Set(["plain", "title", "kinetic", "keyword", "emoji", "counter", "logo", "diagram", "code"]);

/** Free text with no colour of its own turns dark where it lies on a light background. */
export function darkText(doc: Doc, beat: Doc["beats"][number], o: Overlay): boolean {
  if (o.type !== "text" || o.color || o.fill || o.outline) return false;
  const list = [{ at: 0, visual: beat.visual }, ...(beat.shots ?? [])];
  const under = list.findLast((s) => s.at <= (o.at ?? 0) + 1e-3) ?? list[0];
  return OPEN.has(under.visual.type) && isLight(doc, backgroundOf(doc, under.visual));
}
