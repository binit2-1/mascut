import { FilmSlate, GearSix, House, MonitorPlay } from "@phosphor-icons/react";
import { useCallback, useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Api, errorText, type gui, type plan } from "./lib/api";
import { applyTheme } from "./lib/theme";
import EditorView from "./views/EditorView";
import ProjectsView from "./views/ProjectsView";
import ThemeView from "./views/ThemeView";

export type Tab = "projects" | "editor" | "settings";

// The work screens share a slim header; Home is a full-window welcome screen.
const workspaces: { id: Exclude<Tab, "projects">; label: string; icon: typeof House }[] = [
  { id: "editor", label: "Edit", icon: MonitorPlay },
  { id: "settings", label: "Preferences", icon: GearSix },
];
const ids: Tab[] = ["projects", "editor", "settings"];

export default function App() {
  // A #editor / #settings hash opens that screen (handy for screenshots).
  const [tab, setTab] = useState<Tab>(() => {
    const h = window.location.hash.slice(1) as Tab;
    return ids.includes(h) ? h : "projects";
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

  if (tab === "projects") {
    return (
      <div className="shell shell-home">
        {error && <p className="notice error">{error}</p>}
        {settings && (
          <ProjectsView
            settings={settings}
            formats={formats}
            project={project}
            onSettings={setSettings}
            onOpen={open}
            onNavigate={setTab}
          />
        )}
      </div>
    );
  }

  return (
    <div className={`shell ${tab === "editor" ? "shell-editor" : ""}`}>
      <header className="workspace-header">
        <div className="workspace-start">
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            className="home-button"
            title="Home"
            aria-label="Home"
            onClick={() => setTab("projects")}
          >
            <House size={16} />
          </Button>
          <span className="brand">
            <FilmSlate size={15} weight="fill" /> Mascut
          </span>
        </div>
        <nav className="workspace-nav" aria-label="Workspaces">
          {workspaces.map(({ id, label }) => (
            <button
              key={id}
              type="button"
              className="nav"
              aria-current={tab === id ? "page" : undefined}
              onClick={() => setTab(id)}
            >
              {label}
            </button>
          ))}
        </nav>
        <div className="project-chip" title={project?.dir}>
          {project?.title ?? "No project open"}
        </div>
      </header>
      <main className={`main ${tab === "editor" ? "main-full" : ""}`}>
        {error && <p className="notice error">{error}</p>}
        {tab === "editor" && (
          <EditorView key={project?.dir} project={project} formats={formats} onChanged={reload} />
        )}
        {tab === "settings" && settings && (
          <ThemeView themes={themes} current={settings.theme} onChange={changeAppTheme} />
        )}
      </main>
    </div>
  );
}
