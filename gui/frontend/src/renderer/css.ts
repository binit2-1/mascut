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
  const fam = (role: "display" | "body" | "mono", fallback: string) =>
    `"${doc.fonts[role].family}", ${fallback}`;
  const cap = doc.captions?.style;
  return `
${r} { ${vars}
  --font-display: ${fam("display", "sans-serif")}; --font-body: ${fam("body", "sans-serif")}; --font-mono: ${fam("mono", "monospace")};
  position: relative; overflow: hidden; width: ${L.w}px; height: ${L.h}px; color: var(--fg); font-family: var(--font-body);
  background: radial-gradient(ellipse at 50% 30%, var(--surface) 0%, var(--bg) 62%); }
${r} * { margin: 0; padding: 0; box-sizing: border-box; }
${r} .beat { position: absolute; inset: 0; visibility: hidden; }
${r} .stage { position: absolute; left: ${L.side}px; right: ${L.side}px; top: ${L.stageTop}px; height: ${L.stageH}px;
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
${r} .emoji-o { font-size: ${Math.round(140 * L.scale)}px; right: ${L.side}px; top: ${L.stageTop + 20}px; }
${r} .label-o { left: ${L.side}px; top: ${L.stageTop + 20}px; font-size: ${Math.round(48 * L.scale)}px; padding: 10px 24px; border-radius: 14px; background: var(--highlight); color: var(--on-accent); transform: rotate(-3deg); }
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
