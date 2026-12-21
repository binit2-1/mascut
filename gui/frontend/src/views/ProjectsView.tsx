import { FilePlus, Folder, FolderOpen, X } from "@phosphor-icons/react";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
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
      <header className="projects-welcome">
        <div>
          <h1>Projects</h1>
          <p className="muted">Create and edit narration-first videos.</p>
        </div>
        <div className="row">
          <Button type="button" size="lg" onClick={() => setCreating((v) => !v)}>
            <FilePlus data-icon="inline-start" /> New project
          </Button>
          <Button
            type="button"
            variant="outline"
            size="lg"
            onClick={() => run(async () => onOpen(await Api.PickProject()))}
          >
            <FolderOpen data-icon="inline-start" /> Open project
          </Button>
        </div>
      </header>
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
          <Label htmlFor="new-project-title">
            Title
            <Input
              id="new-project-title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Rust ownership in 60 seconds"
            />
          </Label>
          <Label htmlFor="new-project-size">
            Size
            <NativeSelect id="new-project-size" value={format} onChange={(e) => setFormat(e.target.value)}>
              {formats.map((f) => (
                <NativeSelectOption key={f.id} value={f.id}>
                  {f.name} ({f.for})
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </Label>
          <Button type="submit" size="sm" disabled={!title.trim()}>
            Create…
          </Button>
        </form>
      )}

      {error && <p className="notice error">{error}</p>}

      <div className="projects-bar">
        <h2>Recent projects</h2>
        <div className="save-folder">
          <span className="muted">Export to</span>
          <Button
            type="button"
            variant="outline"
            size="sm"
            title={settings.saveFolder || "Ask where to save on every export"}
            onClick={() => run(async () => onSettings(await Api.PickSaveFolder()))}
          >
            <Folder size={16} />
            <span className="path">{settings.saveFolder || "Ask each time"}</span>
          </Button>
          {settings.saveFolder && (
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-label="Ask where to save on every export"
              title="Ask each time instead"
              onClick={() => run(async () => onSettings(await Api.ClearSaveFolder()))}
            >
              <X size={14} />
            </Button>
          )}
        </div>
      </div>

      {recent.length === 0 ? (
        <p className="muted">No projects yet. Create one, or open a folder that has a plan.json.</p>
      ) : (
        <ul className="project-list">
          {recent.map((p) => (
            <li key={p.dir}>
              <Button
                type="button"
                variant="ghost"
                className="project-row"
                onClick={() => run(async () => onOpen(await Api.OpenProject(p.dir)))}
              >
                <span className="project-format">
                  <Folder size={24} />
                  <span>{formatLabel(formats, p.format)}</span>
                </span>
                <strong>{p.title}</strong>
                <span className="project-meta">
                  {p.beats} beats · {p.duration.toFixed(1)} s
                </span>
                <code className="muted" title={p.dir}>
                  {p.dir}
                </code>
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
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
              </Button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
