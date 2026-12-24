// The renderer's stylesheet, scoped to one mounted root so the app's own
// styles and the video's never mix. Every colour is a theme variable.

import type { Layout } from "./layout";
import type { Doc } from "./types";

const kebab = (k: string) => k.replace(/[A-Z]/g, (c) => `-${c.toLowerCase()}`);

export function cssFor(scope: string, doc: Doc, L: Layout): string {
  const r = `[data-mr="${scope}"]`;
  const vars = Object.entries(doc.colors)
    .map(([k, v]) => `--${kebab(k)}: ${v};`)
    .join(" ");
  const fam = (role: string, fallback: string) =>
    doc.fonts[role] ? `"${doc.fonts[role].family}", ${fallback}` : fallback;
  const px = (n: number) => `${Math.round(n * L.scale)}px`;
  const ink = (k: string) => `color-mix(in srgb, ${doc.colors[k] ?? "#111111"} 45%, #000)`;
  const cap = doc.captions?.style;
  return `
${r} { ${vars}
  --font-display: ${fam("display", "sans-serif")}; --font-body: ${fam("body", "sans-serif")}; --font-mono: ${fam("mono", "monospace")};
  --font-condensed: ${fam("condensed", "Impact, sans-serif")}; --font-comic: ${fam("comic", "Impact, sans-serif")};
  --font-comic2: ${fam("comic2", "Impact, sans-serif")}; --font-pixel: ${fam("pixel", "monospace")};
  position: relative; overflow: hidden; width: ${L.w}px; height: ${L.h}px; color: var(--fg); font-family: var(--font-body);
  --stage: repeating-linear-gradient(0deg, rgba(255,255,255,0.035) 0 2px, transparent 2px ${px(90)}),
    repeating-linear-gradient(90deg, rgba(255,255,255,0.035) 0 2px, transparent 2px ${px(90)}),
    radial-gradient(ellipse at 50% 38%, color-mix(in srgb, var(--accent2) 30%, var(--surface)) 0%, color-mix(in srgb, var(--accent2) 9%, var(--bg)) 78%);
  background: var(--stage); }
${r} * { margin: 0; padding: 0; box-sizing: border-box; }
${r} .back, ${r} .shot, ${r} .ovl { position: absolute; inset: 0; visibility: hidden; }
${r} .back, ${r} .ovl { pointer-events: none; }
${r} .cam, ${r} .lens { position: absolute; inset: 0; transform-origin: 50% 50%; }
${r} .place { position: absolute; inset: 0; transform-origin: 50% 50%; }
${r} .txt span { display: block; white-space: pre-wrap; overflow-wrap: break-word; line-height: 1.12; font-family: var(--font-display); paint-order: stroke fill; }
${r} .full { position: absolute; inset: 0; overflow: hidden; }
${r} .fg { position: absolute; inset: 0; width: 100%; height: 100%; }
${r} .near { position: absolute; inset: 0; overflow: hidden; } ${r} .near .fg { object-position: var(--at); }
${r} .fit-cover { object-fit: cover; } ${r} .fit-contain { object-fit: contain; }
${r} .bgblur { position: absolute; inset: -6%; width: 112%; height: 112%; object-fit: cover; filter: blur(40px) brightness(0.45) saturate(1.2); }
${r} .bgblur.soft { filter: none; }
/* While the playhead is dragged the preview leaves soft shadows out. */
${r}[data-moving] :is(.cut-img, .logo-img, .ovm, .media) { filter: none; }
${r} .fx { position: absolute; inset: 0; pointer-events: none; overflow: hidden; }
${r} .gband { position: absolute; left: -12%; width: 124%; visibility: hidden; mix-blend-mode: screen; }
${r} .wipebar { position: absolute; top: -20%; left: 35%; width: 30%; height: 140%; background: #000; transform: skewX(-18deg); }
${r} .flash { position: absolute; inset: 0; background: #fff; visibility: hidden; }
${r} .tcard { border: ${px(12)} solid var(--fg); padding: ${px(18)} ${px(46)}; }
${r} .tcard .title { font-family: var(--font-condensed); font-weight: 400; text-transform: uppercase; letter-spacing: 0.01em; line-height: 1; }
${r} .stage > .subtitle { font-family: var(--font-pixel); font-size: ${px(34)}; color: var(--accent); }
${r} .sweep { position: absolute; inset: 0; background: linear-gradient(100deg, transparent 35%, rgba(255,255,255,0.35) 50%, transparent 65%); mix-blend-mode: overlay; pointer-events: none; }
${r} .kinetic { font-size: ${Math.round(L.keyword * 1.3)}px; line-height: 0.98; color: var(--fg); text-transform: uppercase; text-shadow: 0 ${px(8)} 0 rgba(0,0,0,0.5); }
${r} .kword { display: inline-block; }
${r} .f-comic { font-family: var(--font-comic); letter-spacing: 0.02em; }
${r} .f-condensed { font-family: var(--font-condensed); font-weight: 400; }
${r} .f-pixel { font-family: var(--font-pixel); font-size: ${Math.round(L.keyword * 0.8)}px; line-height: 1.4; }
${r} .cutout { position: absolute; left: 0; right: 0; bottom: 0; height: 88%; display: flex; justify-content: center; }
${r} .cut-img { height: 100%; width: auto; filter: drop-shadow(0 ${px(30)} ${px(40)} rgba(0,0,0,0.6)); }
${r} .stage.cards { display: block; }
${r} .cslot { position: absolute; left: 50%; top: 50%; width: ${L.w > L.h ? "64%" : "96%"}; translate: -50% -50%; }
${r} .xcard { border-radius: ${px(22)}; padding: ${px(36)} ${px(44)}; text-align: left; box-shadow: 0 ${px(30)} ${px(70)} rgba(0,0,0,0.55); }
${r} .tweet { background: #000; border: 2px solid #2f3336; color: #e7e9ea; font-family: var(--font-body); }
${r} .thead { display: flex; align-items: center; gap: ${px(20)}; }
${r} .avatar { width: ${px(96)}; height: ${px(96)}; border-radius: 50%; object-fit: cover; flex: none; }
${r} .avatar.ph { display: grid; place-items: center; background: linear-gradient(135deg, var(--accent), var(--accent2)); font-size: ${px(44)}; font-weight: 800; color: #fff; }
${r} .who { flex: 1; min-width: 0; }
${r} .name { display: flex; align-items: center; gap: ${px(8)}; font-size: ${px(40)}; font-weight: 800; }
${r} .badge { width: ${px(36)}; height: ${px(36)}; }
${r} .handle { font-size: ${px(34)}; color: #71767b; }
${r} .xmark { font-size: ${px(50)}; color: #e7e9ea; }
${r} .ttext { margin-top: ${px(22)}; font-size: ${px(46)}; line-height: 1.35; }
${r} .stats { display: flex; justify-content: space-between; margin-top: ${px(26)}; font-size: ${px(30)}; color: #71767b; }
${r} .headline, ${r} .doc { background: #fff; color: #111; }
${r} .outlet { display: inline-block; padding: ${px(4)} ${px(12)}; border: 3px solid #111; font-family: var(--font-mono); font-weight: 700; font-size: ${px(24)}; letter-spacing: 0.08em; margin-bottom: ${px(16)}; }
${r} .htitle { font-family: Georgia, "Times New Roman", serif; font-size: ${px(62)}; line-height: 1.12; font-weight: 700; }
${r} .dek { margin-top: ${px(14)}; font-size: ${px(30)}; color: #444; }
${r} .dtitle { font-family: Georgia, serif; font-size: ${px(48)}; border-bottom: 2px solid #ccc; padding-bottom: ${px(10)}; margin-bottom: ${px(16)}; }
${r} .dtext { font-size: ${px(40)}; line-height: 1.5; }
${r} .mark { background-image: linear-gradient(rgba(255, 212, 0, 0.85), rgba(255, 212, 0, 0.85)); background-repeat: no-repeat; background-size: 0% 100%; padding: 0 0.08em; }
${r} .tweet .mark { background-image: linear-gradient(rgba(255, 212, 0, 0.42), rgba(255, 212, 0, 0.42)); }
/* Words on a light background are dark. Panels keep the theme's own colours. */
${r} .onlight { --line: #111111; --fg: #111111; --fg-muted: #444444; --accent: ${ink("accent")}; --accent2: ${ink("accent2")}; --highlight: ${ink("highlight")}; --danger: ${ink("danger")}; color: var(--fg); }
${r} .onlight .card { ${vars} color: var(--fg); }
${r} .onlight .kinetic { text-shadow: none; }
${r} .onlight .dcap, ${r} .onlight .dlabel { color: color-mix(in srgb, var(--c) 45%, #000); }
${r} .dtitlebar { position: absolute; left: 0; right: 0; top: 7%; text-align: center; font-family: var(--font-pixel); font-size: ${px(40)}; color: var(--danger); }
${r} .ditem { position: absolute; }
${r} .dbox { border: ${px(5)} solid var(--c); }
${r} .dcap { position: absolute; left: 0; right: 0; bottom: 100%; margin-bottom: ${px(12)}; text-align: center; font-family: var(--font-pixel); font-size: ${px(30)}; color: var(--c); white-space: nowrap; }
${r} .dlabel { font-family: var(--font-pixel); font-size: ${px(42)}; color: var(--c); white-space: nowrap; }
${r} .dgrid { position: absolute; inset: 10%; display: grid; grid-template-columns: repeat(6, 1fr); gap: ${px(4)}; }
${r} .dgrid i { display: block; }
${r} .darrows { position: absolute; inset: 0; width: 100%; height: 100%; overflow: visible; }
${r} .darrows path { fill: none; stroke-width: ${px(8)}; stroke-dasharray: 1; }
${r} .cnum { font-family: var(--font-condensed); font-size: ${Math.round(L.keyword * 1.5)}px; line-height: 1; color: var(--highlight); font-variant-numeric: tabular-nums; }
${r} .clabel { font-family: var(--font-pixel); font-size: ${px(40)}; color: var(--fg); }
${r} .logorow { display: flex; align-items: center; justify-content: center; flex-direction: ${L.w > L.h ? "row" : "column"}; gap: ${px(70)}; }
${r} .logo { display: grid; place-items: center; }
${r} .logo-img { max-width: ${Math.round(L.w * (L.w > L.h ? 0.32 : 0.6))}px; max-height: ${Math.round(L.h * (L.w > L.h ? 0.42 : 0.26))}px; filter: drop-shadow(0 0 ${px(40)} rgba(255,255,255,0.18)); }
${r} .vsword { font-family: var(--font-comic); font-size: ${px(120)}; color: var(--accent); }
${r} .logoname { font-family: var(--font-condensed); font-size: ${px(96)}; text-transform: uppercase; color: var(--fg); }
${r} .ov { position: absolute; visibility: hidden; pointer-events: auto; }
${r} .ovk { transform-origin: 50% 50%; }
${r} .ov-figure svg { filter: drop-shadow(${px(2)} 0 0 #fffc) drop-shadow(${px(-2)} 0 0 #fffc) drop-shadow(0 ${px(2)} 0 #fffc) drop-shadow(0 ${px(-2)} 0 #fffc); display: block; width: 100%; height: auto; overflow: visible; }
${r} svg.ov.arrow { pointer-events: none; }
${r} svg.ov.arrow path { pointer-events: stroke; }
${r} .stk span { display: inline-block; white-space: nowrap; padding: ${px(8)} ${px(26)}; font-family: var(--font-condensed); font-size: ${px(72)}; line-height: 1.1; text-transform: uppercase; }
${r} .stk-red span { background: #e6243a; color: #fff; }
${r} .stk-yellow span { background: #ffd400; color: #111; }
${r} .stk-stamp span { border: ${px(7)} solid #e6243a; color: #e6243a; background: rgba(0,0,0,0.25); }
${r} .stk-comic span { font-family: var(--font-comic); padding: 0; font-size: ${px(96)}; color: #fff; -webkit-text-stroke: ${px(14)} #000; paint-order: stroke fill; }
${r} .stk-white span { padding: 0; color: #fff; -webkit-text-stroke: ${px(12)} #000; paint-order: stroke fill; }
${r} .stk-pixel span { padding: 0; font-family: var(--font-pixel); font-size: ${px(44)}; color: #fff; -webkit-text-stroke: ${px(10)} #000; paint-order: stroke fill; }
${r} .stk-price span { font-family: var(--font-comic); background: #e6243a; color: #fff; font-size: ${px(88)}; }
${r} .stk-starburst span { font-family: var(--font-comic); color: #ffd400; background: #e6243a; padding: ${px(70)} ${px(80)}; font-size: ${px(76)}; -webkit-text-stroke: ${px(8)} #000; paint-order: stroke fill;
  clip-path: polygon(50% 0%, 61% 18%, 80% 6%, 78% 28%, 100% 30%, 84% 48%, 100% 66%, 78% 70%, 82% 94%, 61% 82%, 50% 100%, 39% 82%, 18% 94%, 22% 70%, 0% 66%, 16% 48%, 0% 30%, 22% 28%, 20% 6%, 39% 18%); }
${r} .nametag { left: ${L.safe.left + Math.round(20 * L.scale)}px; bottom: ${Math.round(L.h * (L.w > L.h ? 0.1 : 0.3))}px; }
${r} .nametag span { display: inline-block; background: #e6243a; color: #fff; font-family: var(--font-condensed); font-size: ${px(62)}; text-transform: uppercase; padding: ${px(4)} ${px(22)}; }
${r} .ov-emoji { font-size: ${px(150)}; line-height: 1; }
${r} .pointer { font-size: ${px(130)}; line-height: 1; }
${r} .ov-img .ovm { width: 100%; height: auto; display: block; filter: drop-shadow(0 ${px(20)} ${px(30)} rgba(0,0,0,0.55)); }
${r} .im-bw .ovm { filter: grayscale(1) contrast(1.15) drop-shadow(0 ${px(20)} ${px(30)} rgba(0,0,0,0.55)); }
${r}[data-moving] .im-bw .ovm { filter: grayscale(1); }
${r} .im-outline .ovm { filter: drop-shadow(${px(5)} 0 0 #fff) drop-shadow(${px(-5)} 0 0 #fff) drop-shadow(0 ${px(5)} 0 #fff) drop-shadow(0 ${px(-5)} 0 #fff) drop-shadow(0 ${px(16)} ${px(18)} rgba(0,0,0,0.5)); }
${r} .im-glow .ovm { filter: drop-shadow(0 0 ${px(34)} rgba(255, 212, 0, 0.75)); }
${r} .im-soft .ovm { filter: none; mask-image: radial-gradient(closest-side, #000 62%, transparent 100%); -webkit-mask-image: radial-gradient(closest-side, #000 62%, transparent 100%); }
${r} .arrow { inset: 0; width: 100%; height: 100%; overflow: visible; }
${r} .arrow path { stroke-dasharray: 1; }
${r} .arrow .ahd { stroke-dasharray: none; }
${r} .stage { position: absolute; left: ${L.side}px; right: ${L.side}px; top: ${L.stageTop}px; height: ${doc.captions ? L.stageH : L.h - 2 * L.stageTop}px;
  display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 36px; text-align: center; }
${r} .bar { width: 160px; height: 14px; border-radius: 7px; background: var(--accent); }
${r} .title { font-family: var(--font-display); font-size: ${L.title}px; font-weight: 800; line-height: 1.02; letter-spacing: -0.03em; color: var(--fg); }
${r} .subtitle { font-size: ${Math.floor(L.title / 3)}px; font-weight: 500; color: var(--fg-muted); }
${r} .emoji { line-height: 1; }
${r} .kw-emoji { font-size: ${Math.floor((L.emojiBig * 2) / 3)}px; }
${r} .big-emoji { font-size: ${L.emojiBig}px; }
${r} .kw { font-family: var(--font-display); font-size: ${L.keyword}px; font-weight: 900; line-height: 0.98; letter-spacing: -0.02em; color: var(--accent); text-transform: uppercase; }
${r} .label { font-family: var(--font-display); font-size: ${Math.floor((L.keyword * 2) / 3)}px; font-weight: 800; color: var(--fg); }
${r} .missing { color: var(--danger); font-size: 48px; }
${r} .card { width: 100%; background: var(--bg-elevated); border: 2px solid var(--border); border-radius: 28px; overflow: hidden; text-align: left; box-shadow: 0 40px 80px rgba(0,0,0,0.45); }
${r} .cbar { display: flex; gap: 12px; align-items: center; padding: 22px 28px; background: var(--surface); }
${r} .dot { width: 18px; height: 18px; border-radius: 50%; }
${r} .lang { margin-left: auto; font-family: var(--font-mono); font-size: 24px; color: var(--fg-muted); }
${r} pre { margin: 0; padding: 30px 0; font-family: var(--font-mono); line-height: 1.55; color: var(--fg); }
${r} .ln { display: block; padding: 0 36px; white-space: pre; border-left: 8px solid transparent; }
${r} .ln.hl { background: color-mix(in srgb, var(--accent) 18%, transparent); border-left-color: var(--accent); }
${r} .tok-k { color: var(--accent); } ${r} .tok-s { color: var(--success); }
${r} .tok-c { color: var(--fg-muted); font-style: italic; } ${r} .tok-n { color: var(--warning); }
${r} .frame { position: absolute; left: ${L.side / 2}px; right: ${L.side / 2}px; top: ${L.stageTop}px; height: ${L.stageH}px; display: flex; align-items: center; justify-content: center; }
${r} .media { max-width: 100%; max-height: 100%; object-fit: contain; border-radius: 24px; box-shadow: 0 40px 80px rgba(0,0,0,0.5); }
${r} .media.img, ${r} video.media { width: 100%; height: 100%; border-radius: 0; box-shadow: none; filter: drop-shadow(0 30px 50px rgba(0,0,0,0.5)); }
${r} .overlay { position: absolute; font-family: var(--font-display); font-weight: 800; }
${
  cap
    ? `${r} .band { position: absolute; left: ${L.side / 2}px; right: ${L.side / 2}px; top: ${L.capTop}px; height: ${L.capH}px; display: flex; align-items: center; justify-content: center; }
${r} .line { position: absolute; max-width: 100%; text-align: center; visibility: hidden; font-family: var(--font-body);
  font-size: ${Math.round(cap.fontSize * L.scale)}px; font-weight: ${cap.fontWeight}; line-height: 1.12; color: ${cap.fill};
  text-transform: ${cap.uppercase ? "uppercase" : "none"};
  ${cap.stroke > 0 ? `-webkit-text-stroke: ${cap.stroke}px ${cap.strokeColor}; paint-order: stroke fill;` : ""}
  ${cap.box ? "background: var(--surface); padding: 18px 34px; border-radius: 28px; border: 2px solid var(--border);" : ""} }
${r} .w { display: inline-block; margin: 0 0.04em; transform-origin: 50% 60%; }`
    : ""
}
`;
}
