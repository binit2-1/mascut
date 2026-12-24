// The way of the camera through a shot, for example from click to click of a
// recording. Everything is worked out from the time alone, so any frame can
// be drawn on its own.

import type { CameraPoint } from "./types";

// Seconds a move takes when the point does not say so.
const usual = { in: 1.5, out: 1, over: 1.2 };

interface State {
  x: number;
  y: number;
  k: number; // how many times as big
}

// It starts softly, is quick in the middle and settles slowly: speed and
// acceleration are 0 at both ends, so nothing jerks.
export function soft(t: number): number {
  const u = Math.min(1, Math.max(0, t)) ** 0.8;
  return u * u * u * (u * (u * 6 - 15) + 10);
}

const inside = (p: number, k: number) => Math.min(100 - 50 / k, Math.max(50 / k, p));

export function lens(points: CameraPoint[]): (t: number) => string {
  const at = (p: CameraPoint): State => {
    const k = Math.min(6, Math.max(1, p.closer || 1));
    return { k, x: inside(p.x, k), y: inside(p.y, k) }; // no edge is ever seen
  };
  const whole: State = { x: 50, y: 50, k: 1 };
  return (t) => {
    let from = whole;
    let since = 0; // when the camera was there
    let now = whole;
    for (const p of points) {
      const to = at(p);
      const way = p.dur || (to.k > from.k * 1.05 ? usual.in : to.k < from.k / 1.05 ? usual.out : usual.over);
      const start = Math.max(since, p.at - way);
      if (t < start) break;
      now = p.at <= start ? to : between(from, to, soft((t - start) / (p.at - start)));
      from = to;
      since = p.at;
    }
    return `translate(${(50 - now.x) * now.k}%, ${(50 - now.y) * now.k}%) scale(${now.k})`;
  };
}

function between(a: State, b: State, e: number): State {
  const k = a.k * (b.k / a.k) ** e; // each moment grows by the same share
  // Going closer, the picture grows around one fixed point; that is what an
  // eye expects. Side by side, the camera just travels.
  const side = Math.abs(1 / a.k - 1 / b.k) < 0.02;
  const p = side ? e : (1 / a.k - 1 / k) / (1 / a.k - 1 / b.k);
  return { k, x: a.x + (b.x - a.x) * p, y: a.y + (b.y - a.y) * p };
}
