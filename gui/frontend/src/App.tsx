import { FilmSlate, FolderOpen, GearSix, Palette, Student } from "@phosphor-icons/react";
import { useCallback, useEffect, useState } from "react";
import { Api, errorText, type gui } from "./lib/api";
import { applyTheme } from "./lib/theme";
import LessonsView from "./views/LessonsView";
import ProjectView from "./views/ProjectView";
import SettingsView from "./views/SettingsView";
import StyleView from "./views/StyleView";

type Tab = "project" | "style" | "lessons" | "settings";

const tabs: { id: Tab; label: string; icon: typeof FolderOpen }[] = [
  { id: "project", label: "Project", icon: FolderOpen },
  { id: "style", label: "Style", icon: Palette },
  { id: "lessons", label: "Lessons", icon: Student },
  { id: "settings", label: "Settings", icon: GearSix },
];

export default function App() {
  // A #style / #lessons / #settings hash opens that screen (handy for screenshots).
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
        <div className="project-chip" title={project?.dir}>
          {project ? project.title : "No project open"}
        </div>
      </nav>
      <main className="main">
        {error && <p className="notice error">{error}</p>}
        {tab === "project" && <ProjectView project={project} onOpen={setProject} />}
        {tab === "style" && <StyleView project={project} themes={themes} onSaved={reload} />}
        {tab === "lessons" && <LessonsView project={project} />}
        {tab === "settings" && settings && (
          <SettingsView themes={themes} current={settings.theme} onChange={changeAppTheme} />
        )}
      </main>
    </div>
  );
}
