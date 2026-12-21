// The timeline: beats (sentences), shots, overlays, sound effects and the
// narration waveform, in absolute seconds. Drag a block to move it, drag its
// edges to trim, drag between beats to retime them. Snaps to spoken words,
// beat edges, the playhead and other blocks (hold Alt to turn snapping off).
import {
  ArrowsInLineHorizontal,
  MagnetStraight,
  MagnifyingGlassMinus,
  MagnifyingGlassPlus,
  Pause,
  Play,
} from "@phosphor-icons/react";
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import type { gui, transcript, validate } from "../lib/api";
import { type EditInput, type Item, type PPlan, type Ref, refKey, sameRef } from "../lib/editor";

type Props = {
  plan: PPlan;
  items: Item[];
  duration: number;
  time: number;
  voice: gui.Voice | null;
  issues: validate.Issue[];
  selection: Ref | null;
  playing: boolean;
  onToggle: () => void;
  onSeek: (t: number) => void;
  onSelect: (r: Ref | null) => void;
  onEdit: (e: EditInput) => void;
};

type Mode = "move" | "start" | "end";
type Drag = { item: Item; mode: Mode; x0: number; moved: boolean; start: number; end: number };
type EdgeDrag = { beat: string; x0: number; t0: number; t: number; moved: boolean };

const ROW = 30;

// Keep receiving pointer events while dragging outside the element.
function capture(e: React.PointerEvent) {
  try {
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  } catch {
    // synthetic or already-released pointer: dragging still works inside the element
  }
}
const LANE = 24;
const EDGE = 6; // px at each end of a block that trims instead of moving
const SNAP_PX = 8;

export default function Timeline(p: Props) {
  const scroll = useRef<HTMLDivElement>(null);
  const wave = useRef<HTMLCanvasElement>(null);
  const [pps, setPps] = useState(60); // pixels per second
  const [fitted, setFitted] = useState(false);
  const [snap, setSnap] = useState(true);
  const [drag, setDrag] = useState<Drag | null>(null);
  const [edge, setEdge] = useState<EdgeDrag | null>(null);
  const [scrubbing, setScrubbing] = useState(false);
  const width = Math.max(1, p.duration * pps);

  const fit = () => {
    const w = scroll.current?.clientWidth ?? 800;
    setPps(Math.max(4, (w - 24) / Math.max(p.duration, 1)));
  };
  // Fit once when the timeline first has a size.
  // biome-ignore lint/correctness/useExhaustiveDependencies: only on first layout
  useLayoutEffect(() => {
    if (!fitted && scroll.current && p.duration > 0) {
      fit();
      setFitted(true);
    }
  }, [p.duration]);

  const lanes = Math.max(1, ...p.items.filter((i) => i.track === "overlays").map((i) => i.lane + 1));
  const tracks = [
    { id: "beats", label: "Beats", h: ROW },
    { id: "shots", label: "Shots", h: ROW + 8 },
    { id: "overlays", label: "Overlays", h: lanes * LANE + 6 },
    { id: "sfx", label: "Sounds", h: LANE },
    { id: "voice", label: "Voice", h: 48 },
  ];
  const top: Record<string, number> = {};
  let y = 22; // ruler
  for (const t of tracks) {
    top[t.id] = y;
    y += t.h;
  }
  const height = y;

  // Snap targets: word edges, beat edges, the playhead, other blocks.
  const targets = useMemo(() => {
    const out = new Set<number>([0, p.time]);
    for (const w of p.voice?.words ?? []) {
      out.add(w.start);
      out.add(w.end);
    }
    for (const b of p.plan.beats) {
      out.add(b.start);
      out.add(b.end);
    }
    for (const i of p.items) {
      if (drag && sameRef(i.ref, drag.item.ref)) continue;
      out.add(i.start);
      out.add(i.end);
    }
    return [...out];
  }, [p.voice, p.plan, p.items, p.time, drag]);

  const snapTo = (t: number, alt: boolean): number => {
    if (!snap || alt) return t;
    let best = t;
    let dist = SNAP_PX / pps;
    for (const s of targets) {
      const d = Math.abs(s - t);
      if (d < dist) {
        dist = d;
        best = s;
      }
    }
    return best;
  };

  const tAt = (clientX: number) => {
    const el = scroll.current;
    if (!el) return 0;
    const x = clientX - el.getBoundingClientRect().left + el.scrollLeft;
    return Math.max(0, Math.min(p.duration, x / pps));
  };

  // ---- block drags ----
  const onBlockDown = (e: React.PointerEvent, item: Item) => {
    if (e.button !== 0) return;
    e.stopPropagation();
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    let mode: Mode = "move";
    if (item.track !== "sfx") {
      if (e.clientX - r.left < EDGE) mode = "start";
      else if (r.right - e.clientX < EDGE) mode = "end";
    }
    capture(e);
    setDrag({ item, mode, x0: e.clientX, moved: false, start: item.start, end: item.end });
  };

  const onBlockMove = (e: React.PointerEvent) => {
    if (!drag) return;
    const dt = (e.clientX - drag.x0) / pps;
    const moved = drag.moved || Math.abs(e.clientX - drag.x0) > 3;
    const { item, mode } = drag;
    const len = item.end - item.start;
    let start = item.start;
    let end = item.end;
    if (mode === "move") {
      start = Math.max(0, item.start + dt);
      const s1 = snapTo(start, e.altKey);
      const s2 = snapTo(start + len, e.altKey) - len;
      start = Math.abs(s1 - start) <= Math.abs(s2 - start) ? s1 : s2;
      end = start + len;
    } else if (mode === "start") {
      start = Math.min(snapTo(item.start + dt, e.altKey), item.end - 0.2);
    } else {
      end = Math.max(snapTo(item.end + dt, e.altKey), item.start + 0.2);
    }
    setDrag({ ...drag, moved, start, end });
  };

  const onBlockUp = () => {
    if (!drag) return;
    const { item, mode, moved, start, end } = drag;
    setDrag(null);
    if (!moved) {
      p.onSelect(item.ref);
      return;
    }
    if (mode === "move") p.onEdit({ op: "move", ref: item.ref, start });
    else p.onEdit({ op: "trim", ref: item.ref, start, end });
  };

  // ---- beat edges ----
  const onEdgeDown = (e: React.PointerEvent, beat: string, t: number) => {
    e.stopPropagation();
    capture(e);
    setEdge({ beat, x0: e.clientX, t0: t, t, moved: false });
  };
  const onEdgeMove = (e: React.PointerEvent) => {
    if (!edge) return;
    const t = snapTo(edge.t0 + (e.clientX - edge.x0) / pps, e.altKey);
    setEdge({ ...edge, t, moved: edge.moved || Math.abs(e.clientX - edge.x0) > 3 });
  };
  const onEdgeUp = () => {
    if (edge?.moved)
      p.onEdit({ op: "edge", ref: { beat: edge.beat, kind: "beat", index: 0 }, start: edge.t });
    setEdge(null);
  };

  // ---- scrubbing on the ruler ----
  const onRulerDown = (e: React.PointerEvent) => {
    capture(e);
    setScrubbing(true);
    p.onSeek(tAt(e.clientX));
  };

  // Ctrl+wheel zooms around the pointer.
  useEffect(() => {
    const el = scroll.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      if (!e.ctrlKey) return;
      e.preventDefault();
      const x = e.clientX - el.getBoundingClientRect().left;
      const t = (x + el.scrollLeft) / pps;
      const next = Math.max(4, Math.min(800, pps * (e.deltaY < 0 ? 1.2 : 1 / 1.2)));
      setPps(next);
      requestAnimationFrame(() => {
        el.scrollLeft = t * next - x;
      });
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, [pps]);

  // Keep the playhead in view while it moves.
  useEffect(() => {
    const el = scroll.current;
    if (!el || drag || scrubbing) return;
    const x = p.time * pps;
    if (x < el.scrollLeft || x > el.scrollLeft + el.clientWidth - 40) el.scrollLeft = Math.max(0, x - 80);
  }, [p.time, pps, drag, scrubbing]);

  // Narration waveform.
  useEffect(() => {
    const c = wave.current;
    const peaks = p.voice?.peaks ?? [];
    if (!c) return;
    const w = Math.min(Math.ceil(width), 32000);
    c.width = w;
    c.height = 40;
    const g = c.getContext("2d");
    if (!g) return;
    g.clearRect(0, 0, w, 40);
    g.fillStyle = getComputedStyle(c).color;
    const per = 100; // peaks per second (gui.PeaksPerSecond)
    for (let x = 0; x < w; x++) {
      const a = Math.floor((x / pps) * per);
      const b = Math.max(a + 1, Math.floor(((x + 1) / pps) * per));
      let m = 0;
      for (let i = a; i < b && i < peaks.length; i++) m = Math.max(m, peaks[i]);
      const h = Math.max(1, m * 36);
      g.fillRect(x, 20 - h / 2, 1, h);
    }
  }, [p.voice, pps, width]);

  // Ruler ticks: the smallest step that leaves room for a label.
  const step = [0.1, 0.25, 0.5, 1, 2, 5, 10, 30, 60].find((s) => s * pps >= 56) ?? 60;
  const ticks: number[] = [];
  for (let t = 0; t <= p.duration + 1e-6; t += step) ticks.push(Math.round(t * 100) / 100);

  const warned = new Map<string, string[]>();
  for (const i of p.issues) {
    if (!i.beat) continue;
    warned.set(i.beat, [...(warned.get(i.beat) ?? []), `${i.level}: ${i.msg}`]);
  }

  const blockStyle = (it: Item) => {
    const live = drag && sameRef(drag.item.ref, it.ref) ? drag : null;
    const s = live ? live.start : it.start;
    const e = live ? live.end : it.end;
    const yy = top[it.track] + (it.track === "overlays" ? it.lane * LANE + 3 : 3);
    const h = it.track === "shots" ? ROW + 2 : LANE - 4;
    return { left: s * pps, width: Math.max(3, (e - s) * pps - 1), top: yy, height: h };
  };

  const playX = p.time * pps;
  const showWords = pps >= 70;

  return (
    <div className="tl">
      <div className="tl-bar">
        <button
          type="button"
          className="btn icon"
          onClick={p.onToggle}
          title="Play / pause (Space)"
          aria-label={p.playing ? "Pause" : "Play"}
        >
          {p.playing ? <Pause size={14} weight="fill" /> : <Play size={14} weight="fill" />}
        </button>
        <span className="timecode tl-time">
          {clock(p.time)} / {clock(p.duration)}
        </span>
        <span className="bar-sep" />
        <button
          type="button"
          className="btn icon"
          title="Zoom out"
          aria-label="Zoom out"
          onClick={() => setPps((v) => Math.max(4, v / 1.5))}
        >
          <MagnifyingGlassMinus size={14} />
        </button>
        <button type="button" className="btn icon" title="Fit the whole video" aria-label="Fit" onClick={fit}>
          <ArrowsInLineHorizontal size={14} />
        </button>
        <button
          type="button"
          className="btn icon"
          title="Zoom in"
          aria-label="Zoom in"
          onClick={() => setPps((v) => Math.min(800, v * 1.5))}
        >
          <MagnifyingGlassPlus size={14} />
        </button>
        <button
          type="button"
          className="btn icon"
          aria-pressed={snap}
          title="Snap to words, cuts and the playhead (hold Alt to override)"
          aria-label="Snapping"
          onClick={() => setSnap((v) => !v)}
        >
          <MagnetStraight size={14} weight={snap ? "fill" : "regular"} />
        </button>
        <span className="muted tl-hint">
          Drag to move · drag edges to trim · S split · Del delete · Ctrl+Z undo
        </span>
      </div>
      <div className="tl-body">
        <div className="tl-heads" style={{ height }}>
          {tracks.map((t) => (
            <div key={t.id} className="tl-head" style={{ top: top[t.id], height: t.h }}>
              {t.label}
            </div>
          ))}
        </div>
        <div className="tl-scroll" ref={scroll}>
          <div className="tl-canvas" style={{ width, height }}>
            {/* biome-ignore lint/a11y/noStaticElementInteractions: pointer scrubbing; the keyboard moves the playhead too */}
            <div
              className="tl-ruler"
              onPointerDown={onRulerDown}
              onPointerMove={(e) => scrubbing && p.onSeek(tAt(e.clientX))}
              onPointerUp={() => setScrubbing(false)}
            >
              {ticks.map((t) => (
                <span key={t} className="tl-tick" style={{ left: t * pps }}>
                  {step < 1
                    ? t.toFixed(step < 0.5 ? 2 : 1)
                    : `${Math.floor(t / 60)}:${String(Math.floor(t % 60)).padStart(2, "0")}`}
                </span>
              ))}
            </div>
            {p.plan.beats.map((b, i) => {
              const live =
                edge && (edge.beat === b.id || p.plan.beats[i + 1]?.id === edge.beat) ? edge : null;
              const s = live && edge?.beat === b.id ? live.t : b.start;
              const e = live && p.plan.beats[i + 1]?.id === edge?.beat ? live.t : b.end;
              const warns = warned.get(b.id);
              return (
                <button
                  key={b.id}
                  type="button"
                  className="tl-beat"
                  aria-pressed={p.selection?.kind === "beat" && p.selection.beat === b.id}
                  style={{
                    left: s * pps,
                    width: Math.max(2, (e - s) * pps - 1),
                    top: top.beats + 3,
                    height: ROW - 6,
                  }}
                  title={`${b.id}: ${b.text}${b.locked ? "\n(hand-timed)" : ""}${warns ? `\n\n${warns.join("\n")}` : ""}`}
                  onClick={() => p.onSelect({ beat: b.id, kind: "beat", index: 0 })}
                >
                  {warns && <span className="tl-warn" />}
                  {b.locked && <span className="tl-lock">⏷</span>}
                  {b.text}
                </button>
              );
            })}
            {p.plan.beats.slice(1).map((b) => {
              const t = edge?.beat === b.id ? edge.t : b.start;
              return (
                // biome-ignore lint/a11y/noStaticElementInteractions: drag handle between beats
                <div
                  key={`edge-${b.id}`}
                  className="tl-edge"
                  style={{ left: t * pps - 4, top: top.beats, height: top.sfx - top.beats }}
                  title="Drag to retime the sentence boundary (marks both beats hand-timed)"
                  onPointerDown={(e) => onEdgeDown(e, b.id, b.start)}
                  onPointerMove={onEdgeMove}
                  onPointerUp={onEdgeUp}
                />
              );
            })}
            {p.items.map((it) => (
              // biome-ignore lint/a11y/noStaticElementInteractions: pointer editing; selection also works from the preview and keyboard
              <div
                key={refKey(it.ref)}
                className={`tl-block tl-${it.track} t-${it.type}`}
                data-selected={sameRef(p.selection, it.ref) || undefined}
                style={blockStyle(it)}
                title={`${it.type}: ${it.label}`}
                onPointerDown={(e) => onBlockDown(e, it)}
                onPointerMove={onBlockMove}
                onPointerUp={onBlockUp}
              >
                <span className="tl-type">{it.type}</span>
                <span className="tl-label">{it.label}</span>
              </div>
            ))}
            <canvas
              ref={wave}
              className="tl-wave"
              style={{ top: top.voice + 4, width: Math.min(width, 32000), height: 40 }}
            />
            {showWords &&
              (p.voice?.words ?? []).map((w: transcript.Word) => (
                <span
                  key={`${w.start}-${w.text}`}
                  className="tl-word"
                  style={{
                    left: w.start * pps,
                    top: top.voice - 1,
                    maxWidth: Math.max(8, (w.end - w.start) * pps + 30),
                  }}
                >
                  {w.text}
                </span>
              ))}
            {drag?.moved && (
              <div
                className="tl-ghostline"
                style={{ left: (drag.mode === "end" ? drag.end : drag.start) * pps, height }}
              />
            )}
            <div className="tl-playhead" style={{ left: playX, height }} />
          </div>
        </div>
      </div>
    </div>
  );
}

function clock(t: number): string {
  const m = Math.floor(t / 60);
  return `${m}:${(t - m * 60).toFixed(2).padStart(5, "0")}`;
}
