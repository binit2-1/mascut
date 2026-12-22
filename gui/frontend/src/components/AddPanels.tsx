// The Text and Stickers tabs: one click puts the thing on the video at the
// playhead. What you see on the tile is what you get.

import { TextT } from "@phosphor-icons/react";
import { Button } from "@/components/ui/button";
import { showCharacters, useCharacters } from "../lib/characters";
import type { POverlay } from "../lib/editor";

import Figure from "./Figure";

type Add = (o: POverlay) => void;

const base = { type: "text", x: 50, y: 50, enter: "none" };
const PRESETS: { name: string; look: React.CSSProperties; o: POverlay }[] = [
  {
    name: "Heading",
    look: { fontWeight: 900 },
    o: { ...base, text: "Heading", size: 130, weight: 900 },
  },
  {
    name: "Caption",
    look: { fontWeight: 600, fontSize: 15 },
    o: { ...base, text: "Caption", size: 54, weight: 600, y: 84 },
  },
  {
    name: "Outline",
    look: { fontWeight: 900, WebkitTextStroke: "4px #000", paintOrder: "stroke fill" },
    o: { ...base, text: "Outline", size: 110, weight: 900, outline: "#000000" },
  },
  {
    name: "Highlight",
    look: { fontWeight: 800, background: "#ffd400", color: "#000", padding: "2px 8px", borderRadius: 3 },
    o: { ...base, text: "Highlight", size: 84, color: "#000000", fill: "#ffd400" },
  },
  {
    name: "Alert",
    look: { fontWeight: 800, background: "#e6243a", padding: "2px 8px", borderRadius: 3 },
    o: { ...base, text: "Alert", size: 84, fill: "#e6243a" },
  },
  {
    name: "Yellow",
    look: { fontWeight: 900, color: "#ffd400", WebkitTextStroke: "4px #000", paintOrder: "stroke fill" },
    o: { ...base, text: "Yellow", size: 110, weight: 900, color: "#ffd400", outline: "#000000" },
  },
];

export function TextPanel({ onAdd }: { onAdd: Add }) {
  return (
    <div className="add">
      <Button type="button" className="add-main" onClick={() => onAdd({ ...base, text: "Text", size: 90 })}>
        <TextT size={16} /> Add text
      </Button>
      <div className="add-grid">
        {PRESETS.map((t) => (
          <button key={t.name} type="button" className="add-tile" onClick={() => onAdd(t.o)}>
            <span style={t.look}>{t.name}</span>
          </button>
        ))}
      </div>
      <p className="muted add-hint">Drag it on the video. Double-click to change the words.</p>
    </div>
  );
}

const STICKERS: [string, string, string][] = [
  ["red", "#e6243a", "#fff"],
  ["yellow", "#ffd400", "#111"],
  ["white", "#fff", "#111"],
  ["stamp", "transparent", "#e6243a"],
  ["comic", "#ff7e36", "#fff"],
  ["pixel", "#26bede", "#111"],
  ["starburst", "#7e57d6", "#fff"],
  ["price", "#2ecc71", "#111"],
];
const EMOJI = ["😂", "🔥", "💀", "🤯", "👀", "🚀", "💸", "❌", "✅", "🤡", "🧠", "⚠️"];

export function StickerPanel({ onAdd, onCharacter }: { onAdd: Add; onCharacter: (id: string) => void }) {
  const characters = useCharacters();
  return (
    <div className="add">
      <h3>Characters</h3>
      <div className="char-pick">
        {characters.map((c) => (
          <button key={c.id} type="button" aria-label={`Add ${c.name}`} onClick={() => onCharacter(c.id)}>
            <Figure of={c} />
            {c.name}
          </button>
        ))}
        <button type="button" onClick={() => showCharacters()}>
          {characters.length ? "Edit" : "Add a character"}
        </button>
      </div>
      <h3>Stickers</h3>
      <div className="add-grid">
        {STICKERS.map(([style, background, color]) => (
          <button
            key={style}
            type="button"
            className="add-tile"
            title={`${style} sticker`}
            onClick={() => onAdd({ type: "sticker", text: "Sticker", style, x: 50, y: 50, dur: 1.5 })}
          >
            <span className="add-sticker" style={{ background, color, borderColor: color }}>
              {style}
            </span>
          </button>
        ))}
      </div>
      <h3>Emoji</h3>
      <div className="add-grid add-emoji">
        {EMOJI.map((e) => (
          <button
            key={e}
            type="button"
            className="add-tile"
            aria-label={`Add ${e}`}
            onClick={() => onAdd({ type: "emoji", text: e, x: 50, y: 50, dur: 1.5 })}
          >
            {e}
          </button>
        ))}
      </div>
      <h3>Point at something</h3>
      <div className="add-grid">
        <button
          type="button"
          className="add-tile"
          onClick={() => onAdd({ type: "arrow", x: 30, y: 70, tx: 50, ty: 50, color: "red" })}
        >
          <span style={{ color: "#e6243a", fontSize: 24 }}>↗</span> Arrow
        </button>
        <button
          type="button"
          className="add-tile"
          onClick={() => onAdd({ type: "pointer", text: "👉", x: 50, y: 50 })}
        >
          👉 Hand
        </button>
      </div>
    </div>
  );
}
