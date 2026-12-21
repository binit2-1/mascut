import {
  FilmStrip,
  FolderSimple,
  Image as ImageIcon,
  MagnifyingGlass,
  MusicNote,
  Plus,
} from "@phosphor-icons/react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { EditInput, PPlan } from "../lib/editor";
import type { Playhead } from "../lib/playhead";

export const mediaDragType = "application/x-mascut-media";
export const videoExt = /\.(mp4|webm|mov|m4v|gif)$/i;
export const audioExt = /\.(mp3|wav|m4a|ogg|flac)$/i;

export function mediaEdit(plan: PPlan, id: string, time: number, overlay: boolean): EditInput | null {
  const asset = plan.assets?.[id];
  if (!asset || audioExt.test(asset.file)) return null;
  const video = asset.kind === "video" || asset.kind === "gif" || videoExt.test(asset.file);
  const range = { op: "insert", start: time, end: time + 1.5 } as const;
  return overlay
    ? { ...range, overlay: { type: "image", asset: id, scale: 30 } }
    : { ...range, visual: { type: video ? "footage" : "image", asset: id } };
}

type Props = {
  plan: PPlan;
  playhead: Playhead;
  onEdit: (e: EditInput) => void;
  onImport: () => void;
  onMusic: (id: string) => void;
  importing: boolean;
  thumbnails?: Record<string, string>;
  title: string;
  picked: string | null;
  onPick: (id: string) => void;
};

export default function MediaBin({
  plan,
  playhead,
  onEdit,
  onImport,
  onMusic,
  importing,
  thumbnails,
  title,
  picked,
  onPick,
}: Props) {
  const [query, setQuery] = useState("");
  const assets = Object.entries(plan.assets ?? {});
  const words = query.toLowerCase().trim().split(/\s+/);
  const shown = assets.filter(([id, a]) =>
    words.every((q) => `${id} ${a.file} ${a.source ?? ""}`.toLowerCase().includes(q)),
  );
  const insert = (id: string, overlay: boolean) => {
    const edit = mediaEdit(plan, id, playhead.time, overlay);
    if (edit) onEdit(edit);
  };
  return (
    <section className="bin file-drop-target" aria-label="Project media">
      <div className="panel-heading">
        <span className="panel-tab" aria-current="true">
          Project: {title}
        </span>
      </div>
      <div className="bin-path">
        <FolderSimple size={15} weight="fill" /> <span>{title}</span>
      </div>
      <div className="bin-tools">
        <span className="bin-search-wrap">
          <MagnifyingGlass size={13} aria-hidden="true" />
          <Input
            className="bin-search"
            type="search"
            aria-label="Search project media"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </span>
        <Button
          type="button"
          variant="ghost"
          size="icon-xs"
          disabled={importing}
          onClick={onImport}
          title={importing ? "Importing…" : "Import media"}
          aria-label="Import media"
        >
          <Plus size={14} weight="bold" />
        </Button>
        <span className="bin-count">
          {assets.length} {assets.length === 1 ? "Item" : "Items"}
        </span>
      </div>
      {shown.length === 0 && (
        <p className="muted bin-empty">
          {assets.length ? "No matching media." : "Import or drop media here."}
        </p>
      )}
      <ul className="bin-list">
        {shown.map(([id, a]) => {
          const video = a.kind === "video" || videoExt.test(a.file);
          const audio = audioExt.test(a.file);
          const kind = audio ? "audio" : video ? "video" : "image";
          return (
            <li
              key={id}
              className="bin-item"
              data-kind={kind}
              draggable={!audio}
              onDragStart={(e) => {
                if (audio) return;
                e.dataTransfer.setData(mediaDragType, id);
                e.dataTransfer.effectAllowed = "copy";
              }}
            >
              <button
                type="button"
                className="bin-row"
                aria-pressed={picked === id}
                title={`${a.file}\nDouble-click: ${audio ? "use as music" : "insert at the playhead"}`}
                onClick={() => onPick(id)}
                onDoubleClick={() => (audio ? onMusic(id) : insert(id, false))}
              >
                <span className="bin-label" aria-hidden="true" />
                <span className="bin-icon">
                  {thumbnails?.[id] ? (
                    <img src={`/studio/${thumbnails[id]}`} alt="" loading="lazy" />
                  ) : audio ? (
                    <MusicNote size={15} />
                  ) : video ? (
                    <FilmStrip size={15} />
                  ) : (
                    <ImageIcon size={15} />
                  )}
                </span>
                <span className="bin-name">{a.file.split("/").pop() ?? id}</span>
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
