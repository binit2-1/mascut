// The timeline: beats (sentences), shots, overlays, sound effects and the
// narration waveform, in absolute seconds, with Premiere's tools and keys:
// V select, C razor, S snapping, Alt-drag duplicates, Shift-click adds to
// the selection, = / - / \ zoom, M marker. Drag a block to move it, its
// edges to trim, the line between beats to retime them. Snaps to spoken
// words, cuts, markers and the playhead (hold Shift while dragging to stop).

import {
  ArrowsInLineHorizontal,
  Cursor,
  Eye,
  EyeSlash,
  Knife,
  MagnetStraight,
  MagnifyingGlassMinus,
  MagnifyingGlassPlus,
  Pause,
  Play,
  SpeakerHigh,
  SpeakerSlash,
} from "@phosphor-icons/react";
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuGroup,
  ContextMenuItem,
  ContextMenuTrigger,
} from "@/components/ui/context-menu";
import type { gui, transcript, validate } from "../lib/api";
import { copyOf, type EditInput, type Item, type PPlan, type Ref, refKey, sameRef } from "../lib/editor";
import { type Playhead, tc } from "../lib/playhead";
import { mediaDragType, mediaEdit } from "./MediaBin";

export type Hidden = { overlays: boolean; sfx: boolean; voice: boolean };

type Props = {
  plan: PPlan;
  items: Item[];
  duration: number;
  playhead: Playhead;
  voice: gui.Voice | null;
  issues: validate.Issue[];
  selection: Ref | null;
  selected: Ref[];
  hidden: Hidden;
  onToggleTrack: (t: keyof Hidden) => void;
  onToggleSelect: (r: Ref) => void;
  onCopy: (items: Item[]) => void;
  onDelete: (refs: Ref[]) => void;
  playing: boolean;
  onToggle: () => void;
  onSeek: (t: number) => void;
  onSelect: (r: Ref | null) => void;
  onEdit: (e: EditInput) => void;
  title: string;
  fps?: number;
};

type Mode = "move" | "start" | "end";
type Drag = { item: Item; mode: Mode; x0: number; moved: boolean; start: number; end: number; copy: boolean };
type Menu = { t: number; item: Item | null };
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
  const fps = p.fps ?? 30;
  const head = useRef<HTMLDivElement>(null);
  const timecode = useRef<HTMLSpanElement>(null);
  const scroll = useRef<HTMLDivElement>(null);
  const wave = useRef<HTMLCanvasElement>(null);
  const [pps, setPps] = useState(60); // pixels per second
  const [fitted, setFitted] = useState(false);
  const [snap, setSnap] = useState(true);
  const [drag, setDragState] = useState<Drag | null>(null);
  // The ref mirrors the state so pointer handlers never see a stale drag.
  const dragRef = useRef<Drag | null>(null);
  const setDrag = (d: Drag | null) => {
    dragRef.current = d;
    setDragState(d);
  };
  const [edge, setEdge] = useState<EdgeDrag | null>(null);
  const [scrubbing, setScrubbing] = useState(false);
  const [tool, setTool] = useState<"select" | "razor">("select");
  const [menu, setMenu] = useState<Menu | null>(null);
  const [razorX, setRazorX] = useState<number | null>(null);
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
  // Video tracks stack upwards (V2 above V1), audio below, like an NLE.
  const tracks = [
    { id: "beats", code: "T1", label: "Beats", h: ROW },
    { id: "overlays", code: "V2", label: "Overlays", h: Math.max(ROW + 6, lanes * LANE + 8) },
    { id: "shots", code: "V1", label: "Shots", h: ROW + 12 },
    { id: "voice", code: "A1", label: "Voice", h: 52 },
    { id: "sfx", code: "A2", label: "Sounds", h: ROW + 6 },
  ];
  const top: Record<string, number> = {};
  let y = 22; // ruler
  for (const t of tracks) {
    top[t.id] = y;
    y += t.h;
  }
  const height = y;

  // Snap targets: word edges, beat edges, the playhead, other blocks.
  const draggingRef = drag?.item.ref;
  const targets = useMemo(() => {
    const out = new Set<number>([0]);
    for (const w of p.voice?.words ?? []) {
      out.add(w.start);
      out.add(w.end);
    }
    for (const b of p.plan.beats) {
      out.add(b.start);
      out.add(b.end);
    }
    for (const m of p.plan.markers ?? []) out.add(m.t);
    for (const i of p.items) {
      if (draggingRef && sameRef(i.ref, draggingRef)) continue;
      out.add(i.start);
      out.add(i.end);
    }
    return [...out];
  }, [p.voice, p.plan, p.items, draggingRef]);

  const snapTo = (t: number, off: boolean): number => {
    if (!snap || off) return t;
    const playTime = p.playhead.time;
    let best = Math.abs(playTime - t) < SNAP_PX / pps ? playTime : t;
    let dist = Math.min(Math.abs(playTime - t), SNAP_PX / pps);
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
    setMenu(null);
    if (tool === "razor") {
      if (item.track === "shots") p.onEdit({ op: "split", t: snapTo(tAt(e.clientX), e.shiftKey) });
      return;
    }
    if (e.shiftKey || e.ctrlKey || e.metaKey) {
      p.onToggleSelect(item.ref);
      return;
    }
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
    let mode: Mode = "move";
    if (item.track !== "sfx") {
      if (e.clientX - r.left < EDGE) mode = "start";
      else if (r.right - e.clientX < EDGE) mode = "end";
    }
    capture(e);
    setDrag({ item, mode, x0: e.clientX, moved: false, start: item.start, end: item.end, copy: false });
  };

  const onBlockMove = (e: React.PointerEvent) => {
    const drag = dragRef.current;
    if (!drag) return;
    const dt = (e.clientX - drag.x0) / pps;
    const moved = drag.moved || Math.abs(e.clientX - drag.x0) > 3;
    const { item, mode } = drag;
    const len = item.end - item.start;
    let start = item.start;
    let end = item.end;
    if (mode === "move") {
      start = Math.max(0, item.start + dt);
      const s1 = snapTo(start, e.shiftKey);
      const s2 = snapTo(start + len, e.shiftKey) - len;
      start = Math.abs(s1 - start) <= Math.abs(s2 - start) ? s1 : s2;
      end = start + len;
    } else if (mode === "start") {
      start = Math.min(snapTo(item.start + dt, e.shiftKey), item.end - 0.2);
    } else {
      end = Math.max(snapTo(item.end + dt, e.shiftKey), item.start + 0.2);
    }
    setDrag({ ...drag, moved, start, end, copy: mode === "move" && e.altKey });
  };

  const onBlockUp = () => {
    const drag = dragRef.current;
    if (!drag) return;
    const { item, mode, moved, start, end } = drag;
    setDrag(null);
    if (!moved) {
      p.onSelect(item.ref);
      return;
    }
    if (mode === "move" && drag.copy) {
      const c = copyOf(p.plan, item, start);
      if (c) p.onEdit(c);
    } else if (mode === "move") p.onEdit({ op: "move", ref: item.ref, start });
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
    const t = snapTo(edge.t0 + (e.clientX - edge.x0) / pps, e.shiftKey);
    setEdge({ ...edge, t, moved: edge.moved || Math.abs(e.clientX - edge.x0) > 3 });
  };
  const onEdgeUp = () => {
    if (edge?.moved)
      p.onEdit({ op: "edge", ref: { beat: edge.beat, kind: "beat", index: 0 }, start: edge.t });
    setEdge(null);
  };

  // ---- scrubbing on the ruler ----
  const onRulerDown = (e: React.PointerEvent) => {
    if (e.button !== 0) return;
    capture(e);
    setScrubbing(true);
    p.onSeek(tAt(e.clientX));
  };

  // Timeline keys: V select, C razor, S snapping, = / - zoom, \ fit.
  // biome-ignore lint/correctness/useExhaustiveDependencies: fit reads the current size
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement;
      if (e.defaultPrevented || target.closest("[role=menu], [role=tablist]")) return;
      const tag = target.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || e.ctrlKey || e.metaKey || e.altKey)
        return;
      const k = e.key.toLowerCase();
      if (k === "v") setTool("select");
      else if (k === "c") setTool("razor");
      else if (k === "s") setSnap((v) => !v);
      else if (k === "=" || k === "+") setPps((v) => Math.min(800, v * 1.5));
      else if (k === "-") setPps((v) => Math.max(4, v / 1.5));
      else if (k === "\\") fit();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const openMenu = (e: React.MouseEvent, item: Item | null) => {
    if (item && !p.selected.some((r) => sameRef(r, item.ref))) p.onSelect(item.ref);
    setMenu({ t: e.clientX ? tAt(e.clientX) : p.playhead.time, item });
  };
  const menuItems = (m: Menu): [string, () => void][] => {
    const sel = p.items.filter((it) => p.selected.some((r) => sameRef(r, it.ref)));
    const out: [string, () => void][] = [];
    if (m.item?.track === "shots")
      out.push(["Split here", () => p.onEdit({ op: "split", t: snapTo(m.t, false) })]);
    if (sel.length > 0) {
      out.push([`Copy${sel.length > 1 ? ` ${sel.length} items` : ""}`, () => p.onCopy(sel)]);
      if (sel.length === 1 && m.item) {
        const it = m.item;
        out.push([
          "Duplicate after",
          () => {
            const c = copyOf(p.plan, it, it.track === "sfx" ? it.start + 0.5 : it.end);
            if (c) p.onEdit(c);
          },
        ]);
      }
      out.push([
        `Delete${sel.length > 1 ? ` ${sel.length} items` : ""}`,
        () => p.onDelete(sel.map((i) => i.ref)),
      ]);
    }
    out.push(["Add marker here", () => p.onEdit({ op: "mark", t: m.t })]);
    return out;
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

  useLayoutEffect(
    () =>
      p.playhead.subscribe((time) => {
        const x = time * pps;
        if (head.current) head.current.style.transform = `translateX(${x}px)`;
        const label = timecode.current?.firstChild;
        const displayTime = time;
        const display = tc(displayTime, fps);
        if (label && label.nodeValue !== display) label.nodeValue = display;
        const el = scroll.current;
        if (!el || drag || scrubbing) return;
        if (x < el.scrollLeft || x > el.scrollLeft + el.clientWidth - 40) el.scrollLeft = Math.max(0, x - 80);
      }),
    [p.playhead, fps, pps, drag, scrubbing],
  );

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

  const showWords = pps >= 70;

  return (
    <div className="tl-wrap">
      <div className="tl-tools" role="toolbar" aria-label="Tools" aria-orientation="vertical">
        <button
          type="button"
          className="tool"
          aria-pressed={tool === "select"}
          title="Selection tool (V)"
          aria-label="Selection tool"
          onClick={() => setTool("select")}
        >
          <Cursor size={18} weight={tool === "select" ? "fill" : "regular"} />
        </button>
        <button
          type="button"
          className="tool"
          aria-pressed={tool === "razor"}
          title="Razor tool (C): click a shot to cut it"
          aria-label="Razor tool"
          onClick={() => setTool("razor")}
        >
          <Knife size={18} weight={tool === "razor" ? "fill" : "regular"} />
        </button>
        <button
          type="button"
          className="tool"
          title="Zoom in (=)"
          aria-label="Zoom in"
          onClick={() => setPps((v) => Math.min(800, v * 1.5))}
        >
          <MagnifyingGlassPlus size={18} />
        </button>
        <button
          type="button"
          className="tool"
          title="Zoom out (-)"
          aria-label="Zoom out"
          onClick={() => setPps((v) => Math.max(4, v / 1.5))}
        >
          <MagnifyingGlassMinus size={18} />
        </button>
        <button
          type="button"
          className="tool"
          title="Fit the whole video (\\)"
          aria-label="Fit"
          onClick={fit}
        >
          <ArrowsInLineHorizontal size={18} />
        </button>
      </div>
      <div className="tl">
        <div className="panel-heading">
          <span className="panel-tab" aria-current="true">
            Timeline: {p.title}
          </span>
          <span
            className="tl-hint"
            title="V select · C razor · Ctrl+K cut at playhead · Alt-drag duplicate · Shift-click multi-select · M marker · right-click for more"
          >
            Shortcuts
          </span>
        </div>
        <div className="tl-bar">
          <span className="tl-time">
            <span ref={timecode} role="timer" aria-label="Playhead time">
              {tc(p.playhead.time, fps)}
            </span>
          </span>
          <span className="tl-bar-tools">
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              onClick={p.onToggle}
              title="Play / pause (Space)"
              aria-label={p.playing ? "Pause" : "Play"}
            >
              {p.playing ? <Pause weight="fill" /> : <Play weight="fill" />}
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              aria-pressed={snap}
              title="Snapping (S): to words, cuts, markers and the playhead; hold Shift while dragging to override"
              aria-label="Snapping"
              onClick={() => setSnap((v) => !v)}
            >
              <MagnetStraight weight={snap ? "fill" : "regular"} />
            </Button>
            <span className="tl-total">/ {tc(p.duration, fps)}</span>
          </span>
        </div>
        <div className="tl-body">
          <div className="tl-heads" style={{ height }}>
            {tracks.map((t) => {
              const key =
                t.id === "overlays" ? "overlays" : t.id === "sfx" ? "sfx" : t.id === "voice" ? "voice" : null;
              const off = key ? p.hidden[key] : false;
              return (
                <div
                  key={t.id}
                  className={`tl-head ${off ? "tl-head-off" : ""}`}
                  data-kind={t.code[0]}
                  style={{ top: top[t.id], height: t.h }}
                >
                  <span
                    className="tl-code"
                    data-target={t.id === "shots" || t.id === "voice" ? "" : undefined}
                  >
                    {t.code}
                  </span>
                  <span className="tl-name">{t.label}</span>
                  {key && (
                    <Button
                      variant="ghost"
                      type="button"
                      className="tl-toggle"
                      aria-pressed={off}
                      title={
                        key === "overlays"
                          ? off
                            ? "Show in the preview"
                            : "Hide in the preview"
                          : off
                            ? "Unmute"
                            : "Mute in the preview"
                      }
                      onClick={() => p.onToggleTrack(key)}
                    >
                      {key === "overlays" ? (
                        off ? (
                          <EyeSlash size={13} />
                        ) : (
                          <Eye size={13} />
                        )
                      ) : off ? (
                        <SpeakerSlash size={13} />
                      ) : (
                        <SpeakerHigh size={13} />
                      )}
                    </Button>
                  )}
                </div>
              );
            })}
          </div>
          <div className="tl-scroll" ref={scroll}>
            <ContextMenu
              onOpenChange={(open) => {
                if (!open) setMenu(null);
              }}
            >
              <ContextMenuTrigger
                className={`tl-canvas ${tool === "razor" ? "tl-razor" : ""}`}
                style={{ width, height }}
                onPointerMove={(e) => tool === "razor" && setRazorX(snapTo(tAt(e.clientX), e.shiftKey) * pps)}
                onDragOver={(e) => {
                  if (!e.dataTransfer.types.includes(mediaDragType)) return;
                  e.preventDefault();
                  e.dataTransfer.dropEffect = "copy";
                }}
                onDrop={(e) => {
                  const id = e.dataTransfer.getData(mediaDragType);
                  if (!id) return;
                  e.preventDefault();
                  const y = e.clientY - e.currentTarget.getBoundingClientRect().top;
                  const edit = mediaEdit(
                    p.plan,
                    id,
                    snapTo(tAt(e.clientX), e.shiftKey),
                    y >= top.overlays && y < top.shots,
                  );
                  if (edit) p.onEdit(edit);
                }}
                onPointerLeave={() => setRazorX(null)}
                onPointerDown={(e) => {
                  if (e.button === 0 && e.target === e.currentTarget) {
                    setMenu(null);
                    p.onSelect(null);
                  }
                }}
                onContextMenu={(e) => {
                  if (!(e.target instanceof Element) || !e.target.closest(".tl-block")) openMenu(e, null);
                }}
              >
                <div
                  className="tl-ruler"
                  onPointerDown={onRulerDown}
                  onPointerMove={(e) => scrubbing && p.onSeek(tAt(e.clientX))}
                  onPointerUp={() => setScrubbing(false)}
                  onPointerCancel={() => setScrubbing(false)}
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
                    <Button
                      variant="ghost"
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
                    </Button>
                  );
                })}
                {p.plan.beats.slice(1).map((b) => {
                  const t = edge?.beat === b.id ? edge.t : b.start;
                  return (
                    <div
                      key={`edge-${b.id}`}
                      className="tl-edge"
                      style={{ left: t * pps - 4, top: top.beats, height: top.voice - top.beats }}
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
                    data-selected={p.selected.some((r) => sameRef(r, it.ref)) || undefined}
                    data-primary={sameRef(p.selection, it.ref) || undefined}
                    data-hidden={
                      (it.track === "overlays" && p.hidden.overlays) ||
                      (it.track === "sfx" && p.hidden.sfx) ||
                      undefined
                    }
                    onContextMenu={(e) => openMenu(e, it)}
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
                {(p.plan.markers ?? []).map((m, i) => (
                  <Button
                    variant="ghost"
                    key={`m-${m.t}-${m.note ?? ""}`}
                    type="button"
                    className="tl-marker"
                    aria-pressed={p.selection?.kind === "marker" && p.selection.index === i}
                    style={{ left: m.t * pps - 6 }}
                    title={m.note ? `Marker: ${m.note}` : "Marker (click to edit its note)"}
                    onPointerDown={(e) => e.stopPropagation()}
                    onClick={() => {
                      p.onSeek(m.t);
                      p.onSelect({ beat: "", kind: "marker", index: i });
                    }}
                  />
                ))}
                {razorX !== null && <div className="tl-razorline" style={{ left: razorX, height }} />}
                {drag?.moved && (
                  <div
                    className="tl-ghostline"
                    style={{ left: (drag.mode === "end" ? drag.end : drag.start) * pps, height }}
                  />
                )}
                <div ref={head} className="tl-playhead" style={{ height }} />
              </ContextMenuTrigger>
              <ContextMenuContent>
                <ContextMenuGroup>
                  {menu &&
                    menuItems(menu).map(([label, run]) => (
                      <ContextMenuItem key={label} onClick={run}>
                        {label}
                      </ContextMenuItem>
                    ))}
                </ContextMenuGroup>
              </ContextMenuContent>
            </ContextMenu>
          </div>
        </div>
      </div>
    </div>
  );
}
