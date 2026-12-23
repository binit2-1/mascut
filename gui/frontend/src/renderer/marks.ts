// Signs of a strong feeling on a character's face, as comics and anime draw
// them: an anger vein, bags under the eyes, a gloomy forehead, tears, blushing
// cheeks, sparkling eyes, and a worn-out face with its tongue out. They are placed by the eyes and the mouth, so they
// fit every character, and everything is a function of the time.

type P = [number, number];
type Side = "L" | "R"; // of the picture

/** Where the parts of a face are, in the units marks are drawn in. */
export interface Spots {
  eyes: Record<Side, { from: P; to: P; mid: P; low: number; high: number }>; // corners, middle, lid heights
  mouth: P;
  ink: string;
  whole: boolean; // the face has a clip and layers of its own, so shade may run over its edge
}

export const MARKS = [
  "anger",
  "gloom",
  "bags",
  "tears",
  "tear",
  "blush",
  "sparkle",
  "weary",
  "tongue",
] as const;
export type Mark = (typeof MARKS)[number];
/** under: on the skin, behind the eyes. eye: in the eyes. over: in front of them. top: in front of hair and hands. */
export type Layer = "under" | "eyeL" | "eyeR" | "over" | "top";

/** The marks a mood has by itself. */
export const MOOD_MARKS: Record<string, Mark[]> = {
  angry: ["anger"],
  disappointed: ["gloom", "bags"],
  crying: ["tears"],
  proud: ["blush", "sparkle"],
  tired: ["weary", "tongue"],
};

const n = (v: number) => +v.toFixed(1);
const SIDES = ["L", "R"] as const;
const out = (s: Side) => (s === "L" ? -1 : 1); // away from the nose

// An eye with its own axes: a along it, d down from its lower lid, both in
// shares of its width. A turned head has a smaller far eye, and slants both.
function eyeOf(s: Spots, side: Side) {
  const { from, to, low } = s.eyes[side];
  const w = Math.hypot(to[0] - from[0], to[1] - from[1]) || 1;
  const u: P = [(to[0] - from[0]) / w, (to[1] - from[1]) / w];
  const cx = (from[0] + to[0]) / 2;
  const at = (a: number, d: number): P => [
    cx + a * w * u[0] - d * w * u[1],
    low + a * w * u[1] + d * w * u[0],
  ];
  return { w, at, turn: (Math.atan2(u[1], u[0]) * 180) / Math.PI };
}
// The face between the eyes, in its own axes: how it is turned, half the
// distance of the eyes, and where the mouth lies.
function faceOf(s: Spots) {
  const [l, r] = [s.eyes.L.mid, s.eyes.R.mid];
  const mid: P = [(l[0] + r[0]) / 2, (l[1] + r[1]) / 2];
  const a = Math.atan2(r[1] - l[1], r[0] - l[0]);
  const [dx, dy] = [s.mouth[0] - mid[0], s.mouth[1] - mid[1]];
  return {
    mid,
    turn: (a * 180) / Math.PI,
    half: Math.hypot(r[0] - l[0], r[1] - l[1]) / 2,
    mouth: [dx * Math.cos(a) + dy * Math.sin(a), dy * Math.cos(a) - dx * Math.sin(a)] as P,
  };
}
const xy = ([x, y]: P) => `${n(x)} ${n(y)}`;

function star(x: number, y: number, r: number): string {
  const q = r * 0.16;
  return `<path d="M${n(x)} ${n(y - r)}Q${n(x + q)} ${n(y - q)} ${n(x + r)} ${n(y)}Q${n(x + q)} ${n(y + q)} ${n(x)} ${n(y + r)}Q${n(x - q)} ${n(y + q)} ${n(x - r)} ${n(y)}Q${n(x - q)} ${n(y - q)} ${n(x)} ${n(y - r)}Z" fill="#fff"/>`;
}

/** One layer of the given marks. uid keeps its gradients apart from other figures. */
export function marksSVG(marks: string[], layer: Layer, s: Spots, uid: string): string {
  let svg = "";
  const w = (eyeOf(s, "L").w + eyeOf(s, "R").w) / 2;
  const has = (m: Mark) => marks.includes(m);
  if (layer === "under") {
    if (has("gloom")) {
      const { mid, turn } = faceOf(s);
      const g = `gradientUnits="userSpaceOnUse" x1="0" x2="0" y1="${n(-2.6 * w)}" y2="${n(0.25 * w)}"`;
      const shade = s.whole
        ? `<linearGradient id="${uid}-gloom" ${g}><stop stop-color="#3d4262" stop-opacity=".78"/><stop offset=".7" stop-color="#4a4d6b" stop-opacity=".5"/><stop offset="1" stop-color="#5d5a72" stop-opacity="0"/></linearGradient><rect x="${n(-6 * w)}" y="${n(-6 * w)}" width="${n(12 * w)}" height="${n(6.2 * w)}" fill="url(#${uid}-gloom)"/>`
        : "";
      // Short lines falling from the forehead.
      const lines = [-0.62, -0.38, -0.1, 0.16, 0.44, 0.66]
        .map((x, i) => {
          const top = (s.whole ? -1.62 : -1.42) * w;
          return `M${n(x * w * 1.6)} ${n(top)}v${n(w * [0.5, 0.78, 0.6, 0.86, 0.66, 0.46][i])}`;
        })
        .join("");
      svg += `<g transform="translate(${xy(mid)}) rotate(${n(turn)})">${shade}<path d="${lines}" fill="none" stroke="#2f3350" stroke-opacity=".6" stroke-width="${n(w * 0.035)}" stroke-linecap="round"/></g>`;
    }
    if (has("weary")) {
      // Drained skin, a wrinkled forehead, sunken cheeks and lines around the mouth.
      const { mid, turn, half, mouth } = faceOf(s);
      const [mx, my] = mouth;
      const pale = s.whole
        ? `<rect x="${n(-6 * w)}" y="${n(-6 * w)}" width="${n(12 * w)}" height="${n(14 * w)}" fill="#cfcbb8" fill-opacity=".5"/>`
        : "";
      const fold = (d: number, r: number) =>
        `M${n(-r * w)} ${n(-d * w)}Q${n(-r * 0.4 * w)} ${n(-(d + 0.12) * w)} ${n(0.05 * w)} ${n(-(d - 0.03) * w)}T${n(r * w)} ${n(-(d + 0.02) * w)}`;
      const brow = s.whole ? 1.05 : 0.95;
      let lines = fold(brow, 0.5) + fold(brow + 0.17, 0.42) + fold(brow + 0.33, 0.3);
      for (const k of [-1, 1]) {
        const from = k * half * 0.62;
        const corner = mx + k * w * 0.62;
        // From beside the nose around the mouth, and a hollow in the cheek.
        lines += `M${n(from)} ${n(my * 0.45)}C${n(from + k * 0.12 * w)} ${n(my * 0.7)} ${n(corner + k * 0.1 * w)} ${n(my * 0.8)} ${n(corner)} ${n(my + 0.3 * w)}`;
        lines += `M${n(corner + k * 0.24 * w)} ${n(my * 0.62)}q${n(k * 0.04 * w)} ${n(0.25 * w)} ${n(-k * 0.05 * w)} ${n(0.5 * w)}`;
        for (const [x, y, l] of [
          [0.1, 0.52, 0.26],
          [0.3, 0.56, 0.2],
        ])
          lines += `M${n(mx + k * x * w)} ${n(my - y * w)}v${n(l * w)}`;
      }
      svg += `<g transform="translate(${xy(mid)}) rotate(${n(turn)})">${pale}<path d="${lines}" fill="none" stroke="${s.ink}" stroke-opacity=".85" stroke-width="${n(w * 0.05)}" stroke-linecap="round"/></g>`;
    }
    for (const side of SIDES) {
      const { at, turn, w: ew } = eyeOf(s, side);
      if (has("weary")) {
        const ring = (d: number, r: number) =>
          `M${xy(at(-r, d * 0.4))}C${xy(at(-r * 0.6, d + 0.1))} ${xy(at(r * 0.6, d + 0.1))} ${xy(at(r, d * 0.4))}`;
        const a = out(side);
        svg += `<path d="${ring(0.2, 0.46)}Z" fill="#7a5a66" fill-opacity=".28"/><path d="${ring(0.2, 0.46)}${ring(0.36, 0.36)}M${xy(at(a * 0.6, -0.12))}L${xy(at(a * 0.74, -0.2))}M${xy(at(a * 0.6, 0))}L${xy(at(a * 0.76, 0))}M${xy(at(a * 0.58, 0.12))}L${xy(at(a * 0.72, 0.19))}" fill="none" stroke="${s.ink}" stroke-opacity=".85" stroke-width="${n(ew * 0.045)}" stroke-linecap="round"/>`;
      }
      if (has("bags")) {
        const k = out(side) * 0.05;
        const line = (a: number, b: number, d: number, sag: number) =>
          `M${xy(at(a + k, d))}Q${xy(at((a + b) / 2 + k, d + sag))} ${xy(at(b + k, d))}`;
        svg += `<path d="M${xy(at(-0.46, -0.12))}Q${xy(at(-0.34 + k, 0.38))} ${xy(at(k, 0.36))}Q${xy(at(0.34 + k, 0.36))} ${xy(at(0.46, -0.12))}Z" fill="#6b3f58" fill-opacity=".42"/><path d="${line(-0.34, 0.26, 0.13, 0.1)}${line(-0.16, 0.34, 0.24, 0.07)}" fill="none" stroke="${s.ink}" stroke-opacity=".75" stroke-width="${n(ew * 0.035)}" stroke-linecap="round"/>`;
      }
      if (has("blush")) {
        const [x, y] = at(out(side) * (s.whole ? 0.16 : 0.6), s.whole ? 0.36 : 0.3);
        const lines = [-0.2, 0, 0.2]
          .map((a) => `M${n((a + 0.05) * ew)} ${n(-0.1 * ew)}l${n(-0.1 * ew)} ${n(0.2 * ew)}`)
          .join("");
        svg += `<radialGradient id="${uid}-blush${side}"><stop stop-color="#ff5d6c" stop-opacity=".75"/><stop offset=".55" stop-color="#ff6b78" stop-opacity=".42"/><stop offset="1" stop-color="#ff7d88" stop-opacity="0"/></radialGradient><g transform="translate(${n(x)} ${n(y)}) rotate(${n(turn)})"><ellipse rx="${n(ew * 0.52)}" ry="${n(ew * 0.3)}" fill="url(#${uid}-blush${side})"/><path d="${lines}" fill="none" stroke="#d93a50" stroke-opacity=".85" stroke-width="${n(ew * 0.035)}" stroke-linecap="round"/></g>`;
      }
    }
  }
  if (layer === "eyeL" || layer === "eyeR") {
    if (!has("sparkle")) return "";
    const side = layer === "eyeL" ? "L" : "R";
    const e = s.eyes[side];
    const { w: ew } = eyeOf(s, side);
    const tall = Math.abs(e.low - e.high);
    const r = Math.min(ew, tall * 1.3) * 0.2;
    const [x, y] = e.mid;
    svg += `<g data-twinkle="0" data-at="${xy([x + r * 0.55, y - r * 0.6])}">${star(x + r * 0.55, y - r * 0.6, r * 1.15)}</g><g data-twinkle="1" data-at="${xy([x - r * 0.75, y + r * 0.75])}">${star(x - r * 0.75, y + r * 0.75, r * 0.7)}</g>`;
  }
  if (layer === "over" && has("tongue")) {
    const { turn } = faceOf(s);
    svg += `<g transform="translate(${xy(s.mouth)}) rotate(${n(turn)})"><path data-maw="" fill="#3a1f2b" stroke="${s.ink}" stroke-width="${n(w * 0.075)}" stroke-linejoin="round"/></g>`;
  }
  if (layer === "top" && has("tongue")) {
    const { turn } = faceOf(s);
    svg += `<g transform="translate(${xy(s.mouth)}) rotate(${n(turn)})"><path data-tongue="" fill="#e58a93" stroke="${s.ink}" stroke-width="${n(w * 0.06)}" stroke-linejoin="round" stroke-linecap="round"/><path data-groove="" fill="none" stroke="#b9596a" stroke-width="${n(w * 0.04)}" stroke-linecap="round"/></g>`;
  }
  if (layer === "over") {
    for (const side of SIDES) {
      const { at, w: ew } = eyeOf(s, side);
      if (has("tears"))
        svg += `<g data-stream="${side}"><path data-water="" fill="#a9dcfa" fill-opacity=".93" stroke="#4d93c4" stroke-width="${n(ew * 0.03)}" stroke-linejoin="round"/><path data-shine="" fill="none" stroke="#fff" stroke-opacity=".9" stroke-width="${n(ew * 0.045)}" stroke-linecap="round"/></g>`;
      if (has("tear") && side === "L") {
        const [x, y] = at(-0.2, -0.02);
        const r = ew * 0.17;
        svg += `<g data-drop="${n(ew)}"><path d="M${n(x)} ${n(y - r * 1.5)}C${n(x + r * 0.5)} ${n(y - r * 0.5)} ${n(x + r)} ${n(y)} ${n(x + r)} ${n(y + r * 0.45)}A${n(r)} ${n(r)} 0 0 1 ${n(x - r)} ${n(y + r * 0.45)}C${n(x - r)} ${n(y)} ${n(x - r * 0.5)} ${n(y - r * 0.5)} ${n(x)} ${n(y - r * 1.5)}Z" fill="#a9dcfa" stroke="#4d93c4" stroke-width="${n(ew * 0.03)}"/><path d="M${n(x - r * 0.45)} ${n(y + r * 0.5)}a${n(r * 0.5)} ${n(r * 0.5)} 0 0 0 ${n(r * 0.35)} ${n(r * 0.45)}" fill="none" stroke="#fff" stroke-width="${n(ew * 0.03)}" stroke-linecap="round"/></g>`;
      }
    }
  }
  if (layer === "top" && has("anger")) {
    const { at } = eyeOf(s, "R");
    const [x, y] = at(0.42, s.whole ? -2.35 : -2.75);
    const r = w * (s.whole ? 0.5 : 0.62);
    // Four bows, back to back.
    const bows = [0, 90, 180, 270]
      .map(
        (a) =>
          `<path d="M${n(-0.66 * r)} ${n(-r)}Q${n(0)} ${n(0.02 * r)} ${n(0.66 * r)} ${n(-r)}" transform="rotate(${a})"/>`,
      )
      .join("");
    svg += `<g data-vein="" data-at="${xy([x, y])}"><g fill="none"><g stroke="${s.ink}" stroke-width="${n(r * 0.44)}" stroke-linecap="square">${bows}</g><g stroke="#f23036" stroke-width="${n(r * 0.27)}">${bows}</g></g></g>`;
  }
  return svg;
}

/** Moves the marks: the vein throbs, tears run, stars twinkle. t counts from the
 * start of the mood; talk says how far the voice opens the mouth. */
export function moveMarks(root: Element, s: Spots, t: number, talk = 0) {
  const maw = root.querySelector("[data-maw]");
  if (maw) {
    // A mouth that hangs open; speaking only makes it hang lower.
    const w = (eyeOf(s, "L").w + eyeOf(s, "R").w) / 2;
    const k = w * (s.whole ? 1 : 0.8);
    const deep = k * (0.34 + 0.2 * talk);
    const r = k * 0.5;
    maw.setAttribute(
      "d",
      `M${n(-r)} ${n(deep * 0.45)}C${n(-r * 0.8)} ${n(-k * 0.17)} ${n(r * 0.8)} ${n(-k * 0.17)} ${n(r)} ${n(deep * 0.45)}C${n(r * 0.95)} ${n(deep * 1.15)} ${n(-r * 0.95)} ${n(deep * 1.15)} ${n(-r)} ${n(deep * 0.45)}Z`,
    );
    const y = deep * 0.3;
    const long = k * (0.92 + 0.04 * Math.sin(t * 2.2)) * Math.min(1, 0.4 + t * 2.5);
    const side = k * (0.05 * Math.sin(t * 1.7) - 0.04);
    const q = k * 0.27;
    root
      .querySelector("[data-tongue]")
      ?.setAttribute(
        "d",
        `M${n(-q)} ${n(y)}C${n(-q * 1.1)} ${n(y + long * 0.4)} ${n(side - q * 1.35)} ${n(y + long * 0.65)} ${n(side - q * 1.15)} ${n(y + long * 0.8)}C${n(side - q)} ${n(y + long * 1.08)} ${n(side + q)} ${n(y + long * 1.08)} ${n(side + q * 1.15)} ${n(y + long * 0.8)}C${n(side + q * 1.35)} ${n(y + long * 0.65)} ${n(q * 1.1)} ${n(y + long * 0.4)} ${n(q)} ${n(y)}Q0 ${n(y - k * 0.08)} ${n(-q)} ${n(y)}Z`,
      );
    root
      .querySelector("[data-groove]")
      ?.setAttribute(
        "d",
        `M0 ${n(y + long * 0.14)}Q${n(side * 0.4)} ${n(y + long * 0.4)} ${n(side)} ${n(y + long * 0.66)}`,
      );
  }
  const vein = root.querySelector<SVGElement>("[data-vein]");
  if (vein) {
    // It pops in a little too big, then throbs twice a second.
    const pop = t < 0.3 ? 1 - Math.exp(-14 * t) * Math.cos(20 * t) : 1;
    const k = Math.max(0.01, pop) * (1 + 0.1 * Math.max(0, Math.sin(t * 12.5)) ** 2);
    vein.setAttribute("transform", `translate(${vein.dataset.at}) rotate(8) scale(${k.toFixed(3)})`);
  }
  for (const g of root.querySelectorAll<SVGElement>("[data-stream]")) {
    const side = g.dataset.stream as Side;
    const { at, w } = eyeOf(s, side);
    const grown = Math.min(1, t / 0.35); // they run down first
    const long = (s.whole ? 4 : 1.35) * grown;
    const wide = 0.2;
    const sway = (d: number, k: number) => Math.sin(d * 7.5 - t * 11 + k) * 0.035;
    const edge = (sideways: number, k: number) => {
      const ps: P[] = [];
      for (let i = 0; i <= 26; i++) {
        const d = -0.03 + (long * i) / 26;
        const narrow = Math.min(1, 0.7 + d * 1.2); // it leaves the lid narrower than it ends
        ps.push(at(-out(side) * 0.02 + sideways * narrow + sway(d, k), d));
      }
      return ps;
    };
    const [a, b] = [edge(-wide, 0), edge(wide, 0.9)];
    const end = b[b.length - 1];
    const tip = at(-out(side) * 0.02, long + wide * 0.9);
    g.querySelector("[data-water]")?.setAttribute(
      "d",
      `M${a.map(xy).join("L")}Q${xy(tip)} ${xy(end)}L${b.reverse().map(xy).join("L")}Z`,
    );
    g.querySelector("[data-shine]")?.setAttribute(
      "d",
      `M${edge(-wide * 0.45, 0.3)
        .slice(2, -3)
        .map(xy)
        .join("L")}`,
    );
    g.style.opacity = w > 0 ? "" : "0";
  }
  const drop = root.querySelector<SVGElement>("[data-drop]");
  if (drop) {
    const turn = (t / 2.4) % 1; // wells up, then runs down
    const fall = Math.max(0, turn - 0.35) / 0.65;
    drop.setAttribute("transform", `translate(0 ${n(Number(drop.dataset.drop) * fall * fall * 1.5)})`);
    drop.style.opacity = String(n(turn < 0.12 ? turn / 0.12 : fall > 0.8 ? (1 - fall) / 0.2 : 1));
  }
  for (const el of root.querySelectorAll<SVGElement>("[data-twinkle]")) {
    const i = Number(el.dataset.twinkle);
    const [x, y] = (el.dataset.at ?? "0 0").split(" ").map(Number);
    const k = 0.86 + 0.2 * Math.sin(t * 7 + i * 2.4);
    el.setAttribute(
      "transform",
      `translate(${x} ${y}) rotate(${n(Math.sin(t * 3 + i) * 10)}) scale(${k.toFixed(3)}) translate(${-x} ${-y})`,
    );
  }
}
