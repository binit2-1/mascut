import { useEffect, useRef, useState } from "react";

const MOODS = ["excited", "idea", "worried", "angry", "surprised", "crying", "explaining"];

/** Milo, the character that comes with Mascut. Choose a mood, or watch a few. */
export default function Moods() {
  const [mood, setMood] = useState(0);
  const [mine, setMine] = useState(false);
  const [all, setAll] = useState(false); // the other faces are fetched once somebody gets here
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => setAll(true), []);
  useEffect(() => {
    if (mine || !box.current || matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    let t: ReturnType<typeof setInterval> | undefined;
    const seen = new IntersectionObserver(([e]) => {
      clearInterval(t);
      if (e?.isIntersecting) t = setInterval(() => setMood((m) => (m + 1) % MOODS.length), 1900);
    });
    seen.observe(box.current);
    return () => {
      seen.disconnect();
      clearInterval(t);
    };
  }, [mine]);
  return (
    <div ref={box} className="mt-auto flex items-end justify-between gap-1 pl-5">
      <fieldset aria-label="Milo’s mood" className="grid grid-cols-1 gap-0.5 pb-5">
        {MOODS.map((name, i) => (
          <button
            key={name}
            type="button"
            aria-pressed={i === mood}
            onClick={() => {
              setMine(true);
              setMood(i);
            }}
            className="min-h-8 cursor-pointer rounded-lg px-2.5 text-left text-sm text-soft capitalize hover:text-ink aria-pressed:bg-raised aria-pressed:text-ink"
          >
            {name}
          </button>
        ))}
      </fieldset>
      <div className="relative h-[318px] w-[252px] max-sm:h-[270px] max-sm:w-[213px] shrink-0">
        {MOODS.map(
          (name, i) =>
            (all || i === mood) && (
              <img
                key={name}
                src={`/milo/${name}.webp`}
                alt={i === mood ? `Milo, a drawn boy in an orange hoodie, looks ${name}` : ""}
                width={252}
                height={318}
                loading="lazy"
                className="absolute inset-0 size-full object-contain object-bottom"
                style={{ visibility: i === mood ? "visible" : "hidden" }}
              />
            ),
        )}
      </div>
    </div>
  );
}
