import type { gui } from "../lib/api";

type Props = { themes: gui.ThemeInfo[]; current: string; onChange: (id: string) => void };

export default function SettingsView({ themes, current, onChange }: Props) {
  return (
    <>
      <header>
        <h1>Settings</h1>
        <p className="muted">
          The app's own theme, saved in ~/.config/mascut/gui.json. Videos pick their theme on the Style
          screen.
        </p>
      </header>
      <h2>App theme</h2>
      <div className="grid">
        {themes.map((t) => (
          <button
            key={t.id}
            type="button"
            className="card"
            aria-pressed={t.id === current}
            onClick={() => onChange(t.id)}
          >
            <strong>{t.name}</strong>
            <div className="swatches">
              {["bg", "surface", "fg", "accent", "accent2"].map((k) => (
                <span key={k} style={{ background: t.colors[k] }} />
              ))}
            </div>
          </button>
        ))}
      </div>
    </>
  );
}
