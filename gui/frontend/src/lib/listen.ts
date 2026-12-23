// Plays one sound or song at a time, to choose from.
import { useCallback, useEffect, useRef, useState } from "react";
import { errorText } from "./api";

export function useListen(onError: (message: string) => void) {
  const audio = useRef<HTMLAudioElement | null>(null);
  const wanted = useRef("");
  const [playing, setPlaying] = useState("");
  const stop = useCallback(() => {
    wanted.current = "";
    audio.current?.pause();
    audio.current = null;
    setPlaying("");
  }, []);
  useEffect(() => stop, [stop]);

  /** Starts it, or stops it when it is the one playing. */
  const listen = async (id: string, source: () => Promise<string>) => {
    const again = wanted.current === id;
    stop();
    if (again) return;
    wanted.current = id;
    setPlaying(id);
    try {
      const src = await source();
      if (wanted.current !== id) return;
      const a = new Audio(src);
      a.onended = stop;
      audio.current = a;
      await a.play();
    } catch (e) {
      if (wanted.current !== id) return; // another one was chosen meanwhile
      stop();
      onError(`This one cannot be played: ${errorText(e)}`);
    }
  };
  return { playing, listen, stop };
}
