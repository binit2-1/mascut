import { useLayoutEffect, useRef, useState } from "react";

/** The width of the slot a scene is in, so that it is drawn at its real size
 * and never cut before the edge of its tile. */
export function useWidth(first: number) {
  const ref = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(first);
  useLayoutEffect(() => {
    const box = ref.current;
    if (!box) return;
    const measure = () => setWidth(Math.max(1, Math.round(box.getBoundingClientRect().width)));
    measure();
    const watch = new ResizeObserver(measure);
    watch.observe(box);
    return () => watch.disconnect();
  }, []);
  return [ref, width] as const;
}
