// A drawn character that talks. Its art comes as separate pieces ("units");
// internal/character says which piece belongs to which part and how the parts
// stand in every mood. Everything here is a function of the time, so a frame
// looks the same in the preview and in the export.

import { type Body, type Face, type FaceWords, faceSVG, type Look, lookOf, poseFace, spotsOf } from "./face";
import { type Layer, MOOD_MARKS, marksSVG, moveMarks, type Spots } from "./marks";

// closed, slightly open, wide, round, teeth, open, puckered, teeth on the lip
export type Mouth = 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7;

export interface Pose {
  rot?: number; // degrees, clockwise
  x?: number; // in the drawing's own units
  y?: number;
  sx?: number;
  sy?: number;
  swing?: number; // degrees it waves to and fro
}

export interface Part {
  units?: number[];
  pivot?: [number, number]; // the joint it turns around
  skin?: string; // colour around it
  box?: [number, number, number, number]; // eyes and mouth: centre x, centre y, width, height
}

export interface Extra {
  part?: string; // moves with it
  under?: boolean; // behind the whole figure
  move?: string; // fall | pulse | shake | rise
  svg: string;
}

export interface Mood {
  poses?: Record<string, Pose>;
  mouth?: number; // -1 sad to 1 happy
  eyes?: string; // open | wide | half | happy | closed
  hide?: number[];
  draw?: Extra[];
  motion?: string; // still | sway | bounce | shake | sob
  art?: string; // a picture of its own instead of the drawing
  body?: string; // characters with a face: which of the bodies
  look?: Look;
  marks?: string[]; // signs of the feeling, see marks.ts; without it the mood's usual ones
}

export interface Character {
  id: string;
  name: string;
  view: [number, number, number, number];
  defs?: string;
  units: { svg: string }[];
  art?: string; // a PNG instead of units
  ink: string;
  skin: string;
  parts: Record<string, Part>;
  moods: Record<string, Mood>;
  bodies?: Record<string, Body>; // one drawing per pose, instead of units
  face?: Face;
}

// Characters made before a mood existed use the nearest one they have.
const nearest: Record<string, string> = {
  open: "explaining",
  idea: "explaining",
  worried: "unsure",
  proud: "happy",
  disappointed: "sad",
  crying: "sad",
  tired: "sad",
};
const moodOf = (c: Character, name: string): Mood =>
  c.moods[name] ?? c.moods[nearest[name]] ?? c.moods.explaining ?? {};

// What moves along with what. Everything hangs on the body.
const parents: Record<string, string> = {
  head: "body",
  armL: "body",
  armR: "body",
  eyeL: "head",
  eyeR: "head",
  browL: "head",
  browR: "head",
  mouth: "head",
};

type M = [number, number, number, number, number, number];
const mul = (a: M, b: M): M => [
  a[0] * b[0] + a[2] * b[1],
  a[1] * b[0] + a[3] * b[1],
  a[0] * b[2] + a[2] * b[3],
  a[1] * b[2] + a[3] * b[3],
  a[0] * b[4] + a[2] * b[5] + a[4],
  a[1] * b[4] + a[3] * b[5] + a[5],
];
const about = (p: Pose, [px, py]: [number, number]): M => {
  const r = ((p.rot ?? 0) * Math.PI) / 180;
  const [c, s, sx, sy] = [Math.cos(r), Math.sin(r), p.sx ?? 1, p.sy ?? 1];
  const m: M = [c * sx, s * sx, -s * sy, c * sy, px + (p.x ?? 0), py + (p.y ?? 0)];
  return mul(m, [1, 0, 0, 1, -px, -py]);
};
const css = (m: M) => `matrix(${m.map((v) => +v.toFixed(4)).join(" ")})`;
const n = (v: number) => +v.toFixed(2);

/** The mouth in one of eight shapes, bent by the mood. */
export function mouthSVG(shape: Mouth, curve: number, box: number[], ink: string): string {
  const [cx, cy, w] = box;
  const k = Math.max(-1, Math.min(1, curve));
  const line = `fill="none" stroke="${ink}" stroke-width="${n(w * 0.085)}" stroke-linecap="round" stroke-linejoin="round"`;
  const half = w / 2;
  const cornerY = cy - k * w * 0.13;
  if (shape === 0) {
    return `<path d="M${n(cx - half)} ${n(cornerY)}Q${n(cx)} ${n(cy + k * w * 0.42)} ${n(cx + half)} ${n(cornerY)}" ${line}/>`;
  }
  if (shape === 3 || shape === 6) {
    const [rx, ry] = shape === 3 ? [0.27, 0.3] : [0.15, 0.18]; // "or" and "oo"
    return `<ellipse cx="${n(cx)}" cy="${n(cy + w * 0.06)}" rx="${n(w * rx)}" ry="${n(w * ry)}" fill="#5b1622" stroke="${ink}" stroke-width="${n(w * 0.085)}"/>`;
  }
  const H = w * { 1: 0.2, 2: 0.64, 4: 0.32, 5: 0.42, 7: 0.24 }[shape];
  const hw = half * { 1: 0.78, 2: 0.96, 4: 1, 5: 0.9, 7: 0.74 }[shape];
  const top = cornerY + (k < 0 ? -H * (0.5 - k * 0.7) : -H * 0.12 + k * w * 0.1);
  const bottom = cornerY + (k < 0 ? H * (1.5 + k * 0.7) : H * 1.75 + k * w * 0.1);
  const bow = (y1: number, y2: number) =>
    `M${n(cx - hw)} ${n(cornerY)}Q${n(cx)} ${n(y1)} ${n(cx + hw)} ${n(cornerY)}Q${n(cx)} ${n(y2)} ${n(cx - hw)} ${n(cornerY)}Z`;
  const gap = bottom - top;
  const inside =
    shape === 4
      ? `<path d="${bow(top, bottom)}" fill="#fff"/><path d="M${n(cx - hw)} ${n(cornerY)}Q${n(cx)} ${n((top + bottom) / 2)} ${n(cx + hw)} ${n(cornerY)}" fill="none" stroke="${ink}" stroke-width="${n(w * 0.04)}"/>`
      : shape === 7
        ? `<path d="${bow(top, bottom)}" fill="#e4616a"/><path d="${bow(top, top + gap * 0.62)}" fill="#fff"/>`
        : `<path d="${bow(top, bottom)}" fill="#5b1622"/><path d="${bow(bottom - gap * 0.42, bottom)}" fill="#e4616a"/><path d="${bow(top, top + gap * (shape === 2 ? 0.3 : 0.36))}" fill="#fff"/>`;
  return `${inside}<path d="${bow(top, bottom)}" ${line}/>`;
}

function shutEye(box: number[], least: number, happy: boolean, ink: string): string {
  const [x, y] = box;
  const [w, h] = [Math.max(box[2], least), Math.max(box[3], least)]; // dots for eyes close wider
  const r = w * 0.46;
  const lift = Math.max(h, w) * 0.34 * (happy ? -1 : 1);
  return `<path d="M${n(x - r)} ${n(y - lift * 0.35)}Q${n(x)} ${n(y + lift * 1.5)} ${n(x + r)} ${n(y - lift * 0.35)}" fill="none" stroke="${ink}" stroke-width="${n(w * 0.15)}" stroke-linecap="round"/>`;
}

const partOf = (c: Character) => {
  const of: Record<number, string> = {};
  // The parts listed later are smaller, so an eye wins over the head it is in.
  for (const part of ["body", "armL", "armR", "head", "mouth", "browL", "browR", "eyeL", "eyeR"])
    for (const u of c.parts[part]?.units ?? []) of[u] = part;
  return of;
};

/** The figure in one mood, as markup. poseFigure moves it. */
export function figureSVG(
  c: Character,
  moodName: string,
  urls: Record<string, string>,
  uid = `${c.id}-${moodName}`,
): string {
  const mood = moodOf(c, moodName);
  if (mood.art) {
    const [x, y, w, h] = c.view;
    return `<svg class="figure" viewBox="${c.view.join(" ")}" overflow="visible" xmlns="http://www.w3.org/2000/svg"><g data-all=""><image href="${urls[mood.art] ?? ""}" x="${x}" y="${y}" width="${w}" height="${h}" preserveAspectRatio="xMidYMax meet"/></g></svg>`;
  }
  const pose = c.bodies?.[mood.body ?? ""] ?? Object.values(c.bodies ?? {})[0];
  if (c.face && pose) {
    const [x, y] = pose.at ?? [0, 0];
    const extra = (under: boolean) =>
      (mood.draw ?? [])
        .filter((e) => !!e.under === under)
        .map((e) => `<g data-x="${e.move ?? ""}">${e.svg}</g>`)
        .join("");
    return `<svg class="figure" viewBox="${c.view.join(" ")}" overflow="visible" xmlns="http://www.w3.org/2000/svg"><defs>${pose.defs ?? ""}<clipPath id="${uid}-face">${pose.clip}</clipPath></defs><g data-all=""><g transform="translate(${x} ${y})">${extra(true)}${pose.back}<g clip-path="url(#${uid}-face)"><g data-face="" transform="matrix(${pose.face.join(" ")})">${faceSVG(c.face, uid)}</g></g>${pose.front}${extra(false)}<g data-mark="top" transform="matrix(${pose.face.join(" ")})"></g></g></g></svg>`;
  }
  const of = partOf(c);
  const hide = new Set([...(mood.hide ?? []), ...(c.parts.mouth?.units ?? [])]);
  const g = (part: string, inner: string, more = "") => `<g data-p="${part}"${more}>${inner}</g>`;
  const [vx, vy, vw, vh] = c.view;
  const units = c.art
    ? [`<image href="${urls[c.art] ?? ""}" x="${vx}" y="${vy}" width="${vw}" height="${vh}"/>`]
    : c.units.map((u) => u.svg);
  const extras = (under: boolean) =>
    (mood.draw ?? [])
      .filter((e) => !!e.under === under)
      .map((e) => g(e.part ?? "body", `<g data-x="${e.move ?? ""}">${e.svg}</g>`))
      .join("");
  const eyes = (["eyeL", "eyeR"] as const)
    .map((side) => {
      const box = c.parts[side]?.box;
      if (!box) return "";
      // Without pieces of its own, an eye is painted over to close it.
      const cover = c.parts[side]?.units?.length
        ? ""
        : `<ellipse cx="${n(box[0])}" cy="${n(box[1])}" rx="${n(box[2] * 0.62)}" ry="${n(box[3] * 0.62)}" fill="${c.parts[side]?.skin ?? c.skin}"/>`;
      return g(
        "head",
        cover + shutEye(box, (c.parts.mouth?.box?.[2] ?? 0) * 0.42, mood.eyes === "happy", c.ink),
        ` data-shut=""`,
      );
    })
    .join("");
  const mouthBox = c.parts.mouth?.box;
  const cover =
    mouthBox && !c.parts.mouth?.units?.length
      ? g(
          "head",
          `<ellipse cx="${n(mouthBox[0])}" cy="${n(mouthBox[1])}" rx="${n(mouthBox[2] * 0.62)}" ry="${n(Math.max(mouthBox[3] * 0.8, mouthBox[2] * 0.3))}" fill="${c.parts.mouth?.skin ?? c.skin}"/>`,
        )
      : "";
  const mouth = mouthBox ? cover + g("head", "", ` data-mouth=""`) : "";
  // The mouth takes the place of the drawn one; what was over it stays over it.
  const drawnAt = Math.max(-1, ...(c.parts.mouth?.units ?? []));
  const lastHead = Math.max(
    -1,
    ...units.map((_, i) => (of[i] && of[i] !== "body" && !of[i].startsWith("arm") ? i : -1)),
  );
  const mouthAt = drawnAt >= 0 ? drawnAt : lastHead >= 0 ? lastHead : units.length - 1;
  const eyesAt = Math.max(-1, ...(c.parts.eyeL?.units ?? []), ...(c.parts.eyeR?.units ?? []));
  const body = units
    .map(
      (svg, i) =>
        (hide.has(i) ? "" : g(of[i] ?? "body", svg)) +
        (i === mouthAt ? mouth : "") +
        (i === (eyesAt >= 0 ? eyesAt : mouthAt)
          ? eyes +
            (["under", "eyeL", "eyeR", "over"] as const)
              .map((l) => g("head", "", ` data-mark="${l}"`))
              .join("")
          : ""),
    )
    .join("");
  return `<svg class="figure" viewBox="${c.view.join(" ")}" overflow="visible" xmlns="http://www.w3.org/2000/svg"><defs>${c.defs ?? ""}</defs><g data-all="">${extras(true)}${body}${extras(false)}${g("head", "", ` data-mark="top"`)}</g></svg>`;
}

const hash = (v: number) => {
  const s = Math.sin(v * 127.1) * 43758.5453;
  return s - Math.floor(s);
};

/** Blinks about every three seconds, never at an even beat. */
function blinking(t: number): boolean {
  const slot = Math.floor(t / 3.1);
  const at = slot * 3.1 + 0.9 + hash(slot + 3) * 1.8;
  return t >= at && t < at + 0.13;
}

/** A person blinks every two to six seconds, sometimes twice, and not at all while it stares. */
function blinks(t: number): boolean {
  const slot = Math.floor(t / 4.3);
  const at = slot * 4.3 + 0.4 + hash(slot + 11) * 3.2;
  const twice = hash(slot + 29) > 0.8 ? 0.27 : 0;
  return (t >= at && t < at + 0.1) || (twice > 0 && t >= at + twice && t < at + twice + 0.1);
}

/** What a face does for one moment, besides its mood. */
export interface Acting {
  face?: FaceWords;
  next?: { mood: string; face?: FaceWords }; // where it goes in a moment: the eyes go first
  lift?: number; // 0 to 1: a stressed word raises the brows
}

/** A change to the face for characters made of parts. Their eyes cannot look around. */
function older(c: Character, mood: Mood, face: FaceWords): Mood {
  const m = { ...mood, poses: { ...mood.poses } };
  const eye = c.parts.eyeL?.box?.[3] ?? c.view[3] * 0.04;
  const l = lookOf({}, { brows: face.brows });
  for (const [part, b, turn] of [
    ["browL", l.browL, 1],
    ["browR", l.browR, -1],
  ] as const)
    if (b) m.poses[part] = { y: -b[0] * eye, rot: b[1] * turn };
  if (face.eyes) m.eyes = { squint: "half", blank: "closed" }[face.eyes] ?? face.eyes;
  if (face.mouth) m.mouth = { smile: 0.8, smirk: 0.4, flat: 0, frown: -0.6 }[face.mouth] ?? m.mouth;
  return m;
}

/** Eyes and mouth of a character made of parts, when it has all of them. */
function partSpots(c: Character): Spots | null {
  const [l, r, m] = [c.parts.eyeL?.box, c.parts.eyeR?.box, c.parts.mouth?.box];
  if (!l || !r || !m) return null;
  const eye = ([x, y, w, h]: number[]) => {
    const wide = Math.max(w, m[2] * 0.42); // dots for eyes
    return {
      from: [x - wide / 2, y] as [number, number],
      to: [x + wide / 2, y] as [number, number],
      mid: [x, y] as [number, number],
      low: y + h / 2,
      high: y - h / 2,
    };
  };
  return { eyes: { L: eye(l), R: eye(r) }, mouth: [m[0], m[1]], ink: c.ink, whole: false };
}

/** The signs of a feeling: the mood's own, and one more for this moment. */
function mark(
  svg: Element,
  moodName: string,
  mood: Mood,
  more: string | undefined,
  s: Spots | null,
  t: number,
  talk: number,
) {
  if (!s) return;
  // A mood that has extras of its own shows its feeling with them.
  const own = mood.marks ?? (mood.draw?.length ? [] : (MOOD_MARKS[moodName] ?? []));
  const list = more === "none" ? [] : more && !own.includes(more) ? [...own, more] : own;
  const root = svg as SVGElement;
  const key = JSON.stringify([list, s]);
  if (root.dataset.marks !== key) {
    root.dataset.marks = key;
    for (const el of svg.querySelectorAll<SVGElement>("[data-mark]"))
      el.innerHTML = marksSVG(
        list,
        el.dataset.mark as Layer,
        s,
        `m${svg.querySelector("clipPath")?.id ?? moodName}`,
      );
  }
  for (const el of svg.querySelectorAll<SVGElement>("[data-lips], [data-mouth]"))
    el.style.visibility = list.includes("tongue") ? "hidden" : ""; // it has a mouth of its own
  if (list.length) moveMarks(svg, s, t, talk);
}

// How far each mouth shape is open.
const TALK = [0, 0.35, 1, 0.6, 0.4, 0.7, 0.35, 0.3];

/** Puts the figure in its place for time t (seconds since the mood began). */
export function poseFigure(
  svg: Element,
  c: Character,
  moodName: string,
  t: number,
  mouth: Mouth,
  clock = t,
  acting: Acting = {},
) {
  let mood = moodOf(c, moodName);
  const spot = svg.querySelector("[data-face]");
  if (c.face && spot) {
    const look = lookOf(mood.look ?? {}, acting.face);
    if (acting.next) look.gaze = lookOf(moodOf(c, acting.next.mood).look ?? {}, acting.next.face).gaze;
    const blink = !look.shut && (look.open ?? 1) < 1.1 && t > 0.25 && blinks(clock);
    poseFace(spot, c.face, look, mouth, blink, (acting.lift ?? 0) * 0.14);
    const [, , w, h] = c.view;
    const shake = mood.motion === "shake" ? Math.sin(t * 58) * w * 0.005 : 0;
    const hop = mood.motion === "bounce" ? Math.abs(Math.sin(t * 6.5)) * h * 0.02 : 0;
    svg.querySelector("[data-all]")?.setAttribute("transform", `translate(${n(shake)} ${n(-hop)})`);
    extrasAt(svg, t, w, h);
    mark(svg, moodName, mood, acting.face?.mark, spotsOf(c.face, look), t, TALK[mouth]);
    return;
  }
  if (acting.face) mood = older(c, mood, acting.face);
  const [vx, vy, vw, vh] = c.view;
  const foot: [number, number] = [vx + vw / 2, vy + vh];
  const talk = TALK[mouth];
  const poses: Record<string, Pose> = {};
  for (const [part, p] of Object.entries(mood.poses ?? {})) {
    poses[part] = { ...p, rot: (p.rot ?? 0) + (p.swing ? Math.sin(t * 7.5) * p.swing : 0) };
  }
  const head = { ...poses.head };
  head.rot = (head.rot ?? 0) + Math.sin(clock * 1.7) * 0.9;
  head.y = (head.y ?? 0) - talk * vh * 0.005;
  poses.head = head;
  const body = { ...poses.body };
  body.sy = (body.sy ?? 1) * (1 + Math.sin(clock * 2.1) * 0.006);
  poses.body = body;

  const made: Record<string, M> = {};
  const matrix = (part: string): M => {
    if (made[part]) return made[part];
    const pivot = c.parts[part]?.pivot ?? (part === "body" ? foot : middle(c, part));
    const own = about(poses[part] ?? {}, pivot);
    const up = parents[part];
    made[part] = up ? mul(matrix(up), own) : own;
    return made[part];
  };

  // The whole figure lands with a small bounce whenever the mood changes.
  const spring = 0.09 * Math.exp(-13 * t) * Math.cos(26 * t);
  const all: Pose = { sy: 1 - spring, sx: 1 + spring * 0.6 };
  if (mood.art) all.y = -talk * vh * 0.012; // it cannot move its mouth, so it nods along
  switch (mood.motion) {
    case "bounce":
      all.y = (all.y ?? 0) - Math.abs(Math.sin(t * 6.5)) * vh * 0.035;
      break;
    case "shake":
      all.x = Math.sin(t * 58) * vw * 0.008;
      break;
    case "sway":
      all.rot = Math.sin(t * 2.4) * 1.6;
      break;
    case "sob":
      all.y = (all.y ?? 0) + Math.abs(Math.sin(t * 9)) * vh * 0.008;
      break;
  }
  svg.querySelector("[data-all]")?.setAttribute("transform", css(about(all, foot)));

  const shut = mood.eyes === "happy" || mood.eyes === "closed";
  const blink = !shut && blinking(clock);
  const open = mood.eyes === "wide" ? 1.14 : mood.eyes === "half" ? 0.62 : 1;
  for (const el of svg.querySelectorAll<SVGElement>("[data-p]")) {
    const part = el.dataset.p ?? "body";
    let m = matrix(part);
    const box = c.parts[part]?.box;
    if ((part === "eyeL" || part === "eyeR") && box) {
      el.style.visibility = shut || blink ? "hidden" : "";
      if (open !== 1) m = mul(m, about({ sx: open > 1 ? open : 1, sy: open }, [box[0], box[1]]));
    }
    if ("shut" in el.dataset) el.style.visibility = shut || blink ? "" : "hidden";
    el.setAttribute("transform", css(m));
  }
  const lips = svg.querySelector<SVGElement>("[data-mouth]");
  const box = c.parts.mouth?.box;
  if (lips && box) {
    const key = `${mouth}${acting.face?.mouth ?? ""}`;
    if (lips.dataset.mouth !== key) {
      lips.dataset.mouth = key;
      lips.innerHTML = mouthSVG(mouth, mood.mouth ?? 0.4, box, c.ink);
    }
  }
  extrasAt(svg, t, vw, vh);
  mark(svg, moodName, mood, acting.face?.mark, partSpots(c), t, talk);
  for (const el of svg.querySelectorAll<SVGElement>('[data-mark^="eye"]'))
    el.style.visibility = shut || blink ? "hidden" : "";
}

/** Tears fall, sparks pulse. */
function extrasAt(svg: Element, t: number, vw: number, vh: number) {
  for (const el of svg.querySelectorAll<SVGElement>("[data-x]")) {
    const turn = (t * 1.1) % 1;
    switch (el.dataset.x) {
      case "fall":
        el.setAttribute("transform", `translate(0 ${n(turn * vh * 0.09)})`);
        el.style.opacity = String(n(1 - turn ** 3));
        break;
      case "rise":
        el.setAttribute("transform", `translate(0 ${n(-turn * vh * 0.07)})`);
        el.style.opacity = String(n(1 - turn ** 2));
        break;
      case "pulse":
        el.style.opacity = String(n(0.65 + 0.35 * Math.sin(t * 8)));
        break;
      case "shake":
        el.setAttribute("transform", `translate(${n(Math.sin(t * 30) * vw * 0.006)} 0)`);
        break;
    }
  }
}

function middle(c: Character, part: string): [number, number] {
  const box = c.parts[part]?.box;
  return box ? [box[0], box[1]] : [c.view[0] + c.view[2] / 2, c.view[1] + c.view[3] / 2];
}
