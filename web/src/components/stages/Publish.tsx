import { type Act, Stage, States } from "../../stageshow";
import { useWidth } from "./useWidth";
import "./look.css";

// Publish kit: three titles to choose from; the pointer takes the second.
const TITLES = ["Rust, explained by a tired crab", "The borrow checker is your friend", "Rust in 20 seconds"];

const COPY = { at: "copy", x: 0.86, y: 0.84 };

type S = { on: number; copied: boolean };

async function script(a: Act<S>) {
  await a.wait(800);
  await a.move(COPY);
  a.put({ on: 1 });
  await a.wait(250);
  await a.click(COPY);
  a.put({ copied: true });
  await a.wait(2600);
  a.put({ copied: false });
  await a.move({ x: 60, y: 262 });
  a.put({ on: -1 });
  await a.wait(900);
}

export default function Publish() {
  const [box, width] = useWidth(540);
  return (
    <div ref={box}>
      <Stage<S>
        width={width}
        height={290}
        initial={{ on: -1, copied: false }}
        poster={{ on: 1, copied: true }}
        script={script}
        play="loop"
        theme="dark"
        cursor={{ at: { x: 60, y: 262 }, style: "large" }}
        className="mc"
      >
        {(s) => (
          <div className="pub">
            {TITLES.map((title, i) => (
              <div key={title} className="pub-row" data-on={s.on === i || undefined}>
                {title}
                <span
                  className="pub-copy"
                  data-on={(s.copied && i === 1) || undefined}
                  data-target={i === 1 ? "copy" : undefined}
                  data-cursor="pointer"
                >
                  <States
                    value={s.copied && i === 1 ? "done" : "copy"}
                    align="center"
                    states={{ copy: "Copy", done: "Copied" }}
                  />
                </span>
              </div>
            ))}
            <div className="pub-tags">
              <span>Description</span>
              <span>Chapters</span>
              <span>Tags</span>
              <span>Subtitles</span>
            </div>
          </div>
        )}
      </Stage>
    </div>
  );
}
