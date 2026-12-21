import { FilmStrip, Image as ImageIcon, MusicNote, Plus, Stack } from "@phosphor-icons/react";
import { useState } from "react";
import type { EditInput, PPlan } from "../lib/editor";
import type { Playhead } from "../lib/playhead";

export const mediaDragType = "application/x-mascut-media";
const videoExt = /\.(mp4|webm|mov|m4v|gif)$/i;
const imageExt = /\.(png|jpe?g|webp|svg|gif)$/i;
const audioExt = /\.(mp3|wav|m4a|ogg|flac)$/i;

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
};

export default function MediaBin({ plan, playhead, onEdit, onImport, onMusic, importing }: Props) {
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
      <div className="bin-head">
        <strong>Project media</strong>
        <button type="button" className="btn tiny" disabled={importing} onClick={onImport}>
          <Plus size={14} /> {importing ? "Importing…" : "Import"}
        </button>
      </div>
      <input
        className="bin-search"
        type="search"
        aria-label="Search project media"
        placeholder="Search media"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      {shown.length === 0 && (
        <p className="muted bin-empty">
          {assets.length ? "No matching media." : "Import or drop media here."}
        </p>
      )}
      <ul className="bin-list">
        {shown.map(([id, a]) => {
          const video = a.kind === "video" || videoExt.test(a.file);
          const audio = audioExt.test(a.file);
          return (
            <li
              key={id}
              className="bin-item"
              draggable={!audio}
              onDragStart={(e) => {
                if (audio) return;
                e.dataTransfer.setData(mediaDragType, id);
                e.dataTransfer.effectAllowed = "copy";
              }}
            >
              <span className="bin-icon">
                {imageExt.test(a.file) ? (
                  <img
                    src={`/studio/assets/bin/${encodeURIComponent(id)}?v=${encodeURIComponent(a.file)}`}
                    alt=""
                    loading="lazy"
                  />
                ) : audio ? (
                  <MusicNote size={16} />
                ) : video ? (
                  <FilmStrip size={16} />
                ) : (
                  <ImageIcon size={16} />
                )}
              </span>
              <span className="bin-name" title={a.file}>
                {id}
              </span>
              {audio ? (
                <button type="button" className="btn tiny" onClick={() => onMusic(id)}>
                  Music
                </button>
              ) : (
                <>
                  <button
                    type="button"
                    className="btn tiny"
                    title="Add a shot at the playhead"
                    onClick={() => insert(id, false)}
                  >
                    Shot
                  </button>
                  <button
                    type="button"
                    className="btn tiny"
                    aria-label="Add an overlay at the playhead"
                    onClick={() => insert(id, true)}
                  >
                    <Stack size={13} />
                  </button>
                </>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
