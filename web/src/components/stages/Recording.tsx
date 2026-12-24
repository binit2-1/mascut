import { type Act, Camera, Count, type Rect, Stage, Window } from "../../stageshow";
import { useWidth } from "./useWidth";
import "./look.css";

// Recording: Mascut films a website, clicks a button in it, and the camera
// goes to the click by itself.
type S = { focus: Rect | null; sold: number };

const BUY = { at: "buy", x: 0.86, y: 0.8 };
let sold = 0; // goes on from loop to loop: a counter never runs backwards

async function script(a: Act<S>) {
  await a.wait(700);
  await a.move(BUY);
  const at = a.rect("row", { layout: true });
  await a.wait(150);
  a.put({ focus: at });
  await a.wait(1150);
  await a.click(BUY);
  a.put({ sold: ++sold });
  await a.wait(700);
  await a.click(BUY);
  a.put({ sold: ++sold });
  await a.wait(1600);
  a.put({ focus: null });
  await a.wait(900);
  await a.move({ x: 330, y: 232 });
  await a.wait(500);
}

export default function Recording() {
  const [box, width] = useWidth(540);
  return (
    <div ref={box}>
      <Stage<S>
        width={width}
        height={290}
        initial={{ focus: null, sold: 0 }}
        poster={{ focus: null, sold: 2 }}
        script={script}
        play="loop"
        theme="dark"
        cursor={{ at: { x: 330, y: 232 }, style: "large", ripple: true }}
        className="mc"
      >
        {(s) => (
          <>
            <Camera focus={s.focus} max={1.7} pad={56} feather={0}>
              <Window
                url="localhost:3000"
                style={{
                  position: "absolute",
                  left: 24,
                  top: 0,
                  width: Math.max(300, width - 48),
                  height: 340,
                }}
              >
                <div className="rec-page">
                  <div className="rec-title">Corner shop</div>
                  <div className="rec-lines">
                    <i style={{ width: "72%" }} />
                    <i style={{ width: "54%" }} />
                  </div>
                  <div className="rec-row" data-target="row">
                    <span className="rec-buy" data-target="buy" data-cursor="pointer">
                      Buy bread
                    </span>
                    <span className="rec-count">
                      <Count value={s.sold} /> sold
                    </span>
                  </div>
                </div>
              </Window>
            </Camera>
            <div className="rec-badge">
              <i /> REC
            </div>
          </>
        )}
      </Stage>
    </div>
  );
}
