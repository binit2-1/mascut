// Editor state shared by the timeline, inspector and preview: the plan as
// saved, the items it shows on the timeline, and undo/redo.
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import type { Doc } from "../renderer";
import { Api, errorText, type gui, type plan } from "./api";

export type Kind = "shot" | "overlay" | "sound" | "beat" | "marker" | "music";
/** The background music, as something that can be selected. */
export const musicRef: Ref = { beat: "", kind: "music", index: 0 };
export type Ref = { beat: string; kind: Kind; index: number };

export const refKey = (r: Ref) => `${r.beat}:${r.kind}:${r.index}`;
export const sameRef = (a: Ref | null, b: Ref | null) => !!a && !!b && refKey(a) === refKey(b);

// The parts of plan.json the editor reads. Visuals and overlays stay loose
// records: the inspector edits them field by field.
export type PVisual = { type: string; [k: string]: unknown };
export type POverlay = { type: string; at?: number; dur?: number; text?: string; [k: string]: unknown };
/** A sound effect; without an asset only the music pauses. See internal/plan/sound.go. */
export type PSound = {
  at: number;
  asset?: string;
  gain?: number;
  from?: number;
  dur?: number;
  hush?: number;
};
export type PBeat = {
  id: string;
  text: string;
  start: number;
  end: number;
  locked?: boolean;
  visual: PVisual;
  shots?: { at: number; visual: PVisual }[];
  overlays?: POverlay[];
  sounds?: PSound[];
  [k: string]: unknown;
};
export type PMarker = { t: number; note?: string };
export type FontLibrary = Record<string, { family: string; file?: string }>;

export type PPlan = {
  fonts?: { library?: FontLibrary };
  captions?: { typeface?: string };
  markers?: PMarker[];
  title: string;
  format: string;
  beats: PBeat[];
  audio?: {
    narration?: string;
    music?: string;
    narrationGain?: number;
    musicGain?: number;
    /** Who read it; missing when a person speaks. */
    voice?: { engine: string; voice?: string };
  };
  assets?: Record<
    string,
    {
      file: string;
      kind?: string;
      source?: string;
      duration?: number;
      spots?: { at: number; click?: boolean }[];
    }
  >;
  [k: string]: unknown;
};

// One block on the timeline, in absolute seconds.
export type Item = {
  ref: Ref;
  track: "shots" | "overlays" | "text" | "sounds";
  lane: number; // overlays stack into lanes so they never overlap
  start: number;
  end: number;
  label: string;
  type: string;
  asset?: string;
};

export function labelOf(v: { type: string; [k: string]: unknown }): string {
  const s = (k: string) => (typeof v[k] === "string" ? (v[k] as string) : "");
  return (
    s("text") ||
    s("title") ||
    s("asset") ||
    s("emoji") ||
    (s("code") ? s("code").split("\n")[0] : "") ||
    v.type
  );
}

/** How long a sound is heard; the same rule as plan.SoundLen in Go. */
export function soundLen(p: PPlan, s: PSound): number {
  if (!s.asset) return s.hush ?? 0;
  const rest = Math.max(0.05, (p.assets?.[s.asset]?.duration || 1) - (s.from ?? 0));
  return s.dur ? Math.min(rest, s.dur) : rest;
}

export function itemsOf(p: PPlan): Item[] {
  const out: Item[] = [];
  for (const b of p.beats) {
    const shots = [{ at: 0, visual: b.visual }, ...(b.shots ?? [])];
    shots.forEach((s, i) => {
      const end = i + 1 < shots.length ? b.start + shots[i + 1].at : b.end;
      out.push({
        ref: { beat: b.id, kind: "shot", index: i },
        track: "shots",
        lane: 0,
        start: b.start + s.at,
        end,
        label: labelOf(s.visual),
        type: s.visual.type,
        asset: typeof s.visual.asset === "string" ? s.visual.asset : undefined,
      });
    });
    (b.overlays ?? []).forEach((o, i) => {
      const start = b.start + (o.at ?? 0);
      const end = o.dur ? Math.min(start + o.dur, b.end) : b.end;
      out.push({
        ref: { beat: b.id, kind: "overlay", index: i },
        track: o.type === "text" ? "text" : "overlays",
        lane: 0,
        start,
        end,
        label: labelOf(o),
        type: o.type,
      });
    });
    (b.sounds ?? []).forEach((s, i) => {
      const start = b.start + s.at;
      out.push({
        ref: { beat: b.id, kind: "sound", index: i },
        track: "sounds",
        lane: 0,
        start,
        end: start + soundLen(p, s),
        label: s.asset ?? "music pauses",
        type: "sound",
        asset: s.asset,
      });
    });
  }
  // Give every item the first free row, going through them in time order (the
  // file's order can differ), so two never cover each other.
  const rows: Record<string, number[]> = { overlays: [], text: [], sounds: [] };
  const layers = out.filter((it) => it.track !== "shots");
  for (const it of layers.sort((a, b) => a.start - b.start || b.end - a.end)) {
    const ends = rows[it.track];
    const free = ends.findIndex((e) => e <= it.start + 1e-6);
    it.lane = free < 0 ? ends.length : free;
    ends[it.lane] = it.end;
  }
  return out;
}

// The plan object a ref points at (for the inspector).
export function lookup(p: PPlan, r: Ref): Record<string, unknown> | null {
  if (r.kind === "marker") return (p.markers?.[r.index] as Record<string, unknown>) ?? null;
  if (r.kind === "music") return p.audio?.music ? (p.audio as Record<string, unknown>) : null;
  const b = p.beats.find((x) => x.id === r.beat);
  if (!b) return null;
  switch (r.kind) {
    case "beat":
      return b as unknown as Record<string, unknown>;
    case "shot":
      return (r.index === 0 ? b.visual : b.shots?.[r.index - 1]?.visual) ?? null;
    case "overlay":
      return (b.overlays?.[r.index] as Record<string, unknown>) ?? null;
    case "sound":
      return (b.sounds?.[r.index] as Record<string, unknown> | undefined) ?? null;
  }
  return null;
}

// copyOf is an insert that recreates item at a new start (paste, Alt-drag).
export function copyOf(p: PPlan, it: Item, at: number): EditInput | null {
  const o = lookup(p, it.ref);
  if (!o) return null;
  const clone = JSON.parse(JSON.stringify(o));
  switch (it.ref.kind) {
    case "shot":
      return { op: "insert", start: at, end: at + (it.end - it.start), visual: clone };
    case "overlay":
      delete clone.at;
      return { op: "insert", start: at, overlay: clone };
    case "sound":
      return { op: "insert", start: at, sound: clone };
  }
  return null;
}

// Deletes ordered so earlier ones do not shift the indices of later ones.
export function deletesFor(refs: Ref[]): EditInput[] {
  return [...refs]
    .filter((r) => ["shot", "overlay", "sound"].includes(r.kind))
    .sort((a, b) => b.index - a.index)
    .map((ref) => ({ op: "delete" as const, ref }));
}

export type EditInput = {
  op:
    | "move"
    | "trim"
    | "split"
    | "delete"
    | "insert"
    | "set"
    | "edge"
    | "mark"
    | "unmark"
    | "mix"
    | "background";
  ref?: Ref;
  start?: number;
  end?: number;
  t?: number;
  visual?: PVisual;
  overlay?: POverlay;
  sound?: PSound;
  field?: string;
  value?: unknown;
};

const LIMIT = 100;

// useEditor loads a project, applies edits through Go, keeps undo/redo
// snapshots and reloads when someone else changes plan.json.
// toGo turns an edit into the object Go decodes ("value" stays raw JSON).
function toGo(e: EditInput): plan.Edit {
  return {
    op: e.op,
    ref: e.ref ?? { beat: "", kind: "", index: 0 },
    start: e.start ?? 0,
    end: e.end ?? 0,
    t: e.t ?? 0,
    visual: e.visual,
    overlay: e.overlay,
    sound: e.sound,
    field: e.field,
    value:
      e.op === "set" || e.op === "mark" || e.op === "mix" || e.op === "background"
        ? (e.value ?? null)
        : undefined,
  } as unknown as plan.Edit;
}

export function useEditor(dir: string | null, locked = false) {
  const [res, setRes] = useState<gui.EditResult | null>(null);
  const [error, setError] = useState("");
  // Selected items, in the order picked; the last is the one the inspector shows.
  const [selected, setSelected] = useState<Ref[]>([]);
  const undo = useRef<string[]>([]);
  const redo = useRef<string[]>([]);
  const [, bump] = useState(0);

  const setSelection = useCallback((r: Ref | null) => setSelected(r ? [r] : []), []);
  const toggleSelect = useCallback(
    (r: Ref) =>
      setSelected((s) => (s.some((x) => sameRef(x, r)) ? s.filter((x) => !sameRef(x, r)) : [...s, r])),
    [],
  );

  const take = useCallback((r: gui.EditResult, keepSel = true) => {
    setRes(r);
    setError("");
    if (!keepSel) setSelected([]);
  }, []);

  const load = useCallback(async () => {
    if (!dir) return;
    try {
      const r = await Api.LoadEditor(dir);
      setRes((prev) => {
        // Changed outside the editor (an agent): that change is one undo step.
        if (prev && prev.plan !== r.plan) {
          undo.current = [...undo.current, prev.plan].slice(-LIMIT);
          redo.current = [];
        }
        return r;
      });
      setError("");
    } catch (e) {
      setError(errorText(e));
    }
  }, [dir]);

  useEffect(() => {
    undo.current = [];
    redo.current = [];
    setRes(null);
    setSelected([]);
    void load();
    if (dir) void Api.WatchProject(dir);
  }, [dir, load]);

  useEffect(() => EventsOn("plan:changed", (d: string) => d === dir && void load()), [dir, load]);

  // applyMany makes edits as one change (one undo step).
  const accept = useCallback(
    (r: gui.EditResult) => {
      if (res && res.plan !== r.plan) {
        undo.current = [...undo.current, res.plan].slice(-LIMIT);
        redo.current = [];
      }
      take(r);
      if (r.ref?.beat) setSelected([r.ref as Ref]); // what was just added
    },
    [res, take],
  );

  // A change made while the last one is still being saved waits for it, when
  // that one cannot have moved the item this one is about.
  const latest = useRef(res);
  latest.current = res;
  const saving = useRef<{ done: Promise<void>; still: boolean } | null>(null);
  const settled = useCallback(async () => {
    while (saving.current?.still) await saving.current.done;
  }, []);

  const applyMany = useCallback(
    async (edits: EditInput[]) => {
      await settled();
      const res = latest.current;
      if (!dir || !res || edits.length === 0) return;
      if (locked) {
        setError("The video is still being made. You can change it when it is done.");
        return;
      }
      let done = () => {};
      const mine = {
        done: new Promise<void>((resolve) => {
          done = resolve;
        }),
        still: edits.every((e) => ["set", "mix", "background"].includes(e.op)),
      };
      saving.current = mine;
      try {
        const r = await Api.ApplyAtRevision(dir, res.revision, edits.map(toGo));
        latest.current = r;
        undo.current = [...undo.current, res.plan].slice(-LIMIT);
        redo.current = [];
        take(r);
        const last = edits[edits.length - 1];
        if (last.op === "delete" || last.op === "unmark") setSelected([]);
        else if (r.ref?.beat || r.ref?.kind === "marker") setSelected([r.ref as Ref]);
      } catch (err) {
        setError(errorText(err));
      } finally {
        if (saving.current === mine) saving.current = null;
        done();
      }
    },
    [dir, locked, take, settled],
  );
  const apply = useCallback((e: EditInput) => applyMany([e]), [applyMany]);

  const step = useCallback(
    async (from: typeof undo, to: typeof redo) => {
      if (!dir || !res || locked || from.current.length === 0) return;
      const snap = from.current[from.current.length - 1];
      try {
        const r = await Api.RestoreAtRevision(dir, res.revision, snap);
        from.current = from.current.slice(0, -1);
        to.current = [...to.current, res.plan];
        take(r, false);
        bump((n) => n + 1);
      } catch (err) {
        setError(errorText(err));
      }
    },
    [dir, res, locked, take],
  );

  // Parse once per change: the preview remounts when doc changes identity.
  const planText = res?.plan ?? "";
  const docText = res?.doc ?? "";
  const parsed = useMemo(() => {
    if (!planText) return null;
    const p = JSON.parse(planText) as PPlan;
    return { ...p, beats: p.beats ?? [] }; // a new project has none yet
  }, [planText]);
  const doc = useMemo(() => (docText ? (JSON.parse(docText) as Doc) : null), [docText]);
  return {
    res,
    plan: parsed,
    doc,
    issues: res?.issues ?? [],
    error,
    setError,
    selection: selected[selected.length - 1] ?? null,
    selected,
    setSelection,
    setSelected,
    toggleSelect,
    apply,
    applyMany,
    accept,
    settled,
    now: () => latest.current,
    load,
    undo: () => step(undo, redo),
    redo: () => step(redo, undo),
    canUndo: undo.current.length > 0,
    canRedo: redo.current.length > 0,
  };
}

export type Editor = ReturnType<typeof useEditor>;
