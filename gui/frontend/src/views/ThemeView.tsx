import { CheckCircle, Moon, Sun, Warning } from "@phosphor-icons/react";
import { Button } from "@/components/ui/button";
import type { gui } from "../lib/api";

type Props = { themes: gui.ThemeInfo[]; current: string; onChange: (id: string) => void };

// A tiny drawing of this app in the given theme, so you see the result before
// clicking. Colours come straight from the theme file.
function Mini({ c }: { c: Record<string, string> }) {
  return (
    <div className="mini" style={{ background: c.bg, borderColor: c.border }} aria-hidden="true">
      <div className="mini-side" style={{ background: c.bgElevated, borderColor: c.border }}>
        <i style={{ background: c.accent }} />
        <i style={{ background: c.surface }} />
        <i style={{ background: c.surface }} />
      </div>
      <div className="mini-main">
        <b style={{ background: c.fg }} />
        <s style={{ background: c.fgMuted }} />
        <s style={{ background: c.fgMuted, width: "60%" }} />
        <div className="mini-row">
          <em style={{ background: c.accent }} />
          <em style={{ background: c.surface, borderColor: c.border }} />
        </div>
        <div className="mini-dots">
          {["success", "warning", "danger", "highlight"].map((k) => (
            <u key={k} style={{ background: c[k] }} />
          ))}
        </div>
      </div>
    </div>
  );
}

export default function ThemeView({ themes, current, onChange }: Props) {
  return (
    <>
      <header className="page-heading">
        <h1>Appearance</h1>
        <p className="muted">Choose the palette for your editing workspace.</p>
      </header>
      <div className="theme-grid">
        {themes.map((t) => {
          const aa = (t.aaFailures ?? []).length === 0;
          return (
            <Button
              key={t.id}
              type="button"
              variant="ghost"
              className="card theme-card"
              aria-pressed={t.id === current}
              onClick={() => onChange(t.id)}
            >
              <Mini c={t.colors} />
              <div className="head">
                <strong title={t.name}>{t.name}</strong>
                <span className="row" style={{ gap: 6, flexWrap: "nowrap" }}>
                  {t.dark ? <Moon size={14} aria-label="dark" /> : <Sun size={14} aria-label="light" />}
                  {aa ? (
                    <span className="badge ok" title="Passes WCAG AA contrast checks">
                      <CheckCircle size={12} /> AA
                    </span>
                  ) : (
                    <span className="badge bad" title={(t.aaFailures ?? []).join("\n")}>
                      <Warning size={12} /> AA
                    </span>
                  )}
                </span>
              </div>
            </Button>
          );
        })}
      </div>
    </>
  );
}
