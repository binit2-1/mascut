// The inspector: the selected shot, overlay, sound or beat as a form. Every
// change is one "set" edit on plan.json (and one undo step).

import { Scissors, TextAlignCenter, TextAlignLeft, TextAlignRight, Trash } from "@phosphor-icons/react";
import { useEffect, useId, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Textarea } from "@/components/ui/textarea";
import { type EditInput, type Item, lookup, type PPlan, type Ref } from "../lib/editor";
import type { Playhead } from "../lib/playhead";
import { palette } from "../renderer/scenes";
import FontPicker from "./FontPicker";

type Field =
  | { k: string; label: string; kind: "text" | "area" | "number" | "bool" | "json" | "asset" }
  | { k: string; label: string; kind: "select"; options: string[] };

const VISUALS = [
  "title",
  "kinetic",
  "keyword",
  "emoji",
  "code",
  "image",
  "footage",
  "clip",
  "screen",
  "cutout",
  "cards",
  "diagram",
  "counter",
  "logo",
];
const OVERLAYS = ["text", "sticker", "label", "nametag", "arrow", "pointer", "image", "emoji"];
const STICKERS = ["red", "yellow", "stamp", "comic", "pixel", "starburst", "price", "white"];
const COLORS = ["red", "yellow", "cyan", "green", "purple", "orange", "white", "cream"];

const motion: Field[] = [
  {
    k: "transition",
    label: "Cut in with",
    kind: "select",
    options: ["cut", "glitch", "bulge", "wipe", "smear", "flash"],
  },
  { k: "zoom", label: "Camera", kind: "select", options: ["", "none", "push", "punch", "out"] },
  { k: "zoomAt", label: "Punch at (s)", kind: "number" },
];
const media: Field[] = [
  { k: "asset", label: "Media", kind: "asset" },
  { k: "fit", label: "Fit", kind: "select", options: ["", "cover", "contain"] },
];

const visualFields: Record<string, Field[]> = {
  title: [
    { k: "text", label: "Title", kind: "text" },
    { k: "subtitle", label: "Subtitle", kind: "text" },
  ],
  kinetic: [
    { k: "text", label: "Words", kind: "text" },
    { k: "font", label: "Default lettering", kind: "select", options: ["comic", "condensed", "pixel"] },
  ],
  keyword: [
    { k: "text", label: "Word", kind: "text" },
    { k: "emoji", label: "Emoji", kind: "text" },
  ],
  emoji: [
    { k: "emoji", label: "Emoji", kind: "text" },
    { k: "text", label: "Label", kind: "text" },
  ],
  code: [
    { k: "code", label: "Code", kind: "area" },
    { k: "lang", label: "Language", kind: "text" },
    { k: "highlight", label: "Highlight lines", kind: "json" },
    { k: "reveal", label: "Reveal", kind: "select", options: ["", "lines", "all"] },
  ],
  image: media,
  footage: [
    ...media,
    { k: "trim", label: "Trim [from, to]", kind: "json" },
    { k: "muted", label: "Muted", kind: "bool" },
  ],
  clip: [
    ...media,
    { k: "trim", label: "Trim [from, to]", kind: "json" },
    { k: "muted", label: "Muted", kind: "bool" },
  ],
  screen: [...media, { k: "trim", label: "Trim [from, to]", kind: "json" }],
  cutout: [
    { k: "asset", label: "Cutout", kind: "asset" },
    { k: "bg", label: "Background", kind: "asset" },
    { k: "enter", label: "Enters from", kind: "select", options: ["bottom", "left", "right", "pop"] },
  ],
  cards: [{ k: "cards", label: "Cards", kind: "json" }],
  diagram: [
    { k: "title", label: "Title", kind: "text" },
    { k: "items", label: "Boxes", kind: "json" },
    { k: "arrows", label: "Arrows", kind: "json" },
  ],
  counter: [
    { k: "from", label: "From", kind: "number" },
    { k: "to", label: "To", kind: "number" },
    { k: "decimals", label: "Decimals", kind: "number" },
    { k: "prefix", label: "Prefix", kind: "text" },
    { k: "suffix", label: "Suffix", kind: "text" },
    { k: "text", label: "Label", kind: "text" },
  ],
  logo: [
    { k: "asset", label: "Logo", kind: "asset" },
    { k: "vs", label: "Versus logo", kind: "asset" },
    { k: "text", label: "Name", kind: "text" },
  ],
};

const place: Field[] = [
  { k: "scale", label: "Size (%, default 100)", kind: "number" },
  { k: "x", label: "X (% of width)", kind: "number" },
  { k: "y", label: "Y (% of height)", kind: "number" },
  { k: "rot", label: "Rotation (°)", kind: "number" },
];
const overlayFields: Record<string, Field[]> = {
  sticker: [
    { k: "text", label: "Text", kind: "text" },
    { k: "style", label: "Style", kind: "select", options: STICKERS },
    ...place,
  ],
  label: [{ k: "text", label: "Text", kind: "text" }, ...place],
  nametag: [{ k: "text", label: "Name", kind: "text" }],
  arrow: [
    { k: "x", label: "Tail X %", kind: "number" },
    { k: "y", label: "Tail Y %", kind: "number" },
    { k: "tx", label: "Head X %", kind: "number" },
    { k: "ty", label: "Head Y %", kind: "number" },
    { k: "color", label: "Colour", kind: "select", options: COLORS },
  ],
  pointer: [{ k: "text", label: "Emoji (default 👉)", kind: "text" }, ...place],
  image: [
    { k: "asset", label: "Image", kind: "asset" },
    { k: "scale", label: "Width (% of frame)", kind: "number" },
    { k: "enter", label: "Enters", kind: "select", options: ["pop", "left", "right", "bottom"] },
    ...place.slice(1),
  ],
  emoji: [{ k: "text", label: "Emoji", kind: "text" }, ...place],
};
// The text panel's folded part. Font, size and colour have their own controls.
const textMore: Field[] = [
  {
    k: "enter",
    label: "Animation",
    kind: "select",
    options: ["none", "pop", "fade", "left", "right", "bottom"],
  },
  { k: "rot", label: "Rotation (°)", kind: "number" },
  { k: "w", label: "Wrap width (%)", kind: "number" },
];
const WEIGHTS = [
  [400, "Regular"],
  [500, "Medium"],
  [600, "Semibold"],
  [700, "Bold"],
  [800, "Extra bold"],
  [900, "Black"],
] as const;
const TEXT_SHOTS = ["title", "kinetic", "keyword", "emoji", "code", "counter", "logo"];
const overlayTiming: Field[] = [
  { k: "dur", label: "Duration (s, empty = to the end of the beat)", kind: "number" },
];

const beatFields: Field[] = [
  { k: "text", label: "Narration (what is said)", kind: "area" },
  { k: "locked", label: "Hand-timed (sync keeps these times)", kind: "bool" },
  { k: "commentary", label: "Narration talks over third-party footage", kind: "bool" },
  { k: "notes", label: "Notes", kind: "area" },
];

type Props = {
  plan: PPlan;
  selection: Ref | null;
  item?: Item;
  fps: number;
  playhead: Playhead;
  count: number; // how many items are selected
  onEdit: (e: EditInput) => void;
  onImportFont: (target: Ref) => Promise<void>;
};

export default function Inspector({
  plan,
  selection,
  item,
  fps,
  playhead,
  count,
  onEdit,
  onImportFont,
}: Props) {
  const obj = selection ? lookup(plan, selection) : null;
  if (!selection || !obj) {
    return (
      <div className="insp empty-insp">
        <p className="muted">Click something on the video or the timeline to change it.</p>
      </div>
    );
  }
  const type = String(obj.type ?? "");
  let fields: Field[] = [];
  let heading = "";
  let more: Field[] = []; // folded away under "More"
  let typeOptions: string[] | null = null;
  const isText = selection.kind === "overlay" && type === "text";
  switch (selection.kind) {
    case "shot":
      heading = `Shot ${selection.index + 1} in ${selection.beat}`;
      typeOptions = VISUALS;
      fields = visualFields[type] ?? [];
      if (TEXT_SHOTS.includes(type)) fields = [...fields, { k: "scale", label: "Size (%)", kind: "number" }];
      more = motion;
      break;
    case "overlay":
      heading = `Overlay in ${selection.beat}`;
      typeOptions = OVERLAYS;
      if (isText) heading = "Text";
      fields = (overlayFields[type] ?? []).filter((f) => !place.includes(f));
      more = isText
        ? [...textMore, ...overlayTiming]
        : [...(overlayFields[type] ?? []).filter((f) => place.includes(f)), ...overlayTiming];
      break;
    case "beat":
      heading = `Beat ${selection.beat}`;
      fields = beatFields;
      break;
    case "marker":
      heading = `Marker at ${Number(obj.t).toFixed(2)} s`;
      fields = [{ k: "note", label: "Note (an agent reads these: mascut timeline)", kind: "area" }];
      break;
  }
  if (count > 1) heading += ` (+${count - 1} more selected)`;
  const set = (field: string, value: unknown) =>
    selection.kind === "marker"
      ? onEdit({ op: "mark", ref: selection, t: Number(obj.t), value: value ?? "" })
      : onEdit({ op: "set", ref: selection, field, value });
  const assets = Object.keys(plan.assets ?? {});

  return (
    <div className="insp">
      <div className="insp-head">
        <strong>{heading}</strong>
        <span className="spacer" />
        {selection.kind === "shot" && (
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            title="Cut at the playhead (Ctrl+K)"
            aria-label="Split"
            onClick={() => onEdit({ op: "split", t: playhead.time })}
          >
            <Scissors size={14} />
          </Button>
        )}
        {selection.kind !== "beat" && (
          <Button
            type="button"
            variant="destructive"
            size="icon-sm"
            title="Delete (Del)"
            aria-label="Delete"
            onClick={() =>
              onEdit(
                selection.kind === "marker"
                  ? { op: "unmark", ref: selection }
                  : { op: "delete", ref: selection },
              )
            }
          >
            <Trash size={14} />
          </Button>
        )}
      </div>
      {((selection.kind === "shot" && TEXT_SHOTS.includes(type)) ||
        (selection.kind === "overlay" && ["text", "sticker", "label", "nametag"].includes(type))) && (
        <FontPicker
          fonts={plan.fonts?.library}
          value={String(obj.typeface ?? "")}
          onChange={async (id) => set("typeface", id || null)}
          onImport={() => onImportFont(selection)}
        />
      )}
      {fields.map((f) => (
        <FieldInput
          key={`${selection.beat}-${selection.kind}-${selection.index}-${f.k}`}
          f={f}
          value={obj[f.k]}
          assets={assets}
          onSet={(v) => set(f.k, v)}
        />
      ))}
      {isText && <TextStyle obj={obj} onSet={(value) => onEdit({ op: "set", ref: selection, value })} />}
      {(more.length > 0 || item) && (
        <details className="insp-more">
          <summary>More</summary>
          {isText &&
            (["fill", "outline"] as const).map((k) => (
              <Row key={k} label={k === "fill" ? "Background" : "Outline"}>
                <Colour value={String(obj[k] ?? "")} none onSet={(v) => set(k, v)} />
              </Row>
            ))}
          {more.map((f) => (
            <FieldInput
              key={`${selection.beat}-${selection.kind}-${selection.index}-${f.k}`}
              f={f}
              value={obj[f.k]}
              assets={assets}
              onSet={(v) => set(f.k, v)}
            />
          ))}
          {item &&
            (["start", "end"] as const).map((edge) => (
              <Row label={edge === "start" ? "Start frame" : "End frame"} key={edge}>
                <Input
                  type="number"
                  min={0}
                  step={1}
                  key={`${selection.beat}-${selection.index}-${Math.round(item[edge] * fps)}`}
                  defaultValue={Math.round(item[edge] * fps)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") e.currentTarget.blur();
                  }}
                  onBlur={(e) => {
                    const frame = e.currentTarget.valueAsNumber;
                    if (Number.isInteger(frame) && frame >= 0 && frame !== Math.round(item[edge] * fps))
                      onEdit({
                        op: "trim",
                        ref: selection,
                        start: item.start,
                        end: item.end,
                        [edge]: frame / fps,
                      });
                    e.currentTarget.value = String(Math.round(item[edge] * fps));
                  }}
                />
              </Row>
            ))}
          {typeOptions && (
            <Row label="Type">
              <NativeSelect value={type} onChange={(e) => set("type", e.target.value)}>
                {typeOptions.map((o) => (
                  <NativeSelectOption key={o}>{o}</NativeSelectOption>
                ))}
              </NativeSelect>
            </Row>
          )}
        </details>
      )}
    </div>
  );
}

// Weight, size, alignment and colour of a text layer, as in Figma's panel.
function TextStyle({
  obj,
  onSet,
}: {
  obj: Record<string, unknown>;
  onSet: (value: Record<string, unknown>) => void;
}) {
  const size = Number(obj.size ?? 90);
  const align = String(obj.align ?? "center");
  return (
    <>
      <div className="insp-pair">
        <NativeSelect
          aria-label="Weight"
          value={String(obj.weight ?? 800)}
          onChange={(e) => onSet({ weight: Number(e.target.value) })}
        >
          {WEIGHTS.map(([w, name]) => (
            <NativeSelectOption key={w} value={w}>
              {name}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <Input
          key={size}
          type="number"
          aria-label="Font size"
          title="Font size"
          min={4}
          defaultValue={size}
          onKeyDown={(e) => {
            if (e.key === "Enter") e.currentTarget.blur();
          }}
          onBlur={(e) => {
            const v = e.currentTarget.valueAsNumber;
            if (v >= 4 && v !== size) onSet({ size: v });
          }}
        />
      </div>
      <div className="insp-row">
        <span>Align</span>
        <div className="insp-align">
          {(
            [
              ["left", TextAlignLeft],
              ["center", TextAlignCenter],
              ["right", TextAlignRight],
            ] as const
          ).map(([a, Icon]) => (
            <Button
              key={a}
              type="button"
              variant={align === a ? "secondary" : "ghost"}
              size="icon-sm"
              aria-label={`Align ${a}`}
              aria-pressed={align === a}
              onClick={() => onSet({ align: a })}
            >
              <Icon size={16} />
            </Button>
          ))}
        </div>
      </div>
      <div className="insp-row">
        <span>Colour</span>
        <Colour value={String(obj.color ?? "white")} onSet={(v) => onSet({ color: v })} />
      </div>
    </>
  );
}

const SWATCHES = ["#ffffff", "#000000", "#ffd400", "#e6243a", "#26bede", "#2ecc71"];

function Colour({
  value,
  none,
  onSet,
}: {
  value: string;
  none?: boolean; // can be switched off
  onSet: (v: string | null) => void;
}) {
  const hex = value.startsWith("#") ? value : (palette[value] ?? "");
  const picker = useRef<HTMLInputElement>(null);
  const save = useRef(onSet);
  save.current = onSet;
  // React's onChange fires for every step inside the colour dialog; the
  // browser's own "change" fires once, when a colour is chosen.
  useEffect(() => {
    const el = picker.current;
    const done = () => el && save.current(el.value);
    el?.addEventListener("change", done);
    return () => el?.removeEventListener("change", done);
  }, []);
  useEffect(() => {
    if (picker.current) picker.current.value = hex || "#000000";
  }, [hex]);
  return (
    <span className="insp-colour">
      {none && (
        <Button
          type="button"
          size="xs"
          variant={hex ? "ghost" : "secondary"}
          aria-pressed={!hex}
          onClick={() => onSet(null)}
        >
          None
        </Button>
      )}
      {SWATCHES.map((c) => (
        <button
          key={c}
          type="button"
          className="insp-swatch"
          style={{ background: c }}
          aria-label={c}
          aria-pressed={hex.toLowerCase() === c}
          onClick={() => onSet(c)}
        />
      ))}
      <input ref={picker} type="color" aria-label="Pick a colour" defaultValue={hex || "#000000"} />
    </span>
  );
}

function Row({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <Label className="insp-row">
      <span>{label}</span>
      {children}
    </Label>
  );
}

// FieldInput keeps a local draft and commits on blur / Enter (text) or on
// change (select, checkbox), so typing does not flood plan.json with saves.
function FieldInput({
  f,
  value,
  assets,
  onSet,
}: {
  f: Field;
  value: unknown;
  assets: string[];
  onSet: (v: unknown) => void;
}) {
  const shown =
    f.kind === "json"
      ? value === undefined
        ? ""
        : JSON.stringify(value)
      : value === undefined || value === null
        ? ""
        : String(value);
  const [draft, setDraft] = useState(shown);
  const [bad, setBad] = useState(false);
  useEffect(() => setDraft(shown), [shown]);

  const commit = () => {
    if (draft === shown) return;
    if (f.kind === "number") {
      onSet(draft.trim() === "" ? null : Number(draft));
      return;
    }
    if (f.kind === "json") {
      if (draft.trim() === "") return onSet(null);
      try {
        onSet(JSON.parse(draft));
        setBad(false);
      } catch {
        setBad(true);
      }
      return;
    }
    onSet(draft === "" ? null : draft);
  };
  const keys = (e: React.KeyboardEvent) => {
    if (e.key === "Enter" && f.kind !== "area" && f.kind !== "json") (e.target as HTMLElement).blur();
    if (e.key === "Escape") setDraft(shown);
  };

  const id = useId();
  switch (f.kind) {
    case "bool":
      return (
        <Label className="insp-row insp-check" htmlFor={id}>
          <Checkbox
            id={id}
            checked={value === true}
            aria-label={f.label}
            onCheckedChange={(checked) => onSet(checked ? true : null)}
          />
          <span>{f.label}</span>
        </Label>
      );
    case "select":
      return (
        <Row label={f.label}>
          <NativeSelect value={shown} onChange={(e) => onSet(e.target.value === "" ? null : e.target.value)}>
            {!f.options.includes(shown) && (
              <NativeSelectOption value={shown}>{shown || "(default)"}</NativeSelectOption>
            )}
            {f.options.map((o) => (
              <NativeSelectOption key={o} value={o}>
                {o || "(default)"}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </Row>
      );
    case "asset":
      return (
        <Row label={f.label}>
          <NativeSelect value={shown} onChange={(e) => onSet(e.target.value === "" ? null : e.target.value)}>
            <NativeSelectOption value="">(none)</NativeSelectOption>
            {!assets.includes(shown) && shown && (
              <NativeSelectOption value={shown}>{shown} (missing)</NativeSelectOption>
            )}
            {assets.map((a) => (
              <NativeSelectOption key={a}>{a}</NativeSelectOption>
            ))}
          </NativeSelect>
        </Row>
      );
    case "area":
    case "json":
      return (
        <Row label={f.label}>
          <Textarea
            className={bad ? "bad" : undefined}
            rows={f.kind === "json" ? 4 : 3}
            spellCheck={f.kind !== "json"}
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onBlur={commit}
            onKeyDown={keys}
          />
        </Row>
      );
    default:
      return (
        <Row label={f.label}>
          <Input
            type={f.kind === "number" ? "number" : "text"}
            step="any"
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onBlur={commit}
            onKeyDown={keys}
          />
        </Row>
      );
  }
}
