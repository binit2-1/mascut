// The source monitor: previews the media picked in the Project panel and
// drops it on the timeline at the playhead, as a shot (Insert) or as an
// overlay (Overlay), like an editor's insert and overwrite buttons.

import { FilmStrip, Image as ImageIcon, MusicNote, SquaresFour, Stack } from "@phosphor-icons/react";
import type { PPlan } from "../lib/editor";
import { audioExt, videoExt } from "./MediaBin";

type Props = {
  plan: PPlan;
  id: string | null;
  thumbnails?: Record<string, string>;
  onInsert: (id: string, overlay: boolean) => void;
  onMusic: (id: string) => void;
};

export default function SourceMonitor({ plan, id, thumbnails, onInsert, onMusic }: Props) {
  const asset = id ? plan.assets?.[id] : undefined;
  const audio = !!asset && audioExt.test(asset.file);
  const video = !!asset && (asset.kind === "video" || videoExt.test(asset.file));
  const thumb = id ? thumbnails?.[id] : undefined;
  const file = asset?.file.split("/").pop() ?? "";
  return (
    <section className="player source" aria-label="Source monitor">
      <div className="panel-heading">
        <span className="panel-tab" aria-current="true">
          Source: {asset ? file : "(no clip)"}
        </span>
        {asset && <span className="panel-detail">{asset.kind ?? (video ? "video" : "image")}</span>}
      </div>
      <div className="player-box source-box">
        {thumb ? (
          <img src={`/studio/${thumb}`} alt={id ?? ""} draggable={false} />
        ) : (
          <span className="source-empty">
            {audio ? (
              <MusicNote size={34} weight="light" />
            ) : asset ? (
              video ? (
                <FilmStrip size={34} weight="light" />
              ) : (
                <ImageIcon size={34} weight="light" />
              )
            ) : (
              <SquaresFour size={34} weight="light" />
            )}
            <small>{asset ? id : "Click media in the Project panel to view it here"}</small>
          </span>
        )}
      </div>
      <div className="mc">
        <div className="mc-row">
          <span className="mc-time mc-name">{id ?? "--"}</span>
          <span className="mc-fit">Fit</span>
          <span className="mc-spacer" />
          <span className="mc-total" title={asset?.file}>
            {file.split(".").pop()?.toUpperCase() ?? ""}
          </span>
        </div>
        <div className="mc-scrub mc-scrub-off" aria-hidden="true">
          <span className="mc-ticks" style={{ backgroundSize: "10% 100%" }} />
        </div>
        <div className="mc-transport">
          <span className="mc-gap" />
          {audio ? (
            <button
              type="button"
              className="mc-btn mc-wide"
              disabled={!id}
              onClick={() => id && onMusic(id)}
              title="Use as background music"
            >
              <MusicNote size={16} /> Use as music
            </button>
          ) : (
            <>
              <button
                type="button"
                className="mc-btn mc-wide"
                disabled={!id}
                onClick={() => id && onInsert(id, false)}
                title="Insert as a shot at the playhead"
              >
                <FilmStrip size={16} /> Insert
              </button>
              <button
                type="button"
                className="mc-btn mc-wide"
                disabled={!id}
                onClick={() => id && onInsert(id, true)}
                title="Add as an overlay at the playhead"
              >
                <Stack size={16} /> Overlay
              </button>
            </>
          )}
          <span className="mc-gap" />
        </div>
      </div>
    </section>
  );
}
