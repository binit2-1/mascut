// The render document. It mirrors internal/compile/studio.Doc and
// internal/plan (Beat, Visual, Overlay); keep them in step.

export interface Word {
  text: string;
  start: number;
  end: number;
}

export interface Overlay {
  typeface?: string;
  type: "sticker" | "nametag" | "arrow" | "pointer" | "image" | "emoji" | "label";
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
  color?: string;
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
  transition?: string;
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
  sfx?: { at: number; sound: string }[];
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
}

export interface Doc {
  version: number;
  title: string;
  width: number;
  height: number;
  fps: number;
  duration: number;
  colors: Record<string, string>;
  // display, body, mono, plus the bundled condensed, comic, comic2 and pixel faces.
  fonts: Record<string, { family: string; url?: string }>;
  captions: { style: CaptionStyle; lines: { start: number; end: number; words: Word[] }[] } | null;
  beats: Beat[];
  media: Record<string, Media>;
  narration: string;
  music?: string;
  narrationGain?: number;
  musicGain?: number;
  effectsGain?: number;
  sfx?: { at: number; sound: string; url: string }[];
}

export interface MountOptions {
  // export: every seek waits for media and paint; audio is left to ffmpeg.
  // preview: real-time playback with narration, unmuted clips and sound effects.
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
