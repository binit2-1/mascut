// The editor: things to add | the video | settings of what is selected, with
// the timeline below. Every change goes through Go (plan.json stays the source of truth),
// and changes made by an agent show up live.

import {
  ArrowLeft,
  CaretDown,
  ClosedCaptioning,
  Export,
  FilmStrip,
  Keyboard,
  Megaphone,
  MusicNote,
  Notepad,
  Sparkle,
  Sticker,
  TextT,
} from "@phosphor-icons/react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuShortcut,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Progress } from "@/components/ui/progress";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { StickerPanel, TextPanel } from "../components/AddPanels";
import AgentPanel, { rememberCreation } from "../components/AgentPanel";
import AudioDrop from "../components/AudioDrop";
import AudioPanel from "../components/AudioPanel";
import BuildPanel from "../components/BuildPanel";
import { CaptionsPanel } from "../components/CaptionsPanel";
import Inspector from "../components/Inspector";
import MediaBin from "../components/MediaBin";
import PartDialog from "../components/PartDialog";
import Player, { type Transport } from "../components/Player";
import PublishDialog from "../components/PublishDialog";
import SetupPanel from "../components/SetupPanel";
import ShortcutsDialog from "../components/ShortcutsDialog";
import Splitter, { useSize } from "../components/Splitter";
import Timeline, { type Hidden } from "../components/Timeline";
import { Api, errorText, type gui, type plan, type project as projectModels } from "../lib/api";
import { carryOn, useCreation } from "../lib/creation";
import { fileName, isAudio, isRecording, useFileDrop } from "../lib/drop";
import {
  copyOf,
  deletesFor,
  type EditInput,
  type Item,
  itemsOf,
  type POverlay,
  sameRef,
  useEditor,
} from "../lib/editor";
import { Playhead } from "../lib/playhead";
import type { Doc } from "../renderer";

// The clipboard: copied items with their times relative to the first one.
// No item: the whole video.
const noRef = { beat: "", kind: "", index: 0 };

let clipboard: { items: Item[]; plan: import("../lib/editor").PPlan } | null = null;

type Panel = "media" | "text" | "stickers" | "captions" | "audio" | "chat";
const PANELS = [
  { id: "media", label: "Media", icon: FilmStrip },
  { id: "text", label: "Text", icon: TextT },
  { id: "stickers", label: "Stickers", icon: Sticker },
  { id: "captions", label: "Captions", icon: ClosedCaptioning },
  { id: "audio", label: "Audio", icon: MusicNote },
  { id: "chat", label: "AI", icon: Sparkle },
] as const;

const clock = (s: number) =>
  `${Math.floor(Math.round(s) / 60)}:${String(Math.round(s) % 60).padStart(2, "0")}`;

// A small outline in the shape of the video.
function Shape({ of }: { of?: plan.FormatSpec }) {
  const { width: w = 16, height: h = 9 } = of ?? {};
  const k = 14 / Math.max(w, h);
  return (
    <span className="shape" aria-hidden="true">
      <span style={{ width: w * k, height: h * k }} />
    </span>
  );
}

type Props = {
  onBack: () => void;
  onCreateVideo: (idea?: string, recording?: string) => void;
  project: gui.ProjectInfo | null;
  formats: plan.FormatSpec[];
  onChanged: () => void;
  onOpen: (dir: string) => void;
};

export default function EditorView({ project, formats, onChanged, onBack, onCreateVideo, onOpen }: Props) {
  const made = useCreation();
  const creation = made && made.dir === project?.dir ? made : null;
  const making = !!creation?.running;
  const [drafting, setDrafting] = useState<projectModels.Drafting | null>(null);
  // Whoever makes the video writes the plan, so nobody else may until it is done.
  const locked = making || !!drafting;
  const ed = useEditor(project?.dir ?? null, locked);
  const [playhead] = useState(() => new Playhead());
  const [playing, setPlaying] = useState(false);
  const transport = useRef<Transport | null>(null);
  const [voice, setVoice] = useState<gui.Voice | null>(null);
  const [exporting, setExporting] = useState<{ done: number; total: number } | null>(null);
  // Another process may still be filling this video with pictures.
  const openDir = project?.dir ?? "";
  useEffect(() => {
    if (!openDir) return;
    const check = () =>
      Api.Drafting(openDir)
        .then((d) => setDrafting(d ?? null))
        .catch(() => {});
    void check();
    const timer = setInterval(check, 2000);
    return () => clearInterval(timer);
  }, [openDir]);
  const [keys, setKeys] = useState(false); // the list of shortcuts
  const [publishing, setPublishing] = useState(false);
  const [adding, setAdding] = useState(false); // a part
  // A draft or a part that was stopped can carry on.
  const [unfinished, setUnfinished] = useState("");
  // biome-ignore lint/correctness/useExhaustiveDependencies: looked at again whenever the making ends
  useEffect(() => {
    if (openDir)
      Api.Unfinished(openDir)
        .then(setUnfinished)
        .catch(() => setUnfinished(""));
  }, [openDir, locked]);
  const video = project?.thumbnailOf ?? ""; // this is a thumbnail of that video
  const [importing, setImporting] = useState(false);
  const importingRef = useRef(false);
  const [result, setResult] = useState("");
  const [note, setNote] = useState("");
  const [showSetup, setShowSetup] = useState(false);
  const [side, setSide] = useState<Panel>(creation ? "chat" : "media");
  // When it is done the chat takes over, with the making of it as its start.
  const shownBuild = making ? creation : null;
  if (creation && !making) rememberCreation(creation);
  const [libW, setLibW] = useSize("library", 360, 280, 640);
  const [sideW, setSideW] = useSize("settings", 270, 220, 520);
  const [tlH, setTlH] = useSize("timeline3", 300, 160, 700);
  const [hidden, setHidden] = useState<Hidden>({ overlays: false, voice: false });

  const dir = project?.dir ?? "";
  const items = useMemo(() => (ed.plan ? itemsOf(ed.plan) : []), [ed.plan]);
  const empty = !!ed.plan && !ed.doc; // no timed beats yet

  // Hidden or muted tracks change only what the preview shows and plays.
  const shown = useMemo((): Doc | null => {
    const d = ed.doc;
    if (!d || (!hidden.overlays && !hidden.voice)) return d;
    return {
      ...d,
      beats: hidden.overlays ? d.beats.map((b) => ({ ...b, overlays: [] })) : d.beats,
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

  const seekRef = useRef<(t: number) => void>(() => {});
  const picked = items.find((i) => sameRef(i.ref, ed.selection));
  const timeRef = useRef(() => playhead.time);
  const pickedRef = useRef(picked);
  pickedRef.current = picked;
  const askAI = useCallback(() => {
    setSide("chat");
    const it = pickedRef.current; // show what the question is about
    if (it && (timeRef.current() < it.start || timeRef.current() >= it.end))
      seekRef.current(it.start + (it.end - it.start) * 0.6);
    // The menu gives the focus back to the timeline first.
    setTimeout(() => document.querySelector<HTMLTextAreaElement>(".chat-box textarea")?.focus(), 80);
  }, []);
  const revision = ed.res?.revision;
  const { accept, setError } = ed;
  const importMedia = useCallback(
    async (paths?: string[]) => {
      if (!dir || !revision || locked || importingRef.current) return;
      importingRef.current = true;
      setImporting(true);
      try {
        const saved = paths
          ? await Api.ImportMedia(dir, revision, paths)
          : await Api.PickMedia(dir, revision);
        if (saved.revision) accept(saved);
        return !!saved.revision;
      } catch (err) {
        setError(errorText(err));
        return false;
      } finally {
        importingRef.current = false;
        setImporting(false);
      }
    },
    [dir, revision, locked, accept, setError],
  );

  // Pictures and clips go into the project. A recording, song or sound could
  // be many things: over the chat it joins the message, elsewhere we ask.
  const [audio, setAudio] = useState<{ file: string; as?: string }[]>([]);
  const [attached, setAttached] = useState<string[]>([]);
  const [attachedOwn, setAttachedOwn] = useState<string[]>([]);
  // Something for the AI: a picture goes into the project first. A clip may be
  // a recording of the voice as well, so the AI is told about both.
  const attach = useCallback(
    async (paths: string[]) => {
      const voices = paths.filter((p) => isRecording(p));
      const pictures = paths.filter((p) => !isAudio(p));
      if (pictures.length && (await importMedia(pictures)))
        setAttachedOwn((list) => [...new Set([...list, ...pictures.map(fileName)])]);
      if (voices.length) setAttached((list) => [...new Set([...list, ...voices])]);
    },
    [importMedia],
  );
  useFileDrop(!!dir, (paths, x, y) => {
    if (locked) return;
    if (document.elementFromPoint(x, y)?.closest(".chat") && ed.doc) return void attach(paths);
    const sounds = paths.filter(isAudio);
    const rest = paths.filter((p) => !isAudio(p));
    if (rest.length) void importMedia(rest);
    if (!sounds.length) return;
    if (!ed.doc) onCreateVideo("", sounds[0]);
    else setAudio(sounds.map((file) => ({ file })));
  });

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
  seekRef.current = seek;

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

  // What is left or right of the playhead goes: of what is selected, or else
  // of the clip that shows.
  const trimTo = useCallback(
    (side: "start" | "end") => {
      const t = playhead.time;
      const over = (it?: Item) => it && t > it.start + 0.05 && t < it.end - 0.05;
      const it = over(pickedRef.current)
        ? pickedRef.current
        : items.find((i) => i.track === "shots" && over(i));
      if (it) void apply({ op: "trim", ref: it.ref, start: it.start, end: it.end, [side]: t });
    },
    [apply, items, playhead],
  );

  // Something new over whatever is showing. Text is ready to type into.
  const addOverlay = useCallback(
    (overlay: POverlay) => {
      if (playing) transport.current?.toggle();
      if (overlay.type === "text") transport.current?.typeSoon();
      const start = Math.floor(playhead.time * 100) / 100; // never after the playhead
      void apply({ op: "insert", start, overlay });
    },
    [apply, playhead, playing],
  );
  const addText = useCallback(
    () => addOverlay({ type: "text", text: "Text", x: 50, y: 50, size: 90, enter: "none" }),
    [addOverlay],
  );

  // Keyboard: the keys of Premiere and of CapCut (ShortcutsDialog lists them).
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement;
      if (e.defaultPrevented || target.closest("dialog, [role=menu], [role=listbox], [role=tablist]")) return;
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
      } else if (mod && (k === "k" || k === "b")) {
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
        const d = ((e.shiftKey ? 5 : 1) / fps) * (k === "arrowleft" ? -1 : 1);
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
      } else if (k === "t" && !mod) {
        e.preventDefault();
        addText();
      } else if ((k === "q" || k === "w") && !mod) {
        trimTo(k === "q" ? "start" : "end");
      } else if (k === "?") {
        setKeys(true);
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
    addText,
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
    trimTo,
  ]);

  // biome-ignore lint/correctness/useExhaustiveDependencies: only when the making starts or ends
  useEffect(() => {
    if (making) setSide("chat");
    else if (creation) void ed.load(); // what was made is in the file now
  }, [making]);

  if (!project) {
    return (
      <div className="empty">
        <p className="muted">No project is open.</p>
        <Button type="button" onClick={onBack} data-back>
          <ArrowLeft size={16} /> Projects
        </Button>
      </div>
    );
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

  const format = formats.find((f) => f.id === project.format);

  const exportVideo = async (quality: "final" | "draft") => {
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
      <header className="editor-bar">
        <Button
          type="button"
          variant="ghost"
          size="sm"
          data-back
          onClick={video ? () => onOpen(video) : onBack}
          title={video ? "Back to the video. The thumbnail is saved." : "Back to all projects"}
        >
          <ArrowLeft size={16} /> {video ? "Back to the video" : "Projects"}
        </Button>
        <div className="editor-title">
          <h1 className="title" title={project.title}>
            {project.title}
          </h1>
          {drafting ? (
            <span className="drafting" role="status">
              Still being made. {drafting.step}…
            </span>
          ) : (
            <span className="muted">{ed.error ? "Not saved" : "Saved"}</span>
          )}
        </div>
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
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              title="Keyboard shortcuts (?)"
              aria-label="Keyboard shortcuts"
              onClick={() => setKeys(true)}
            >
              <Keyboard size={19} />
            </Button>
            {!video && (
              <>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() => setPublishing(true)}
                  disabled={!ed.doc || locked}
                  title="Thumbnail, titles, description, subtitles"
                >
                  <Megaphone size={16} /> Publish kit
                </Button>
                <span className="export-split">
                  <Button
                    type="button"
                    size="sm"
                    onClick={() => void exportVideo("final")}
                    disabled={!ed.doc || locked}
                    title="Save the video in the best quality"
                  >
                    <Export size={16} /> Export
                  </Button>
                  <DropdownMenu>
                    <DropdownMenuTrigger
                      disabled={!ed.doc || locked}
                      aria-label="Other ways to export"
                      render={<Button type="button" size="icon-sm" />}
                    >
                      <CaretDown size={13} weight="bold" />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" className="w-60">
                      <DropdownMenuItem onClick={() => void exportVideo("final")}>
                        Best quality
                        <DropdownMenuShortcut className="tracking-normal">For uploading</DropdownMenuShortcut>
                      </DropdownMenuItem>
                      <DropdownMenuItem onClick={() => void exportVideo("draft")}>
                        Quick draft
                        <DropdownMenuShortcut className="tracking-normal">
                          Faster, to check it
                        </DropdownMenuShortcut>
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </span>
              </>
            )}
          </div>
        )}
      </header>
      {ed.error && (
        <div className="notice error">
          {ed.error}{" "}
          <Button type="button" variant="link" className="text-wrap px-0" onClick={() => ed.setError("")}>
            Dismiss
          </Button>
        </div>
      )}
      {adding && ed.plan && (
        <PartDialog
          dir={dir}
          plan={ed.plan}
          after={
            ed.selection && ed.selection.kind !== "marker"
              ? ed.selection.beat
              : (ed.plan.beats.find((b) => playhead.time >= b.start && playhead.time < b.end)?.id ?? "")
          }
          onClose={() => setAdding(false)}
        />
      )}
      {keys && <ShortcutsDialog onClose={() => setKeys(false)} />}
      {publishing && <PublishDialog dir={dir} onOpen={onOpen} onClose={() => setPublishing(false)} />}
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
      {note && (
        <p className="notice ok" role="status">
          {note}{" "}
          <Button type="button" variant="link" className="px-0" onClick={() => setNote("")}>
            OK
          </Button>
        </p>
      )}
      {empty && making && creation && (
        <div className="studio studio-build" style={{ gridTemplateColumns: `${libW}px minmax(0, 1fr)` }}>
          <div className="lib">
            <BuildPanel creation={creation} />
          </div>
          <div className="build-stage" role="status">
            <strong>{creation.steps.filter((s) => s.kind === "step").at(-1)?.text ?? "Starting"}</strong>
            <p>{creation.script || "The timeline appears here once the voice is recorded."}</p>
          </div>
        </div>
      )}
      {unfinished && !locked && !video && (
        <p className="notice" role="status">
          {unfinished} {!empty && creation?.error}{" "}
          <Button
            type="button"
            variant="link"
            className="px-1"
            onClick={() =>
              void carryOn(dir, localStorage.getItem("agent-engine") ?? "").catch((e) =>
                setNote(errorText(e)),
              )
            }
          >
            Carry on
          </Button>
          {unfinished.includes("part") && (
            <Button
              type="button"
              variant="link"
              className="px-1"
              onClick={() =>
                void Api.GiveUp(dir)
                  .then(() => setUnfinished(""))
                  .catch((e) => setNote(errorText(e)))
              }
            >
              Forget it
            </Button>
          )}
        </p>
      )}
      {empty && !making && creation?.error && (
        <p className="notice error" role="alert">
          The video was not finished: {creation.error}
        </p>
      )}
      {((empty && !making) || showSetup) && (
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
      {audio[0] && ed.plan && (
        <AudioDrop
          key={audio[0].file}
          dir={dir}
          file={audio[0].file}
          as={audio[0].as}
          plan={ed.plan}
          time={playhead.time}
          onUsed={(edit, note) => {
            accept(edit);
            setNote(note);
            setAudio((list) => list.slice(1));
          }}
          onClose={() => setAudio((list) => list.slice(1))}
        />
      )}
      {ed.plan && ed.doc && !showSetup && (
        <div className="studio" style={{ gridTemplateRows: `minmax(0, 1fr) 4px ${tlH}px` }}>
          <div
            className="studio-row"
            style={{ gridTemplateColumns: `${libW}px 4px minmax(0, 1fr) 4px ${sideW}px` }}
          >
            <Tabs className="lib" value={side} onValueChange={(value) => setSide(value as Panel)}>
              <TabsList variant="line" className="lib-tabs" aria-label="Things to add">
                {PANELS.map(({ id, label, icon: Icon }) => (
                  <TabsTrigger key={id} value={id} disabled={locked && id !== "chat"}>
                    <Icon size={20} /> {label}
                  </TabsTrigger>
                ))}
              </TabsList>
              <TabsContent value="media" className="lib-panel">
                <MediaBin
                  dir={dir}
                  plan={ed.plan}
                  onAdded={accept}
                  playhead={playhead}
                  onEdit={apply}
                  importing={importing}
                  thumbnails={ed.res?.thumbnails}
                  onImport={() => void importMedia()}
                  onRecorded={(paths) => void importMedia(paths)}
                  onMusic={(id) => {
                    setSide("audio");
                    void apply({ op: "mix", field: "music", value: id });
                  }}
                />
              </TabsContent>
              <TabsContent value="text" className="lib-panel">
                <TextPanel onAdd={addOverlay} />
              </TabsContent>
              <TabsContent value="stickers" className="lib-panel">
                <StickerPanel
                  onAdd={addOverlay}
                  onCharacter={(id) => {
                    const at = Math.floor(playhead.time * 100) / 100;
                    void Api.AddCharacter(dir, "", id, "explaining", at)
                      .then(accept)
                      .catch((e) => setError(errorText(e)));
                  }}
                />
              </TabsContent>
              <TabsContent value="captions" className="lib-panel">
                <CaptionsPanel
                  project={project}
                  onSaved={() => {
                    onChanged();
                    void ed.load();
                  }}
                />
              </TabsContent>
              <TabsContent value="audio" className="lib-panel">
                <AudioPanel
                  dir={dir}
                  plan={ed.plan}
                  playhead={playhead}
                  playing={playing}
                  onEdit={(e) => void apply(e)}
                  onSaved={accept}
                  onSetup={() => setShowSetup(true)}
                  onFile={(file, as) => setAudio([{ file, as }])}
                />
              </TabsContent>
              <TabsContent value="chat" className="lib-panel agent-host" keepMounted>
                {shownBuild ? (
                  <BuildPanel creation={shownBuild} onSeek={seek} />
                ) : (
                  <AgentPanel
                    key={dir}
                    dir={dir}
                    plan={ed.plan}
                    playhead={playhead}
                    selected={selected}
                    onClearSelection={() => ed.setSelection(null)}
                    revision={revision ?? ""}
                    onSaved={accept}
                    onSeek={seek}
                    onCreateVideo={onCreateVideo}
                    onAddPart={() => setAdding(true)}
                    files={attached}
                    onFiles={setAttached}
                    own={attachedOwn}
                    onOwn={setAttachedOwn}
                    onAttach={(f) => void attach([f])}
                  />
                )}
              </TabsContent>
            </Tabs>
            <Splitter dir="x" size={libW} onSize={setLibW} />
            <Player
              doc={shown ?? ed.doc}
              playhead={playhead}
              onPlaying={setPlaying}
              playing={playing}
              transport={transport}
              plan={ed.plan}
              selection={selection}
              onSelect={ed.setSelection}
              onEdit={apply}
            >
              <DropdownMenu>
                <DropdownMenuTrigger
                  disabled={locked}
                  aria-label="Video size"
                  title="The shape of the video"
                  render={<Button type="button" variant="ghost" size="sm" />}
                >
                  <Shape of={format} />
                  <span className="truncate">{format?.name ?? project.format}</span>
                  <CaretDown size={12} className="text-muted-foreground" aria-hidden="true" />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="w-auto min-w-56">
                  <DropdownMenuRadioGroup
                    value={project.format}
                    onValueChange={(id) => void changeFormat(id)}
                  >
                    {formats.map((f) => (
                      <DropdownMenuRadioItem key={f.id} value={f.id} closeOnClick>
                        <Shape of={f} /> {f.name}
                        <span className="text-xs text-muted-foreground">
                          {f.width} × {f.height}
                        </span>
                      </DropdownMenuRadioItem>
                    ))}
                  </DropdownMenuRadioGroup>
                </DropdownMenuContent>
              </DropdownMenu>
            </Player>
            <Splitter dir="x" size={sideW} onSize={setSideW} invert />
            <aside className="side" aria-label="Settings" inert={locked}>
              <Inspector
                about={[
                  ["Name", project.title],
                  ["Size", format ? `${format.width} × ${format.height}` : project.format],
                  ["Length", clock(duration)],
                  ["Frames per second", String(fps)],
                  ["Sentences", String(ed.plan.beats.length)],
                ]}
                onReveal={() => void Api.RevealFile(`${dir}/plan.json`)}
                plan={ed.plan}
                selection={selection}
                item={selection ? items.find((item) => sameRef(item.ref, selection)) : undefined}
                onImportFont={async (target) => {
                  if (!revision) return;
                  const imported = await Api.PickFont(dir, revision, target as plan.Ref);
                  if (imported.font) accept(imported.edit);
                }}
                onPickBackground={async (shot) => {
                  if (!revision) return;
                  try {
                    const file = await Api.PickBackground();
                    if (!file) return;
                    await ed.settled();
                    const shotRef = (shot ?? noRef) as plan.Ref;
                    accept(await Api.UseBackground(dir, ed.now()?.revision ?? "", file, shotRef));
                  } catch (err) {
                    ed.setError(errorText(err));
                  }
                }}
                onShout={async (beat, voices) => {
                  try {
                    await ed.settled();
                    accept(await Api.Shout(dir, beat, voices));
                  } catch (err) {
                    ed.setError(errorText(err));
                  }
                }}
                fps={fps}
                count={selected.length}
                playhead={playhead}
                onEdit={apply}
                onAskAI={askAI}
              />
            </aside>
          </div>
          <Splitter dir="y" size={tlH} onSize={setTlH} invert />
          <Timeline
            plan={ed.plan}
            items={items}
            duration={duration}
            playhead={playhead}
            voice={voice}
            issues={ed.issues}
            selection={selection}
            selected={selected}
            hidden={hidden}
            thumbnails={ed.res?.thumbnails}
            onTrim={trimTo}
            onToggleTrack={(t) => setHidden((h) => ({ ...h, [t]: !h[t] }))}
            onToggleSelect={ed.toggleSelect}
            onCopy={copy}
            onDelete={(refs) => void applyMany(deletesFor(refs))}
            onSeek={(t) => seek(t)}
            onSelect={ed.setSelection}
            onEdit={(e) => void apply(e)}
            onAskAI={askAI}
            onUndo={ed.canUndo ? () => void undo() : undefined}
            onRedo={ed.canRedo ? () => void redo() : undefined}
          />
        </div>
      )}
    </div>
  );
}
