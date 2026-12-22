// What shows behind the shots: the built-in grid, a colour, or your own picture
// or video. Used for the whole video, for one shot, and for a new video.
import { ImageSquare } from "@phosphor-icons/react";
import { useEffect, useRef } from "react";
import { Button } from "@/components/ui/button";
import type { Background } from "../renderer/types";

const COLOURS = [
  ["#000000", "Black"],
  ["#ffffff", "White"],
  ["#14213d", "Navy"],
  ["#1f4d1a", "Green"],
  ["#4a1259", "Purple"],
  ["#ffd400", "Yellow"],
] as const;

export default function BackgroundPicker({
  value,
  file,
  inherit,
  onSet,
  onPickFile,
}: {
  value?: Background | null;
  /** The name of the chosen picture or video. */
  file?: string;
  /** For one shot: what it is called to have no background of its own. */
  inherit?: string;
  onSet: (b: Background | null) => void;
  onPickFile: () => void;
}) {
  const grid = value ? value.color === "grid" && !value.asset : !inherit;
  const colour = !file && value?.color && value.color !== "grid" ? value.color : "";
  const picker = useRef<HTMLInputElement>(null);
  const save = useRef(onSet);
  save.current = onSet;
  // The browser's own "change" fires once, when a colour is chosen.
  useEffect(() => {
    const el = picker.current;
    const done = () => el && save.current({ color: el.value });
    el?.addEventListener("change", done);
    return () => el?.removeEventListener("change", done);
  }, []);
  useEffect(() => {
    if (picker.current) picker.current.value = colour || "#000000";
  }, [colour]);
  return (
    <fieldset className="bg-picker" aria-label="Background">
      <div className="bg-choices">
        {inherit && (
          <Button
            type="button"
            size="xs"
            variant={value ? "ghost" : "secondary"}
            aria-pressed={!value}
            onClick={() => onSet(null)}
          >
            {inherit}
          </Button>
        )}
        <button
          type="button"
          className="bg-swatch bg-grid"
          title="Grid"
          aria-label="Grid"
          aria-pressed={grid && !file}
          onClick={() => onSet({ color: "grid" })}
        />
        {COLOURS.map(([hex, name]) => (
          <button
            key={hex}
            type="button"
            className="bg-swatch"
            style={{ background: hex }}
            title={name}
            aria-label={name}
            aria-pressed={colour === hex}
            onClick={() => onSet({ color: hex })}
          />
        ))}
        <input ref={picker} type="color" aria-label="Any colour" title="Any colour" />
      </div>
      <Button type="button" size="sm" variant={file ? "secondary" : "outline"} onClick={onPickFile}>
        <ImageSquare size={15} /> <span>{file || "Your picture or video"}</span>
      </Button>
      {file && (
        <label className="bg-dim">
          <span>Darker</span>
          <input
            type="range"
            min={0}
            max={90}
            step={5}
            key={value?.dim ?? 0}
            defaultValue={Math.round((value?.dim ?? 0) * 100)}
            aria-label="How much darker"
            onPointerUp={(e) => onSet({ ...value, dim: e.currentTarget.valueAsNumber / 100 })}
            onKeyUp={(e) => onSet({ ...value, dim: e.currentTarget.valueAsNumber / 100 })}
          />
        </label>
      )}
    </fieldset>
  );
}
