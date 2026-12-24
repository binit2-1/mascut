// Home: the welcome screen. A rail with New/Open and navigation, a Quick
// Start strip, and the recent projects as poster cards. New Project opens a
// modal dialog with the name, location and video format.

import {
  CaretDown,
  ClockCounterClockwise,
  FilmSlate,
  FolderOpen,
  FolderSimple,
  GearSix,
  House,
  List,
  MagnifyingGlass,
  MonitorPlay,
  Plus,
  SquaresFour,
  UserSound,
  Waveform,
  X,
} from "@phosphor-icons/react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import wails from "../../../wails.json";
import type { Tab } from "../App";
import Logo, { Mark } from "../components/Logo";
import UpdateNotice from "../components/UpdateNotice";
import { Api, errorText, type gui, type plan } from "../lib/api";
import { showCharacters } from "../lib/characters";

type Props = {
  settings: gui.Settings;
  formats: plan.FormatSpec[];
  project: gui.ProjectInfo | null;
  onSettings: (s: gui.Settings) => void;
  onOpen: (p: gui.ProjectInfo) => void;
  onNavigate: (t: Tab) => void;
  onCreateVideo: (idea?: string) => void;
};

const aspect: Record<string, string> = {
  vertical: "9:16",
  landscape: "16:9",
  portrait: "4:5",
  square: "1:1",
};

export function formatLabel(formats: plan.FormatSpec[], id: string): string {
  const f = formats.find((x) => x.id === id);
  return f ? `${f.name} · ${f.width}×${f.height}` : id;
}

function ago(ms: number): string {
  if (!ms) return "";
  const s = (Date.now() - ms) / 1000;
  if (s < 60) return "just now";
  if (s < 3600) return `${Math.floor(s / 60)}m ago`;
  if (s < 86400) return `${Math.floor(s / 3600)} hours ago`;
  if (s < 172800) return "Yesterday";
  if (s < 604800) return `${Math.floor(s / 86400)} days ago`;
  return new Intl.DateTimeFormat(undefined, { month: "short", day: "numeric", year: "numeric" }).format(ms);
}

function length(seconds: number): string {
  const s = Math.floor(seconds);
  return `${Math.floor(s / 60)}m ${String(s % 60).padStart(2, "0")}s`;
}

function metaLines(project: gui.ProjectInfo, formats: plan.FormatSpec[]): [string, string] {
  const f = formats.find((x) => x.id === project.format);
  const first = [
    project.modified ? `Modified ${ago(project.modified)}` : "",
    aspect[project.format] ?? project.format,
    f ? `${f.width}×${f.height}` : "",
  ];
  const second = [
    project.duration > 0 ? length(project.duration) : "Script draft",
    `${project.beats} ${project.beats === 1 ? "beat" : "beats"}`,
    project.theme,
  ];
  return [first.filter(Boolean).join(" • "), second.filter(Boolean).join(" • ")];
}

function ProjectPoster({ project }: { project: gui.ProjectInfo }) {
  const element = useRef<HTMLSpanElement | null>(null);
  const [poster, setPoster] = useState("");
  useEffect(() => {
    const target = element.current;
    if (!target || project.duration <= 0) return;
    let active = true;
    const observer = new IntersectionObserver(
      (entries) => {
        if (!entries.some((entry) => entry.isIntersecting)) return;
        observer.disconnect();
        void Api.ProjectPoster(project.dir)
          .then((url) => {
            if (active) setPoster(url);
          })
          .catch(() => {});
      },
      { rootMargin: "120px" },
    );
    observer.observe(target);
    return () => {
      active = false;
      observer.disconnect();
    };
  }, [project.dir, project.duration]);
  return (
    <span ref={element} className="home-poster" data-format={project.format}>
      {poster ? (
        <img src={poster} alt="" draggable={false} />
      ) : (
        <span className="home-placeholder" aria-hidden="true">
          <FilmSlate size={30} weight="light" />
        </span>
      )}
    </span>
  );
}

function NewProjectDialog({
  open,
  formats,
  settings,
  onClose,
  onCreated,
}: {
  open: boolean;
  formats: plan.FormatSpec[];
  settings: gui.Settings;
  onClose: () => void;
  onCreated: (p: gui.ProjectInfo) => void;
}) {
  const dialog = useRef<HTMLDialogElement | null>(null);
  const [title, setTitle] = useState("");
  const [format, setFormat] = useState("vertical");
  const [location, setLocation] = useState(settings.saveFolder);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (open && !d.open) {
      setError("");
      setLocation((l) => l || settings.saveFolder);
      d.showModal();
    }
    if (!open && d.open) d.close();
  }, [open, settings.saveFolder]);

  const f = formats.find((x) => x.id === format);
  const folderName = title
    .trim()
    .replace(/[^\w.-]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .toLowerCase();

  const browse = async () => {
    try {
      setLocation(await Api.PickProjectFolder());
    } catch (e) {
      const m = errorText(e);
      if (!/no folder chosen/.test(m)) setError(m);
    }
  };

  const create = async () => {
    setBusy(true);
    setError("");
    try {
      const p = await Api.CreateProjectAt(location, title.trim(), format);
      setTitle("");
      onCreated(p);
    } catch (e) {
      const m = errorText(e);
      if (!/no folder chosen/.test(m)) setError(m);
    } finally {
      setBusy(false);
    }
  };

  return (
    <dialog ref={dialog} className="np-dialog" aria-labelledby="np-title" onClose={onClose}>
      <form
        method="dialog"
        onSubmit={(e) => {
          e.preventDefault();
          void create();
        }}
      >
        <header className="np-head">
          <h2 id="np-title">New Project</h2>
          <Button type="button" variant="ghost" size="icon-xs" aria-label="Close" onClick={onClose}>
            <X />
          </Button>
        </header>
        <div className="np-tabs" role="presentation">
          <span className="np-tab" aria-current="true">
            General
          </span>
        </div>
        <div className="np-body">
          <Label htmlFor="np-name" className="np-field">
            Project Name:
            <Input
              id="np-name"
              value={title}
              autoFocus
              required
              placeholder="Rust ownership in 60 seconds"
              onChange={(e) => setTitle(e.target.value)}
            />
          </Label>
          <div className="np-field">
            <Label htmlFor="np-location">Project Location:</Label>
            <div className="np-location">
              <Input
                id="np-location"
                readOnly
                value={location ? `${location}/${folderName || "…"}` : ""}
                placeholder="Choose a folder (or you'll be asked on Create)"
              />
              <Button type="button" variant="outline" className="pill" onClick={browse}>
                Browse...
              </Button>
            </div>
          </div>

          <h3>Sequence Preset &amp; Format</h3>
          <div className="np-grid">
            <Label htmlFor="np-format" className="np-field">
              Video Format:
              <NativeSelect id="np-format" value={format} onChange={(e) => setFormat(e.target.value)}>
                {formats.map((x) => (
                  <NativeSelectOption key={x.id} value={x.id}>
                    {x.name}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </Label>
            <Label htmlFor="np-res" className="np-field">
              Resolution:
              <Input id="np-res" readOnly value={f ? `${f.width}×${f.height}` : ""} />
            </Label>
            <Label htmlFor="np-aspect" className="np-field">
              Aspect Ratio:
              <Input id="np-aspect" readOnly value={aspect[format] ?? ""} />
            </Label>
            <Label htmlFor="np-for" className="np-field">
              Made For:
              <Input id="np-for" readOnly value={f?.for ?? ""} />
            </Label>
          </div>
          <p className="np-note">
            The project opens in Script &amp; voice: write the narration, add a voice-over, and Mascut builds
            the timeline from it.
          </p>
          {error && (
            <p role="alert" className="notice error">
              {error}
            </p>
          )}
        </div>
        <footer className="np-foot">
          <Button type="button" variant="outline" className="pill" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" className="pill" disabled={!title.trim() || busy}>
            {busy ? "Creating…" : "Create Project"}
          </Button>
        </footer>
      </form>
    </dialog>
  );
}

export default function ProjectsView({
  settings,
  formats,
  project,
  onSettings,
  onOpen,
  onNavigate,
  onCreateVideo,
}: Props) {
  const [recent, setRecent] = useState<gui.ProjectInfo[]>([]);
  const [section, setSection] = useState<"home" | "recent">("home");
  const [creating, setCreating] = useState(false);
  const [query, setQuery] = useState("");
  const [layout, setLayout] = useState<"grid" | "list">("grid");
  const [sort, setSort] = useState("opened");
  const [shape, setShape] = useState<"all" | "vertical" | "wide">("all");
  const [error, setError] = useState("");

  const refresh = () => {
    Api.RecentProjects()
      .then(setRecent)
      .catch((e) => setError(errorText(e)));
  };
  useEffect(refresh, []);

  const run = async (fn: () => Promise<void>) => {
    setError("");
    try {
      await fn();
    } catch (e) {
      const message = errorText(e);
      if (!/no folder chosen|nothing chosen/.test(message)) setError(message);
    }
  };

  const filter = query.trim().toLocaleLowerCase();
  const visible = recent.filter(
    (p) =>
      `${p.title} ${p.dir} ${formatLabel(formats, p.format)}`.toLocaleLowerCase().includes(filter) &&
      (shape === "all" || (shape === "vertical" ? p.format !== "landscape" : p.format === "landscape")),
  );
  if (sort === "modified") visible.sort((a, b) => (b.modified ?? 0) - (a.modified ?? 0));
  if (sort === "title") visible.sort((a, b) => a.title.localeCompare(b.title));

  const nav: { id: string; label: string; sub?: string; icon: typeof House; go: () => void; on?: boolean }[] =
    [
      { id: "home", label: "Home", icon: House, go: () => setSection("home"), on: section === "home" },
      {
        id: "recent",
        label: "Recent Projects",
        icon: ClockCounterClockwise,
        go: () => setSection("recent"),
        on: section === "recent",
      },
      {
        id: "editor",
        label: "Editor",
        sub: project ? project.title : "no project open",
        icon: MonitorPlay,
        go: () => onNavigate("editor"),
      },
      { id: "characters", label: "Characters", icon: UserSound, go: () => showCharacters() },
    ];

  return (
    <div className="home">
      <aside className="home-rail" aria-label="Home">
        <div className="home-logo">
          <Logo size={40} />
        </div>
        <div className="home-actions">
          <Button type="button" className="pill home-new" onClick={() => setCreating(true)}>
            <Plus weight="bold" /> New Project
          </Button>
          <Button
            type="button"
            variant="outline"
            className="pill home-open"
            onClick={() => run(async () => onOpen(await Api.PickProject()))}
          >
            <FolderOpen weight="fill" /> Open Project...
          </Button>
        </div>
        <nav className="home-nav">
          {nav.map(({ id, label, sub, icon: Icon, go, on }) => (
            <button
              key={id}
              type="button"
              className="home-nav-item"
              aria-current={on ? "page" : undefined}
              onClick={go}
            >
              <Icon size={19} weight={on ? "fill" : "regular"} />
              <span>
                {label}
                {sub && <small>{sub}</small>}
              </span>
            </button>
          ))}
        </nav>
        <div className="home-rail-foot">
          <UpdateNotice current={wails.info.productVersion} />
          <button
            type="button"
            className="home-status-block"
            title="Change the default export folder"
            onClick={() => run(async () => onSettings(await Api.PickSaveFolder()))}
          >
            <strong>Export folder:</strong>
            <small>{settings.saveFolder || "Ask each time"}</small>
          </button>
          {settings.saveFolder && (
            <button
              type="button"
              className="home-link"
              onClick={() => run(async () => onSettings(await Api.ClearSaveFolder()))}
            >
              Ask where to save on each export
            </button>
          )}
          <div className="home-status-block">
            <strong>Recent projects:</strong>
            <small>{recent.length} saved on this computer</small>
          </div>
          <button type="button" className="home-nav-item" onClick={() => onNavigate("settings")}>
            <GearSix size={19} /> <span>Preferences</span>
          </button>
          <span className="home-version">v{wails.info.productVersion}</span>
        </div>
      </aside>

      <section className="home-main" aria-labelledby="home-title">
        <header className="home-heading">
          <h1 id="home-title">{section === "home" ? "Welcome to Mascut" : "Recent Projects"}</h1>
          <p>Open a recent project or create a new one to start editing</p>
        </header>

        {section === "home" && (
          <div className="home-quick">
            <h2>Quick Start</h2>
            <div className="home-quick-tile">
              <span>
                <strong>Create a video</strong>
                <small>Say what it is about, or give it a recording. AI makes the whole first draft</small>
              </span>
              <Button type="button" className="pill" onClick={() => onCreateVideo()}>
                <Waveform weight="bold" /> Create
              </Button>
            </div>
            <div className="home-quick-tile">
              <span>
                <strong>Start from a script</strong>
                <small>Write what is said, then record it</small>
              </span>
              <Button type="button" variant="outline" className="pill" onClick={() => setCreating(true)}>
                New Project
              </Button>
            </div>
          </div>
        )}

        {error && (
          <p role="alert" className="notice error">
            {error}
          </p>
        )}

        <div className="home-toolbar">
          <h2>Recent</h2>
          <div className="home-layout">
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-label="Grid view"
              aria-pressed={layout === "grid"}
              onClick={() => setLayout("grid")}
            >
              <SquaresFour weight="fill" />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-label="List view"
              aria-pressed={layout === "list"}
              onClick={() => setLayout("list")}
            >
              <List />
            </Button>
          </div>
          <div className="home-search">
            <MagnifyingGlass size={16} aria-hidden="true" />
            <Input
              type="search"
              value={query}
              aria-label="Filter recent projects"
              placeholder="Filter recent projects..."
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
          <label className="home-sort">
            Sort by:
            <span>
              <select value={sort} onChange={(e) => setSort(e.target.value)}>
                <option value="opened">Last Opened</option>
                <option value="modified">Last Edited</option>
                <option value="title">Name</option>
              </select>
              <CaretDown size={13} weight="bold" aria-hidden="true" />
            </span>
          </label>
          <fieldset className="home-filter">
            <legend>Filter:</legend>
            {(
              [
                ["all", "All Projects"],
                ["vertical", "Vertical"],
                ["wide", "Landscape"],
              ] as const
            ).map(([id, label]) => (
              <button key={id} type="button" aria-pressed={shape === id} onClick={() => setShape(id)}>
                {label}
              </button>
            ))}
          </fieldset>
        </div>

        {visible.length > 0 ? (
          <ul className="home-projects" data-layout={section === "recent" ? "list" : layout}>
            {visible.map((p) => {
              const [m1, m2] = metaLines(p, formats);
              return (
                <li key={p.dir} className="home-card">
                  <button
                    type="button"
                    className="home-card-open"
                    title={p.dir}
                    onClick={() => run(async () => onOpen(await Api.OpenProject(p.dir)))}
                  >
                    <ProjectPoster key={p.modified} project={p} />
                    <span className="home-card-info">
                      <strong>{p.title}</strong>
                      <small>{m1}</small>
                      <small>{m2}</small>
                    </span>
                  </button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-xs"
                    className="home-card-remove"
                    aria-label={`Remove ${p.title} from recent projects`}
                    title="Remove from recent projects"
                    onClick={() =>
                      run(async () => {
                        await Api.ForgetProject(p.dir);
                        refresh();
                      })
                    }
                  >
                    <X />
                  </Button>
                </li>
              );
            })}
          </ul>
        ) : (
          <div className="home-empty">
            {recent.length ? <FolderSimple size={30} weight="light" /> : <Mark size={84} />}
            <p>{recent.length ? "No projects match this filter." : "No recent projects yet."}</p>
            {filter || shape !== "all" ? (
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => {
                  setQuery("");
                  setShape("all");
                }}
              >
                Clear filter
              </Button>
            ) : (
              <p className="muted">Create a project or open an existing one to get started.</p>
            )}
          </div>
        )}
      </section>

      <footer className="home-statusbar">
        Status: {project ? `${project.title} open` : "No project open"} • Auto-save active • {visible.length}{" "}
        recent {visible.length === 1 ? "project" : "projects"} listed
      </footer>

      <NewProjectDialog
        open={creating}
        formats={formats}
        settings={settings}
        onClose={() => setCreating(false)}
        onCreated={(p) => {
          setCreating(false);
          onOpen(p);
        }}
      />
    </div>
  );
}
