// The program monitor: Mascut's renderer (the same code the export uses)
// mounted at full size and scaled down to fit. Click selects what is under
// the pointer; drag moves an overlay; the corner handle resizes it;
// double-click edits text in place. Every change is one edit through Go.

import {
  BookmarkSimple,
  FastForward,
  Pause,
  Play,
  Rewind,
  SkipBack,
  SkipForward,
  SquaresFour,
} from "@phosphor-icons/react";
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { Textarea } from "@/components/ui/textarea";
import { Api, errorText } from "../lib/api";
import { type EditInput, lookup, type PPlan, type Ref, refKey } from "../lib/editor";
import { type Playhead, tc } from "../lib/playhead";
import { type Doc, mount, type Player as RPlayer } from "../renderer";
import { layoutFor } from "../renderer/layout";

// Transport lets the timeline's toolbar play and pause this preview.
export type Transport = { toggle: () => void; seek: (time: number) => void };

type Props = {
  doc: Doc;
  playhead: Playhead;
  onPlaying: (playing: boolean) => void;
  transport: React.MutableRefObject<Transport | null>;
  plan: PPlan;
  selection: Ref | null;
  onSelect: (r: Ref | null) => void;
  onEdit: (e: EditInput) => void;
  title: string;
  playing: boolean;
};

const TEXT_OVERLAYS = new Set(["sticker", "label", "emoji", "pointer"]);
const TEXT_SHOTS = new Set(["title", "kinetic", "keyword"]);
const SNAP = 1.5; // % of the frame

function parseRef(s: string | null): Ref | null {
  if (!s) return null;
  const [beat, kind, i] = s.split(":");
  if (kind !== "shot" && kind !== "overlay") return null;
  return { beat, kind, index: Number(i) };
}

type Rect = { left: number; top: number; width: number; height: number };
type Drag =
  | {
      mode: "move";
      ref: Ref;
      el: HTMLElement;
      arrow: boolean;
      x0: number;
      y0: number;
      cx: number;
      cy: number;
      dx: number;
      dy: number;
      moved: boolean;
    }
  | {
      mode: "scale";
      ref: Ref;
      el: HTMLElement;
      image: boolean;
      base: number;
      cx: number;
      cy: number;
      d0: number;
      k: number;
    };

// Where the preview loads media from: a loopback server, because the Linux
// web view cannot stream audio or video from the app's own scheme. Falls
// back to /studio/ (the browser dev server, tests).
let mediaBase: Promise<string> | null = null;
function loadMediaBase(): Promise<string> {
  mediaBase ??= Api.MediaBase().catch(() => "/studio/");
  return mediaBase;
}

// GSAP is a classic script (UMD); load it once from the preview bundle the
// Go side serves, the same file the export page uses.
let gsapLoaded: Promise<void> | null = null;
function loadGsap(): Promise<void> {
  if ("gsap" in window) return Promise.resolve();
  gsapLoaded ??= new Promise((res, rej) => {
    const s = document.createElement("script");
    s.src = "/studio/assets/gsap.min.js";
    s.onload = () => res();
    s.onerror = () => rej(new Error("could not load GSAP"));
    document.head.append(s);
  });
  return gsapLoaded;
}

export default function Player({
  doc,
  playhead,
  onPlaying,
  transport,
  plan,
  selection,
  onSelect,
  onEdit,
  title,
  playing,
}: Props) {
  const box = useRef<HTMLDivElement>(null);
  const stage = useRef<HTMLDivElement>(null);
  const player = useRef<RPlayer | null>(null);
  const wantsPlayback = useRef(false);
  const seekFrame = useRef(0);
  const pendingSeek = useRef(0);
  const [previewError, setPreviewError] = useState("");
  const [scale, setScale] = useState(0.3);
  const [guides, setGuides] = useState(false);
  const frame = useRef<HTMLDivElement>(null);
  const [selBox, setSelBox] = useState<Rect | null>(null);
  const [hover, setHover] = useState<Rect | null>(null);
  const [snapLines, setSnapLines] = useState<{ x: boolean; y: boolean }>({ x: false, y: false });
  const drag = useRef<Drag | null>(null);
  const [editing, setEditing] = useState<{ ref: Ref; field: string; value: string; box: Rect } | null>(null);
  const [mounted, setMounted] = useState(0);
  const L = layoutFor(doc.width, doc.height);
  const latest = useRef(doc);
  latest.current = doc;
  // Bumped when a change is too broad to patch into the running preview.
  const [build, setBuild] = useState(0);

  // An edit patches the preview in place; only scenes that changed rebuild.
  useEffect(() => {
    const p = player.current;
    if (!p) return;
    if (p.update(doc)) setMounted((n) => n + 1);
    else setBuild((n) => n + 1);
  }, [doc]);

  // biome-ignore lint/correctness/useExhaustiveDependencies: build asks for a fresh mount
  useEffect(() => {
    const el = stage.current;
    if (!el) return;
    let p: RPlayer | null = null;
    let gone = false;
    setPreviewError("");
    void Promise.all([loadGsap(), loadMediaBase()])
      .then(async ([, base]) => {
        if (gone) return;
        const shown = latest.current;
        const pl = mount(el, shown, { mode: "preview", base, onError: setPreviewError });
        p = pl;
        player.current = pl;
        pl.onTime = (t) => playhead.set(t);
        pl.onPlaying = (playing) => {
          wantsPlayback.current = playing;
          onPlaying(playing);
        };
        await pl.seek(playhead.time);
        if (gone) return;
        if (latest.current !== shown && !pl.update(latest.current)) return setBuild((n) => n + 1);
        if (wantsPlayback.current && playhead.time < latest.current.duration) pl.play();
        else {
          wantsPlayback.current = false;
          onPlaying(false);
        }
        setMounted((n) => n + 1);
      })
      .catch((err) => {
        if (!gone) {
          setPreviewError(errorText(err));
          onPlaying(false);
        }
      });
    return () => {
      gone = true;
      cancelAnimationFrame(seekFrame.current);
      seekFrame.current = 0;
      p?.destroy();
      player.current = null;
    };
  }, [build, onPlaying, playhead]);

  const seek = (time: number) => {
    pendingSeek.current = time;
    if (seekFrame.current) return;
    seekFrame.current = requestAnimationFrame(() => {
      seekFrame.current = 0;
      void player.current?.seek(pendingSeek.current);
    });
  };

  // Fit the stage into the available space.
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    const fit = () => setScale(Math.min(el.clientWidth / doc.width, el.clientHeight / doc.height));
    fit();
    const ro = new ResizeObserver(fit);
    ro.observe(el);
    return () => ro.disconnect();
  }, [doc.width, doc.height]);

  // Client rect → frame-relative pixels.
  const rel = useCallback((r: DOMRect): Rect | null => {
    const f = frame.current?.getBoundingClientRect();
    if (!f) return null;
    return { left: r.left - f.left, top: r.top - f.top, width: r.width, height: r.height };
  }, []);

  // Keep the selection box on the selected item as time and layout change.
  // biome-ignore lint/correctness/useExhaustiveDependencies: recompute on these
  useEffect(() => {
    const id = requestAnimationFrame(() => {
      const p = player.current;
      const r = selection && selection.kind !== "beat" ? p?.box(refKey(selection)) : null;
      setSelBox(r ? rel(r) : null);
    });
    return () => cancelAnimationFrame(id);
  }, [selection, scale, mounted, rel]);

  const objOf = (r: Ref) => lookup(plan, r) ?? {};

  const onDown = (e: React.PointerEvent) => {
    if (e.button !== 0 || editing) return;
    const p = player.current;
    if (!p) return;
    const ref = parseRef(p.hit(e.clientX, e.clientY));
    onSelect(ref);
    if (ref?.kind !== "overlay") return;
    const o = objOf(ref);
    if (o.type === "nametag") return;
    const el = p.element(refKey(ref));
    const b = p.box(refKey(ref));
    const f = frame.current?.getBoundingClientRect();
    if (!el || !b || !f) return;
    const arrow = o.type === "arrow";
    const cx = arrow ? Number(o.x ?? 50) : ((b.left + b.width / 2 - f.left) / f.width) * 100;
    const cy = arrow ? Number(o.y ?? 50) : ((b.top + b.height / 2 - f.top) / f.height) * 100;
    drag.current = {
      mode: "move",
      ref,
      el,
      arrow,
      x0: e.clientX,
      y0: e.clientY,
      cx,
      cy,
      dx: 0,
      dy: 0,
      moved: false,
    };
    try {
      (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    } catch {
      // synthetic pointer
    }
  };

  const onScaleDown = (e: React.PointerEvent) => {
    e.stopPropagation();
    const p = player.current;
    if (!p || !selection || selection.kind !== "overlay") return;
    const el = p.element(refKey(selection));
    const b = p.box(refKey(selection));
    if (!el || !b) return;
    const o = objOf(selection);
    const image = o.type === "image";
    const base = Number(o.scale ?? (image ? 30 : 100));
    const cx = b.left + b.width / 2;
    const cy = b.top + b.height / 2;
    drag.current = {
      mode: "scale",
      ref: selection,
      el,
      image,
      base,
      cx,
      cy,
      d0: Math.hypot(e.clientX - cx, e.clientY - cy) || 1,
      k: 1,
    };
    try {
      (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    } catch {
      // synthetic pointer
    }
  };

  const onMove = (e: React.PointerEvent) => {
    const d = drag.current;
    const p = player.current;
    const f = frame.current?.getBoundingClientRect();
    if (!p || !f) return;
    if (!d) {
      const ref = p.hit(e.clientX, e.clientY);
      const r = ref && ref !== (selection ? refKey(selection) : "") ? p.box(ref) : null;
      setHover(r ? rel(r) : null);
      return;
    }
    if (d.mode === "move") {
      let dx = ((e.clientX - d.x0) / f.width) * 100;
      let dy = ((e.clientY - d.y0) / f.height) * 100;
      d.moved = d.moved || Math.abs(e.clientX - d.x0) + Math.abs(e.clientY - d.y0) > 3;
      if (!d.moved) return;
      let sx = false;
      let sy = false;
      if (!e.altKey && !d.arrow) {
        if (Math.abs(d.cx + dx - 50) < SNAP) {
          dx = 50 - d.cx;
          sx = true;
        }
        if (Math.abs(d.cy + dy - 50) < SNAP) {
          dy = 50 - d.cy;
          sy = true;
        }
      }
      setSnapLines({ x: sx, y: sy });
      d.dx = dx;
      d.dy = dy;
      if (d.arrow) {
        d.el.style.translate = `${(dx / 100) * doc.width}px ${(dy / 100) * doc.height}px`;
      } else {
        d.el.style.left = `${d.cx + dx}%`;
        d.el.style.top = `${d.cy + dy}%`;
      }
    } else {
      d.k = Math.max(0.2, Math.hypot(e.clientX - d.cx, e.clientY - d.cy) / d.d0);
      if (d.image) d.el.style.width = `${d.base * d.k}%`;
      else {
        const inner = d.el.querySelector<HTMLElement>(":scope > .ovk");
        if (inner) inner.style.transform = `scale(${(d.base * d.k) / 100})`;
      }
    }
    const r = p.box(refKey(d.ref));
    if (r) setSelBox(rel(r));
  };

  const onUp = () => {
    const d = drag.current;
    drag.current = null;
    setSnapLines({ x: false, y: false });
    if (!d) return;
    const r1 = (v: number) => Math.round(v * 10) / 10;
    if (d.mode === "move") {
      if (!d.moved) return;
      const o = objOf(d.ref);
      const value: Record<string, number> = { x: r1(d.cx + d.dx), y: r1(d.cy + d.dy) };
      if (d.arrow) {
        value.tx = r1(Number(o.tx ?? 50) + d.dx);
        value.ty = r1(Number(o.ty ?? 50) + d.dy);
      }
      onEdit({ op: "set", ref: d.ref, value });
    } else if (Math.abs(d.k - 1) > 0.02) {
      onEdit({ op: "set", ref: d.ref, field: "scale", value: Math.round(d.base * d.k) });
    }
  };

  const onDouble = (e: React.MouseEvent) => {
    const p = player.current;
    if (!p) return;
    const ref = parseRef(p.hit(e.clientX, e.clientY));
    if (!ref) return;
    const o = objOf(ref);
    const type = String(o.type ?? "");
    const ok = ref.kind === "overlay" ? TEXT_OVERLAYS.has(type) || type === "nametag" : TEXT_SHOTS.has(type);
    if (!ok) return;
    const field = type === "emoji" && ref.kind === "shot" ? "emoji" : "text";
    const b = p.box(refKey(ref));
    const box = b ? rel(b) : null;
    if (!box) return;
    const shot = ref.kind === "shot";
    setEditing({
      ref,
      field,
      value: String(o[field] ?? ""),
      box: shot
        ? { left: box.width * 0.15, top: box.height * 0.42, width: box.width * 0.7, height: 44 }
        : box,
    });
  };

  const finishEdit = (commit: boolean) => {
    const ed = editing;
    setEditing(null);
    if (!ed || !commit) return;
    const before = String(objOf(ed.ref)[ed.field] ?? "");
    if (ed.value !== before)
      onEdit({ op: "set", ref: ed.ref, field: ed.field, value: ed.value === "" ? null : ed.value });
  };

  const selType = selection ? String(objOf(selection).type ?? "") : "";
  const scalable = selection?.kind === "overlay" && (TEXT_OVERLAYS.has(selType) || selType === "image");

  const toggle = () => {
    const p = player.current;
    wantsPlayback.current = !wantsPlayback.current;
    if (p) {
      if (wantsPlayback.current) p.play();
      else p.pause();
    } else {
      onPlaying(wantsPlayback.current);
    }
  };
  transport.current = { toggle, seek };

  // Space plays and pauses (unless typing in a field).
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement;
      if (e.defaultPrevented || target.closest("[role=menu], [role=tablist]")) return;
      const tag = target.tagName;
      if (e.code === "Space" && tag !== "INPUT" && tag !== "TEXTAREA" && tag !== "SELECT") {
        e.preventDefault();
        toggle();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  return (
    <section className="player" aria-label="Program monitor">
      <div className="panel-heading">
        <span className="panel-tab" aria-current="true">
          Program: {title}
        </span>
        <span className="panel-detail">
          {doc.width} × {doc.height} · {doc.fps} fps
        </span>
      </div>
      {previewError && (
        <p className="preview-error" role="status">
          {previewError}
        </p>
      )}
      <div className="player-box" ref={box}>
        {/* biome-ignore lint/a11y/noStaticElementInteractions: pointer editing in the monitor; the timeline and inspector cover the keyboard */}
        <div
          className="player-frame"
          ref={frame}
          style={{ width: doc.width * scale, height: doc.height * scale }}
          onPointerDown={onDown}
          onPointerMove={onMove}
          onPointerUp={onUp}
          onPointerLeave={() => setHover(null)}
          onDoubleClick={onDouble}
        >
          <div
            ref={stage}
            style={{
              width: doc.width,
              height: doc.height,
              // zoom, not transform: the picture is painted at the size it is
              // seen, not at 1920x1080 and then shrunk.
              zoom: scale,
            }}
          />
          {hover && !drag.current && <div className="pm-hover" style={hover} />}
          {selBox && (
            <div className={`pm-sel ${selection?.kind === "shot" ? "pm-sel-shot" : ""}`} style={selBox}>
              {scalable && (
                <div
                  className="pm-handle"
                  title="Drag to resize"
                  onPointerDown={onScaleDown}
                  onPointerMove={onMove}
                  onPointerUp={onUp}
                />
              )}
            </div>
          )}
          {snapLines.x && <div className="pm-snap pm-snap-x" />}
          {snapLines.y && <div className="pm-snap pm-snap-y" />}
          {editing && (
            <Textarea
              className="pm-edit"
              autoFocus
              style={{ ...editing.box, minWidth: 160, minHeight: 40 }}
              value={editing.value}
              onChange={(e) => setEditing({ ...editing, value: e.target.value })}
              onPointerDown={(e) => e.stopPropagation()}
              onBlur={() => finishEdit(true)}
              onKeyDown={(e) => {
                e.stopPropagation();
                if (e.key === "Enter" && !e.shiftKey) {
                  e.preventDefault();
                  finishEdit(true);
                }
                if (e.key === "Escape") finishEdit(false);
              }}
            />
          )}
          {guides && (
            <div
              className="safe-guide"
              style={{
                top: L.safe.top * scale,
                right: L.safe.right * scale,
                bottom: L.safe.bottom * scale,
                left: L.safe.left * scale,
              }}
              title="Keep text inside: platform buttons and captions cover the rest"
            />
          )}
        </div>
      </div>
      <MonitorControls
        playhead={playhead}
        duration={doc.duration}
        fps={doc.fps}
        playing={playing}
        onToggle={toggle}
        onSeek={(t) => {
          const next = Math.max(0, Math.min(doc.duration, t));
          playhead.set(next);
          seek(next);
        }}
        onMarker={() => onEdit({ op: "mark", t: playhead.time })}
        extra={
          <button
            type="button"
            className="mc-btn"
            aria-pressed={guides}
            onClick={() => setGuides((g) => !g)}
            title="Safe-area guides"
            aria-label="Safe-area guides"
          >
            <SquaresFour size={17} weight={guides ? "fill" : "regular"} />
          </button>
        }
      />
    </section>
  );
}

// The monitor's footer: timecode, a mini scrubber, and the transport buttons.
// It follows the playhead through refs, so playback never re-renders React.
export function MonitorControls({
  playhead,
  duration,
  fps,
  playing,
  onToggle,
  onSeek,
  onMarker,
  extra,
}: {
  playhead: Playhead;
  duration: number;
  fps: number;
  playing: boolean;
  onToggle: () => void;
  onSeek: (t: number) => void;
  onMarker?: () => void;
  extra?: React.ReactNode;
}) {
  const time = useRef<HTMLSpanElement>(null);
  const knob = useRef<HTMLSpanElement>(null);
  const bar = useRef<HTMLDivElement>(null);
  useEffect(
    () =>
      playhead.subscribe((t) => {
        if (time.current) time.current.textContent = tc(t, fps);
        if (knob.current) knob.current.style.left = `${(100 * t) / Math.max(duration, 0.001)}%`;
      }),
    [playhead, fps, duration],
  );
  const at = (x: number) => {
    const r = bar.current?.getBoundingClientRect();
    if (!r) return 0;
    return Math.max(0, Math.min(1, (x - r.left) / r.width)) * duration;
  };
  const frame = 1 / fps;
  const ticks = Math.min(60, Math.max(4, Math.floor(duration)));
  return (
    <div className="mc">
      <div className="mc-row">
        <span ref={time} className="mc-time" role="timer" aria-label="Playhead time">
          {tc(playhead.time, fps)}
        </span>
        <span className="mc-fit">Fit</span>
        <span className="mc-spacer" />
        <span className="mc-total" title="Duration">
          {tc(duration, fps)}
        </span>
      </div>
      <div
        ref={bar}
        className="mc-scrub"
        onPointerDown={(e) => {
          e.currentTarget.setPointerCapture(e.pointerId);
          onSeek(at(e.clientX));
        }}
        onPointerMove={(e) => {
          if (e.buttons === 1) onSeek(at(e.clientX));
        }}
      >
        <span className="mc-ticks" style={{ backgroundSize: `${100 / ticks}% 100%` }} aria-hidden="true" />
        <span ref={knob} className="mc-knob" />
      </div>
      <div className="mc-transport">
        {onMarker && (
          <button
            type="button"
            className="mc-btn"
            title="Add marker (M)"
            aria-label="Add marker"
            onClick={onMarker}
          >
            <BookmarkSimple size={16} weight="fill" />
          </button>
        )}
        <span className="mc-gap" />
        <button
          type="button"
          className="mc-btn"
          title="Go to start (Home)"
          aria-label="Go to start"
          onClick={() => onSeek(0)}
        >
          <SkipBack size={16} weight="fill" />
        </button>
        <button
          type="button"
          className="mc-btn"
          title="Step back one frame (←)"
          aria-label="Step back one frame"
          onClick={() => onSeek(playhead.time - frame)}
        >
          <Rewind size={16} weight="fill" />
        </button>
        <button
          type="button"
          className="mc-btn mc-play"
          title="Play / pause (Space)"
          aria-label={playing ? "Pause" : "Play"}
          onClick={onToggle}
        >
          {playing ? <Pause size={18} weight="fill" /> : <Play size={18} weight="fill" />}
        </button>
        <button
          type="button"
          className="mc-btn"
          title="Step forward one frame (→)"
          aria-label="Step forward one frame"
          onClick={() => onSeek(playhead.time + frame)}
        >
          <FastForward size={16} weight="fill" />
        </button>
        <button
          type="button"
          className="mc-btn"
          title="Go to end (End)"
          aria-label="Go to end"
          onClick={() => onSeek(duration)}
        >
          <SkipForward size={16} weight="fill" />
        </button>
        <span className="mc-gap" />
        {extra}
      </div>
    </div>
  );
}

export function fmt(t: number): string {
  const m = Math.floor(t / 60);
  const s = t - m * 60;
  return `${m}:${s.toFixed(2).padStart(5, "0")}`;
}
