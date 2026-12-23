import { ArrowLeft, FilmSlate } from "@phosphor-icons/react";
import { useCallback, useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { AgentSettings } from "./components/Agents";
import Characters from "./components/Characters";
import Connections from "./components/Connections";
import CreateDialog from "./components/CreateDialog";
import { UpdateSwitch } from "./components/UpdateNotice";
import { Api, errorText, type gui, type plan } from "./lib/api";
import { useCreation } from "./lib/creation";
import { isAudio, isRecording, useFileDrop } from "./lib/drop";
import { applyTheme } from "./lib/theme";
import EditorView from "./views/EditorView";
import ProjectsView from "./views/ProjectsView";
import ThemeView from "./views/ThemeView";

export type Tab = "projects" | "editor" | "settings";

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
  const [creating, setCreating] = useState(false);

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
      try {
        // Read again: other screens save their own settings.
        const next = { ...(await Api.Settings()), theme: id } as gui.Settings;
        setSettings(next);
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

  // A video being made names itself on the way: read the project again.
  const creation = useCreation();
  const making = creation?.dir ?? "";
  const news = creation ? `${creation.script} ${creation.plan.length} ${creation.running}` : "";
  // biome-ignore lint/correctness/useExhaustiveDependencies: news says when to look
  useEffect(() => {
    if (!making) return;
    Api.OpenProject(making)
      .then((p) => setProject((open) => (open?.dir === p.dir ? p : open)))
      .catch(() => {});
  }, [making, news]);

  const [idea, setIdea] = useState("");
  const [recording, setRecording] = useState("");
  const [pictures, setPictures] = useState<string[]>([]);
  const create = useCallback((text = "", file = "", own: string[] = []) => {
    setError("");
    setIdea(text);
    setRecording(file);
    setPictures(own);
    setCreating(true);
  }, []);
  // What is dropped on the start screen becomes a new video: a voice alone, or
  // pictures and clips to use in it.
  useFileDrop(tab === "projects" && !creating, (paths) => {
    const voice = paths.find(isAudio) ?? (paths.length === 1 ? paths.find(isRecording) : undefined);
    create(
      "",
      voice,
      paths.filter((p) => p !== voice),
    );
  });
  const dialog = (
    <>
      <CreateDialog
        open={creating}
        idea={idea}
        recording={recording}
        pictures={pictures}
        formats={formats}
        onClose={() => setCreating(false)}
        onCreated={(p) => {
          setCreating(false);
          open(p);
        }}
      />
      <Characters />
    </>
  );

  if (tab === "projects") {
    return (
      <div className="shell shell-home">
        {dialog}
        {error && <p className="notice error">{error}</p>}
        {settings && (
          <ProjectsView
            settings={settings}
            formats={formats}
            project={project}
            onSettings={setSettings}
            onOpen={open}
            onNavigate={setTab}
            onCreateVideo={create}
          />
        )}
      </div>
    );
  }

  // The editor has its own top bar, with the way back in its corner.
  if (tab === "editor") {
    return (
      <div className="shell shell-editor">
        {dialog}
        <main className="main main-full">
          {error && <p className="notice error">{error}</p>}
          <EditorView
            key={project?.dir}
            project={project}
            formats={formats}
            onChanged={reload}
            onBack={() => setTab("projects")}
            onCreateVideo={create}
            onOpen={(dir) =>
              void Api.OpenProject(dir)
                .then(open)
                .catch((e) => setError(errorText(e)))
            }
          />
        </main>
      </div>
    );
  }

  return (
    <div className="shell">
      <header className="workspace-header">
        <div className="workspace-start">
          <Button type="button" variant="ghost" size="sm" data-back onClick={() => setTab("projects")}>
            <ArrowLeft size={16} /> Projects
          </Button>
          <span className="brand">
            <FilmSlate size={15} weight="fill" /> Mascut
          </span>
        </div>
        <strong>Preferences</strong>
        <span />
      </header>
      <main className="main">
        {error && <p className="notice error">{error}</p>}
        {tab === "settings" && settings && (
          <>
            <Connections />
            <ThemeView themes={themes} current={settings.theme} onChange={changeAppTheme} />
            <AgentSettings />
            <UpdateSwitch />
          </>
        )}
      </main>
    </div>
  );
}
