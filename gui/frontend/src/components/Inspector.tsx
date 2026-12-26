// The inspector: the selected shot, overlay, sound or beat as a form. Every
// change is one "set" edit on plan.json (and one undo step).

import {
  FolderOpen,
  Scissors,
  Sparkle,
  TextAlignCenter,
  TextAlignLeft,
  TextAlignRight,
  Trash,
} from "@phosphor-icons/react";
import { useEffect, useRef } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { typeNames } from "../lib/describe";
import { type EditInput, type Item, lookup, type PPlan, type Ref } from "../lib/editor";
import type { Playhead } from "../lib/playhead";
import { palette } from "../renderer/scenes";
import type { Background } from "../renderer/types";
import BackgroundPicker from "./BackgroundPicker";
import { type Field, FieldInput, Row } from "./Fields";
import FontPicker from "./FontPicker";
import { Level } from "./Level";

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
  "plain",
];
const OVERLAYS = ["text", "sticker", "label", "nametag", "arrow", "pointer", "image", "emoji"];
const STICKERS = ["red", "yellow", "stamp", "comic", "pixel", "starburst", "price", "white"];
const ENTERS = ["pop", "left", "right", "top", "bottom", "drop", "slam", "spin", "fade", "none"];
const EXITS = ["", "pop", "left", "right", "top", "bottom", "fade"];
const MOVES = ["", "float", "bob", "wiggle", "shake", "spin", "grow"];
const animation: Field[] = [
  { k: "enter", label: "Comes in", kind: "select", options: ENTERS },
  { k: "move", label: "Keeps moving", kind: "select", options: MOVES },
  { k: "exit", label: "Goes out", kind: "select", options: EXITS },
];
const COLORS = ["red", "yellow", "cyan", "green", "purple", "orange", "white", "cream"];

const motion: Field[] = [
  {
    k: "transition",
    label: "Cut in with",
    kind: "select",
    options: ["cut", "glitch", "bulge", "wipe", "smear", "flash"],
  },
  {
    k: "zoom",
    label: "Camera",
    kind: "select",
    options: ["", "none", "push", "punch", "out", "clicks"],
    names: { clicks: "follow the clicks" },
  },
  { k: "zoomAt", label: "Punch at (s)", kind: "number" },
];
const cameraPoints: Field = {
  k: "camera",
  label: "Camera points",
  kind: "list",
  one: "Point",
  name: (p) => `${p.at ?? 0} s, ${p.closer ?? 1}×`,
  blank: (list) => ({ at: Number(list.at(-1)?.at ?? -1) + 2, x: 50, y: 50, closer: 1.8 }),
  fields: () => [
    { k: "at", label: "Is there at (s)", kind: "number" },
    { k: "x", label: "Look at, across (%)", kind: "number" },
    { k: "y", label: "Look at, down (%)", kind: "number" },
    { k: "closer", label: "Closer (×, 1 = everything)", kind: "number" },
    { k: "dur", label: "Way there takes (s)", kind: "number" },
  ],
};
const media: Field[] = [
  { k: "asset", label: "Media", kind: "asset" },
  { k: "fit", label: "Fit", kind: "select", options: ["", "cover", "contain"] },
  { k: "focusX", label: "Look at, across (%)", kind: "number" },
  { k: "focusY", label: "Look at, down (%)", kind: "number" },
  { k: "closer", label: "Closer (×)", kind: "number" },
  cameraPoints,
];

const at: Field = { k: "at", label: "Appears at (s)", kind: "number" };
const cardList: Field = {
  k: "cards",
  label: "Cards",
  kind: "list",
  one: "Card",
  name: (c) => String(c.title || c.text || c.name || ""),
  blank: (list) => ({ style: "headline", title: "New card", at: list.length * 0.8 }),
  fields: (c) => [
    {
      k: "style",
      label: "Looks like",
      kind: "select",
      options: ["headline", "tweet", "doc"],
      names: { headline: "News headline", tweet: "Post", doc: "Document" },
    },
    ...((c.style === "tweet"
      ? [
          { k: "name", label: "Name", kind: "text" },
          { k: "handle", label: "Handle", kind: "text" },
          { k: "avatar", label: "Photo", kind: "asset" },
          { k: "text", label: "Post", kind: "area" },
          { k: "stats", label: "Show likes and reposts", kind: "bool" },
        ]
      : [
          ...(c.style === "headline" ? [{ k: "outlet", label: "Newspaper", kind: "text" }] : []),
          { k: "title", label: "Title", kind: "area" },
          { k: "text", label: "Text", kind: "area" },
        ]) as Field[]),
    { k: "mark", label: "Highlighted words (one per line)", kind: "phrases" },
    at,
  ],
};
const boxList: Field = {
  k: "items",
  label: "Boxes",
  kind: "list",
  one: "Box",
  name: (b) => String(b.text || b.id || ""),
  blank: (list) => {
    const ids = new Set(list.map((b) => b.id));
    let n = list.length + 1;
    while (ids.has(`box${n}`)) n++;
    return {
      id: `box${n}`,
      kind: "box",
      text: "New box",
      x: 50,
      y: 50,
      w: 20,
      h: 20,
      color: "cyan",
      at: list.length,
    };
  },
  fields: () => [
    { k: "text", label: "Text", kind: "text" },
    {
      k: "kind",
      label: "Shape",
      kind: "select",
      options: ["box", "grid", "label"],
      names: { box: "Box", grid: "Grid of cells", label: "Only text" },
    },
    { k: "color", label: "Colour", kind: "select", options: COLORS },
    { k: "x", label: "Across (%)", kind: "number" },
    { k: "y", label: "Down (%)", kind: "number" },
    { k: "w", label: "Width (%)", kind: "number" },
    { k: "h", label: "Height (%)", kind: "number" },
    at,
  ],
};
// Arrows join boxes, so their choices are the boxes there are.
function arrowList(boxes: { id?: string; text?: string }[]): Field {
  const options = boxes.map((b) => b.id ?? "").filter(Boolean);
  const names = Object.fromEntries(boxes.map((b) => [b.id ?? "", b.text || b.id || ""]));
  return {
    k: "arrows",
    label: "Arrows",
    kind: "list",
    one: "Arrow",
    name: (a) => `${names[String(a.from)] ?? a.from} → ${names[String(a.to)] ?? a.to}`,
    blank: (list) =>
      options.length < 2 ? null : { from: options.at(-2), to: options.at(-1), at: list.length + 1 },
    fields: () => [
      { k: "from", label: "From", kind: "select", options, names },
      { k: "to", label: "To", kind: "select", options, names },
      { k: "color", label: "Colour", kind: "select", options: COLORS },
      at,
    ],
  };
}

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
    { k: "highlight", label: "Highlight lines (2, 4-6)", kind: "lines" },
    { k: "reveal", label: "Reveal", kind: "select", options: ["", "lines", "all"] },
  ],
  image: media,
  footage: [
    ...media,
    { k: "trim", label: "Part used", kind: "trim" },
    { k: "muted", label: "Muted", kind: "bool" },
  ],
  clip: [
    ...media,
    { k: "trim", label: "Part used", kind: "trim" },
    { k: "muted", label: "Muted", kind: "bool" },
  ],
  screen: [...media, { k: "trim", label: "Part used", kind: "trim" }],
  cutout: [
    { k: "asset", label: "Cutout", kind: "asset" },
    { k: "bg", label: "Background", kind: "asset" },
    { k: "enter", label: "Enters from", kind: "select", options: ["bottom", "left", "right", "pop"] },
  ],
  cards: [cardList],
  diagram: [{ k: "title", label: "Title", kind: "text" }, boxList],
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
// A change to the face the mood gives; "" leaves it to the mood. The words are
// those of plan.FaceWords.
const FACE: Field[] = [
  {
    k: "face.brows",
    label: "Brows",
    kind: "select",
    options: ["", "up", "down", "left-up", "right-up", "worried", "angry"],
    names: { "": "From the mood", "left-up": "Left one up", "right-up": "Right one up" },
  },
  {
    k: "face.eyes",
    label: "Eyes",
    kind: "select",
    options: ["", "wide", "squint", "half", "closed", "happy", "blank"],
    names: { "": "From the mood", half: "Half closed", happy: "Laughing", blank: "White, for crying" },
  },
  {
    k: "face.gaze",
    label: "Looks at",
    kind: "select",
    options: ["", "viewer", "content", "up", "down", "away"],
    names: { "": "From the mood", viewer: "You", content: "What is beside it" },
  },
  {
    k: "face.mouth",
    label: "Mouth",
    kind: "select",
    options: ["", "smile", "smirk", "flat", "frown"],
    names: { "": "From the mood" },
  },
  {
    k: "face.mark",
    label: "Emotion mark",
    kind: "select",
    options: ["", "anger", "gloom", "bags", "tears", "tear", "blush", "sparkle", "weary", "tongue", "none"],
    names: {
      "": "From the mood",
      anger: "Angry vein",
      gloom: "Grey forehead",
      bags: "Bags under the eyes",
      tears: "Streams of tears",
      tear: "One tear",
      blush: "Blushing cheeks",
      sparkle: "Sparkling eyes",
      weary: "Worn-out wrinkles",
      tongue: "Tongue out",
      none: "None",
    },
  },
];

const overlayFields: Record<string, Field[]> = {
  sticker: [
    { k: "text", label: "Text", kind: "text" },
    { k: "style", label: "Style", kind: "select", options: STICKERS },
    ...place,
    ...animation.slice(1),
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
    {
      k: "style",
      label: "Look",
      kind: "select",
      options: ["", "bw", "outline", "glow", "soft"],
      names: { bw: "Black and white", outline: "White outline", glow: "Glow", soft: "Soft edges" },
    },
    ...animation,
    ...place.slice(1),
  ],
  emoji: [{ k: "text", label: "Emoji", kind: "text" }, ...place],
  character: [
    {
      k: "mood",
      label: "Mood",
      kind: "select",
      options: [
        "explaining",
        "open",
        "pointing",
        "idea",
        "happy",
        "excited",
        "thinking",
        "unsure",
        "worried",
        "surprised",
        "sad",
        "angry",
        "neutral",
        "proud",
        "disappointed",
        "crying",
        "tired",
      ],
    },
    ...FACE,
    { k: "flip", label: "Face the other way", kind: "bool" },
    { k: "scale", label: "Width (% of frame)", kind: "number" },
    ...animation.filter((f) => f.k !== "move"),
    ...place.slice(1),
  ],
};
// The text panel's folded part. Font, size and colour have their own controls.
const textMore: Field[] = [
  ...animation,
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

const titled = (type: string) => {
  const name = typeNames[type] ?? type;
  return name.charAt(0).toUpperCase() + name.slice(1);
};

type Props = {
  /** Facts about the video, for when nothing is selected. */
  about: [string, string][];
  onReveal: () => void;
  plan: PPlan;
  selection: Ref | null;
  item?: Item;
  fps: number;
  playhead: Playhead;
  count: number; // how many items are selected
  onEdit: (e: EditInput) => void;
  /** Lays copies of a sentence's voice over each other; 1 is normal. */
  onShout: (beat: string, voices: number) => void;
  /** Opens the chat about the selected item. */
  onAskAI: () => void;
  onImportFont: (target: Ref) => Promise<void>;
  /** Chooses a file for the background of one shot, or of the video. */
  onPickBackground: (shot: Ref | null) => void;
};

export default function Inspector({
  about,
  onReveal,
  plan,
  selection,
  item,
  fps,
  playhead,
  count,
  onEdit,
  onShout,
  onAskAI,
  onImportFont,
  onPickBackground,
}: Props) {
  const obj = selection ? lookup(plan, selection) : null;
  if (!selection || !obj) {
    return (
      <div className="insp empty-insp">
        <strong>Details</strong>
        <dl className="insp-about">
          {about.map(([k, v]) => (
            <div key={k}>
              <dt>{k}</dt>
              <dd title={v}>{v}</dd>
            </div>
          ))}
        </dl>
        <Button type="button" variant="outline" size="sm" onClick={onReveal}>
          <FolderOpen size={15} /> Show the project's folder
        </Button>
        <strong>Background</strong>
        <BackgroundPicker
          value={plan.background as Background | undefined}
          file={(plan.background as Background | undefined)?.asset}
          onSet={(value) => onEdit({ op: "background", value })}
          onPickFile={() => onPickBackground(null)}
        />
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
      heading = titled(type);
      typeOptions = VISUALS;
      fields = visualFields[type] ?? [];
      if (type === "diagram") fields = [...fields, arrowList((obj.items as { id?: string }[]) ?? [])];
      if (TEXT_SHOTS.includes(type)) fields = [...fields, { k: "scale", label: "Size (%)", kind: "number" }];
      more = motion;
      break;
    case "overlay":
      heading = titled(type);
      typeOptions = type === "character" ? null : OVERLAYS;
      fields = (overlayFields[type] ?? []).filter((f) => !place.includes(f));
      more = isText
        ? [...textMore, ...overlayTiming]
        : [...(overlayFields[type] ?? []).filter((f) => place.includes(f)), ...overlayTiming];
      break;
    case "beat":
      heading = "Sentence";
      fields = beatFields;
      break;
    case "music":
      heading = "Music";
      break;
    case "sound":
      heading = obj.asset ? "Sound effect" : "Pause in the music";
      break;
    case "marker":
      heading = `Marker at ${Number(obj.t).toFixed(2)} s`;
      fields = [{ k: "note", label: "Note (an agent reads these: mascut timeline)", kind: "area" }];
      break;
  }
  if (count > 1) heading += ` (+${count - 1} more selected)`;
  const faceOf = (obj.face ?? {}) as Record<string, unknown>;
  const shownAt = (k: string) => (k.startsWith("face.") ? faceOf[k.slice(5)] : obj[k]);
  const set = (field: string, value: unknown) => {
    if (field.startsWith("face.")) {
      const face = Object.fromEntries(
        Object.entries({ ...faceOf, [field.slice(5)]: value }).filter(([, v]) => v),
      );
      onEdit({ op: "set", ref: selection, field: "face", value: Object.keys(face).length > 0 ? face : null });
    } else if (selection.kind === "marker") {
      onEdit({ op: "mark", ref: selection, t: Number(obj.t), value: value ?? "" });
    } else {
      onEdit({ op: "set", ref: selection, field, value });
    }
  };
  const assets = Object.keys(plan.assets ?? {});

  return (
    <div className="insp">
      <div className="insp-head">
        <strong>{heading}</strong>
        <span className="spacer" />
        {selection.kind !== "marker" && (
          <Button type="button" variant="ghost" size="sm" className="ask-ai" onClick={onAskAI}>
            <Sparkle size={14} /> Ask AI
          </Button>
        )}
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
                  : selection.kind === "music"
                    ? { op: "mix", field: "music", value: "" }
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
      {selection.kind === "music" && (
        <>
          <p className="muted">{String(obj.music)}</p>
          <Level
            label="Loudness"
            value={Number(obj.musicGain ?? 0.14)}
            onSet={(value) => onEdit({ op: "mix", field: "musicGain", value })}
          />
        </>
      )}
      {selection.kind === "sound" && (
        <>
          {!!obj.asset && (
            <>
              <p className="muted">{String(obj.asset)}</p>
              <Level label="Loudness" value={Number(obj.gain ?? 0.35)} onSet={(v) => set("gain", v)} />
            </>
          )}
          <FieldInput
            f={{ k: "hush", label: "Music stops for (s)", kind: "number" }}
            value={Number(obj.hush ?? 0)}
            assets={assets}
            onSet={(v) => set("hush", Number(v) > 0 ? Number(v) : null)}
          />
        </>
      )}
      {fields.map((f) => (
        <FieldInput
          key={`${selection.beat}-${selection.kind}-${selection.index}-${f.k}`}
          f={f}
          value={shownAt(f.k)}
          assets={assets}
          onSet={(v) => set(f.k, v)}
        />
      ))}
      {selection.kind === "beat" && (
        <Row label="Voice">
          <NativeSelect
            size="sm"
            value={String(obj.voices || 1)}
            aria-label="Normal or shouted"
            title="The same voice several times on top of each other: a shout"
            onChange={(e) => onShout(selection.beat, Number(e.target.value))}
          >
            <NativeSelectOption value="1">Normal</NativeSelectOption>
            <NativeSelectOption value="2">Shout, 2 voices</NativeSelectOption>
            <NativeSelectOption value="3">Shout, 3 voices</NativeSelectOption>
            <NativeSelectOption value="4">Shout, 4 voices</NativeSelectOption>
          </NativeSelect>
        </Row>
      )}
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
              value={shownAt(f.k)}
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
          {selection.kind === "shot" && (
            <div className="insp-row insp-tall">
              <span>Background</span>
              <BackgroundPicker
                value={obj.backdrop as Background | undefined}
                file={(obj.backdrop as Background | undefined)?.asset}
                inherit="As the video"
                onSet={(v) => set("backdrop", v)}
                onPickFile={() => onPickBackground(selection)}
              />
            </div>
          )}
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
