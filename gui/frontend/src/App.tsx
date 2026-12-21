import { ClosedCaptioning, FilmSlate, FolderSimple, GearSix, MonitorPlay } from "@phosphor-icons/react";
import { useCallback, useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Api, errorText, type gui, type plan } from "./lib/api";
import { applyTheme } from "./lib/theme";
import CaptionsView from "./views/CaptionsView";
import EditorView from "./views/EditorView";
import ProjectsView from "./views/ProjectsView";
import ThemeView from "./views/ThemeView";

type Tab = "projects" | "editor" | "captions" | "settings";

const tabs: { id: Tab; label: string; icon: typeof FolderSimple }[] = [
  { id: "projects", label: "Projects", icon: FolderSimple },
  { id: "editor", label: "Editor", icon: MonitorPlay },
  { id: "captions", label: "Captions", icon: ClosedCaptioning },
  { id: "settings", label: "Settings", icon: GearSix },
];

export default function App() {
  // A #editor / #captions / #settings hash opens that screen (handy for screenshots).
  const [tab, setTab] = useState<Tab>(() => {
    const h = window.location.hash.slice(1) as Tab;
    return tabs.some((t) => t.id === h) ? h : "projects";
  });
  const [themes, setThemes] = useState<gui.ThemeInfo[]>([]);
  const [formats, setFormats] = useState<plan.FormatSpec[]>([]);
  const [settings, setSettings] = useState<gui.Settings | null>(null);
  const [project, setProject] = useState<gui.ProjectInfo | null>(null);
  const [error, setError] = useState("");

  // Load themes, sizes and settings once; apply the app theme; reopen the last project.
  useEffect(() => {
    Promise.all([Api.Themes(), Api.Settings(), Api.Formats()])
      .then(([ts, s, fs]) => {
        setThemes(ts);
        setSettings(s);
        setFormats(fs);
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

  const open = (p: gui.ProjectInfo) => {
    setProject(p);
    setTab("editor");
    Api.Settings().then(setSettings);
  };

  return (
    <div className={`shell ${tab === "editor" ? "shell-editor" : ""}`}>
      <header className="workspace-header">
        <div className="brand">
          <span className="brand-mark">
            <FilmSlate size={17} weight="fill" />
          </span>
          <span>Mascut</span>
        </div>
        <nav className="workspace-nav" aria-label="Main">
          {tabs.map(({ id, label, icon: Icon }) => (
            <Button
              key={id}
              type="button"
              variant="ghost"
              className="nav"
              aria-current={tab === id ? "page" : undefined}
              title={label}
              aria-label={label}
              onClick={() => setTab(id)}
            >
              <Icon size={16} weight={tab === id ? "bold" : "regular"} /> <span>{label}</span>
            </Button>
          ))}
        </nav>
        {project && tab !== "editor" && (
          <div className="project-chip" title={project.dir}>
            {project.title}
          </div>
        )}
      </header>
      <main className={`main ${tab === "editor" ? "main-full" : ""}`}>
        {error && <p className="notice error">{error}</p>}
        {tab === "projects" && settings && (
          <ProjectsView settings={settings} formats={formats} onSettings={setSettings} onOpen={open} />
        )}
        {tab === "editor" && (
          <EditorView key={project?.dir} project={project} formats={formats} onChanged={reload} />
        )}
        {tab === "captions" && <CaptionsView project={project} themes={themes} onSaved={reload} />}
        {tab === "settings" && settings && (
          <ThemeView themes={themes} current={settings.theme} onChange={changeAppTheme} />
        )}
      </main>
    </div>
  );
}
