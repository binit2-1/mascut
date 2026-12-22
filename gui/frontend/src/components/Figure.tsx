// A character, alive: drawn by the same code as in the video.
import { useEffect, useRef } from "react";
import type { Figure as Drawing } from "../lib/characters";
import { figureSVG, type Mouth, poseFigure } from "../renderer/character";

// Some seconds of speech with a pause, for showing how it talks.
const speech: Mouth[] = [1, 2, 4, 1, 0, 3, 2, 1, 4, 2, 0, 2, 3, 1, 2, 4, 0, 0, 0, 0, 0, 0];

export default function Figure({
  of,
  mood = "explaining",
  talking = false,
}: {
  of: Drawing;
  mood?: string;
  talking?: boolean;
}) {
  const box = useRef<HTMLSpanElement>(null);
  useEffect(() => {
    const el = box.current;
    if (!el) return;
    el.innerHTML = figureSVG(of, mood, of.urls ?? {}); // cleaned in Go, see internal/character
    const svg = el.firstElementChild;
    if (!svg) return;
    if (!talking || window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      poseFigure(svg, of, mood, 2, 0, 0);
      return;
    }
    const start = performance.now();
    let [frame, last] = [0, 0];
    const draw = (now: number) => {
      frame = requestAnimationFrame(draw);
      if (now - last < 40) return;
      last = now;
      const t = (now - start) / 1000;
      poseFigure(svg, of, mood, t, speech[Math.floor(t / 0.11) % speech.length], t);
    };
    frame = requestAnimationFrame(draw);
    return () => cancelAnimationFrame(frame);
  }, [of, mood, talking]);
  return <span ref={box} className="figure-box" aria-hidden="true" />;
}
