import { type Act, Stage } from "../../stageshow";
import { useWidth } from "./useWidth";
import "./look.css";

// Captions: the words of a sentence light up one after the other, in the video
// and on their times below it. Three words at a time, as Mascut shows them.
const LINES = [
  ["Every", "word", "lands"],
  ["right", "on", "time."],
];
const WORDS = LINES.flat();
const WIDE = [84, 72, 80, 74, 52, 84]; // how long each word is said, as a width

type S = { word: number };

async function script(a: Act<S>) {
  await a.wait(500);
  for (let i = 0; i < WORDS.length; i++) {
    a.put({ word: i });
    await a.wait((WIDE[i] ?? 70) * 7);
  }
  await a.wait(1500);
}

export default function Captions() {
  const [box, width] = useWidth(360);
  return (
    <div ref={box}>
      <Stage<S>
        width={width}
        height={408}
        initial={{ word: 0 }}
        poster={{ word: 2 }}
        script={script}
        play="loop"
        theme="dark"
        className="mc"
      >
        {(s) => {
          const before = WIDE.slice(0, s.word).reduce((sum, w) => sum + w + 4, 0);
          return (
            <>
              <div className="cap-frame">
                <img src="/milo/explaining.webp" alt="" width={270} height={341} loading="lazy" />
                {LINES.map((line, l) => (
                  <div key={line[0]} className="cap-line" data-on={Math.floor(s.word / 3) === l || undefined}>
                    {line.map((w, i) => (
                      <span key={w} data-on={s.word === l * 3 + i || undefined}>
                        {w}
                      </span>
                    ))}
                  </div>
                ))}
              </div>
              <div className="cap-track" style={{ translate: `${-Math.max(0, before - 90)}px 0` }}>
                {WORDS.map((w, i) => (
                  <span
                    key={w}
                    className="cap-word"
                    style={{ width: WIDE[i] }}
                    data-on={s.word === i || undefined}
                  >
                    {w}
                  </span>
                ))}
              </div>
            </>
          );
        }}
      </Stage>
    </div>
  );
}
