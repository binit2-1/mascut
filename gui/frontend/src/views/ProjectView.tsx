import { FolderOpen, Play } from "@phosphor-icons/react";
import { useState } from "react";
import { Api, errorText, type gui } from "../lib/api";

type Props = { project: gui.ProjectInfo | null; onOpen: (p: gui.ProjectInfo) => void };

export default function ProjectView({ project, onOpen }: Props) {
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);

  const run = async (fn: () => Promise<unknown>, ok: string) => {
    setMsg(null);
    try {
      await fn();
      setMsg({ ok: true, text: ok });
    } catch (e) {
      setMsg({ ok: false, text: errorText(e) });
    }
  };

  return (
    <>
      <header>
        <h1>Project</h1>
        <p className="muted">
          A Mascut project is a folder with a plan.json. The terminal, your agent and this app edit the same
          files.
        </p>
      </header>
      <div className="row">
        <button
          type="button"
          className="btn primary"
          onClick={() => run(async () => onOpen(await Api.PickProject()), "Project opened.")}
        >
          <FolderOpen size={16} /> Open project…
        </button>
        {project && (
          <button
            type="button"
            className="btn"
            onClick={() => run(() => Api.Preview(project.dir), "Opening HyperFrames Studio in your browser…")}
          >
            <Play size={16} /> Preview in Studio
          </button>
        )}
      </div>
      {msg && (
        <p className={`notice ${msg.ok ? "ok" : "error"}`} style={{ marginTop: 12 }}>
          {msg.text}
        </p>
      )}
      {project && (
        <>
          <h2>Details</h2>
          <dl className="facts">
            <dt>Title</dt>
            <dd>{project.title}</dd>
            <dt>Folder</dt>
            <dd>
              <code>{project.dir}</code>
            </dd>
            <dt>Format</dt>
            <dd>
              {project.format === "landscape" ? "Landscape 16:9 (1920×1080)" : "Vertical 9:16 (1080×1920)"}
            </dd>
            <dt>Beats</dt>
            <dd>
              {project.beats} · {project.duration.toFixed(1)} s
            </dd>
            <dt>Video colours</dt>
            <dd>{project.theme}</dd>
            <dt>Captions</dt>
            <dd>{project.captionStyle}</dd>
            <dt>Agent draft</dt>
            <dd>
              {project.hasDraft
                ? "saved (lessons available)"
                : "none yet: the agent runs `mascut plan freeze`"}
            </dd>
            <dt>Skill pack</dt>
            <dd>
              {project.skillDir ? (
                <code>{project.skillDir}</code>
              ) : (
                "not found: run `mascut skill install <workspace>`"
              )}
            </dd>
          </dl>
          <h2>Terminal</h2>
          <pre className="diff">{`mascut plan validate ${project.dir}\nmascut render ${project.dir}`}</pre>
        </>
      )}
    </>
  );
}
