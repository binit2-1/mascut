import { ClosedCaptioning, FilmSlate, FolderOpen, Palette, Student } from "@phosphor-icons/react";
import { useCallback, useEffect, useState } from "react";
import { Api, errorText, type gui } from "./lib/api";
import { applyTheme } from "./lib/theme";
import CaptionsView from "./views/CaptionsView";
import LessonsView from "./views/LessonsView";
import ProjectView from "./views/ProjectView";
import ThemeView from "./views/ThemeView";

type Tab = "project" | "captions" | "lessons" | "theme";

const tabs: { id: Tab; label: string; icon: typeof FolderOpen }[] = [
  { id: "project", label: "Project", icon: FolderOpen },
  { id: "captions", label: "Captions", icon: ClosedCaptioning },
  { id: "lessons", label: "Lessons", icon: Student },
  { id: "theme", label: "Theme", icon: Palette },
];

export default function App() {
  // A #captions / #lessons / #theme hash opens that screen (handy for screenshots).
  const [tab, setTab] = useState<Tab>(() => {
    const h = window.location.hash.slice(1) as Tab;
    return tabs.some((t) => t.id === h) ? h : "project";
  });
  const [themes, setThemes] = useState<gui.ThemeInfo[]>([]);
  const [settings, setSettings] = useState<gui.Settings | null>(null);
  const [project, setProject] = useState<gui.ProjectInfo | null>(null);
  const [error, setError] = useState("");

  // Load themes + settings once, apply the saved app theme, reopen the last project.
  useEffect(() => {
    Promise.all([Api.Themes(), Api.Settings()])
      .then(([ts, s]) => {
        setThemes(ts);
        setSettings(s);
        const t = ts.find((x) => x.id === s.theme);
        if (t) applyTheme(t.colors, t.dark);
        if (s.lastProject) {
          Api.OpenProject(s.lastProject)
            .then(setProject)
            .catch(() => {});
        }
      })
      .catch((e) => setError(errorText(e)));
  }, []);

  const changeAppTheme = useCallback(
    async (id: string) => {
      const t = themes.find((x) => x.id === id);
      if (!t || !settings) return;
      applyTheme(t.colors, t.dark);
      const next = { ...settings, theme: id };
      setSettings(next);
      try {
        await Api.SaveSettings(next);
      } catch (e) {
        setError(errorText(e));
      }
    },
    [themes, settings],
  );

  const reload = useCallback(async () => {
    if (!project) return;
    setProject(await Api.OpenProject(project.dir));
  }, [project]);

  return (
    <div className="shell">
      <nav className="sidebar" aria-label="Main">
        <div className="brand">
          <FilmSlate size={20} weight="bold" /> Mascut
        </div>
        {tabs.map(({ id, label, icon: Icon }) => (
          <button
            key={id}
            type="button"
            className="nav"
            aria-current={tab === id ? "page" : undefined}
            onClick={() => setTab(id)}
          >
            <Icon size={16} weight={tab === id ? "bold" : "regular"} /> {label}
          </button>
        ))}
        <div className="spacer" />
        <label className="quick-theme">
          <Palette size={14} />
          <span className="sr-only">App theme</span>
          <select value={settings?.theme ?? ""} onChange={(e) => changeAppTheme(e.target.value)}>
            {themes.map((t) => (
              <option key={t.id} value={t.id}>
                {t.name}
              </option>
            ))}
          </select>
        </label>
        <div className="project-chip" title={project?.dir}>
          {project ? project.title : "No project open"}
        </div>
      </nav>
      <main className="main">
        {error && <p className="notice error">{error}</p>}
        {tab === "project" && <ProjectView project={project} onOpen={setProject} />}
        {tab === "captions" && <CaptionsView project={project} themes={themes} onSaved={reload} />}
        {tab === "lessons" && <LessonsView project={project} />}
        {tab === "theme" && settings && (
          <ThemeView themes={themes} current={settings.theme} onChange={changeAppTheme} />
        )}
      </main>
    </div>
  );
}
