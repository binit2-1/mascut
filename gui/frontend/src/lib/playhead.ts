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
