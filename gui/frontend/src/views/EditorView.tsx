import { ArrowClockwise, Export, Notepad } from "@phosphor-icons/react";
import { useCallback, useEffect, useState } from "react";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import Player, { fmt } from "../components/Player";
import SetupPanel from "../components/SetupPanel";
import { Api, errorText, type gui, type plan } from "../lib/api";
import type { Doc } from "../renderer";

type Props = {
  project: gui.ProjectInfo | null;
  formats: plan.FormatSpec[];
  onChanged: () => void;
};

export default function EditorView({ project, formats, onChanged }: Props) {
  const [doc, setDoc] = useState<Doc | null>(null);
  const [time, setTime] = useState(0);
  const [error, setError] = useState("");
  const [exporting, setExporting] = useState<{ done: number; total: number } | null>(null);
  const [result, setResult] = useState("");
  const [empty, setEmpty] = useState(false); // no timed beats yet: show the setup steps
  const [showSetup, setShowSetup] = useState(false);

  const load = useCallback(async () => {
    if (!project) return;
    setError("");
    try {
      setDoc(JSON.parse(await Api.PreviewDoc(project.dir)) as Doc);
      // Just finished the script: keep the steps open for the voice-over.
      setEmpty((was) => {
        if (was) setShowSetup(true);
        return false;
      });
    } catch (e) {
      setDoc(null);
      const msg = errorText(e);
      if (/no timed beats/.test(msg)) setEmpty(true);
      else setError(msg);
    }
  }, [project]);

  useEffect(() => {
    void load();
  }, [load]);

  // Coming back to the window (e.g. after the agent edited plan.json) reloads.
  useEffect(() => {
    const onFocus = () => void load();
    window.addEventListener("focus", onFocus);
    return () => window.removeEventListener("focus", onFocus);
  }, [load]);

  useEffect(() => EventsOn("export:progress", (p: { done: number; total: number }) => setExporting(p)), []);

  if (!project) {
    return <p className="muted empty">Open or create a project on the Projects screen.</p>;
  }

  const changeFormat = async (id: string) => {
    try {
      await Api.SetFormat(project.dir, id);
      onChanged();
      await load();
    } catch (e) {
      setError(errorText(e));
    }
  };

  const exportVideo = async () => {
    setResult("");
    setError("");
    setExporting({ done: 0, total: 1 });
    try {
      const out = await Api.Export(project.dir);
      setResult(out);
    } catch (e) {
      const msg = errorText(e);
      if (!/export cancelled/.test(msg)) setError(msg);
    } finally {
      setExporting(null);
    }
  };

  const active = doc?.beats.findIndex((b) => time >= b.start && time < b.end) ?? -1;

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
          onClick={() => load()}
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
          <button type="button" className="btn primary" onClick={exportVideo} disabled={!doc}>
            <Export size={16} /> Export
          </button>
        )}
      </div>
      {error && <pre className="notice error">{error}</pre>}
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
          dir={project.dir}
          onChanged={() => {
            onChanged();
            void load();
          }}
        />
      )}
      {doc && !showSetup && (
        <div className="editor-body">
          <aside className="beats" aria-label="Beats">
            {doc.beats.map((b, i) => (
              <button
                key={b.id}
                type="button"
                className="beat-row"
                aria-current={i === active ? "true" : undefined}
                onClick={() => setTime(b.start)}
              >
                <span className="beat-head">
                  <span className="badge">{b.visual.type}</span>
                  <span className="muted">{fmt(b.start)}</span>
                </span>
                <span className="beat-text">{b.text}</span>
              </button>
            ))}
          </aside>
          <Player doc={doc} time={time} onTime={setTime} />
        </div>
      )}
    </div>
  );
}
