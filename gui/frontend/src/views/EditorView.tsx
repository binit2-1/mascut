// The editor: media bin | preview | inspector and chat, with the timeline
// below. Every change goes through Go (plan.json stays the source of truth),
// and changes made by an agent show up live.
import {
  ArrowClockwise,
  ArrowUUpLeft,
  ArrowUUpRight,
  ChatCircleDots,
  Export,
  MusicNote,
  Notepad,
  SlidersHorizontal,
  Sticker,
  TextT,
} from "@phosphor-icons/react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import Inspector from "../components/Inspector";
import MediaBin from "../components/MediaBin";
import Player, { type Transport } from "../components/Player";
import SetupPanel from "../components/SetupPanel";
import Splitter, { useSize } from "../components/Splitter";
import Timeline from "../components/Timeline";
import { Api, errorText, type gui, type plan } from "../lib/api";
import { itemsOf, useEditor } from "../lib/editor";

type Props = {
  project: gui.ProjectInfo | null;
  formats: plan.FormatSpec[];
  onChanged: () => void;
};

export default function EditorView({ project, formats, onChanged }: Props) {
  const ed = useEditor(project?.dir ?? null);
  const [time, setTime] = useState(0);
  const [playing, setPlaying] = useState(false);
  const transport = useRef<Transport | null>(null);
  const [voice, setVoice] = useState<gui.Voice | null>(null);
  const [exporting, setExporting] = useState<{ done: number; total: number } | null>(null);
  const [result, setResult] = useState("");
  const [showSetup, setShowSetup] = useState(false);
  const [side, setSide] = useState<"inspect" | "chat">("inspect");
  const [binW, setBinW] = useSize("bin", 240, 160, 480);
  const [sideW, setSideW] = useSize("side", 300, 220, 560);
  const [tlH, setTlH] = useSize("timeline", 250, 140, 520);

  const dir = project?.dir ?? "";
  const items = useMemo(() => (ed.plan ? itemsOf(ed.plan) : []), [ed.plan]);
  const empty = !!ed.plan && !ed.doc; // no timed beats yet

  // The narration's waveform and words (reloaded when the plan's audio changes).
  const audioKey = ed.plan ? JSON.stringify(ed.plan.audio ?? null) : "";
  useEffect(() => {
    if (!dir || !audioKey) return;
    Api.Voice(dir)
      .then(setVoice)
      .catch(() => setVoice(null));
  }, [dir, audioKey]);

  useEffect(() => EventsOn("export:progress", (p: { done: number; total: number }) => setExporting(p)), []);

  const { apply, undo, redo, selection } = ed;
  const duration = ed.doc?.duration ?? 0;
  const fps = ed.doc?.fps ?? 30;
  const seek = useCallback((t: number) => setTime(Math.max(0, Math.min(duration, t))), [duration]);

  // Keyboard: S split, Del delete, Ctrl+Z / Ctrl+Shift+Z, arrows, Home/End.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement).tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      const k = e.key.toLowerCase();
      if ((e.ctrlKey || e.metaKey) && k === "z") {
        e.preventDefault();
        if (e.shiftKey) void redo();
        else void undo();
      } else if ((e.ctrlKey || e.metaKey) && k === "y") {
        e.preventDefault();
        void redo();
      } else if (k === "s" && !e.ctrlKey) {
        void apply({ op: "split", t: time });
      } else if ((k === "delete" || k === "backspace") && selection && selection.kind !== "beat") {
        void apply({ op: "delete", ref: selection });
      } else if (k === "arrowleft" || k === "arrowright") {
        e.preventDefault();
        const d = (e.shiftKey ? 1 : 1 / fps) * (k === "arrowleft" ? -1 : 1);
        seek(time + d);
      } else if (k === "j") seek(time - 1);
      else if (k === "home") seek(0);
      else if (k === "end") seek(duration);
      else if (k === "escape") ed.setSelection(null);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [apply, undo, redo, selection, time, fps, duration, seek, ed]);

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
      setResult(await Api.Export(dir));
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
        <strong className="title">{project.title}</strong>
        <select value={project.format} onChange={(e) => changeFormat(e.target.value)} aria-label="Video size">
          {formats.map((f) => (
            <option key={f.id} value={f.id}>
              {f.name} · {f.for}
            </option>
          ))}
        </select>
        <button
          type="button"
          className="btn icon"
          onClick={() => void undo()}
          disabled={!ed.canUndo}
          title="Undo (Ctrl+Z)"
          aria-label="Undo"
        >
          <ArrowUUpLeft size={16} />
        </button>
        <button
          type="button"
          className="btn icon"
          onClick={() => void redo()}
          disabled={!ed.canRedo}
          title="Redo (Ctrl+Shift+Z)"
          aria-label="Redo"
        >
          <ArrowUUpRight size={16} />
        </button>
        <span className="bar-sep" />
        <button
          type="button"
          className="btn"
          disabled={!ed.doc}
          title="Add a big kinetic word at the playhead"
          onClick={() =>
            apply({
              op: "insert",
              start: time,
              end: time + 1.2,
              visual: { type: "kinetic", text: "new text", font: "comic" },
            })
          }
        >
          <TextT size={16} /> Text
        </button>
        <button
          type="button"
          className="btn"
          disabled={!ed.doc}
          title="Add a sticker at the playhead"
          onClick={() =>
            apply({
              op: "insert",
              start: time,
              end: time + 1.5,
              overlay: { type: "sticker", text: "sticker", style: "red" },
            })
          }
        >
          <Sticker size={16} /> Sticker
        </button>
        <button
          type="button"
          className="btn"
          disabled={!ed.doc}
          title="Add a sound effect at the playhead"
          onClick={() => apply({ op: "insert", start: time, sfx: { at: 0, sound: "whoosh" } })}
        >
          <MusicNote size={16} /> Sound
        </button>
        <span className="bar-sep" />
        <button
          type="button"
          className="btn icon"
          onClick={() => ed.load()}
          title="Reload plan.json"
          aria-label="Reload"
        >
          <ArrowClockwise size={16} />
        </button>
        <button
          type="button"
          className="btn"
          aria-pressed={showSetup || empty}
          disabled={empty}
          onClick={() => setShowSetup((v) => !v)}
        >
          <Notepad size={16} /> Script & voice
        </button>
        <div className="spacer" />
        {exporting ? (
          <span className="export-progress">
            Exporting {Math.floor((exporting.done * 100) / Math.max(exporting.total, 1))}%
            <progress value={exporting.done} max={exporting.total} />
          </span>
        ) : (
          <button type="button" className="btn primary" onClick={exportVideo} disabled={!ed.doc}>
            <Export size={16} /> Export
          </button>
        )}
      </div>
      {ed.error && (
        <div className="notice error">
          {ed.error}{" "}
          <button type="button" className="link" onClick={() => ed.setError("")}>
            Dismiss
          </button>
        </div>
      )}
      {result && (
        <p className="notice ok">
          Saved <code>{result}</code>{" "}
          <button type="button" className="link" onClick={() => Api.RevealFile(result)}>
            Show in folder
          </button>
        </p>
      )}
      {(empty || showSetup) && (
        <SetupPanel
          dir={dir}
          onChanged={() => {
            onChanged();
            void ed.load();
          }}
        />
      )}
      {ed.plan && ed.doc && !showSetup && (
        <div className="studio" style={{ gridTemplateRows: `minmax(0, 1fr) 6px ${tlH}px` }}>
          <div
            className="studio-top"
            style={{ gridTemplateColumns: `${binW}px 6px minmax(0, 1fr) 6px ${sideW}px` }}
          >
            <MediaBin plan={ed.plan} time={time} onEdit={apply} />
            <Splitter dir="x" size={binW} onSize={setBinW} />
            <Player
              doc={ed.doc}
              time={time}
              onTime={setTime}
              onPlaying={setPlaying}
              transport={transport}
              plan={ed.plan}
              selection={selection}
              onSelect={ed.setSelection}
              onEdit={(e) => void apply(e)}
            />
            <Splitter dir="x" size={sideW} onSize={setSideW} invert />
            <aside className="side">
              <div className="side-tabs" role="tablist">
                <button
                  type="button"
                  role="tab"
                  aria-selected={side === "inspect"}
                  onClick={() => setSide("inspect")}
                >
                  <SlidersHorizontal size={14} /> Inspector
                </button>
                <button
                  type="button"
                  role="tab"
                  aria-selected={side === "chat"}
                  onClick={() => setSide("chat")}
                >
                  <ChatCircleDots size={14} /> Agent
                </button>
              </div>
              {side === "inspect" ? (
                <Inspector plan={ed.plan} selection={selection} time={time} onEdit={apply} />
              ) : (
                <div className="insp empty-insp">
                  <p className="muted">
                    The agent chat is coming next. For now, run <code>claude</code> or <code>codex</code> in{" "}
                    <code>{dir}</code>: its edits show up here live, and each one is a single undo step.
                  </p>
                </div>
              )}
            </aside>
          </div>
          <Splitter dir="y" size={tlH} onSize={setTlH} invert />
          <Timeline
            plan={ed.plan}
            items={items}
            duration={duration}
            time={time}
            voice={voice}
            issues={ed.issues}
            selection={selection}
            playing={playing}
            onToggle={() => transport.current?.toggle()}
            onSeek={(t) => seek(t)}
            onSelect={ed.setSelection}
            onEdit={(e) => void apply(e)}
          />
        </div>
      )}
    </div>
  );
}
