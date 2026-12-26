// The program monitor: Mascut's renderer (the same code the export uses)
// mounted at full size and scaled down to fit. Click selects what is under
// the pointer; useCanvas does the moving, resizing and typing on the video. Every change is one edit through Go.

import {
  CornersIn,
  CornersOut,
  Pause,
  Play,
  SkipBack,
  SkipForward,
  SquaresFour,
} from "@phosphor-icons/react";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Textarea } from "@/components/ui/textarea";
import { WindowFullscreen, WindowUnfullscreen } from "../../wailsjs/runtime/runtime";
import { Api, errorText } from "../lib/api";
import { type EditInput, lookup, type PPlan, type Ref } from "../lib/editor";
import { type Playhead, tc } from "../lib/playhead";
import { type Doc, mount, type Player as RPlayer } from "../renderer";
import { layoutFor } from "../renderer/layout";
import { useCanvas } from "./useCanvas";

// Transport lets the timeline's toolbar play and pause this preview.
// typeSoon puts the cursor in the text layer that is about to be added.
export type Transport = { toggle: () => void; seek: (time: number) => void; typeSoon: () => void };

type Props = {
  doc: Doc;
  playhead: Playhead;
  onPlaying: (playing: boolean) => void;
  transport: React.MutableRefObject<Transport | null>;
  plan: PPlan;
  selection: Ref | null;
  onSelect: (r: Ref | null) => void;
  onEdit: (e: EditInput) => void;
  playing: boolean;
  /** More controls under the video. */
  children?: React.ReactNode;
};

const HANDLES = ["n", "e", "s", "w", "nw", "ne", "se", "sw", "rotate"];

type Rect = { left: number; top: number; width: number; height: number };

// Where the preview loads media from: a loopback server, because the Linux
// web view cannot stream audio or video from the app's own scheme. Falls
// back to /studio/ (the browser dev server, tests).
let mediaBase: Promise<string> | null = null;
function loadMediaBase(): Promise<string> {
  mediaBase ??= Api.MediaBase().catch(() => "/studio/");
  return mediaBase;
}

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

export default function Player({
  doc,
  playhead,
  onPlaying,
  transport,
  plan,
  selection,
  onSelect,
  onEdit,
  playing,
  children,
}: Props) {
  const box = useRef<HTMLDivElement>(null);
  const stage = useRef<HTMLDivElement>(null);
  const player = useRef<RPlayer | null>(null);
  const wantsPlayback = useRef(false);
  const seekFrame = useRef(0);
  const pendingSeek = useRef(0);
  const [previewError, setPreviewError] = useState("");
  const [scale, setScale] = useState(0.3);
  const [guides, setGuides] = useState(false);
  // The video alone, on the whole screen. The page does it, not the browser:
  // the web view of Linux cannot.
  const [full, setFull] = useState(false);
  const showFull = (on: boolean) => {
    setFull(on);
    if (on) {
      onSelect(null);
      WindowFullscreen();
    } else WindowUnfullscreen();
  };
  const [editing, setEditing] = useState<{ ref: Ref; field: string; value: string; box: Rect } | null>(null);
  const [mounted, setMounted] = useState(0);
  const L = layoutFor(doc.width, doc.height);
  const latest = useRef(doc);
  latest.current = doc;
  // Bumped when a change is too broad to patch into the running preview.
  const [build, setBuild] = useState(0);

  // An edit patches the preview in place; only scenes that changed rebuild.
  useEffect(() => {
    const p = player.current;
    if (!p) return;
    if (p.update(doc)) setMounted((n) => n + 1);
    else setBuild((n) => n + 1);
  }, [doc]);

  // biome-ignore lint/correctness/useExhaustiveDependencies: build asks for a fresh mount
  useEffect(() => {
    const el = stage.current;
    if (!el) return;
    let p: RPlayer | null = null;
    let gone = false;
    setPreviewError("");
    void Promise.all([loadGsap(), loadMediaBase()])
      .then(async ([, base]) => {
        if (gone) return;
        const shown = latest.current;
        const pl = mount(el, shown, { mode: "preview", base, onError: setPreviewError });
        p = pl;
        player.current = pl;
        pl.onTime = (t) => playhead.set(t);
        pl.onPlaying = (playing) => {
          wantsPlayback.current = playing;
          onPlaying(playing);
        };
        await pl.seek(playhead.time);
        if (gone) return;
        if (latest.current !== shown && !pl.update(latest.current)) return setBuild((n) => n + 1);
        if (wantsPlayback.current && playhead.time < latest.current.duration) pl.play();
        else {
          wantsPlayback.current = false;
          onPlaying(false);
        }
        setMounted((n) => n + 1);
      })
      .catch((err) => {
        if (!gone) {
          setPreviewError(errorText(err));
          onPlaying(false);
        }
      });
    return () => {
      gone = true;
      cancelAnimationFrame(seekFrame.current);
      seekFrame.current = 0;
      p?.destroy();
      player.current = null;
    };
  }, [build, onPlaying, playhead]);

  const seek = (time: number) => {
    pendingSeek.current = time;
    if (seekFrame.current) return;
    seekFrame.current = requestAnimationFrame(() => {
      seekFrame.current = 0;
      void player.current?.seek(pendingSeek.current);
    });
  };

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

  const canvas = useCanvas({
    player,
    plan,
    selection,
    scale,
    shown: mounted,
    playing,
    playhead,
    onSelect,
    onEdit,
    onField: (ref, field, value, b) => {
      const f = canvas.refs.frame.current?.getBoundingClientRect();
      if (!f) return;
      const box = { left: b.left - f.left, top: b.top - f.top, width: b.width, height: b.height };
      setEditing({ ref, field, value, box });
    },
  });

  const finishEdit = (commit: boolean) => {
    const ed = editing;
    setEditing(null);
    if (!ed || !commit) return;
    const before = String(lookup(plan, ed.ref)?.[ed.field] ?? "");
    if (ed.value !== before)
      onEdit({ op: "set", ref: ed.ref, field: ed.field, value: ed.value === "" ? null : ed.value });
  };

  const toggle = () => {
    const p = player.current;
    wantsPlayback.current = !wantsPlayback.current;
    if (p) {
      if (wantsPlayback.current) p.play();
      else p.pause();
    } else {
      onPlaying(wantsPlayback.current);
    }
  };
  transport.current = { toggle, seek, typeSoon: canvas.typeSoon };

  // Space plays and pauses (unless typing in a field). The listener stays the
  // same one: a key that also redraws the editor would otherwise take it away
  // before it is called.
  const onKey = (e: KeyboardEvent) => {
    const target = e.target as HTMLElement;
    if (e.defaultPrevented || target.closest("dialog, [role=menu], [role=listbox], [role=tablist]")) return;
    const typing = ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName);
    const k = e.key.toLowerCase();
    if (full && k === "escape") {
      e.preventDefault();
      showFull(false);
    } else if (((e.ctrlKey || e.metaKey) && e.shiftKey && k === "f") || (k === "`" && !typing)) {
      e.preventDefault();
      showFull(!full);
    } else if (e.code === "Space" && !typing) {
      e.preventDefault();
      toggle();
    }
  };
  const keyRef = useRef(onKey);
  keyRef.current = onKey;
  useEffect(() => {
    const listen = (e: KeyboardEvent) => keyRef.current(e);
    window.addEventListener("keydown", listen);
    return () => window.removeEventListener("keydown", listen);
  }, []);

  return (
    <section className="player" aria-label="Video" data-full={full || undefined}>
      {previewError && (
        <p className="preview-error" role="status">
          {previewError}
        </p>
      )}
      <div className="player-box" ref={box}>
        {/* biome-ignore lint/a11y/noStaticElementInteractions: pointer editing in the monitor; the timeline and inspector cover the keyboard */}
        <div
          className="player-frame"
          ref={canvas.refs.frame}
          style={{ width: doc.width * scale, height: doc.height * scale }}
          {...canvas.on}
        >
          <div
            ref={stage}
            style={{
              width: doc.width,
              height: doc.height,
              // zoom, not transform: the picture is painted at the size it is
              // seen, not at 1920x1080 and then shrunk.
              zoom: scale,
            }}
          />
          <div ref={canvas.refs.hover} className="pm-hover" />
          <div ref={canvas.refs.border} className="pm-sel">
            {HANDLES.map((h) => (
              <span key={h} className={`pm-h pm-h-${h}`} data-handle={h} />
            ))}
          </div>
          <div ref={canvas.refs.lineX} className="pm-snap pm-snap-x" />
          <div ref={canvas.refs.lineY} className="pm-snap pm-snap-y" />
          {editing && (
            <Textarea
              className="pm-edit"
              autoFocus
              style={{ ...editing.box, minWidth: 160, minHeight: 40 }}
              value={editing.value}
              onChange={(e) => setEditing({ ...editing, value: e.target.value })}
              onPointerDown={(e) => e.stopPropagation()}
              onBlur={() => finishEdit(true)}
              onKeyDown={(e) => {
                e.stopPropagation();
                if (e.key === "Enter" && !e.shiftKey) {
                  e.preventDefault();
                  finishEdit(true);
                }
                if (e.key === "Escape") finishEdit(false);
              }}
            />
          )}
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
      <MonitorControls
        playhead={playhead}
        duration={doc.duration}
        fps={doc.fps}
        playing={playing}
        onToggle={toggle}
        onSeek={(t) => {
          const next = Math.max(0, Math.min(doc.duration, t));
          playhead.set(next);
          seek(next);
        }}
        extra={
          <>
            {!full && children}
            <button
              type="button"
              className="mc-btn"
              aria-pressed={guides}
              onClick={() => setGuides((g) => !g)}
              title="Show where apps cover the video"
              aria-label="Safe-area guides"
            >
              <SquaresFour size={17} weight={guides ? "fill" : "regular"} />
            </button>
            <button
              type="button"
              className="mc-btn"
              aria-pressed={full}
              onClick={() => showFull(!full)}
              title={full ? "Back to the editor (Esc)" : "Full screen (Ctrl+Shift+F)"}
              aria-label={full ? "Leave full screen" : "Full screen"}
            >
              {full ? <CornersIn size={17} /> : <CornersOut size={17} />}
            </button>
          </>
        }
      />
    </section>
  );
}

// Time, play and the ends. It follows the playhead through refs, so playback
// never re-renders React.
function MonitorControls({
  playhead,
  duration,
  fps,
  playing,
  onToggle,
  onSeek,
  extra,
}: {
  playhead: Playhead;
  duration: number;
  fps: number;
  playing: boolean;
  onToggle: () => void;
  onSeek: (t: number) => void;
  extra?: React.ReactNode;
}) {
  const time = useRef<HTMLSpanElement>(null);
  useEffect(
    () =>
      playhead.subscribe((t) => {
        if (time.current) time.current.textContent = tc(t, fps);
      }),
    [playhead, fps],
  );
  return (
    <div className="mc">
      <span className="mc-total">
        <span ref={time} className="mc-time" role="timer" aria-label="Playhead time">
          {tc(playhead.time, fps)}
        </span>{" "}
        / {tc(duration, fps)}
      </span>
      <span className="mc-transport">
        <button
          type="button"
          className="mc-btn"
          title="Go to start (Home)"
          aria-label="Go to start"
          onClick={() => onSeek(0)}
        >
          <SkipBack size={16} weight="fill" />
        </button>
        <button
          type="button"
          className="mc-btn mc-play"
          title="Play / pause (Space)"
          aria-label={playing ? "Pause" : "Play"}
          onClick={onToggle}
        >
          {playing ? <Pause size={22} weight="fill" /> : <Play size={22} weight="fill" />}
        </button>
        <button
          type="button"
          className="mc-btn"
          title="Go to end (End)"
          aria-label="Go to end"
          onClick={() => onSeek(duration)}
        >
          <SkipForward size={16} weight="fill" />
        </button>
      </span>
      <span className="mc-extra">{extra}</span>
    </div>
  );
}
