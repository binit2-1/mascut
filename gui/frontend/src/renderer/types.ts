// The render document. It mirrors internal/compile/studio.Doc and
// internal/plan (Beat, Visual, Overlay); keep them in step.

import type { Character, Mouth } from "./character";
import type { FaceWords } from "./face";

export interface Word {
  text: string;
  start: number;
  end: number;
}

export interface Overlay {
  typeface?: string;
  type: "text" | "sticker" | "nametag" | "arrow" | "pointer" | "image" | "emoji" | "label" | "character";
  text?: string;
  at?: number;
  dur?: number;
  style?: string;
  x?: number;
  y?: number;
  tx?: number;
  ty?: number;
  rot?: number;
  scale?: number;
  asset?: string;
  enter?: string;
  exit?: string;
  move?: string;
  color?: string;
  face?: FaceWords; // character: a change to the mood's face
  mood?: string; // character
  flip?: boolean;
  // Free text: px on a 1080-wide frame, wrap width in % of the frame.
  size?: number;
  w?: number;
  weight?: number;
  align?: string;
  outline?: string;
  fill?: string;
}

export interface Card {
  style: "tweet" | "headline" | "doc";
  name?: string;
  handle?: string;
  avatar?: string;
  outlet?: string;
  title?: string;
  text?: string;
  mark?: string[];
  stats?: boolean;
  at?: number;
}

export interface DiagramItem {
  id: string;
  text?: string;
  kind?: "box" | "grid" | "label";
  x: number;
  y: number;
  w?: number;
  h?: number;
  color?: string;
  at?: number;
}

export interface DiagramArrow {
  from: string;
  to: string;
  at?: number;
  color?: string;
}

// What shows where a shot leaves the stage empty (see background.ts).
export interface Background {
  color?: string; // #rrggbb, or "grid"
  asset?: string;
  dim?: number;
}

export interface Visual {
  typeface?: string;
  type: string;
  text?: string;
  subtitle?: string;
  title?: string;
  emoji?: string;
  code?: string;
  lang?: string;
  reveal?: string;
  highlight?: number[];
  asset?: string;
  trim?: number[];
  muted?: boolean;
  font?: string;
  fit?: string;
  bg?: string;
  enter?: string;
  vs?: string;
  cards?: Card[];
  items?: DiagramItem[];
  arrows?: DiagramArrow[];
  from?: number;
  to?: number;
  decimals?: number;
  prefix?: string;
  suffix?: string;
  zoom?: string;
  zoomAt?: number;
  camera?: CameraPoint[]; // worked out by Go, also for recordings with clicks
  focusX?: number;
  focusY?: number;
  closer?: number;
  transition?: string;
  backdrop?: Background; // this shot's own background
  // Offset from the centre (% of the frame), size (%) and rotation of a text shot.
  dx?: number;
  dy?: number;
  scale?: number;
  rot?: number;
}

// Where the camera has arrived "at" seconds into the shot, in % of the frame.
export interface CameraPoint {
  at: number;
  x: number;
  y: number;
  closer: number;
  dur?: number; // seconds of the way there
}

export interface Shot {
  at: number;
  visual: Visual;
}

export interface Beat {
  id: string;
  text: string;
  start: number;
  end: number;
  locked?: boolean;
  visual: Visual;
  shots?: Shot[];
  overlays?: Overlay[];
}

export interface CaptionStyle {
  typeface?: string;
  fontSize: number;
  fontWeight: number;
  stroke: number;
  strokeColor: string;
  uppercase: boolean;
  fill: string;
  active: string;
  activeScale: number;
  box: boolean;
}

export interface Media {
  url: string;
  kind: "image" | "video";
  loop?: boolean;
  clear?: boolean; // moving, with a transparent background
  luma?: number; // backgrounds: how bright it is, 0 to 1
  blur?: string; // preview only: a tiny blurred copy for the backdrop
  // Preview only: a picture with the clip's frames in a grid, for scrubbing.
  strip?: { url: string; cols: number; count: number; fps: number; w: number; h: number; dur: number };
}

export interface Doc {
  version: number;
  title: string;
  width: number;
  height: number;
  fps: number;
  duration: number;
  colors: Record<string, string>;
  // display, body, mono, plus the bundled condensed, comic, comic2, chunky and pixel faces.
  fonts: Record<string, { family: string; url?: string }>;
  captions: { style: CaptionStyle; lines: { start: number; end: number; words: Word[] }[] } | null;
  beats: Beat[];
  media: Record<string, Media>;
  // Talking figures by asset id, and their mouth over the whole video.
  characters?: Record<string, Character & { rev: string; urls?: Record<string, string> }>;
  mouth?: { t: number; s: Mouth }[];
  stress?: number[]; // when a word is stressed, for the brows
  narration: string;
  music?: string;
  sounds?: SoundCue[];
  narrationGain?: number;
  musicGain?: number;
  background?: Background;
}

/** A sound effect, in seconds of the whole video. Without a url only the music pauses. */
export interface SoundCue {
  url?: string;
  at: number;
  from?: number; // seconds into the file
  len: number;
  gain: number;
  hush?: number; // silences the music for so many seconds
}

export interface MountOptions {
  // export: every seek waits for media and paint; audio is left to ffmpeg.
  // preview: real-time playback with narration, and unmuted clips.
  mode: "export" | "preview";
  // Prefix for the document's relative URLs (e.g. "/studio/").
  base?: string;
  onError?: (message: string) => void;
}

export interface Player {
  readonly duration: number;
  readonly time: number;
  readonly playing: boolean;
  // Resolves when fonts, images and video metadata are loaded.
  ready(): Promise<void>;
  // Show a changed document, rebuilding only the scenes that differ. False
  // means the change is too broad (size, theme, fonts, sound): mount again.
  update(doc: Doc): boolean;
  // Draw time t. In export mode the promise resolves after media has seeked
  // and the frame has painted.
  seek(t: number): Promise<void>;
  play(): void;
  pause(): void;
  // The ref ("b03:overlay:1", "b03:shot:0") of the topmost item at a client
  // point, or null. Hidden items are skipped.
  hit(x: number, y: number): string | null;
  // Where an item is drawn now (client coordinates), or null when hidden.
  box(ref: string): DOMRect | null;
  element(ref: string): HTMLElement | null;
  // Called on every drawn frame while playing (and after seek).
  onTime?: (t: number) => void;
  onPlaying?: (playing: boolean) => void;
  destroy(): void;
}
