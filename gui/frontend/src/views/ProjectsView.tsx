import { FilePlus, Folder, FolderOpen, X } from "@phosphor-icons/react";
import { useEffect, useState } from "react";
import { Api, errorText, type gui, type plan } from "../lib/api";

type Props = {
  settings: gui.Settings;
  formats: plan.FormatSpec[];
  onSettings: (s: gui.Settings) => void;
  onOpen: (p: gui.ProjectInfo) => void;
};

export function formatLabel(formats: plan.FormatSpec[], id: string): string {
  const f = formats.find((x) => x.id === id);
  return f ? `${f.name} · ${f.width}×${f.height}` : id;
}

export default function ProjectsView({ settings, formats, onSettings, onOpen }: Props) {
  const [recent, setRecent] = useState<gui.ProjectInfo[]>([]);
  const [creating, setCreating] = useState(false);
  const [title, setTitle] = useState("");
  const [format, setFormat] = useState("vertical");
  const [error, setError] = useState("");

  const refresh = () => {
    Api.RecentProjects()
      .then(setRecent)
      .catch((e) => setError(errorText(e)));
  };
  useEffect(refresh, []);

  const run = async (fn: () => Promise<void>) => {
    setError("");
    try {
      await fn();
    } catch (e) {
      const msg = errorText(e);
      if (!/no folder chosen/.test(msg)) setError(msg);
    }
  };

  return (
    <div className="projects">
      <div className="projects-bar">
        <div className="row">
          <button type="button" className="btn primary" onClick={() => setCreating((v) => !v)}>
            <FilePlus size={16} /> New project
          </button>
          <button
            type="button"
            className="btn"
            onClick={() => run(async () => onOpen(await Api.PickProject()))}
          >
            <FolderOpen size={16} /> Open project
          </button>
        </div>
        <div className="save-folder">
          <span className="muted">Export to</span>
          <button
            type="button"
            className="btn"
            title={settings.saveFolder || "Ask where to save on every export"}
            onClick={() => run(async () => onSettings(await Api.PickSaveFolder()))}
          >
            <Folder size={16} />
            <span className="path">{settings.saveFolder || "Ask each time"}</span>
          </button>
          {settings.saveFolder && (
            <button
              type="button"
              className="btn icon"
              aria-label="Ask where to save on every export"
              title="Ask each time instead"
              onClick={() => run(async () => onSettings(await Api.ClearSaveFolder()))}
            >
              <X size={14} />
            </button>
          )}
        </div>
      </div>

      {creating && (
        <form
          className="new-project"
          onSubmit={(e) => {
            e.preventDefault();
            run(async () => {
              const p = await Api.CreateProject(title, format);
              setCreating(false);
              setTitle("");
              onOpen(p);
            });
          }}
        >
          <label>
            Title
            <input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Rust ownership in 60 seconds"
            />
          </label>
          <label>
            Size
            <select value={format} onChange={(e) => setFormat(e.target.value)}>
              {formats.map((f) => (
                <option key={f.id} value={f.id}>
                  {f.name} ({f.for})
                </option>
              ))}
            </select>
          </label>
          <button type="submit" className="btn primary" disabled={!title.trim()}>
            Create…
          </button>
        </form>
      )}

      {error && <p className="notice error">{error}</p>}

      <h2>Recent projects</h2>
      {recent.length === 0 ? (
        <p className="muted">No projects yet. Create one, or open a folder that has a plan.json.</p>
      ) : (
        <ul className="project-list">
          {recent.map((p) => (
            <li key={p.dir}>
              <button
                type="button"
                className="project-row"
                onClick={() => run(async () => onOpen(await Api.OpenProject(p.dir)))}
              >
                <strong>{p.title}</strong>
                <span className="muted">{formatLabel(formats, p.format)}</span>
                <span className="muted">
                  {p.beats} beats · {p.duration.toFixed(1)} s
                </span>
                <code className="muted">{p.dir}</code>
              </button>
              <button
                type="button"
                className="btn icon"
                aria-label={`Remove ${p.title} from the list`}
                title="Remove from list (files stay)"
                onClick={() =>
                  run(async () => {
                    await Api.ForgetProject(p.dir);
                    refresh();
                  })
                }
              >
                <X size={14} />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
