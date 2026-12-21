// The media bin: everything the project can use. Add an item at the
// playhead as a shot or as an overlay. (Search tabs come next.)
import { FilmStrip, Image as ImageIcon, Stack } from "@phosphor-icons/react";
import type { EditInput, PPlan } from "../lib/editor";

type Props = {
  plan: PPlan;
  time: number;
  onEdit: (e: EditInput) => void;
};

const videoExt = /\.(mp4|webm|mov|mkv|gif)$/i;

export default function MediaBin({ plan, time, onEdit }: Props) {
  const assets = Object.entries(plan.assets ?? {});
  return (
    <div className="bin">
      <div className="bin-head">
        <strong>Project media</strong>
        <span className="muted">{assets.length}</span>
      </div>
      {assets.length === 0 && (
        <p className="muted bin-empty">
          No media yet. Ask the agent, or use `mascut assets` to add logos, clips, memes and photos.
        </p>
      )}
      <ul className="bin-list">
        {assets.map(([id, a]) => {
          const video = a.kind === "video" || a.kind === "gif" || videoExt.test(a.file);
          const type = video ? "footage" : "image";
          return (
            <li key={id} className="bin-item">
              <span className="bin-icon">{video ? <FilmStrip size={16} /> : <ImageIcon size={16} />}</span>
              <span className="bin-name" title={`${a.file}\n${a.source ?? ""}`}>
                {id}
              </span>
              <button
                type="button"
                className="btn tiny"
                title="Add at the playhead as a shot"
                onClick={() =>
                  onEdit({ op: "insert", start: time, end: time + 1.5, visual: { type, asset: id } })
                }
              >
                Shot
              </button>
              <button
                type="button"
                className="btn tiny"
                title="Add at the playhead as an overlay"
                onClick={() =>
                  onEdit({
                    op: "insert",
                    start: time,
                    end: time + 1.5,
                    overlay: { type: "image", asset: id, scale: 30 },
                  })
                }
              >
                <Stack size={12} />
              </button>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
