// The editor's live preview: Mascut's renderer (the same code the export
// uses) mounted at full size and scaled down to fit. Play uses the
// narration as the clock; the scrubber seeks.
import { Pause, Play, SquaresFour } from "@phosphor-icons/react";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { type Doc, mount, type Player as RPlayer } from "../renderer";
import { layoutFor } from "../renderer/layout";

type Props = {
  doc: Doc;
  time: number;
  onTime: (t: number) => void;
};

// GSAP is a classic script (UMD); load it once from the preview bundle the
// Go side serves, the same file the export page uses.
let gsapLoaded: Promise<void> | null = null;
function loadGsap(): Promise<void> {
  if ("gsap" in window) return Promise.resolve();
  gsapLoaded ??= new Promise((res, rej) => {
    const s = document.createElement("script");
    s.src = "/studio/assets/gsap.min.js";
    s.onload = () => res();
    s.onerror = () => rej(new Error("could not load GSAP"));
    document.head.append(s);
  });
  return gsapLoaded;
}

export default function Player({ doc, time, onTime }: Props) {
  const box = useRef<HTMLDivElement>(null);
  const stage = useRef<HTMLDivElement>(null);
  const player = useRef<RPlayer | null>(null);
  const [scale, setScale] = useState(0.3);
  const [playing, setPlaying] = useState(false);
  const [guides, setGuides] = useState(false);
  const L = layoutFor(doc.width, doc.height);

  // Mount (again) whenever the document changes; keep the current time.
  // biome-ignore lint/correctness/useExhaustiveDependencies: time is read once per mount on purpose
  useEffect(() => {
    const el = stage.current;
    if (!el) return;
    let p: RPlayer | null = null;
    let gone = false;
    void loadGsap().then(() => {
      if (gone) return;
      p = mount(el, doc, { mode: "preview", base: "/studio/" });
      const pl = p;
      player.current = pl;
      pl.onTime = (t) => {
        onTime(t);
        if (!pl.playing) setPlaying(false);
      };
      void pl.ready().then(() => pl.seek(Math.min(time, doc.duration)));
    });
    return () => {
      gone = true;
      p?.destroy();
      player.current = null;
      setPlaying(false);
    };
  }, [doc]);

  // External seeks (timeline, beat list) while paused.
  useEffect(() => {
    const p = player.current;
    if (p && !p.playing && Math.abs(p.time - time) > 1 / 120) void p.seek(time);
  }, [time]);

  // Fit the stage into the available space.
  useLayoutEffect(() => {
    const el = box.current;
    if (!el) return;
    const fit = () => setScale(Math.min(el.clientWidth / doc.width, el.clientHeight / doc.height));
    fit();
    const ro = new ResizeObserver(fit);
    ro.observe(el);
    return () => ro.disconnect();
  }, [doc.width, doc.height]);

  const toggle = () => {
    const p = player.current;
    if (!p) return;
    if (p.playing) p.pause();
    else p.play();
    setPlaying(p.playing);
  };

  // Space plays and pauses (unless typing in a field).
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement).tagName;
      if (e.code === "Space" && tag !== "INPUT" && tag !== "TEXTAREA" && tag !== "SELECT") {
        e.preventDefault();
        toggle();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  return (
    <div className="player">
      <div className="player-box" ref={box}>
        <div className="player-frame" style={{ width: doc.width * scale, height: doc.height * scale }}>
          <div
            ref={stage}
            style={{
              width: doc.width,
              height: doc.height,
              transform: `scale(${scale})`,
              transformOrigin: "0 0",
            }}
          />
          {guides && (
            <div
              className="safe-guide"
              style={{
                top: L.safe.top * scale,
                right: L.safe.right * scale,
                bottom: L.safe.bottom * scale,
                left: L.safe.left * scale,
              }}
              title="Keep text inside: platform buttons and captions cover the rest"
            />
          )}
        </div>
      </div>
      <div className="player-controls">
        <button type="button" className="btn icon" onClick={toggle} aria-label={playing ? "Pause" : "Play"}>
          {playing ? <Pause size={16} weight="fill" /> : <Play size={16} weight="fill" />}
        </button>
        <span className="timecode">
          {fmt(time)} / {fmt(doc.duration)}
        </span>
        <input
          className="scrub"
          type="range"
          min={0}
          max={doc.duration}
          step={1 / doc.fps}
          value={time}
          onChange={(e) => {
            player.current?.pause();
            onTime(Number(e.target.value));
          }}
          aria-label="Playhead"
        />
        <button
          type="button"
          className="btn icon"
          aria-pressed={guides}
          onClick={() => setGuides((g) => !g)}
          title="Safe-area guides"
          aria-label="Safe-area guides"
        >
          <SquaresFour size={16} weight={guides ? "bold" : "regular"} />
        </button>
      </div>
    </div>
  );
}

export function fmt(t: number): string {
  const m = Math.floor(t / 60);
  const s = t - m * 60;
  return `${m}:${s.toFixed(2).padStart(5, "0")}`;
}
