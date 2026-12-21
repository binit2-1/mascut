// A draggable divider between two panes. The size is remembered per key.
import { useCallback, useState } from "react";

export function useSize(key: string, initial: number, min: number, max: number) {
  const [size, setSize] = useState(() => {
    const v = Number(localStorage.getItem(`mascut.size.${key}`));
    return v >= min && v <= max ? v : initial;
  });
  const set = useCallback(
    (v: number) => {
      const c = Math.max(min, Math.min(max, v));
      setSize(c);
      localStorage.setItem(`mascut.size.${key}`, String(c));
    },
    [key, min, max],
  );
  return [size, set] as const;
}

type Props = {
  dir: "x" | "y";
  size: number;
  onSize: (v: number) => void;
  invert?: boolean; // the pane grows when dragging left/up
};

export default function Splitter({ dir, size, onSize, invert }: Props) {
  const down = (e: React.PointerEvent) => {
    const start = dir === "x" ? e.clientX : e.clientY;
    const s0 = size;
    const el = e.currentTarget as HTMLElement;
    el.setPointerCapture(e.pointerId);
    const move = (m: PointerEvent) => {
      const d = (dir === "x" ? m.clientX : m.clientY) - start;
      onSize(s0 + (invert ? -d : d));
    };
    const up = () => {
      el.removeEventListener("pointermove", move);
      el.removeEventListener("pointerup", up);
    };
    el.addEventListener("pointermove", move);
    el.addEventListener("pointerup", up);
  };
  return (
    // biome-ignore lint/a11y/useSemanticElements: a pointer-only resize handle
    <div
      className={`splitter splitter-${dir}`}
      role="separator"
      aria-orientation={dir === "x" ? "vertical" : "horizontal"}
      aria-valuenow={size}
      tabIndex={-1}
      onPointerDown={down}
    />
  );
}
