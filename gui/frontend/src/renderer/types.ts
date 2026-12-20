// The render document. It mirrors internal/compile/studio.Doc; keep both in step.

export interface Word {
  text: string;
  start: number;
  end: number;
}

export interface Overlay {
  type: "emoji" | "label";
  text: string;
  at?: number;
}

export interface Visual {
  type: string; // title | keyword | emoji | code | image | clip | screen
  text?: string;
  subtitle?: string;
  emoji?: string;
  code?: string;
  lang?: string;
  reveal?: string;
  highlight?: number[];
  asset?: string;
  trim?: number[];
  muted?: boolean;
}

export interface Beat {
  id: string;
  text: string;
  start: number;
  end: number;
  visual: Visual;
  overlays?: Overlay[];
}

export interface CaptionStyle {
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

export interface Doc {
  version: number;
  title: string;
  width: number;
  height: number;
  fps: number;
  duration: number;
  colors: Record<string, string>;
  fonts: Record<"display" | "body" | "mono", { family: string; url?: string }>;
  captions: { style: CaptionStyle; lines: { start: number; end: number; words: Word[] }[] } | null;
  beats: Beat[];
  media: Record<string, { url: string; kind: "image" | "video"; loop?: boolean }>;
  narration: string;
}

export interface MountOptions {
  // export: every seek waits for media and paint; audio is left to ffmpeg.
  // preview: real-time playback with narration and unmuted clips.
  mode: "export" | "preview";
  // Prefix for the document's relative URLs (e.g. "/studio/").
  base?: string;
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
  // Called on every drawn frame while playing (and after seek).
  onTime?: (t: number) => void;
  destroy(): void;
}
