// Direct editing on the video, the way Figma does it: a border with handles,
// drag to move, corners to resize, sides to change the wrap width, a round
// handle to rotate, double-click to type. While the pointer moves nothing goes
// through React or Go: the item's own style and the border are moved, at most
// once per screen refresh. Letting go makes one edit.

import { useCallback, useEffect, useRef } from "react";
import { type EditInput, lookup, type PPlan, type Ref, refKey } from "../lib/editor";
import type { Playhead } from "../lib/playhead";
import type { Player as RPlayer } from "../renderer";
import { MOVABLE, placeStyle } from "../renderer/scenes";

declare const gsap: { getProperty(el: Element, name: string): number | string };

const SNAP_PX = 6;
const SCALED = new Set(["text", "sticker", "label", "emoji", "pointer", "image"]);

type Obj = Record<string, unknown>;
type Kind = "text" | "scaled" | "shot" | "fixed" | "arrow";
// The item's box in frame pixels: centre, size before rotation, rotation.
type Geo = { cx: number; cy: number; w: number; h: number; rot: number };
type Drag = {
  how: string; // move | rotate | a handle: nw n ne e se s sw w
  ref: Ref;
  el: HTMLElement;
  kind: Kind;
  obj: Obj;
  from: Geo;
  now: Geo;
  k: number;
  x0: number;
  y0: number;
  moved: boolean;
  xs: number[]; // lines to snap to
  ys: number[];
};

const r1 = (v: number) => Math.round(v * 10) / 10;
const num = (v: unknown, or: number) => (typeof v === "number" ? v : or);

export function parseRef(s: string | null): Ref | null {
  if (!s) return null;
  const [beat, kind, i] = s.split(":");
  if (kind !== "shot" && kind !== "overlay") return null;
  return { beat, kind, index: Number(i) };
}

const kindOf = (ref: Ref, o: Obj): Kind => {
  const t = String(o.type ?? "");
  if (ref.kind === "shot") return MOVABLE.has(t) ? "shot" : "fixed";
  if (t === "text") return "text";
  if (t === "arrow") return "arrow";
  return SCALED.has(t) ? "scaled" : "fixed";
};

export function useCanvas(p: {
  player: React.MutableRefObject<RPlayer | null>;
  plan: PPlan;
  selection: Ref | null;
  scale: number; // frame pixels per video pixel
  shown: number; // changes when the preview has drawn a new document
  playing: boolean;
  playhead: Playhead;
  onSelect: (r: Ref | null) => void;
  onEdit: (e: EditInput) => void;
  // Text that is not a free text layer is typed in a small field instead.
  onField: (ref: Ref, field: string, value: string, box: DOMRect) => void;
}) {
  const frame = useRef<HTMLDivElement>(null);
  const border = useRef<HTMLDivElement>(null);
  const hover = useRef<HTMLDivElement>(null);
  const lineX = useRef<HTMLDivElement>(null);
  const lineY = useRef<HTMLDivElement>(null);
  const drag = useRef<Drag | null>(null);
  const typing = useRef<{ ref: Ref; span: HTMLElement; before: string } | null>(null);
  const typeNext = useRef(false);
  const inCanvas = useRef(false); // the last click was on the video
  const raf = useRef(0);
  const last = useRef<{ x: number; y: number; alt: boolean; shift: boolean } | null>(null);
  const props = useRef(p);
  props.current = p;

  const objOf = (r: Ref): Obj => lookup(props.current.plan, r) ?? {};

  const measure = useCallback((ref: Ref): Geo | null => {
    const pl = props.current.player.current;
    const f = frame.current?.getBoundingClientRect();
    const el = pl?.element(refKey(ref));
    const b = pl?.box(refKey(ref));
    if (!f || !el || !b) return null;
    const g: Geo = {
      cx: b.left + b.width / 2 - f.left,
      cy: b.top + b.height / 2 - f.top,
      w: b.width,
      h: b.height,
      rot: 0,
    };
    const o = lookup(props.current.plan, ref) ?? {};
    const kind = kindOf(ref, o);
    if (kind === "text" || kind === "scaled") {
      const root = el.closest<HTMLElement>("[data-mr]");
      const ratio = f.width / (root?.offsetWidth || f.width);
      const k = kind === "scaled" && o.type !== "image" ? num(o.scale, 100) / 100 : 1;
      g.w = el.offsetWidth * ratio * k;
      g.h = el.offsetHeight * ratio * k;
      g.rot = Number(gsap.getProperty(el, "rotation")) || 0;
    }
    return g;
  }, []);

  const draw = useCallback((g: Geo | null, kind?: Kind) => {
    const el = border.current;
    if (!el) return;
    if (!g) {
      el.style.display = "none";
      return;
    }
    if (kind) el.dataset.kind = kind;
    el.style.display = "block";
    el.style.width = `${g.w}px`;
    el.style.height = `${g.h}px`;
    el.style.transform = `translate(${g.cx - g.w / 2}px, ${g.cy - g.h / 2}px) rotate(${g.rot}deg)`;
  }, []);

  const refresh = useCallback(() => {
    if (drag.current) return;
    const { selection, playing, plan } = props.current;
    if (!selection || playing || (selection.kind !== "shot" && selection.kind !== "overlay"))
      return draw(null);
    draw(measure(selection), kindOf(selection, lookup(plan, selection) ?? {}));
  }, [draw, measure]);

  // ---- typing on the video ----
  const type = useCallback(
    (ref: Ref) => {
      const el = props.current.player.current?.element(refKey(ref));
      const span = el?.querySelector<HTMLElement>("span");
      if (!span || typing.current) return false;
      const before = span.textContent ?? "";
      typing.current = { ref, span, before };
      span.contentEditable = "plaintext-only";
      if (span.contentEditable !== "plaintext-only") span.contentEditable = "true";
      span.spellcheck = false;
      span.style.setProperty("-webkit-user-select", "text");
      span.style.userSelect = "text";
      span.style.outline = "none";
      span.style.cursor = "text";
      span.style.minWidth = "0.3em";
      if (border.current) border.current.dataset.typing = "";
      const end = (keep: boolean) => {
        if (!typing.current) return;
        typing.current = null;
        span.removeEventListener("blur", onBlur);
        span.removeEventListener("keydown", onKey);
        span.removeEventListener("input", refresh);
        span.contentEditable = "false";
        span.style.cursor = "";
        if (border.current) delete border.current.dataset.typing;
        const text = span.innerText.replace(/\n$/, "");
        if (!keep) span.textContent = before;
        else if (text.trim() === "") props.current.onEdit({ op: "delete", ref });
        else if (text !== before) props.current.onEdit({ op: "set", ref, field: "text", value: text });
        window.getSelection()?.removeAllRanges();
        refresh();
      };
      const onBlur = () => end(true);
      const onKey = (e: KeyboardEvent) => {
        e.stopPropagation(); // the editor's shortcuts must not see typing
        if (e.key === "Escape" || (e.key === "Enter" && (e.ctrlKey || e.metaKey))) {
          e.preventDefault();
          end(true);
        }
      };
      span.addEventListener("blur", onBlur);
      span.addEventListener("keydown", onKey);
      span.addEventListener("input", refresh);
      span.focus();
      window.getSelection()?.selectAllChildren(span);
      refresh();
      return true;
    },
    [refresh],
  );

  // Follow the selection, the layout and new documents.
  // biome-ignore lint/correctness/useExhaustiveDependencies: measured again when these change
  useEffect(() => {
    const id = requestAnimationFrame(() => {
      refresh();
      const s = props.current.selection;
      if (typeNext.current && s?.kind === "overlay" && objOf(s).type === "text" && type(s))
        typeNext.current = false;
    });
    return () => cancelAnimationFrame(id);
  }, [p.selection, p.scale, p.shown, p.playing, refresh, type]);

  // The border goes while time moves and comes back when it rests.
  useEffect(() => {
    let timer = 0;
    let at = p.playhead.time;
    const stop = p.playhead.subscribe((t) => {
      if (t === at) return;
      at = t;
      if (typing.current || drag.current) return;
      if (border.current) border.current.style.display = "none";
      clearTimeout(timer);
      timer = window.setTimeout(refresh, 90);
    });
    return () => {
      clearTimeout(timer);
      stop();
    };
  }, [p.playhead, refresh]);

  // ---- pointer ----
  const lines = (g: Geo) => {
    const a = (g.rot * Math.PI) / 180;
    const w = (Math.abs(Math.cos(a)) * g.w + Math.abs(Math.sin(a)) * g.h) / 2;
    const h = (Math.abs(Math.sin(a)) * g.w + Math.abs(Math.cos(a)) * g.h) / 2;
    return { x: [g.cx, g.cx - w, g.cx + w], y: [g.cy, g.cy - h, g.cy + h] };
  };

  const begin = (e: React.PointerEvent, how: string, ref: Ref) => {
    const pl = p.player.current;
    const el = pl?.element(refKey(ref));
    const from = measure(ref);
    const f = frame.current;
    if (!pl || !el || !from || !f) return;
    const obj = objOf(ref);
    const kind = kindOf(ref, obj);
    if (kind === "fixed") return;
    const xs = [f.clientWidth / 2, 0, f.clientWidth];
    const ys = [f.clientHeight / 2, 0, f.clientHeight];
    const beat = p.plan.beats.find((b) => b.id === ref.beat);
    (beat?.overlays ?? []).forEach((o, index) => {
      const other: Ref = { beat: ref.beat, kind: "overlay", index };
      if (refKey(other) === refKey(ref) || o.type === "arrow") return;
      const g = measure(other);
      if (!g) return;
      const l = lines(g);
      xs.push(...l.x);
      ys.push(...l.y);
    });
    drag.current = {
      how,
      ref,
      el,
      kind,
      obj,
      from,
      now: from,
      k: 1,
      x0: e.clientX,
      y0: e.clientY,
      moved: false,
      xs,
      ys,
    };
    if (hover.current) hover.current.style.display = "none";
    draw(from, kind);
    try {
      frame.current?.setPointerCapture(e.pointerId);
    } catch {
      // synthetic pointer
    }
  };

  const guide = (x: number | null, y: number | null) => {
    if (lineX.current) {
      lineX.current.style.display = x === null ? "none" : "block";
      if (x !== null) lineX.current.style.transform = `translateX(${x}px)`;
    }
    if (lineY.current) {
      lineY.current.style.display = y === null ? "none" : "block";
      if (y !== null) lineY.current.style.transform = `translateY(${y}px)`;
    }
  };

  // Put the item where the drag says, by style only.
  const show = (d: Drag) => {
    const { from, now, kind, obj, el } = d;
    const s = p.scale;
    const mx = (now.cx - from.cx) / s;
    const my = (now.cy - from.cy) / s;
    if (kind === "shot") {
      const place = el.querySelector<HTMLElement>(".place");
      if (place) place.style.transform = placeStyle(shotPlace(d));
      return;
    }
    el.style.translate = `${mx}px ${my}px`;
    if (kind === "arrow") return;
    const inner = el.querySelector<HTMLElement>(":scope > .ovk");
    const base = kind === "scaled" && obj.type !== "image" ? num(obj.scale, 100) / 100 : 1;
    if (inner) inner.style.transform = `rotate(${now.rot - from.rot}deg) scale(${base * d.k})`;
  };

  const shotPlace = (d: Drag) => {
    const f = frame.current;
    const w = f?.clientWidth || 1;
    const h = f?.clientHeight || 1;
    return {
      dx: r1(num(d.obj.dx, 0) + ((d.now.cx - d.from.cx) / w) * 100),
      dy: r1(num(d.obj.dy, 0) + ((d.now.cy - d.from.cy) / h) * 100),
      scale: Math.round(num(d.obj.scale, 100) * d.k),
      rot: num(d.obj.rot, 0) + Math.round(d.now.rot - d.from.rot),
    };
  };

  const step = () => {
    raf.current = 0;
    const m = last.current;
    const f = frame.current;
    const pl = p.player.current;
    if (!m || !f || !pl) return;
    const d = drag.current;
    if (!d) {
      const el = hover.current;
      if (!el) return;
      const ref = p.playing || typing.current ? null : pl.hit(m.x, m.y);
      const r = ref && ref !== (p.selection ? refKey(p.selection) : "") ? pl.box(ref) : null;
      if (!r) {
        el.style.display = "none";
        return;
      }
      const o = f.getBoundingClientRect();
      el.style.display = "block";
      el.style.width = `${r.width}px`;
      el.style.height = `${r.height}px`;
      el.style.transform = `translate(${r.left - o.left}px, ${r.top - o.top}px)`;
      return;
    }
    const dx = m.x - d.x0;
    const dy = m.y - d.y0;
    d.moved ||= Math.abs(dx) + Math.abs(dy) > 3;
    if (!d.moved) return;
    const g = d.from;
    if (d.how === "move") {
      const now = { ...g, cx: g.cx + dx, cy: g.cy + dy };
      let sx: number | null = null;
      let sy: number | null = null;
      if (!m.alt && d.kind !== "arrow") {
        const near = (mine: number[], to: number[]) => {
          let best = { by: 0, line: null as number | null, far: SNAP_PX };
          for (const a of mine)
            for (const b of to)
              if (Math.abs(b - a) < best.far) best = { by: b - a, line: b, far: Math.abs(b - a) };
          return best;
        };
        const l = lines(now);
        const x = near(l.x, d.xs);
        const y = near(l.y, d.ys);
        now.cx += x.by;
        now.cy += y.by;
        sx = x.line;
        sy = y.line;
      }
      guide(sx, sy);
      d.now = now;
    } else if (d.how === "rotate") {
      const o = f.getBoundingClientRect();
      const a = (Math.atan2(m.y - o.top - g.cy, m.x - o.left - g.cx) * 180) / Math.PI + 90;
      let rot = ((a + 540) % 360) - 180;
      if (m.shift) rot = Math.round(rot / 15) * 15;
      else if (Math.abs(rot) < 2) rot = 0;
      d.now = { ...g, rot };
    } else {
      // Work in the item's own axes, with the opposite side held still.
      const a = (g.rot * Math.PI) / 180;
      const ux = dx * Math.cos(a) + dy * Math.sin(a);
      const uy = -dx * Math.sin(a) + dy * Math.cos(a);
      const sx = d.how.includes("e") ? 1 : d.how.includes("w") ? -1 : 0;
      const sy = d.how.includes("s") ? 1 : d.how.includes("n") ? -1 : 0;
      let w = g.w;
      let h = g.h;
      if (sx && sy) {
        const along = ((g.w + sx * ux) * g.w + (g.h + sy * uy) * g.h) / (g.w * g.w + g.h * g.h);
        d.k = Math.max(12 / Math.max(g.w, g.h), along);
        w = g.w * d.k;
        h = g.h * d.k;
      } else if (sx && d.kind === "text") {
        w = Math.max(24, g.w + sx * ux);
        const span = d.el.querySelector<HTMLElement>("span");
        if (span) {
          span.style.boxSizing = "border-box";
          span.style.width = `${w / p.scale}px`;
          const root = d.el.closest<HTMLElement>("[data-mr]");
          h = d.el.offsetHeight * (f.clientWidth / (root?.offsetWidth || f.clientWidth));
        }
      } else return;
      const mx = (sx * (w - g.w)) / 2;
      const my = sy ? (sy * (h - g.h)) / 2 : 0;
      d.now = {
        w,
        h,
        rot: g.rot,
        cx: g.cx + mx * Math.cos(a) - my * Math.sin(a),
        cy: g.cy + mx * Math.sin(a) + my * Math.cos(a),
      };
    }
    show(d);
    draw(d.now);
  };

  const commit = (d: Drag) => {
    const f = frame.current;
    if (!f) return;
    const { obj, now, from, kind } = d;
    const x = r1((now.cx / f.clientWidth) * 100);
    const y = r1((now.cy / f.clientHeight) * 100);
    let value: Record<string, number>;
    if (kind === "shot") value = shotPlace(d);
    else if (kind === "arrow") {
      const ax = r1(((now.cx - from.cx) / f.clientWidth) * 100);
      const ay = r1(((now.cy - from.cy) / f.clientHeight) * 100);
      value = {
        x: r1(num(obj.x, 50) + ax),
        y: r1(num(obj.y, 50) + ay),
        tx: r1(num(obj.tx, 50) + ax),
        ty: r1(num(obj.ty, 50) + ay),
      };
    } else if (d.how === "rotate") value = { rot: Math.round(now.rot) };
    else {
      value = { x, y };
      if (d.how.length === 2) {
        if (kind === "text") {
          value.size = Math.max(4, Math.round(num(obj.size, 90) * d.k));
          if (obj.w) value.w = r1(num(obj.w, 0) * d.k);
        } else
          value.scale = Math.max(
            1,
            Math.round(
              num(
                obj.scale,
                obj.type === "image"
                  ? 30
                  : obj.type === "character"
                    ? f.clientHeight > f.clientWidth
                      ? 62
                      : 32
                    : 100,
              ) * d.k,
            ),
          );
      } else if (d.how === "e" || d.how === "w") value.w = r1((now.w / f.clientWidth) * 100);
    }
    const el = d.el;
    void Promise.resolve(p.onEdit({ op: "set", ref: d.ref, value })).then(() =>
      // Saved edits replace the element. If it is still here, saving failed or
      // nothing changed, so put it back.
      window.setTimeout(() => {
        if (!el.isConnected || drag.current) return;
        el.style.translate = "none";
        refresh();
      }, 400),
    );
  };

  const onPointerDown = (e: React.PointerEvent) => {
    if (e.button !== 0) return;
    inCanvas.current = true;
    if (typing.current) {
      if (typing.current.span.contains(e.target as Node)) return; // moving the caret
      typing.current.span.blur();
    }
    const handle = (e.target as HTMLElement).dataset.handle;
    if (handle && p.selection) {
      e.preventDefault();
      return begin(e, handle, p.selection);
    }
    const ref = parseRef(p.player.current?.hit(e.clientX, e.clientY) ?? null);
    p.onSelect(ref);
    if (!ref) return;
    if (ref.kind === "shot") {
      // A shot fills the frame; only its text can be picked up.
      const g = measure(ref);
      const o = frame.current?.getBoundingClientRect();
      if (!g || !o) return;
      if (Math.abs(e.clientX - o.left - g.cx) > g.w / 2 || Math.abs(e.clientY - o.top - g.cy) > g.h / 2)
        return;
    }
    begin(e, "move", ref);
  };

  const onPointerMove = (e: React.PointerEvent) => {
    last.current = { x: e.clientX, y: e.clientY, alt: e.altKey, shift: e.shiftKey };
    raf.current ||= requestAnimationFrame(step);
  };

  const onPointerUp = () => {
    if (raf.current) {
      cancelAnimationFrame(raf.current);
      step();
    }
    const d = drag.current;
    drag.current = null;
    guide(null, null);
    if (d?.moved) commit(d);
  };

  const onDoubleClick = (e: React.MouseEvent) => {
    const pl = p.player.current;
    const ref = parseRef(pl?.hit(e.clientX, e.clientY) ?? null);
    if (!pl || !ref || typing.current) return;
    const o = objOf(ref);
    const t = String(o.type ?? "");
    if (ref.kind === "overlay" && t === "text") {
      type(ref);
      return;
    }
    const texts =
      ref.kind === "overlay" ? "sticker label emoji pointer nametag" : "title kinetic keyword emoji";
    if (!texts.split(" ").includes(t)) return;
    const field = t === "emoji" && ref.kind === "shot" ? "emoji" : "text";
    const b = pl.box(refKey(ref));
    if (b) p.onField(ref, field, String(o[field] ?? ""), b);
  };

  // Arrow keys nudge what was clicked on the video. After a click anywhere
  // else they step through time again.
  useEffect(() => {
    const away = (e: PointerEvent) => {
      if (!frame.current?.contains(e.target as Node)) inCanvas.current = false;
    };
    const key = (e: KeyboardEvent) => {
      const { selection, onEdit, playing } = props.current;
      if (!inCanvas.current || !selection || playing || typing.current || e.altKey || e.ctrlKey || e.metaKey)
        return;
      const by = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key];
      const t = e.target as HTMLElement;
      const f = frame.current;
      if (!by || !f || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName)) return;
      const o = lookup(props.current.plan, selection) ?? {};
      const kind = kindOf(selection, o);
      const g = measure(selection);
      if (!g || (kind !== "text" && kind !== "scaled" && kind !== "shot")) return;
      e.preventDefault();
      e.stopImmediatePropagation();
      const n = e.shiftKey ? 2 : 0.2;
      const value =
        kind === "shot"
          ? { dx: r1(num(o.dx, 0) + by[0] * n), dy: r1(num(o.dy, 0) + by[1] * n) }
          : {
              x: r1((g.cx / f.clientWidth) * 100 + by[0] * n),
              y: r1((g.cy / f.clientHeight) * 100 + by[1] * n),
            };
      onEdit({ op: "set", ref: selection, value });
    };
    window.addEventListener("pointerdown", away, true);
    window.addEventListener("keydown", key, true);
    return () => {
      window.removeEventListener("pointerdown", away, true);
      window.removeEventListener("keydown", key, true);
      cancelAnimationFrame(raf.current);
    };
  }, [measure]);

  return {
    refs: { frame, border, hover, lineX, lineY },
    // Start typing as soon as the text that is being added appears.
    typeSoon: () => {
      typeNext.current = true;
      inCanvas.current = true;
    },
    on: {
      onPointerDown,
      onPointerMove,
      onPointerUp,
      onPointerCancel: onPointerUp,
      onPointerLeave: () => {
        if (hover.current && !drag.current) hover.current.style.display = "none";
      },
      onDoubleClick,
    },
  };
}
