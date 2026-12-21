import { useEffect, useState } from "react";
import { Api, errorText, type gui, type theme } from "../lib/api";
import type { PPlan } from "../lib/editor";
import CaptionWords from "./CaptionWords";
import FontPicker from "./FontPicker";

function CaptionFont({ dir, onChanged }: { dir: string; onChanged: () => void }) {
  const [edit, setEdit] = useState<gui.EditResult | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    let active = true;
    void Api.LoadEditor(dir)
      .then((result) => {
        if (active) setEdit(result);
      })
      .catch((err) => {
        if (active) setError(errorText(err));
      });
    return () => {
      active = false;
    };
  }, [dir]);

  if (!edit) return error ? <p role="status">{error}</p> : null;
  const data = JSON.parse(edit.plan) as PPlan;
  return (
    <FontPicker
      value={data.captions?.typeface ?? ""}
      fonts={data.fonts?.library}
      onChange={async (id) => {
        const current = await Api.LoadEditor(dir);
        const result = await Api.ApplyAtRevision(dir, current.revision, [
          {
            op: "caption-font",
            value: id,
            ref: { beat: "", kind: "caption", index: 0 },
            start: 0,
            end: 0,
            t: 0,
          } as unknown as import("../lib/api").plan.Edit,
        ]);
        setEdit(result);
        onChanged();
      }}
      onImport={async () => {
        const current = await Api.LoadEditor(dir);
        const imported = await Api.PickFont(dir, current.revision, { beat: "", kind: "caption", index: 0 });
        if (imported.font) {
          setEdit(imported.edit);
          onChanged();
        }
      }}
    />
  );
}

// The editor's Captions tab: style, font and word fixes in the side panel.
// A style applies as soon as it is chosen; the program monitor shows it.
export function CaptionsPanel({ project, onSaved }: { project: gui.ProjectInfo; onSaved: () => void }) {
  const [fontVersion, setFontVersion] = useState(0);
  const [captions, setCaptions] = useState<theme.CaptionStyle[]>([]);
  const [error, setError] = useState("");
  const current = project.captionStyle || "pop";

  useEffect(() => {
    Api.CaptionStyles()
      .then(setCaptions)
      .catch((e) => setError(errorText(e)));
  }, []);

  const choose = async (id: string) => {
    if (id === current) return;
    setError("");
    try {
      await Api.SetCaptionStyle(project.dir, id);
      onSaved();
    } catch (e) {
      setError(errorText(e));
    }
  };

  return (
    <div className="insp captions-panel">
      <h3 className="insp-section">Caption Style</h3>
      <div className="caption-style-list">
        {captions.map((x) => (
          <button
            key={x.id}
            type="button"
            className="caption-style"
            aria-pressed={x.id === current}
            title={x.description}
            onClick={() => void choose(x.id)}
          >
            <strong>{x.name}</strong>
            <small>{x.description}</small>
          </button>
        ))}
      </div>
      {error && (
        <p role="alert" className="notice error">
          {error}
        </p>
      )}
      <h3 className="insp-section">Font</h3>
      <CaptionFont
        key={project.dir}
        dir={project.dir}
        onChanged={() => {
          setFontVersion((version) => version + 1);
          onSaved();
        }}
      />
      <h3 className="insp-section">Words &amp; Timing</h3>
      <CaptionWords key={`${project.dir}-${current}-${fontVersion}`} dir={project.dir} />
    </div>
  );
}
