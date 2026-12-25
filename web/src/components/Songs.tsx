import { useEffect, useRef, useState } from "react";
import { TextMorph } from "torph/react";

const STEPS = ["12", "48", "76", "100+"];

/** The number of songs, counted up once when it comes into view. The page
 * holds the real number from the start. */
export default function Songs() {
  const box = useRef<HTMLSpanElement>(null);
  const [value, setValue] = useState("100+");
  useEffect(() => {
    if (!box.current || matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const timers: ReturnType<typeof setTimeout>[] = [];
    const seen = new IntersectionObserver(
      ([e]) => {
        if (!e?.isIntersecting) return;
        seen.disconnect();
        STEPS.forEach((s, i) => {
          timers.push(setTimeout(() => setValue(s), i * 420));
        });
      },
      { threshold: 0.6 },
    );
    seen.observe(box.current);
    return () => {
      seen.disconnect();
      timers.forEach(clearTimeout);
    };
  }, []);
  return (
    <span ref={box}>
      <TextMorph as="span">{value}</TextMorph>
    </span>
  );
}
