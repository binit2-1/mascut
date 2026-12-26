// The timeline: beats (sentences), shots, overlays and the
// narration waveform, in absolute seconds, with the tools and keys of CapCut
// and Premiere: A or V select, B or C blade, N or S snapping, Alt-drag
// duplicates, Shift-click adds to the selection, + / - / \ zoom, M marker. Drag a block to move it, its
// edges to trim, the line between beats to retime them. Snaps to spoken
// words, cuts, markers and the playhead (hold Shift while dragging to stop).

import {
  ArrowLineLeft,
  ArrowLineRight,
  ArrowUUpLeft,
  ArrowUUpRight,
  ClosedCaptioning,
  Code,
  Cursor,
  Eye,
  EyeSlash,
  FilmStrip,
  FlowArrow,
  type Icon,
  Image,
  Knife,
  MagnetStraight,
  MagnifyingGlassMinus,
  MagnifyingGlassPlus,
  MapPin,
  Microphone,
  MusicNote,
  Scissors,
  Smiley,
  SpeakerHigh,
  SpeakerSlash,
  Sticker,
  TextT,
  Trash,
  UserCircle,
  Waveform,
} from "@phosphor-icons/react";
import { memo, useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuGroup,
  ContextMenuItem,
  ContextMenuTrigger,
} from "@/components/ui/context-menu";
import type { gui, transcript, validate } from "../lib/api";
import {
  copyOf,
  type EditInput,
  type Item,
  musicRef,
  type PPlan,
  type Ref,
  refKey,
  sameRef,
} from "../lib/editor";
import { type Playhead, tc } from "../lib/playhead";
import { mediaDragType, mediaEdit } from "./MediaBin";

export type Hidden = { overlays: boolean; voice: boolean };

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
  thumbnails?: Record<string, string>; // of the project's pictures and clips
  onTrim: (side: "start" | "end") => void; // to the playhead
  onToggleTrack: (t: keyof Hidden) => void;
  onToggleSelect: (r: Ref) => void;
  onCopy: (items: Item[]) => void;
  onDelete: (refs: Ref[]) => void;
  onSeek: (t: number) => void;
  onSelect: (r: Ref | null) => void;
  onEdit: (e: EditInput) => void;
  onAskAI: () => void; // about what is selected
  onUndo?: () => void; // absent when there is nothing to undo
  onRedo?: () => void;
};

type Mode = "move" | "start" | "end";
type Drag = { item: Item; mode: Mode; x0: number; moved: boolean; start: number; end: number; copy: boolean };
type Menu = { t: number; item: Item | null };
type EdgeDrag = { beat: string; x0: number; t0: number; t: number; moved: boolean };

const ROW = 30;
const CLIP = 48; // a video clip: its name and a strip of its picture
const MIN_PPS = 4;
const MAX_PPS = 800;

// The slider is even to the eye: every step zooms by the same factor.
const zoomPart = (pps: number) => (100 * Math.log(pps / MIN_PPS)) / Math.log(MAX_PPS / MIN_PPS);
const zoomOf = (part: number) => MIN_PPS * (MAX_PPS / MIN_PPS) ** (part / 100);

const TYPES: Record<string, Icon> = {
  code: Code,
  diagram: FlowArrow,
  cards: FlowArrow,
  image: Image,
  cutout: Image,
  logo: Image,
  footage: FilmStrip,
  clip: FilmStrip,
  screen: FilmStrip,
  emoji: Smiley,
  sticker: Sticker,
  character: UserCircle,
  sound: Waveform,
};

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

interface BlockHandlers {
  down(e: React.PointerEvent, item: Item): void;
  move(e: React.PointerEvent): void;
  up(): void;
  menu(e: React.MouseEvent, item: Item): void;
}

interface BlockProps {
  item: Item;
  left: number;
  width: number;
  top: number;
  height: number;
  selected: boolean;
  primary: boolean;
  off: boolean;
  picture?: string;
  on: BlockHandlers;
}

const sameBlock = (a: BlockProps, b: BlockProps) =>
  a.left === b.left &&
  a.width === b.width &&
  a.top === b.top &&
  a.height === b.height &&
  a.selected === b.selected &&
  a.primary === b.primary &&
  a.off === b.off &&
  a.picture === b.picture &&
  a.item.start === b.item.start &&
  a.item.end === b.item.end &&
  a.item.type === b.item.type &&
  a.item.label === b.item.label &&
  a.item.lane === b.item.lane &&
  refKey(a.item.ref) === refKey(b.item.ref);

const Block = memo(function Block({ item, on, ...b }: BlockProps) {
  const Kind = TYPES[item.type] ?? TextT;
  // The handlers need the newest item, which an unchanged block may not get
  // as a prop; its times and ref are compared above, and those are all they use.
  return (
    // biome-ignore lint/a11y/noStaticElementInteractions: pointer editing; selection also works from the preview and keyboard
    <div
      className={`tl-block tl-${item.track} t-${item.type}`}
      data-selected={b.selected || undefined}
      data-primary={b.primary || undefined}
      data-hidden={b.off || undefined}
      data-tiny={b.width <= 14 || undefined}
      onContextMenu={(e) => on.menu(e, item)}
      style={{ left: b.left, width: b.width, top: b.top, height: b.height }}
      title={`${item.type}: ${item.label}`}
      onPointerDown={(e) => on.down(e, item)}
      onPointerMove={on.move}
      onPointerUp={on.up}
    >
      {b.width > 14 && (
        <>
          <span className="tl-label">
            {b.width > 44 && <Kind size={12} aria-hidden="true" />}
            <span>{item.label}</span>
          </span>
          {b.picture && (
            <span className="tl-strip" style={{ backgroundImage: `url("/studio/${b.picture}")` }} />
          )}
        </>
      )}
    </div>
  );
}, sameBlock);

export default function Timeline(p: Props) {
  const head = useRef<HTMLDivElement>(null);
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
  // Only the part in view is drawn, with half a screen to spare on each side.
  // It moves in steps, so most scroll events change nothing.
  const [view, setView] = useState({ from: 0, to: 4000 }); // px
  const look = useCallback(() => {
    const el = scroll.current;
    if (!el) return;
    const chunk = Math.max(200, Math.ceil(el.clientWidth / 2));
    const from = Math.max(0, (Math.floor(el.scrollLeft / chunk) - 1) * chunk);
    const to = (Math.floor(el.scrollLeft / chunk) + 4) * chunk;
    setView((v) => (v.from === from && v.to === to ? v : { from, to }));
  }, []);
  // biome-ignore lint/correctness/useExhaustiveDependencies: zooming moves what is in view
  useLayoutEffect(look, [pps, width]);
  useEffect(() => {
    const el = scroll.current;
    if (!el) return;
    const ro = new ResizeObserver(look);
    ro.observe(el);
    return () => ro.disconnect();
  }, [look]);
  const seen = (start: number, end: number) => end * pps >= view.from && start * pps <= view.to;

  const fit = () => {
    const w = scroll.current?.clientWidth ?? 800;
    setPps(Math.max(MIN_PPS, (w - 24) / Math.max(p.duration, 1)));
  };
  // Zooming keeps the playhead where it is, or the left edge if it is not in view.
  const zoom = (next: number) => {
    const el = scroll.current;
    const to = Math.max(MIN_PPS, Math.min(MAX_PPS, next));
    setPps(to);
    if (!el) return;
    const at = p.playhead.time * pps - el.scrollLeft;
    const x = at >= 0 && at <= el.clientWidth ? at : 0;
    const t = (x + el.scrollLeft) / pps;
    requestAnimationFrame(() => {
      el.scrollLeft = t * to - x;
    });
  };
  const zoomRef = useRef<(factor: number) => void>(() => {});
  zoomRef.current = (factor) => zoom(pps * factor);
  // Fit once when the timeline first has a size.
  // biome-ignore lint/correctness/useExhaustiveDependencies: only on first layout
  useLayoutEffect(() => {
    if (!fitted && scroll.current && p.duration > 0) {
      fit();
      setFitted(true);
    }
  }, [p.duration]);

  const lanes = (track: Item["track"]) =>
    p.items.reduce((n, i) => (i.track === track ? Math.max(n, i.lane + 1) : n), 1);
  // Video tracks stack upwards (V2 above V1), audio below, like an NLE.
  const tracks: { id: string; kind: "V" | "A" | "T"; icon: Icon; label: string; h: number }[] = [
    { id: "beats", kind: "T", icon: ClosedCaptioning, label: "Script", h: ROW },
    { id: "text", kind: "V", icon: TextT, label: "Text", h: Math.max(ROW, lanes("text") * LANE + 6) },
    {
      id: "overlays",
      kind: "V",
      icon: Sticker,
      label: "Stickers",
      h: Math.max(ROW, lanes("overlays") * LANE + 6),
    },
    { id: "shots", kind: "V", icon: FilmStrip, label: "Video", h: CLIP + 6 },
    { id: "voice", kind: "A", icon: Microphone, label: "Voice", h: 52 },
  ];
  if (p.items.some((i) => i.track === "sounds"))
    tracks.push({
      id: "sounds",
      kind: "A",
      icon: Waveform,
      label: "Effects",
      h: Math.max(ROW, lanes("sounds") * LANE + 6),
    });
  if (p.plan.audio?.music) tracks.push({ id: "music", kind: "A", icon: MusicNote, label: "Music", h: ROW });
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
    if (e.clientX - r.left < EDGE) mode = "start";
    else if (r.right - e.clientX < EDGE) mode = "end";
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

  // Timeline keys: A or V select, B or C blade, N or S snapping, = / - zoom
  // (also with Ctrl), \ fit.
  // biome-ignore lint/correctness/useExhaustiveDependencies: fit reads the current size
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement;
      if (e.defaultPrevented || target.closest("dialog, [role=menu], [role=listbox], [role=tablist]")) return;
      const tag = target.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || e.altKey) return;
      const k = e.key.toLowerCase();
      if (k === "=" || k === "+" || k === "-") {
        e.preventDefault(); // with Ctrl the page itself would grow
        zoomRef.current(k === "-" ? 1 / 1.5 : 1.5);
        return;
      }
      if (e.ctrlKey || e.metaKey) return;
      if (k === "v" || k === "a") setTool("select");
      else if (k === "c" || k === "b") setTool("razor");
      else if (k === "s" || k === "n") setSnap((v) => !v);
      else if (k === "\\") fit();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const beatAt = (t: number) => p.plan.beats.find((b) => t < b.end) ?? p.plan.beats[p.plan.beats.length - 1];
  const openMenu = (e: React.MouseEvent, item: Item | null) => {
    const on = (e.target as Element).closest<HTMLElement>("[data-pick]")?.dataset.pick;
    const beat = on === "voice" ? beatAt(tAt(e.clientX))?.id : on;
    if (on === "music") p.onSelect(musicRef);
    else if (beat) p.onSelect({ beat, kind: "beat", index: 0 });
    if (item && !p.selected.some((r) => sameRef(r, item.ref))) p.onSelect(item.ref);
    setMenu({ t: e.clientX ? tAt(e.clientX) : p.playhead.time, item });
  };
  const menuItems = (m: Menu): [string, () => void][] => {
    const sel = p.items.filter((it) => p.selected.some((r) => sameRef(r, it.ref)));
    const out: [string, () => void][] = [];
    if (p.selected.length > 0) out.push(["Ask AI", p.onAskAI]);
    if (m.item?.track === "shots")
      out.push(["Split here", () => p.onEdit({ op: "split", t: snapTo(m.t, false) })]);
    if (sel.length > 0) {
      out.push([`Copy${sel.length > 1 ? ` ${sel.length} items` : ""}`, () => p.onCopy(sel)]);
      if (sel.length === 1 && m.item) {
        const it = m.item;
        out.push([
          "Duplicate after",
          () => {
            const c = copyOf(p.plan, it, it.end);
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
      const next = Math.max(MIN_PPS, Math.min(MAX_PPS, pps * (e.deltaY < 0 ? 1.2 : 1 / 1.2)));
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
        const el = scroll.current;
        if (!el || drag || scrubbing) return;
        if (x < el.scrollLeft || x > el.scrollLeft + el.clientWidth - 40) el.scrollLeft = Math.max(0, x - 80);
      }),
    [p.playhead, pps, drag, scrubbing],
  );

  // Narration waveform.
  useEffect(() => {
    const c = wave.current;
    const peaks = p.voice?.peaks ?? [];
    if (!c) return;
    const w = Math.max(1, Math.ceil(Math.min(width, view.to) - view.from));
    c.width = w;
    c.height = 40;
    const g = c.getContext("2d");
    if (!g) return;
    g.clearRect(0, 0, w, 40);
    g.fillStyle = getComputedStyle(c).color;
    const per = 100; // peaks per second (gui.PeaksPerSecond)
    for (let x = 0; x < w; x++) {
      const a = Math.floor(((x + view.from) / pps) * per);
      const b = Math.max(a + 1, Math.floor(((x + 1 + view.from) / pps) * per));
      let m = 0;
      for (let i = a; i < b && i < peaks.length; i++) m = Math.max(m, peaks[i]);
      const h = Math.max(1, m * 36);
      g.fillRect(x, 20 - h / 2, 1, h);
    }
  }, [p.voice, pps, width, view]);

  // Ruler ticks: the smallest step that leaves room for a label.
  const step = [0.1, 0.25, 0.5, 1, 2, 5, 10, 30, 60].find((s) => s * pps >= 56) ?? 60;
  const ticks: number[] = [];
  const lastTick = Math.min(p.duration, view.to / pps);
  for (let i = Math.floor(view.from / pps / step); i * step <= lastTick + 1e-6; i++)
    ticks.push(Math.round(i * step * 100) / 100);

  const warned = new Map<string, string[]>();
  for (const i of p.issues) {
    if (!i.beat) continue;
    warned.set(i.beat, [...(warned.get(i.beat) ?? []), `${i.level}: ${i.msg}`]);
  }

  const blockStyle = (it: Item) => {
    const live = drag && sameRef(drag.item.ref, it.ref) ? drag : null;
    const s = live ? live.start : it.start;
    const e = live ? live.end : it.end;
    const yy = top[it.track] + (it.track === "shots" ? 3 : it.lane * LANE + 3);
    const h = it.track === "shots" ? CLIP : LANE - 2;
    return { left: s * pps, width: Math.max(3, (e - s) * pps - 1), top: yy, height: h };
  };

  // One set of handlers that never changes, so blocks redraw only when their
  // own data does. They call the newest versions.
  const latest = useRef({ onBlockDown, onBlockMove, onBlockUp, openMenu });
  latest.current = { onBlockDown, onBlockMove, onBlockUp, openMenu };
  const [on] = useState<BlockHandlers>(() => ({
    down: (e, it) => latest.current.onBlockDown(e, it),
    move: (e) => latest.current.onBlockMove(e),
    up: () => latest.current.onBlockUp(),
    menu: (e, it) => latest.current.openMenu(e, it),
  }));

  const showWords = pps >= 70;

  return (
    <div className="tl-wrap">
      <div className="tl">
        <div className="tl-bar" role="toolbar" aria-label="Timeline tools">
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            disabled={!p.onUndo}
            onClick={p.onUndo}
            title="Undo (Ctrl+Z)"
            aria-label="Undo"
          >
            <ArrowUUpLeft size={17} />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            disabled={!p.onRedo}
            onClick={p.onRedo}
            title="Redo (Ctrl+Shift+Z)"
            aria-label="Redo"
          >
            <ArrowUUpRight size={17} />
          </Button>
          <span className="tl-gap" />
          <fieldset className="tl-modes" aria-label="Tool">
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-pressed={tool === "select"}
              title="Select and move clips (A or V)"
              aria-label="Select"
              onClick={() => setTool("select")}
            >
              <Cursor size={17} />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-pressed={tool === "razor"}
              title="Blade: click a clip to cut it (B or C)"
              aria-label="Blade"
              onClick={() => setTool("razor")}
            >
              <Knife size={17} />
            </Button>
          </fieldset>
          <span className="tl-gap" />
          <Button
            type="button"
            variant="ghost"
            size="sm"
            title="Cut at the playhead (Ctrl+B)"
            onClick={() => p.onEdit({ op: "split", t: p.playhead.time })}
          >
            <Scissors size={16} /> Split
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            title="Remove what is left of the playhead (Q)"
            aria-label="Trim the start to the playhead"
            onClick={() => p.onTrim("start")}
          >
            <ArrowLineLeft size={17} />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            title="Remove what is right of the playhead (W)"
            aria-label="Trim the end to the playhead"
            onClick={() => p.onTrim("end")}
          >
            <ArrowLineRight size={17} />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            title="Delete what is selected (Del)"
            aria-label="Delete"
            disabled={!p.selected.some((r) => ["shot", "overlay", "sound"].includes(r.kind))}
            onClick={() => p.onDelete(p.selected)}
          >
            <Trash size={17} />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            title="Add a marker at the playhead (M)"
            aria-label="Add a marker"
            onClick={() => p.onEdit({ op: "mark", t: p.playhead.time })}
          >
            <MapPin size={17} />
          </Button>
          <span className="tl-space" />
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            aria-pressed={snap}
            title={`Snap to cuts and words is ${snap ? "on" : "off"} (N)`}
            aria-label="Snap to cuts and words"
            onClick={() => setSnap((v) => !v)}
          >
            <MagnetStraight size={17} weight={snap ? "fill" : "regular"} />
          </Button>
          <span className="tl-gap" />
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            title="Zoom out (Ctrl -)"
            aria-label="Zoom out"
            onClick={() => zoom(pps / 1.5)}
          >
            <MagnifyingGlassMinus size={17} />
          </Button>
          <input
            type="range"
            className="range tl-zoom"
            min={0}
            max={100}
            step="any"
            value={zoomPart(pps)}
            aria-label="Zoom of the timeline"
            title="Zoom (Ctrl and the mouse wheel)"
            onChange={(e) => zoom(zoomOf(Number(e.target.value)))}
            onPointerUp={(e) => e.currentTarget.blur()}
          />
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            title="Zoom in (Ctrl +)"
            aria-label="Zoom in"
            onClick={() => zoom(pps * 1.5)}
          >
            <MagnifyingGlassPlus size={17} />
          </Button>
          <Button type="button" variant="ghost" size="sm" title="Show the whole video (\)" onClick={fit}>
            Fit
          </Button>
        </div>
        <div className="tl-body">
          <div className="tl-heads" style={{ height }}>
            {tracks.map((t) => {
              const key = t.id === "overlays" ? "overlays" : t.id === "voice" ? "voice" : null;
              const off = key ? p.hidden[key] : false;
              return (
                <div
                  key={t.id}
                  className={`tl-head ${off ? "tl-head-off" : ""}`}
                  data-kind={t.kind}
                  style={{ top: top[t.id], height: t.h }}
                >
                  <t.icon size={15} aria-hidden="true" />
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
          <div className="tl-scroll" ref={scroll} onScroll={look}>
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
                  if (!seen(b.start, b.end) && edge?.beat !== b.id) return null;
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
                      data-pick={b.id}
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
                  if (!seen(b.start, b.start) && edge?.beat !== b.id) return null;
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
                {p.items.map((it) => {
                  const primary = sameRef(p.selection, it.ref);
                  const box = blockStyle(it);
                  if (!primary && drag?.item !== it && !seen(it.start, it.end)) return null;
                  return (
                    <Block
                      key={refKey(it.ref)}
                      item={it}
                      left={box.left}
                      width={box.width}
                      top={box.top}
                      height={box.height}
                      selected={primary || p.selected.some((r) => sameRef(r, it.ref))}
                      primary={primary}
                      picture={it.track === "shots" && it.asset ? p.thumbnails?.[it.asset] : undefined}
                      off={it.track !== "shots" && it.track !== "sounds" && p.hidden.overlays}
                      on={on}
                    />
                  );
                })}
                {/* biome-ignore lint/a11y/useKeyWithClickEvents: the Script row above does the same with buttons */}
                <canvas
                  ref={wave}
                  className="tl-wave"
                  data-pick="voice"
                  onClick={(e) => {
                    const beat = beatAt(tAt(e.clientX));
                    if (beat) p.onSelect({ beat: beat.id, kind: "beat", index: 0 });
                  }}
                  style={{
                    top: top.voice + 4,
                    left: view.from,
                    width: Math.max(1, Math.min(width, view.to) - view.from),
                    height: 40,
                  }}
                />
                {!!p.plan.audio?.music && (
                  <Button
                    variant="ghost"
                    type="button"
                    className="tl-beat tl-music"
                    data-pick="music"
                    aria-pressed={p.selection?.kind === "music"}
                    style={{ left: 0, width: Math.max(2, width - 1), top: top.music + 3, height: ROW - 6 }}
                    onClick={() => p.onSelect(musicRef)}
                  >
                    {String(p.plan.audio.music)}
                  </Button>
                )}
                {showWords &&
                  (p.voice?.words ?? [])
                    .filter((w: transcript.Word) => seen(w.start, w.end))
                    .map((w: transcript.Word) => (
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
