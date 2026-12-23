// A face that acts: brows, lids, gaze and a full set of drawn mouths, for
// characters that have one drawing per pose. internal/character/build.go makes
// the data from a person's own files. Everything is computed on points and not
// by scaling, so a squeezed eye keeps its line width and its round iris: a
// lowered brow cuts the top of the eye off along a straight edge, as animators
// draw it.
import type { Mouth } from "./character";
import type { Spots } from "./marks";

type P = [number, number];
type Side = "L" | "R"; // of the picture, not of the person

export interface Eye {
  top: P[]; // the lid lines, from the left corner to the right one
  bottom: P[];
  iris: string; // whole, also the part the lid hides
  pupil?: string;
  mid: P; // of the pupil
}

export interface Face {
  line: number; // width of the lid lines
  eyes: Record<Side, Eye>;
  brows: Record<Side, { svg: string; mid: P }>;
  mouths: Record<string, Record<string, string>>; // smile | flat | frown, then the name of the shape
  mid: P; // of the mouth
}

/** One drawing of the body. The face is drawn between back and front. */
export interface Body {
  back: string;
  front: string;
  clip: string; // the empty face: nothing is drawn outside it
  defs?: string;
  at?: P; // moves it, so the body stays put when the pose changes
  face: [number, number, number, number, number, number];
}

/** How a face looks. Every number is a share of the height of an eye. */
export interface Look {
  browL?: P; // up (+) or down (-), and degrees its inner end goes down (+, angry) or up (-, worried)
  browR?: P;
  eyeL?: [number, number, number]; // cut off at the top, at the bottom, and degrees the top edge falls towards the nose
  eyeR?: [number, number, number];
  open?: number; // 1 as drawn, 1.2 wide
  shut?: string; // closed | happy
  gaze?: P; // -1 to 1: right, down
  pupil?: number;
  mouth?: string; // smile | flat | frown | smirk
  blank?: boolean; // white eyes, without iris
}

/** A change to the mood's look for one moment, in words. */
export interface FaceWords {
  brows?: string;
  eyes?: string;
  gaze?: string;
  mouth?: string;
  mark?: string; // see marks.ts; none takes away what the mood has
}

const atLeast = (e: Look["eyeL"], top: number, tilt = 0): Look["eyeL"] => [
  Math.max(e?.[0] ?? 0, top),
  e?.[1] ?? 0,
  tilt || (e?.[2] ?? 0),
];
const free = (e: Look["eyeL"]): Look["eyeL"] => [0, e?.[1] ?? 0, 0];

const BROWS: Record<string, (l: Look) => Look> = {
  up: (l) => ({ browL: [0.3, 0], browR: [0.34, -3], eyeL: free(l.eyeL), eyeR: free(l.eyeR) }),
  down: (l) => ({
    browL: [-0.42, 4],
    browR: [-0.4, 4],
    eyeL: atLeast(l.eyeL, 0.26),
    eyeR: atLeast(l.eyeR, 0.26),
  }),
  "left-up": (l) => ({
    browL: [0.36, -5],
    browR: [-0.44, 6],
    eyeL: free(l.eyeL),
    eyeR: atLeast(l.eyeR, 0.32, 3),
  }),
  "right-up": (l) => ({
    browL: [-0.42, 6],
    browR: [0.36, -5],
    eyeL: atLeast(l.eyeL, 0.32, 3),
    eyeR: free(l.eyeR),
  }),
  worried: (l) => ({
    browL: [0.12, -20],
    browR: [0.16, -18],
    eyeL: atLeast(l.eyeL, 0.18, -14),
    eyeR: atLeast(l.eyeR, 0.18, -14),
  }),
  angry: (l) => ({
    browL: [-0.46, 18],
    browR: [-0.44, 18],
    eyeL: atLeast(l.eyeL, 0.32, 16),
    eyeR: atLeast(l.eyeR, 0.32, 16),
  }),
};
const EYES: Record<string, (l: Look) => Look> = {
  wide: () => ({ open: 1.2, eyeL: [0, 0, 0], eyeR: [0, 0, 0], shut: "", pupil: 0.75 }),
  squint: (l) => ({
    open: 1,
    shut: "",
    eyeL: [0.34, 0.26, l.eyeL?.[2] ?? 0],
    eyeR: [0.4, 0.26, l.eyeR?.[2] ?? 0],
  }),
  half: (l) => ({
    open: 1,
    shut: "",
    eyeL: [0.44, 0, l.eyeL?.[2] ?? 0],
    eyeR: [0.4, 0, l.eyeR?.[2] ?? 0],
  }),
  closed: () => ({ shut: "closed" }),
  happy: () => ({ shut: "happy" }),
  blank: () => ({ open: 1, shut: "", blank: true, eyeL: [0.3, 0.2, 0], eyeR: [0.3, 0.2, 0] }),
};
const GAZE: Record<string, P> = {
  viewer: [0, 0],
  content: [1, 0.05], // beside it: the figure is mirrored as a whole when that is on its left
  up: [0.35, -1],
  down: [0.15, 1],
  away: [-1, 0.15],
};

export function lookOf(base: Look, words?: FaceWords): Look {
  let l = { ...base };
  if (words?.brows) l = { ...l, ...BROWS[words.brows]?.(l) };
  if (words?.eyes) l = { ...l, ...EYES[words.eyes]?.(l) };
  if (words?.gaze) l.gaze = GAZE[words.gaze] ?? l.gaze;
  if (words?.mouth) l.mouth = words.mouth;
  return l;
}

const n = (v: number) => +v.toFixed(1);
const line = (ps: P[]) => ps.map(([x, y], i) => `${i ? "L" : "M"}${n(x)} ${n(y)}`).join("");

/** The two lid lines of an eye, as they are drawn. */
export function lids(eye: Eye, side: Side, look: Look, blink = false): { top: P[]; bottom: P[] } {
  const [a0, a1] = [eye.top[0], eye.top[eye.top.length - 1]];
  const len = Math.hypot(a1[0] - a0[0], a1[1] - a0[1]) || 1;
  const u: P = [(a1[0] - a0[0]) / len, (a1[1] - a0[1]) / len];
  const mid: P = [(a0[0] + a1[0]) / 2, (a0[1] + a1[1]) / 2];
  // Along the eye, and up from the line between its corners.
  const into = ([x, y]: P): P => [
    (x - mid[0]) * u[0] + (y - mid[1]) * u[1],
    (x - mid[0]) * u[1] - (y - mid[1]) * u[0],
  ];
  const out = ([a, h]: P): P => [mid[0] + a * u[0] + h * u[1], mid[1] + a * u[1] - h * u[0]];
  const open = look.open ?? 1;
  const grow = ([a, h]: P): P => [a * (1 + (open - 1) * 0.35), h * open];
  let top = eye.top.map((p) => grow(into(p)));
  let bottom = eye.bottom.map((p) => grow(into(p)));
  const at = (ps: P[], a: number) => {
    for (let i = 1; i < ps.length; i++) {
      const [[x0, y0], [x1, y1]] = [ps[i - 1], ps[i]];
      if (a >= Math.min(x0, x1) && a <= Math.max(x0, x1) && x1 !== x0)
        return y0 + ((y1 - y0) * (a - x0)) / (x1 - x0);
    }
    return a < ps[0][0] ? ps[0][1] : ps[ps.length - 1][1];
  };
  const high = Math.max(...top.map((p) => p[1]));
  const low = Math.min(...bottom.map((p) => p[1]));
  if (blink || look.shut) {
    const happy = look.shut === "happy" && !blink;
    const one = bottom.map(([a, h]): P => [a, happy ? at(top, a) * 0.62 : h * 0.62 + at(top, a) * 0.06]);
    return { top: one.map(out), bottom: one.map(out) };
  }
  const [cutTop, cutBottom, tilt] = look[`eye${side}`] ?? [0, 0, 0];
  const fall = Math.tan((tilt * Math.PI) / 180) * (side === "L" ? -1 : 1);
  const tall = high - low;
  const edge = (a: number) => (cutTop > 0 ? high - cutTop * tall + fall * a : Infinity);
  const cheek = (a: number) =>
    cutBottom > 0 ? low + cutBottom * tall - (a / len) ** 2 * tall * 0.5 : -Infinity;
  const [t0, b0] = [top, bottom];
  top = t0.map(([a, h]) => [a, Math.max(Math.min(h, edge(a)), at(b0, a))]);
  bottom = b0.map(([a, h]) => [a, Math.min(Math.max(h, cheek(a)), at(t0, a), Math.max(edge(a), h))]);
  return { top: top.map(out), bottom: bottom.map(out) };
}

const SHAPES = ["closed", "slight", "wide", "round", "teeth", "open", "pucker", "lip"];
// What stands in for a mouth nobody has drawn.
const NEAREST: Record<string, string[]> = {
  slight: ["teeth", "open"],
  wide: ["open", "teeth"],
  round: ["open", "wide"],
  teeth: ["slight", "open"],
  open: ["wide", "slight"],
  pucker: ["round", "slight"],
  lip: ["teeth", "slight"],
};
function mouthOf(f: Face, feeling: string, shape: Mouth): string {
  const name = SHAPES[shape];
  for (const set of [feeling === "smirk" ? "smile" : feeling, "flat", "smile", "frown"])
    for (const s of [name, ...(NEAREST[name] ?? [])]) {
      const svg = f.mouths[set]?.[s];
      if (svg) return feeling === "smirk" ? smirk(f, svg) : svg;
    }
  return Object.values(Object.values(f.mouths)[0] ?? {})[0] ?? "";
}
// One corner up: the smile, smaller and turned.
const smirk = (f: Face, svg: string) =>
  `<g transform="translate(${n(f.mid[0] + 14)} ${n(f.mid[1])}) rotate(-7) scale(.8) translate(${n(-f.mid[0])} ${n(-f.mid[1])})">${svg}</g>`;

/** The empty places of a face; poseFace fills them. uid keeps its clips apart from other figures. */
export function faceSVG(f: Face, uid: string): string {
  const stroke = `fill="none" stroke="#000" stroke-width="${f.line}" stroke-linecap="round" stroke-linejoin="round"`;
  const eye = (s: Side) =>
    `<clipPath id="${uid}-eye${s}"><path data-hole="${s}"/></clipPath><path data-hole="${s}" fill="#fff"/><g clip-path="url(#${uid}-eye${s})"><g data-iris="${s}">${f.eyes[s].iris}<g data-pupil="${s}">${f.eyes[s].pupil ?? ""}</g><g data-mark="eye${s}"></g></g></g><path data-lid="${s}" ${stroke}/>`;
  const brow = (s: Side) => `<g data-brow="${s}">${f.brows[s].svg}</g>`;
  return `<g data-mark="under"></g>${eye("L")}${eye("R")}${brow("L")}${brow("R")}<g data-lips=""></g><g data-mark="over"></g>`;
}

/** Where its eyes and mouth are in this look, for the marks. */
export function spotsOf(f: Face, look: Look): Spots {
  const eye = (s: Side) => {
    const { top, bottom } = lids(f.eyes[s], s, look);
    const ys = [...top, ...bottom].map((p) => p[1]);
    const mid = bottom[Math.floor(bottom.length / 2)];
    return { from: top[0], to: top[top.length - 1], mid: f.eyes[s].mid, low: mid[1], high: Math.min(...ys) };
  };
  return { eyes: { L: eye("L"), R: eye("R") }, mouth: f.mid, ink: "#1a1a22", whole: true };
}

/** Puts a face into a look. lift raises the brows a little, on a stressed word. */
export function poseFace(el: Element, f: Face, look: Look, mouth: Mouth, blink: boolean, lift = 0) {
  const key = JSON.stringify([look, mouth, blink, +lift.toFixed(2)]);
  const root = el as SVGElement;
  if (root.dataset.now === key) return;
  root.dataset.now = key;
  const set = (sel: string, name: string, value: string) => {
    for (const e of el.querySelectorAll(sel)) e.setAttribute(name, value);
  };
  for (const s of ["L", "R"] as const) {
    const eye = f.eyes[s];
    const ys = [...eye.top, ...eye.bottom].map((p) => p[1]);
    const xs = eye.top.map((p) => p[0]);
    const [tall, wide] = [Math.max(...ys) - Math.min(...ys), Math.max(...xs) - Math.min(...xs)];
    const { top, bottom } = lids(eye, s, look, blink);
    const hole = `${line(top)}${line([...bottom].reverse()).replace("M", "L")}Z`;
    set(`[data-hole="${s}"]`, "d", hole);
    set(`[data-lid="${s}"]`, "d", line(top) + line(bottom));
    const [gx, gy] = look.gaze ?? [0, 0];
    set(`[data-iris="${s}"]`, "visibility", look.blank ? "hidden" : "visible");
    set(`[data-iris="${s}"]`, "transform", `translate(${n(gx * wide * 0.23)} ${n(gy * tall * 0.22)})`);
    const [px, py] = eye.mid;
    const k = look.pupil ?? 1;
    set(`[data-pupil="${s}"]`, "transform", `translate(${px} ${py}) scale(${k}) translate(${-px} ${-py})`);
    const [up, slant] = look[`brow${s}`] ?? [0, 0];
    const [bx, by] = f.brows[s].mid;
    set(
      `[data-brow="${s}"]`,
      "transform",
      `translate(0 ${n(-(up + lift) * tall)}) rotate(${n(s === "L" ? slant : -slant)} ${n(bx)} ${n(by)})`,
    );
  }
  const lips = el.querySelector<SVGElement>("[data-lips]");
  const feeling = look.mouth ?? "smile";
  if (lips && lips.dataset.lips !== `${feeling}${mouth}`) {
    lips.dataset.lips = `${feeling}${mouth}`;
    lips.innerHTML = mouthOf(f, feeling, mouth);
  }
}
