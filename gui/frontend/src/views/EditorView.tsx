// The editor: media bin | preview | inspector and chat, with the timeline
// below. Every change goes through Go (plan.json stays the source of truth),
// and changes made by an agent show up live.

import {
  ArrowClockwise,
  ArrowUUpLeft,
  ArrowUUpRight,
  ChatCircleDots,
  ClosedCaptioning,
  Export,
  MusicNote,
  Notepad,
  SlidersHorizontal,
  Sticker,
  TextT,
} from "@phosphor-icons/react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Progress } from "@/components/ui/progress";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { EventsOn, OnFileDrop, OnFileDropOff } from "../../wailsjs/runtime/runtime";
import AgentPanel from "../components/AgentPanel";
import { CaptionsPanel } from "../components/CaptionsPanel";
import Inspector from "../components/Inspector";
import MediaBin, { mediaEdit } from "../components/MediaBin";
import Player, { type Transport } from "../components/Player";
import SetupPanel from "../components/SetupPanel";
import SourceMonitor from "../components/SourceMonitor";
import Splitter, { useSize } from "../components/Splitter";
import Timeline, { type Hidden } from "../components/Timeline";
import { Api, errorText, type gui, type plan } from "../lib/api";
import { copyOf, deletesFor, type EditInput, type Item, itemsOf, sameRef, useEditor } from "../lib/editor";
import { Playhead } from "../lib/playhead";
import type { Doc } from "../renderer";

// The clipboard: copied items with their times relative to the first one.
let clipboard: { items: Item[]; plan: import("../lib/editor").PPlan } | null = null;

type Props = {
  project: gui.ProjectInfo | null;
  formats: plan.FormatSpec[];
  onChanged: () => void;
};

export default function EditorView({ project, formats, onChanged }: Props) {
  const ed = useEditor(project?.dir ?? null);
  const [playhead] = useState(() => new Playhead());
  const [playing, setPlaying] = useState(false);
  const transport = useRef<Transport | null>(null);
  const [voice, setVoice] = useState<gui.Voice | null>(null);
  const [exporting, setExporting] = useState<{ done: number; total: number } | null>(null);
  const [quality, setQuality] = useState("final");
  const [importing, setImporting] = useState(false);
  const importingRef = useRef(false);
  const [result, setResult] = useState("");
  const [showSetup, setShowSetup] = useState(false);
  const [side, setSide] = useState<"inspect" | "captions" | "audio" | "chat">("inspect");
  const [picked, setPicked] = useState<string | null>(null);
  const [srcW, setSrcW] = useSize("source", 520, 240, 1100);
  const [binW, setBinW] = useSize("bin", 330, 180, 640);
  const [sideW, setSideW] = useSize("side", 330, 240, 600);
  const [tlH, setTlH] = useSize("timeline2", 390, 160, 700);
  const [hidden, setHidden] = useState<Hidden>({ overlays: false, sfx: false, voice: false });

  const dir = project?.dir ?? "";
  const items = useMemo(() => (ed.plan ? itemsOf(ed.plan) : []), [ed.plan]);
  const empty = !!ed.plan && !ed.doc; // no timed beats yet

  // Hidden or muted tracks change only what the preview shows and plays.
  const shown = useMemo((): Doc | null => {
    const d = ed.doc;
    if (!d || (!hidden.overlays && !hidden.sfx && !hidden.voice)) return d;
    return {
      ...d,
      beats: hidden.overlays ? d.beats.map((b) => ({ ...b, overlays: [] })) : d.beats,
      sfx: hidden.sfx ? [] : d.sfx,
      narration: hidden.voice ? undefined : d.narration,
    } as Doc;
  }, [ed.doc, hidden]);

  // The narration's waveform and words (reloaded when the plan's audio changes).
  const audioKey = ed.plan ? JSON.stringify(ed.plan.audio ?? null) : "";
  useEffect(() => {
    if (!dir || !audioKey) return;
    Api.Voice(dir)
      .then(setVoice)
      .catch(() => setVoice(null));
  }, [dir, audioKey]);

  useEffect(() => EventsOn("export:progress", (p: { done: number; total: number }) => setExporting(p)), []);

  const revision = ed.res?.revision;
  const { accept, setError } = ed;
  const importMedia = useCallback(
    async (paths?: string[]) => {
      if (!dir || !revision || importingRef.current) return;
      importingRef.current = true;
      setImporting(true);
      try {
        const saved = paths
          ? await Api.ImportMedia(dir, revision, paths)
          : await Api.PickMedia(dir, revision);
        if (saved.revision) accept(saved);
      } catch (err) {
        setError(errorText(err));
      } finally {
        importingRef.current = false;
        setImporting(false);
      }
    },
    [dir, revision, accept, setError],
  );
  useEffect(() => {
    OnFileDrop((_x, _y, paths) => {
      if (paths.length) void importMedia(paths);
    }, true);
    return OnFileDropOff;
  }, [importMedia]);

  const { apply, applyMany, undo, redo, selection, selected } = ed;
  const duration = ed.doc?.duration ?? 0;
  const fps = ed.doc?.fps ?? 30;
  const seek = useCallback(
    (t: number) => {
      const next = Math.max(0, Math.min(duration, t));
      playhead.set(next);
      transport.current?.seek(next);
    },
    [duration, playhead],
  );

  const selectedItems = useCallback(
    () => items.filter((it) => selected.some((r) => sameRef(r, it.ref))),
    [items, selected],
  );
  const copy = useCallback(
    (its: Item[]) => {
      if (its.length > 0 && ed.plan) clipboard = { items: its, plan: ed.plan };
    },
    [ed.plan],
  );
  const paste = useCallback(
    (at: number) => {
      if (!clipboard) return;
      const t0 = Math.min(...clipboard.items.map((i) => i.start));
      const cb = clipboard;
      const edits = cb.items
        .map((it) => copyOf(cb.plan, it, at + (it.start - t0)))
        .filter((e): e is EditInput => e !== null);
      void applyMany(edits);
    },
    [applyMany],
  );
  // Edit points: every cut between shots and every beat edge.
  const cuts = useMemo(() => {
    const out = new Set<number>([0, duration]);
    for (const it of items) if (it.track === "shots") out.add(it.start);
    return [...out].sort((a, b) => a - b);
  }, [items, duration]);

  // Keyboard, Premiere's keys where it has them.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement;
      if (e.defaultPrevented || target.closest("[role=menu], [role=tablist]")) return;
      const tag = target.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      const time = playhead.time;
      const k = e.key.toLowerCase();
      const mod = e.ctrlKey || e.metaKey;
      const sel = selectedItems();
      if (mod && k === "z") {
        e.preventDefault();
        if (e.shiftKey) void redo();
        else void undo();
      } else if (mod && k === "y") {
        e.preventDefault();
        void redo();
      } else if (mod && k === "k") {
        e.preventDefault();
        void apply({ op: "split", t: time });
      } else if (mod && k === "c") {
        copy(sel);
      } else if (mod && k === "x") {
        copy(sel);
        void applyMany(deletesFor(sel.map((i) => i.ref)));
      } else if (mod && k === "v") {
        e.preventDefault();
        paste(time);
      } else if (mod && k === "a") {
        e.preventDefault();
        ed.setSelected(items.map((i) => i.ref));
      } else if (k === "delete" || k === "backspace") {
        if (selection?.kind === "marker") void apply({ op: "unmark", ref: selection });
        else void applyMany(deletesFor(selected));
      } else if (e.altKey && (k === "arrowleft" || k === "arrowright") && sel.length > 0) {
        // Nudge the selection by a frame (Shift: 10 frames).
        e.preventDefault();
        const d = ((e.shiftKey ? 10 : 1) / fps) * (k === "arrowleft" ? -1 : 1);
        void applyMany(
          sel.map((it) => ({ op: "move" as const, ref: it.ref, start: Math.max(0, it.start + d) })),
        );
      } else if (k === "arrowleft" || k === "arrowright") {
        e.preventDefault();
        const d = (e.shiftKey ? 1 : 1 / fps) * (k === "arrowleft" ? -1 : 1);
        seek(time + d);
      } else if (k === "arrowup") {
        e.preventDefault();
        seek([...cuts].reverse().find((c) => c < time - 1e-3) ?? 0);
      } else if (k === "arrowdown") {
        e.preventDefault();
        seek(cuts.find((c) => c > time + 1e-3) ?? duration);
      } else if (k === "j") {
        if (playing) transport.current?.toggle();
        seek(time - 1);
      } else if (k === "k" && !mod) {
        if (playing) transport.current?.toggle();
      } else if (k === "l") {
        if (!playing) transport.current?.toggle();
      } else if (k === "m" && !mod) {
        void apply({ op: "mark", t: time });
      } else if (k === "home") seek(0);
      else if (k === "end") seek(duration);
      else if (k === "escape") ed.setSelection(null);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [
    apply,
    applyMany,
    undo,
    redo,
    selection,
    selected,
    selectedItems,
    items,
    playhead,
    fps,
    duration,
    seek,
    ed,
    copy,
    paste,
    cuts,
    playing,
  ]);

  if (!project) {
    return <p className="muted empty">Open or create a project on the Projects screen.</p>;
  }

  const changeFormat = async (id: string) => {
    try {
      await Api.SetFormat(dir, id);
      onChanged();
      await ed.load();
    } catch (e) {
      ed.setError(errorText(e));
    }
  };

  const exportVideo = async () => {
    setResult("");
    setExporting({ done: 0, total: 1 });
    try {
      setResult(await Api.ExportVideo(dir, quality));
    } catch (e) {
      const msg = errorText(e);
      if (!/export cancelled/.test(msg)) ed.setError(msg);
    } finally {
      setExporting(null);
    }
  };

  return (
    <div className="editor">
      <div className="editor-bar">
        <div className="editor-title">
          <h1 className="title" title={project.title}>
            {project.title}
          </h1>
          <NativeSelect
            size="sm"
            value={project.format}
            onChange={(e) => changeFormat(e.target.value)}
            aria-label="Video size"
          >
            {formats.map((f) => (
              <NativeSelectOption key={f.id} value={f.id}>
                {f.name}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
        <fieldset className="editor-tools" aria-label="Edit tools">
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            onClick={() => void undo()}
            disabled={!ed.canUndo}
            title="Undo (Ctrl+Z)"
            aria-label="Undo"
          >
            <ArrowUUpLeft size={16} />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            onClick={() => void redo()}
            disabled={!ed.canRedo}
            title="Redo (Ctrl+Shift+Z)"
            aria-label="Redo"
          >
            <ArrowUUpRight size={16} />
          </Button>
          <Separator orientation="vertical" className="bar-sep" />
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={!ed.doc}
            title="Add a big kinetic word at the playhead"
            onClick={() =>
              apply({
                op: "insert",
                start: playhead.time,
                end: playhead.time + 1.2,
                visual: { type: "kinetic", text: "new text", font: "comic" },
              })
            }
          >
            <TextT size={16} /> Text
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={!ed.doc}
            title="Add a sticker at the playhead"
            onClick={() =>
              apply({
                op: "insert",
                start: playhead.time,
                end: playhead.time + 1.5,
                overlay: { type: "sticker", text: "sticker", style: "red" },
              })
            }
          >
            <Sticker size={16} /> Sticker
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={!ed.doc}
            title="Add a sound effect at the playhead"
            onClick={() => apply({ op: "insert", start: playhead.time, sfx: { at: 0, sound: "whoosh" } })}
          >
            <MusicNote size={16} /> Sound
          </Button>
          <Separator orientation="vertical" className="bar-sep" />
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            onClick={() => ed.load()}
            title="Reload plan.json"
            aria-label="Reload"
          >
            <ArrowClockwise size={16} />
          </Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-pressed={showSetup || empty}
            disabled={empty}
            onClick={() => setShowSetup((v) => !v)}
          >
            <Notepad size={16} /> Script & voice
          </Button>
        </fieldset>
        {exporting ? (
          <div className="export-progress">
            Exporting {Math.floor((exporting.done * 100) / Math.max(exporting.total, 1))}%
            <Progress
              aria-label="Export progress"
              value={Math.min(100, (exporting.done * 100) / Math.max(1, exporting.total))}
              className="w-28"
            />
            <Button type="button" variant="outline" size="sm" onClick={() => Api.CancelExport()}>
              Cancel
            </Button>
          </div>
        ) : (
          <div className="export-actions">
            <NativeSelect
              aria-label="Export quality"
              value={quality}
              onChange={(e) => setQuality(e.target.value)}
            >
              <NativeSelectOption value="draft">Draft</NativeSelectOption>
              <NativeSelectOption value="final">Final</NativeSelectOption>
            </NativeSelect>
            <Button type="button" size="sm" onClick={exportVideo} disabled={!ed.doc}>
              <Export size={16} /> Export
            </Button>
          </div>
        )}
      </div>
      {ed.error && (
        <div className="notice error">
          {ed.error}{" "}
          <Button type="button" variant="link" className="text-wrap px-0" onClick={() => ed.setError("")}>
            Dismiss
          </Button>
        </div>
      )}
      {result && (
        <p className="notice ok">
          Saved <code>{result}</code>{" "}
          <Button
            type="button"
            variant="link"
            className="text-wrap px-0"
            onClick={() => Api.RevealFile(result)}
          >
            Show in folder
          </Button>
        </p>
      )}
      {(empty || showSetup) && (
        <SetupPanel
          dir={dir}
          onDone={() => setShowSetup(false)}
          onChanged={() => {
            if (empty) setShowSetup(true);
            onChanged();
            void ed.load();
          }}
        />
      )}
      {ed.plan && ed.doc && !showSetup && (
        <div className="studio" style={{ gridTemplateColumns: `minmax(0, 1fr) 4px ${sideW}px` }}>
          <div className="studio-main" style={{ gridTemplateRows: `minmax(0, 1fr) 4px ${tlH}px` }}>
            <div className="studio-row" style={{ gridTemplateColumns: `${srcW}px 4px minmax(0, 1fr)` }}>
              <SourceMonitor
                plan={ed.plan}
                id={picked && ed.plan.assets?.[picked] ? picked : null}
                thumbnails={ed.res?.thumbnails}
                onInsert={(id, overlay) => {
                  if (!ed.plan) return;
                  const edit = mediaEdit(ed.plan, id, playhead.time, overlay);
                  if (edit) void apply(edit);
                }}
                onMusic={(id) => {
                  setSide("audio");
                  void apply({ op: "mix", field: "music", value: id });
                }}
              />
              <Splitter dir="x" size={srcW} onSize={setSrcW} />
              <Player
                doc={shown ?? ed.doc}
                playhead={playhead}
                onPlaying={setPlaying}
                playing={playing}
                title={project.title}
                transport={transport}
                plan={ed.plan}
                selection={selection}
                onSelect={ed.setSelection}
                onEdit={(e) => void apply(e)}
              />
            </div>
            <Splitter dir="y" size={tlH} onSize={setTlH} invert />
            <div className="studio-row" style={{ gridTemplateColumns: `${binW}px 4px minmax(0, 1fr)` }}>
              <MediaBin
                plan={ed.plan}
                title={project.title}
                picked={picked}
                onPick={setPicked}
                playhead={playhead}
                onEdit={apply}
                importing={importing}
                thumbnails={ed.res?.thumbnails}
                onImport={() => void importMedia()}
                onMusic={(id) => {
                  setSide("audio");
                  void apply({ op: "mix", field: "music", value: id });
                }}
              />
              <Splitter dir="x" size={binW} onSize={setBinW} />
              <Timeline
                title={project.title}
                fps={fps}
                plan={ed.plan}
                items={items}
                duration={duration}
                playhead={playhead}
                voice={voice}
                issues={ed.issues}
                selection={selection}
                selected={selected}
                hidden={hidden}
                onToggleTrack={(t) => setHidden((h) => ({ ...h, [t]: !h[t] }))}
                onToggleSelect={ed.toggleSelect}
                onCopy={copy}
                onDelete={(refs) => void applyMany(deletesFor(refs))}
                playing={playing}
                onToggle={() => transport.current?.toggle()}
                onSeek={(t) => seek(t)}
                onSelect={ed.setSelection}
                onEdit={(e) => void apply(e)}
              />
            </div>
          </div>
          <Splitter dir="x" size={sideW} onSize={setSideW} invert />
          <Tabs
            className="side"
            value={side}
            onValueChange={(value) => {
              if (value === "inspect" || value === "captions" || value === "audio" || value === "chat")
                setSide(value);
            }}
          >
            <TabsList variant="line" className="side-tabs" aria-label="Editor panels">
              <TabsTrigger value="inspect">
                <SlidersHorizontal /> Inspector
              </TabsTrigger>
              <TabsTrigger value="captions">
                <ClosedCaptioning /> Captions
              </TabsTrigger>
              <TabsTrigger value="audio">
                <MusicNote /> Audio
              </TabsTrigger>
              <TabsTrigger value="chat">
                <ChatCircleDots /> Agent
              </TabsTrigger>
            </TabsList>
            <TabsContent value="inspect" className="side-panel">
              <Inspector
                plan={ed.plan}
                selection={selection}
                item={selection ? items.find((item) => sameRef(item.ref, selection)) : undefined}
                onImportFont={async (target) => {
                  if (!revision) return;
                  const imported = await Api.PickFont(dir, revision, target as plan.Ref);
                  if (imported.font) accept(imported.edit);
                }}
                fps={fps}
                count={selected.length}
                playhead={playhead}
                onEdit={apply}
              />
            </TabsContent>
            <TabsContent value="captions" className="side-panel">
              <CaptionsPanel
                project={project}
                onSaved={() => {
                  onChanged();
                  void ed.load();
                }}
              />
            </TabsContent>
            <TabsContent value="audio" className="side-panel">
              <div className="insp mixer">
                <Label htmlFor="mixer-music">
                  Music
                  <NativeSelect
                    id="mixer-music"
                    value={ed.plan.audio?.music ?? ""}
                    onChange={(e) => void apply({ op: "mix", field: "music", value: e.target.value })}
                  >
                    <NativeSelectOption value="">No music</NativeSelectOption>
                    {Object.entries(ed.plan.assets ?? {})
                      .filter(([, a]) => a.kind === "audio")
                      .map(([id]) => (
                        <NativeSelectOption key={id} value={id}>
                          {id}
                        </NativeSelectOption>
                      ))}
                  </NativeSelect>
                </Label>
                {(
                  [
                    ["Narration", "narrationGain", 1],
                    ["Music", "musicGain", 0.14],
                    ["Effects", "effectsGain", 0.45],
                  ] as const
                ).map(([label, field, fallback]) => (
                  <Label key={field} htmlFor={`mixer-${field}`}>
                    {label} level (%)
                    <Input
                      id={`mixer-${field}`}
                      key={ed.plan?.audio?.[field] ?? fallback}
                      type="number"
                      min={0}
                      max={100}
                      defaultValue={Math.round((ed.plan?.audio?.[field] ?? fallback) * 100)}
                      onBlur={(e) => {
                        const value = e.target.valueAsNumber / 100;
                        if (
                          Number.isFinite(value) &&
                          value >= 0 &&
                          value <= 1 &&
                          value !== Math.round((ed.plan?.audio?.[field] ?? fallback) * 100) / 100
                        )
                          void apply({ op: "mix", field, value });
                      }}
                    />
                  </Label>
                ))}
              </div>
            </TabsContent>
            <TabsContent value="chat" className="side-panel agent-host" keepMounted>
              <AgentPanel
                dir={dir}
                playhead={playhead}
                selected={selected}
                revision={revision ?? ""}
                onSaved={accept}
                onSeek={seek}
              />
            </TabsContent>
          </Tabs>
        </div>
      )}
    </div>
  );
}
