// Sound effects in the editor's preview. The export mixes them with FFmpeg
// (internal/run/export.go), from the same list.

import type { SoundCue } from "./types";

const OUT = 0.06; // the music goes and comes back like in the export
const IN = 0.4;

/** How loud the music is at t: 1, or less around a pause for a punchline. */
export function hushAt(cues: SoundCue[], t: number): number {
  let k = 1;
  for (const s of cues) {
    if (!s.hush) continue;
    const in0 = (t - (s.at - OUT)) / OUT;
    const out0 = (s.at + s.hush + IN - t) / IN;
    k *= 1 - Math.max(0, Math.min(1, in0, out0));
  }
  return k;
}

export class SoundPlayer {
  private pool = new Map<string, HTMLAudioElement[]>();
  private on = new Map<string, HTMLAudioElement>();

  constructor(
    private cues: SoundCue[],
    private src: (url: string) => string,
  ) {
    this.load();
  }

  // Every file is opened ahead, so an effect does not come late.
  private load() {
    for (const s of this.cues) if (s.url && !this.pool.has(s.url)) this.pool.set(s.url, [this.open(s.url)]);
  }

  private open(url: string): HTMLAudioElement {
    const a = new Audio(this.src(url));
    a.preload = "auto";
    return a;
  }

  set(cues: SoundCue[]) {
    this.stop();
    this.cues = cues;
    this.load();
  }

  /** Called on every frame while the video plays. */
  play(t: number) {
    this.cues.forEach((s, i) => {
      if (!s.url) return;
      const key = `${i}`;
      const now = this.on.get(key);
      const due = t >= s.at && t < s.at + s.len;
      if (due && !now) {
        const idle = this.pool.get(s.url)?.pop() ?? this.open(s.url);
        idle.volume = Math.max(0, Math.min(1, s.gain));
        const late = t - s.at;
        idle.currentTime = (s.from ?? 0) + (late > 0.08 ? late : 0);
        this.on.set(key, idle);
        void idle.play().catch(() => {});
      } else if (!due && now) this.end(key, s.url);
    });
  }

  private end(key: string, url: string) {
    const a = this.on.get(key);
    if (!a) return;
    a.pause();
    this.on.delete(key);
    this.pool.set(url, [...(this.pool.get(url) ?? []), a]);
  }

  stop() {
    for (const key of [...this.on.keys()]) this.end(key, this.cues[Number(key)]?.url ?? "");
  }

  close() {
    this.stop();
    for (const list of this.pool.values())
      for (const a of list) {
        a.removeAttribute("src");
        a.load();
      }
    this.pool.clear();
  }
}
