// A drawn character that talks. Its art comes as separate pieces ("units");
// internal/character says which piece belongs to which part and how the parts
// stand in every mood. Everything here is a function of the time, so a frame
// looks the same in the preview and in the export.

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
}

// Characters made before a mood existed use the nearest one they have.
const nearest: Record<string, string> = { open: "explaining", idea: "explaining", worried: "unsure" };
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
export function figureSVG(c: Character, moodName: string, urls: Record<string, string>): string {
  const mood = moodOf(c, moodName);
  if (mood.art) {
    const [x, y, w, h] = c.view;
    return `<svg class="figure" viewBox="${c.view.join(" ")}" overflow="visible" xmlns="http://www.w3.org/2000/svg"><g data-all=""><image href="${urls[mood.art] ?? ""}" x="${x}" y="${y}" width="${w}" height="${h}" preserveAspectRatio="xMidYMax meet"/></g></svg>`;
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
        (i === (eyesAt >= 0 ? eyesAt : mouthAt) ? eyes : ""),
    )
    .join("");
  return `<svg class="figure" viewBox="${c.view.join(" ")}" overflow="visible" xmlns="http://www.w3.org/2000/svg"><defs>${c.defs ?? ""}</defs><g data-all="">${extras(true)}${body}${extras(false)}</g></svg>`;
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

/** Puts the figure in its place for time t (seconds since the mood began). */
export function poseFigure(svg: Element, c: Character, moodName: string, t: number, mouth: Mouth, clock = t) {
  const mood = moodOf(c, moodName);
  const [vx, vy, vw, vh] = c.view;
  const foot: [number, number] = [vx + vw / 2, vy + vh];
  const talk = [0, 0.35, 1, 0.6, 0.4, 0.7, 0.35, 0.3][mouth];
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
    const key = `${mouth}`;
    if (lips.dataset.mouth !== key) {
      lips.dataset.mouth = key;
      lips.innerHTML = mouthSVG(mouth, mood.mouth ?? 0.4, box, c.ink);
    }
  }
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
