// The preview clock updates the timeline without rendering the React workspace.
export class Playhead {
  time = 0;
  private listeners = new Set<(time: number) => void>();

  set(time: number) {
    this.time = time;
    for (const listener of this.listeners) listener(time);
  }

  subscribe(listener: (time: number) => void) {
    this.listeners.add(listener);
    listener(this.time);
    return () => {
      this.listeners.delete(listener);
    };
  }
}

// Timecode as HH:MM:SS:FF, the way editors show it.
export function tc(t: number, fps: number): string {
  const f = Math.max(0, Math.round(t * fps));
  const p2 = (n: number) => String(n).padStart(2, "0");
  const s = Math.floor(f / fps);
  return `${p2(Math.floor(s / 3600))}:${p2(Math.floor(s / 60) % 60)}:${p2(s % 60)}:${p2(f % fps)}`;
}
