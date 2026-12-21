// Editor state shared by the timeline, inspector and preview: the plan as
// saved, the items it shows on the timeline, and undo/redo.
import { useCallback, useEffect, useRef, useState } from "react";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import type { Doc } from "../renderer";
import { Api, errorText, type gui, type plan } from "./api";

export type Kind = "shot" | "overlay" | "sfx" | "beat";
export type Ref = { beat: string; kind: Kind; index: number };

export const refKey = (r: Ref) => `${r.beat}:${r.kind}:${r.index}`;
export const sameRef = (a: Ref | null, b: Ref | null) => !!a && !!b && refKey(a) === refKey(b);

// The parts of plan.json the editor reads. Visuals and overlays stay loose
// records: the inspector edits them field by field.
export type PVisual = { type: string; [k: string]: unknown };
export type POverlay = { type: string; at?: number; dur?: number; text?: string; [k: string]: unknown };
export type PBeat = {
  id: string;
  text: string;
  start: number;
  end: number;
  locked?: boolean;
  visual: PVisual;
  shots?: { at: number; visual: PVisual }[];
  overlays?: POverlay[];
  sfx?: { at: number; sound: string }[];
};
export type PPlan = {
  title: string;
  format: string;
  beats: PBeat[];
  assets?: Record<string, { file: string; kind?: string; source?: string }>;
  [k: string]: unknown;
};

// One block on the timeline, in absolute seconds.
export type Item = {
  ref: Ref;
  track: "shots" | "overlays" | "sfx";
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
    s("sound") ||
    (s("code") ? s("code").split("\n")[0] : "") ||
    v.type
  );
}

export function itemsOf(p: PPlan): Item[] {
  const out: Item[] = [];
  const laneEnds: number[] = [];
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
      let lane = laneEnds.findIndex((e) => e <= start + 1e-6);
      if (lane < 0) lane = laneEnds.length;
      laneEnds[lane] = end;
      out.push({
        ref: { beat: b.id, kind: "overlay", index: i },
        track: "overlays",
        lane,
        start,
        end,
        label: labelOf(o),
        type: o.type,
      });
    });
    (b.sfx ?? []).forEach((x, i) => {
      const start = b.start + x.at;
      out.push({
        ref: { beat: b.id, kind: "sfx", index: i },
        track: "sfx",
        lane: 0,
        start,
        end: start + 0.35,
        label: x.sound,
        type: "sfx",
      });
    });
  }
  return out;
}

// The plan object a ref points at (for the inspector).
export function lookup(p: PPlan, r: Ref): Record<string, unknown> | null {
  const b = p.beats.find((x) => x.id === r.beat);
  if (!b) return null;
  switch (r.kind) {
    case "beat":
      return b as unknown as Record<string, unknown>;
    case "shot":
      return (r.index === 0 ? b.visual : b.shots?.[r.index - 1]?.visual) ?? null;
    case "overlay":
      return (b.overlays?.[r.index] as Record<string, unknown>) ?? null;
    case "sfx":
      return (b.sfx?.[r.index] as unknown as Record<string, unknown>) ?? null;
  }
}

export type EditInput = {
  op: "move" | "trim" | "split" | "delete" | "insert" | "set" | "edge";
  ref?: Ref;
  start?: number;
  end?: number;
  t?: number;
  visual?: PVisual;
  overlay?: POverlay;
  sfx?: { at: number; sound: string };
  field?: string;
  value?: unknown;
};

const LIMIT = 100;

// useEditor loads a project, applies edits through Go, keeps undo/redo
// snapshots and reloads when someone else changes plan.json.
export function useEditor(dir: string | null) {
  const [res, setRes] = useState<gui.EditResult | null>(null);
  const [error, setError] = useState("");
  const [selection, setSelection] = useState<Ref | null>(null);
  const undo = useRef<string[]>([]);
  const redo = useRef<string[]>([]);
  const [, bump] = useState(0);

  const take = useCallback((r: gui.EditResult, keepSel = true) => {
    setRes(r);
    setError("");
    if (!keepSel) setSelection(null);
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
    setSelection(null);
    void load();
    if (dir) void Api.WatchProject(dir);
  }, [dir, load]);

  useEffect(() => EventsOn("plan:changed", (d: string) => d === dir && void load()), [dir, load]);

  const apply = useCallback(
    async (e: EditInput) => {
      if (!dir || !res) return;
      try {
        // A plain object: Go decodes "value" as raw JSON of any type.
        const edit = {
          op: e.op,
          ref: e.ref ?? { beat: "", kind: "", index: 0 },
          start: e.start ?? 0,
          end: e.end ?? 0,
          t: e.t ?? 0,
          visual: e.visual,
          overlay: e.overlay,
          sfx: e.sfx,
          field: e.field,
          value: e.op === "set" ? (e.value ?? null) : undefined,
        } as unknown as plan.Edit;
        const r = await Api.ApplyEdit(dir, edit);
        undo.current = [...undo.current, res.plan].slice(-LIMIT);
        redo.current = [];
        take(r);
        if (e.op === "delete") setSelection(null);
        else if (r.ref?.beat) setSelection(r.ref as Ref);
      } catch (err) {
        setError(errorText(err));
      }
    },
    [dir, res, take],
  );

  const step = useCallback(
    async (from: typeof undo, to: typeof redo) => {
      if (!dir || !res || from.current.length === 0) return;
      const snap = from.current[from.current.length - 1];
      try {
        const r = await Api.RestorePlan(dir, snap);
        from.current = from.current.slice(0, -1);
        to.current = [...to.current, res.plan];
        take(r, false);
        bump((n) => n + 1);
      } catch (err) {
        setError(errorText(err));
      }
    },
    [dir, res, take],
  );

  const parsed = res ? (JSON.parse(res.plan) as PPlan) : null;
  const doc = res?.doc ? (JSON.parse(res.doc) as Doc) : null;
  return {
    res,
    plan: parsed,
    doc,
    issues: res?.issues ?? [],
    error,
    setError,
    selection,
    setSelection,
    apply,
    load,
    undo: () => step(undo, redo),
    redo: () => step(redo, undo),
    canUndo: undo.current.length > 0,
    canRedo: redo.current.length > 0,
  };
}

export type Editor = ReturnType<typeof useEditor>;
