import { useEffect, useMemo, useState } from "react";
import { Button } from "@/components/ui/button";
import CaptionWords from "../components/CaptionWords";
import FontPicker from "../components/FontPicker";
import { Api, errorText, type gui, type theme } from "../lib/api";
import type { PPlan } from "../lib/editor";
import { resolve } from "../lib/theme";

type Props = { project: gui.ProjectInfo | null; themes: gui.ThemeInfo[]; onSaved: () => void };

// Caption style on a phone frame, in the video's own colours (plan.json `theme`).
function Preview({ c, cs }: { c: Record<string, string>; cs: theme.CaptionStyle }) {
  const word = (w: string, active: boolean) => (
    <span
      style={{
        color: active ? resolve(c, cs.active) : resolve(c, cs.fill),
        fontWeight: cs.fontWeight,
        WebkitTextStroke: cs.stroke
          ? `${Math.max(1, cs.stroke / 5)}px ${resolve(c, cs.strokeColor)}`
          : undefined,
        paintOrder: "stroke fill",
        textTransform: cs.uppercase ? "uppercase" : "none",
      }}
    >
      {w}{" "}
    </span>
  );
  return (
    <div
      className="phone"
      style={{ background: `radial-gradient(ellipse at 50% 30%, ${c.surface}, ${c.bg} 62%)` }}
    >
      <div className="kw" style={{ color: c.accent }}>
        BORROW CHECKER
      </div>
      <div className="cap">
        <span
          style={
            cs.box
              ? {
                  background: c.surface,
                  border: `1px solid ${c.border}`,
                  borderRadius: 8,
                  padding: "3px 8px",
                }
              : undefined
          }
        >
          {word("the", false)}
          {word("borrow", true)}
          {word("checker", false)}
        </span>
      </div>
    </div>
  );
}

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

export default function CaptionsView({ project, themes, onSaved }: Props) {
  const [fontVersion, setFontVersion] = useState(0);
  const [captions, setCaptions] = useState<theme.CaptionStyle[]>([]);
  const [captionId, setCaptionId] = useState(project?.captionStyle || "pop");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);

  useEffect(() => {
    Api.CaptionStyles()
      .then(setCaptions)
      .catch((e) => setMsg({ ok: false, text: errorText(e) }));
  }, []);
  useEffect(() => {
    if (project) setCaptionId(project.captionStyle || "pop");
  }, [project]);

  const video = useMemo(
    () => themes.find((x) => x.id === (project?.theme || "catppuccin-mocha")) ?? themes[0],
    [themes, project],
  );
  const cs = captions.find((x) => x.id === captionId);

  if (!project) return <p className="notice">Open a project first.</p>;
  const dirty = project.captionStyle !== captionId;

  const save = async () => {
    try {
      await Api.SetCaptionStyle(project.dir, captionId);
      setMsg({ ok: true, text: "Saved to plan.json. Re-render to see it in the video." });
      onSaved();
    } catch (e) {
      setMsg({ ok: false, text: errorText(e) });
    }
  };

  return (
    <>
      <header className="page-heading">
        <h1>Captions</h1>
        <p className="muted">Style the captions and fix individual words or timings.</p>
      </header>
      <div className="caption-workspace">
        <section className="caption-controls" aria-labelledby="caption-styles">
          <h2 id="caption-styles">Caption style</h2>
          <div className="grid caption-styles">
            {captions.map((x) => (
              <Button
                key={x.id}
                type="button"
                variant="ghost"
                className="card"
                aria-pressed={x.id === captionId}
                onClick={() => setCaptionId(x.id)}
              >
                <strong>{x.name}</strong>
                <p className="muted" style={{ marginTop: 4 }}>
                  {x.description}
                </p>
              </Button>
            ))}
          </div>
          <div className="row">
            <Button type="button" size="sm" disabled={!dirty} onClick={save}>
              Save style
            </Button>
            {msg && <span className={msg.ok ? "muted" : "notice error"}>{msg.text}</span>}
          </div>
          <CaptionFont
            key={project.dir}
            dir={project.dir}
            onChanged={() => setFontVersion((version) => version + 1)}
          />
          <CaptionWords key={`${project.dir}-${project.captionStyle}-${fontVersion}`} dir={project.dir} />
        </section>
        {video && cs && (
          <aside className="caption-preview" aria-label="Caption preview">
            <Preview c={video.colors} cs={cs} />
          </aside>
        )}
      </div>
    </>
  );
}
