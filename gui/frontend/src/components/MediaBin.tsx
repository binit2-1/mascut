import {
  EyeSlash,
  FilmStrip,
  Image as ImageIcon,
  MagnifyingGlass,
  MusicNote,
  NotePencil,
  Plus,
  Stack,
} from "@phosphor-icons/react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { gui } from "../lib/api";
import type { EditInput, PPlan } from "../lib/editor";
import type { Playhead } from "../lib/playhead";
import FindMedia from "./FindMedia";
import { MediaNoteEditor, useMediaNotes } from "./OwnMedia";
import { RecordButton } from "./RecordDialog";

export const mediaDragType = "application/x-mascut-media";
export const videoExt = /\.(mp4|webm|mov|m4v|gif)$/i;
export const audioExt = /\.(mp3|wav|m4a|ogg|flac)$/i;

export function mediaEdit(plan: PPlan, id: string, time: number, overlay: boolean): EditInput | null {
  const asset = plan.assets?.[id];
  if (!asset) return null;
  if (asset.kind === "audio" || audioExt.test(asset.file))
    return { op: "insert", start: time, sound: { at: 0, asset: id } };
  const video = asset.kind === "video" || asset.kind === "gif" || videoExt.test(asset.file);
  const range = { op: "insert", start: time, end: time + 1.5 } as const;
  return overlay
    ? { ...range, overlay: { type: "image", asset: id, scale: 30 } }
    : { ...range, visual: { type: video ? "footage" : "image", asset: id } };
}

type Props = {
  dir: string;
  plan: PPlan;
  onAdded: (r: gui.EditResult) => void;
  playhead: Playhead;
  onEdit: (e: EditInput) => void;
  onImport: () => void;
  onRecorded: (paths: string[]) => void;
  onMusic: (id: string) => void;
  importing: boolean;
  thumbnails?: Record<string, string>;
};

export default function MediaBin(props: Props) {
  const [online, setOnline] = useState(false);
  return (
    <>
      <fieldset className="find-kinds bin-where" aria-label="Where to look">
        <button type="button" aria-pressed={!online} onClick={() => setOnline(false)}>
          This project
        </button>
        <button type="button" aria-pressed={online} onClick={() => setOnline(true)}>
          Find online
        </button>
      </fieldset>
      {/* Kept while hidden, so the last search is still there. */}
      <div hidden={!online}>
        <FindMedia dir={props.dir} playhead={props.playhead} onAdded={props.onAdded} />
      </div>
      {!online && <ProjectMedia {...props} />}
    </>
  );
}

function ProjectMedia({
  dir,
  plan,
  playhead,
  onEdit,
  onImport,
  onRecorded,
  onMusic,
  importing,
  thumbnails,
}: Props) {
  const [query, setQuery] = useState("");
  const assets = Object.entries(plan.assets ?? {});
  const [notes, setNotes] = useMediaNotes(dir, Object.keys(plan.assets ?? {}).join());
  const [noting, setNoting] = useState("");
  const noted = notes.find((n) => n.id === noting);
  const words = query.toLowerCase().trim().split(/\s+/);
  // Their own files first, the newest at the top.
  const place = (id: string) => notes.findIndex((n) => n.id === id);
  const shown = [...assets]
    .sort(([a], [b]) => place(b) - place(a))
    .filter(([id, a]) => words.every((q) => `${id} ${a.file} ${a.source ?? ""}`.toLowerCase().includes(q)));
  const insert = (id: string, overlay: boolean) => {
    const edit = mediaEdit(plan, id, playhead.time, overlay);
    if (edit) onEdit(edit);
  };
  return (
    <section className="bin" aria-label="Project media">
      <div className="bin-get">
        <Button type="button" className="add-main" disabled={importing} onClick={onImport}>
          <Plus size={16} weight="bold" /> {importing ? "Importing…" : "Import media"}
        </Button>
        <RecordButton label="Record" format={plan.format} onFiles={onRecorded} />
      </div>
      {assets.length > 8 && (
        <span className="bin-search-wrap">
          <MagnifyingGlass size={13} aria-hidden="true" />
          <Input
            className="bin-search"
            type="search"
            placeholder="Search"
            aria-label="Search project media"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </span>
      )}
      {shown.length === 0 && (
        <p className="muted bin-empty">
          {assets.length ? "No matching media." : "Drop photos, videos or music here."}
        </p>
      )}
      {noted && (
        <MediaNoteEditor
          key={noted.id}
          dir={dir}
          note={noted}
          onSaved={setNotes}
          onClose={() => setNoting("")}
        />
      )}
      <ul className="bin-grid">
        {shown.map(([id, a]) => {
          const video = a.kind === "video" || videoExt.test(a.file);
          const audio = audioExt.test(a.file);
          const name = a.file.split("/").pop() ?? id;
          const note = notes.find((n) => n.id === id);
          const Icon = audio ? MusicNote : video ? FilmStrip : ImageIcon;
          return (
            <li
              key={id}
              className="bin-tile"
              draggable
              onDragStart={(e) => {
                e.dataTransfer.setData(mediaDragType, id);
                e.dataTransfer.effectAllowed = "copy";
              }}
            >
              <button
                type="button"
                className="bin-thumb"
                title={audio ? `Use ${name} as music` : `Add ${name} at the playhead`}
                onClick={() => (audio ? onMusic(id) : insert(id, false))}
              >
                {thumbnails?.[id] ? (
                  <img src={`/studio/${thumbnails[id]}`} alt="" loading="lazy" draggable={false} />
                ) : (
                  <Icon size={24} />
                )}
                {video && <FilmStrip className="bin-kind" size={13} weight="fill" />}
                <span className="bin-add" aria-hidden="true">
                  <Plus size={14} weight="bold" />
                </span>
              </button>
              {!audio && (
                <button
                  type="button"
                  className="bin-over"
                  title="Add on top of the current clip"
                  aria-label={`Add ${name} on top`}
                  onClick={() => insert(id, true)}
                >
                  <Stack size={14} weight="bold" />
                </button>
              )}
              {note ? (
                <button
                  type="button"
                  className="bin-name bin-note"
                  aria-expanded={noting === id}
                  title={note.shows || "Say what it shows and when to use it"}
                  onClick={() => setNoting(noting === id ? "" : id)}
                >
                  {note.hidden ? <EyeSlash size={12} /> : <NotePencil size={12} />} {note.name}
                </button>
              ) : (
                <span className="bin-name">{name}</span>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
