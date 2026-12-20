import { CheckCircle, Warning } from "@phosphor-icons/react";
import { useEffect, useMemo, useState } from "react";
import { Api, errorText, type gui, type theme } from "../lib/api";
import { resolve } from "../lib/theme";

type Props = { project: gui.ProjectInfo | null; themes: gui.ThemeInfo[]; onSaved: () => void };

const SWATCHES = ["bg", "surface", "fg", "accent", "highlight"];

// Live preview of a caption style on a phone frame, in the chosen video theme.
function Preview({ t, cs }: { t: gui.ThemeInfo; cs: theme.CaptionStyle }) {
  const c = t.colors;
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

export default function StyleView({ project, themes, onSaved }: Props) {
  const [captions, setCaptions] = useState<theme.CaptionStyle[]>([]);
  const [themeId, setThemeId] = useState(project?.theme ?? "catppuccin-mocha");
  const [captionId, setCaptionId] = useState(project?.captionStyle ?? "pop");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);

  useEffect(() => {
    Api.CaptionStyles()
      .then(setCaptions)
      .catch((e) => setMsg({ ok: false, text: errorText(e) }));
  }, []);
  useEffect(() => {
    if (project) {
      setThemeId(project.theme || "catppuccin-mocha");
      setCaptionId(project.captionStyle || "pop");
    }
  }, [project]);

  const t = useMemo(() => themes.find((x) => x.id === themeId), [themes, themeId]);
  const cs = captions.find((x) => x.id === captionId);
  const dirty = project && (project.theme !== themeId || project.captionStyle !== captionId);

  const save = async () => {
    if (!project) return;
    try {
      await Api.SetStyle(project.dir, themeId, captionId);
      setMsg({ ok: true, text: "Saved to plan.json. Re-render to see it in the video." });
      onSaved();
    } catch (e) {
      setMsg({ ok: false, text: errorText(e) });
    }
  };

  return (
    <>
      <header>
        <h1>Video style</h1>
        <p className="muted">
          Theme and caption style for this video. Saved into plan.json, the same file the CLI reads.
        </p>
      </header>
      {!project && <p className="notice">Open a project first.</p>}
      <div className="row" style={{ alignItems: "flex-start", gap: 24 }}>
        <div style={{ flex: 1, minWidth: 0 }}>
          <h2>Theme</h2>
          <div className="grid">
            {themes.map((x) => (
              <button
                key={x.id}
                type="button"
                className="card"
                aria-pressed={x.id === themeId}
                onClick={() => setThemeId(x.id)}
              >
                <div className="head">
                  <strong title={x.name}>{x.name}</strong>
                  {(x.aaFailures ?? []).length === 0 ? (
                    <span className="badge ok" title="Passes WCAG AA contrast checks">
                      <CheckCircle size={12} /> AA
                    </span>
                  ) : (
                    <span className="badge bad" title={(x.aaFailures ?? []).join("\n")}>
                      <Warning size={12} /> AA
                    </span>
                  )}
                </div>
                <div className="swatches">
                  {SWATCHES.map((k) => (
                    <span key={k} style={{ background: x.colors[k] }} title={k} />
                  ))}
                </div>
              </button>
            ))}
          </div>
          <h2>Captions</h2>
          <div className="grid">
            {captions.map((x) => (
              <button
                key={x.id}
                type="button"
                className="card"
                aria-pressed={x.id === captionId}
                onClick={() => setCaptionId(x.id)}
              >
                <strong>{x.name}</strong>
                <p className="muted" style={{ marginTop: 4 }}>
                  {x.description}
                </p>
              </button>
            ))}
          </div>
        </div>
        {t && cs && (
          <div>
            <h2>Preview</h2>
            <Preview t={t} cs={cs} />
          </div>
        )}
      </div>
      <div className="row" style={{ marginTop: 20 }}>
        <button type="button" className="btn primary" disabled={!dirty} onClick={save}>
          Save to plan.json
        </button>
        {msg && <span className={msg.ok ? "muted" : "notice error"}>{msg.text}</span>}
      </div>
    </>
  );
}
