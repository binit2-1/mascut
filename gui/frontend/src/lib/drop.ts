// Files dropped on the window. Wails keeps one listener for the whole app, so
// the screen or dialog that opened last gets them.
import { useEffect, useRef } from "react";
import { OnFileDrop } from "../../wailsjs/runtime/runtime";

type Drop = (paths: string[], x: number, y: number) => void;

const stack: { current: Drop }[] = [];
let listening = false;

/** Tests and Wails both come in here. */
export function dropped(x: number, y: number, paths: string[]) {
  if (paths.length) stack.at(-1)?.current(paths, x, y);
}

export function useFileDrop(active: boolean, drop: Drop) {
  const latest = useRef(drop);
  latest.current = drop;
  useEffect(() => {
    if (!active) return;
    if (!listening) {
      listening = true;
      OnFileDrop(dropped, true);
      (window as unknown as { __drop: typeof dropped }).__drop = dropped;
    }
    stack.push(latest);
    return () => {
      stack.splice(stack.indexOf(latest), 1);
    };
  }, [active]);
}

export const isAudio = (path: string) => /\.(mp3|wav|m4a|aac|ogg|opus|flac)$/i.test(path);
export const isRecording = (path: string) => isAudio(path) || /\.(mp4|mov|m4v|webm|mkv)$/i.test(path);
export const fileName = (path: string) => path.split(/[\\/]/).at(-1) ?? path;
