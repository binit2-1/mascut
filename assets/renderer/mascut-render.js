var MascutRender = (function(exports) {
	Object.defineProperty(exports, Symbol.toStringTag, { value: "Module" });
	// src/renderer/css.ts
	var kebab = (k) => k.replace(/[A-Z]/g, (c) => `-${c.toLowerCase()}`);
	function cssFor(scope, doc, L) {
		const r = `[data-mr="${scope}"]`;
		const vars = Object.entries(doc.colors).map(([k, v]) => `--${kebab(k)}: ${v};`).join(" ");
		const fam = (role, fallback) => doc.fonts[role] ? `"${doc.fonts[role].family}", ${fallback}` : fallback;
		const px = (n) => `${Math.round(n * L.scale)}px`;
		const cap = doc.captions?.style;
		return `
${r} { ${vars}
  --font-display: ${fam("display", "sans-serif")}; --font-body: ${fam("body", "sans-serif")}; --font-mono: ${fam("mono", "monospace")};
  --font-condensed: ${fam("condensed", "Impact, sans-serif")}; --font-comic: ${fam("comic", "Impact, sans-serif")};
  --font-comic2: ${fam("comic2", "Impact, sans-serif")}; --font-pixel: ${fam("pixel", "monospace")};
  position: relative; overflow: hidden; width: ${L.w}px; height: ${L.h}px; color: var(--fg); font-family: var(--font-body);
  background: radial-gradient(ellipse at 50% 30%, var(--surface) 0%, var(--bg) 62%); }
${r} * { margin: 0; padding: 0; box-sizing: border-box; }
${r} .shot, ${r} .ovl { position: absolute; inset: 0; visibility: hidden; }
${r} .ovl { pointer-events: none; }
${r} .cam { position: absolute; inset: 0; transform-origin: 50% 50%; }
${r} .full { position: absolute; inset: 0; overflow: hidden; }
${r} .fg { position: absolute; inset: 0; width: 100%; height: 100%; }
${r} .fit-cover { object-fit: cover; } ${r} .fit-contain { object-fit: contain; }
${r} .bgblur { position: absolute; inset: -6%; width: 112%; height: 112%; object-fit: cover; filter: blur(40px) brightness(0.45) saturate(1.2); }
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
${r} .f-pixel { font-family: var(--font-pixel); font-size: ${Math.round(L.keyword * .8)}px; line-height: 1.4; }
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
${r} .diagram { background: var(--bg); }
${r} .dtitlebar { position: absolute; left: 0; right: 0; top: 7%; text-align: center; font-family: var(--font-pixel); font-size: ${px(40)}; color: var(--danger); }
${r} .ditem { position: absolute; }
${r} .dbox { border: ${px(5)} solid var(--c); }
${r} .dcap { position: absolute; left: 0; right: 0; bottom: 100%; margin-bottom: ${px(12)}; text-align: center; font-family: var(--font-pixel); font-size: ${px(30)}; color: var(--c); white-space: nowrap; }
${r} .dlabel { font-family: var(--font-pixel); font-size: ${px(32)}; color: var(--c); white-space: nowrap; }
${r} .dgrid { position: absolute; inset: 10%; display: grid; grid-template-columns: repeat(6, 1fr); gap: ${px(4)}; }
${r} .dgrid i { display: block; }
${r} .darrows { position: absolute; inset: 0; width: 100%; height: 100%; overflow: visible; }
${r} .darrows path { fill: none; stroke-width: ${px(8)}; stroke-dasharray: 1; }
${r} .cnum { font-family: var(--font-condensed); font-size: ${Math.round(L.keyword * 1.5)}px; line-height: 1; color: var(--highlight); font-variant-numeric: tabular-nums; }
${r} .clabel { font-family: var(--font-pixel); font-size: ${px(40)}; color: var(--fg); }
${r} .logorow { display: flex; align-items: center; justify-content: center; flex-direction: ${L.w > L.h ? "row" : "column"}; gap: ${px(70)}; }
${r} .logo { display: grid; place-items: center; }
${r} .logo-img { max-width: ${Math.round(L.w * (L.w > L.h ? .32 : .6))}px; max-height: ${Math.round(L.h * (L.w > L.h ? .42 : .26))}px; filter: drop-shadow(0 0 ${px(40)} rgba(255,255,255,0.18)); }
${r} .vsword { font-family: var(--font-comic); font-size: ${px(120)}; color: var(--accent); }
${r} .logoname { font-family: var(--font-condensed); font-size: ${px(96)}; text-transform: uppercase; color: var(--fg); }
${r} .ov { position: absolute; visibility: hidden; pointer-events: auto; }
${r} .ovk { transform-origin: 50% 50%; }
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
${r} .nametag { left: ${L.safe.left + Math.round(20 * L.scale)}px; bottom: ${Math.round(L.h * (L.w > L.h ? .1 : .3))}px; }
${r} .nametag span { display: inline-block; background: #e6243a; color: #fff; font-family: var(--font-condensed); font-size: ${px(62)}; text-transform: uppercase; padding: ${px(4)} ${px(22)}; }
${r} .ov-emoji { font-size: ${px(150)}; line-height: 1; }
${r} .pointer { font-size: ${px(130)}; line-height: 1; }
${r} .ov-img .ovm { width: 100%; height: auto; display: block; filter: drop-shadow(0 ${px(20)} ${px(30)} rgba(0,0,0,0.55)); }
${r} .arrow { inset: 0; width: 100%; height: 100%; overflow: visible; }
${r} .arrow path { stroke-dasharray: 1; }
${r} .arrow .ahd { stroke-dasharray: none; }
${r} .stage { position: absolute; left: ${L.side}px; right: ${L.side}px; top: ${L.stageTop}px; height: ${doc.captions ? L.stageH : L.h - 2 * L.stageTop}px;
  display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 36px; text-align: center; }
${r} .bar { width: 160px; height: 14px; border-radius: 7px; background: var(--accent); }
${r} .title { font-family: var(--font-display); font-size: ${L.title}px; font-weight: 800; line-height: 1.02; letter-spacing: -0.03em; color: var(--fg); }
${r} .subtitle { font-size: ${Math.floor(L.title / 3)}px; font-weight: 500; color: var(--fg-muted); }
${r} .emoji { line-height: 1; }
${r} .kw-emoji { font-size: ${Math.floor(L.emojiBig * 2 / 3)}px; }
${r} .big-emoji { font-size: ${L.emojiBig}px; }
${r} .kw { font-family: var(--font-display); font-size: ${L.keyword}px; font-weight: 900; line-height: 0.98; letter-spacing: -0.02em; color: var(--accent); text-transform: uppercase; }
${r} .label { font-family: var(--font-display); font-size: ${Math.floor(L.keyword * 2 / 3)}px; font-weight: 800; color: var(--fg); }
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
${cap ? `${r} .band { position: absolute; left: ${L.side / 2}px; right: ${L.side / 2}px; top: ${L.capTop}px; height: ${L.capH}px; display: flex; align-items: center; justify-content: center; }
${r} .line { position: absolute; max-width: 100%; text-align: center; visibility: hidden; font-family: var(--font-body);
  font-size: ${Math.round(cap.fontSize * L.scale)}px; font-weight: ${cap.fontWeight}; line-height: 1.12; color: ${cap.fill};
  text-transform: ${cap.uppercase ? "uppercase" : "none"};
  ${cap.stroke > 0 ? `-webkit-text-stroke: ${cap.stroke}px ${cap.strokeColor}; paint-order: stroke fill;` : ""}
  ${cap.box ? "background: var(--surface); padding: 18px 34px; border-radius: 28px; border: 2px solid var(--border);" : ""} }
${r} .w { display: inline-block; margin: 0 0.04em; transform-origin: 50% 60%; }` : ""}
`;
	}
	// src/renderer/highlight.ts
	var keywords = new Set(`fn let mut const var func function return if else for while loop match
  struct enum impl trait pub use mod import from export default class new type interface package
  async await go defer chan select switch case break continue true false nil null None True False
  def self this in of try catch throw where as static void int string bool`.split(/\s+/));
	function esc(s) {
		return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&#34;");
	}
	var isWord = (c) => /[A-Za-z0-9_]/.test(c);
	function highlight(line) {
		let out = "";
		let i = 0;
		while (i < line.length) {
			const c = line[i];
			if (line.startsWith("//", i) || c === "#") return `${out}<span class="tok-c">${esc(line.slice(i))}</span>`;
			if (c === "\"" || c === "'" || c === "`") {
				let j = i + 1;
				while (j < line.length && line[j] !== c) {
					if (line[j] === "\\") j++;
					j++;
				}
				j = Math.min(j + 1, line.length);
				out += `<span class="tok-s">${esc(line.slice(i, j))}</span>`;
				i = j;
			} else if (isWord(c)) {
				let j = i;
				while (j < line.length && isWord(line[j])) j++;
				const w = line.slice(i, j);
				if (keywords.has(w)) out += `<span class="tok-k">${esc(w)}</span>`;
				else if (w[0] >= "0" && w[0] <= "9") out += `<span class="tok-n">${esc(w)}</span>`;
				else out += esc(w);
				i = j;
			} else {
				out += esc(c);
				i++;
			}
		}
		return out;
	}
	// src/renderer/layout.ts
	var designs = {
		vertical: {
			w: 1080,
			h: 1920,
			stageTop: 120,
			stageH: 1e3,
			capTop: 1180,
			capH: 300,
			title: 120,
			keyword: 132,
			emojiBig: 320,
			codeFont: 44,
			side: 72,
			safe: {
				top: 120,
				right: 140,
				bottom: 380,
				left: 40
			}
		},
		portrait: {
			w: 1080,
			h: 1350,
			stageTop: 70,
			stageH: 780,
			capTop: 900,
			capH: 260,
			title: 110,
			keyword: 120,
			emojiBig: 260,
			codeFont: 42,
			side: 72,
			safe: {
				top: 60,
				right: 60,
				bottom: 120,
				left: 60
			}
		},
		square: {
			w: 1080,
			h: 1080,
			stageTop: 40,
			stageH: 720,
			capTop: 780,
			capH: 230,
			title: 104,
			keyword: 112,
			emojiBig: 240,
			codeFont: 40,
			side: 72,
			safe: {
				top: 50,
				right: 50,
				bottom: 80,
				left: 50
			}
		},
		landscape: {
			w: 1920,
			h: 1080,
			stageTop: 0,
			stageH: 820,
			capTop: 840,
			capH: 200,
			title: 120,
			keyword: 140,
			emojiBig: 260,
			codeFont: 54,
			side: 140,
			safe: {
				top: 54,
				right: 96,
				bottom: 100,
				left: 96
			}
		}
	};
	function designFor(w, h) {
		const a = h / w;
		if (a >= 1.5) return "vertical";
		if (a >= 1.15) return "portrait";
		if (a >= .85) return "square";
		return "landscape";
	}
	function layoutFor(w, h) {
		const d = designs[designFor(w, h)];
		const s = Math.min(w / d.w, h / d.h);
		const px = (n) => Math.round(n * s);
		const ys = h / d.h;
		return {
			w,
			h,
			scale: s,
			stageTop: Math.round(d.stageTop * ys),
			stageH: Math.round(d.stageH * ys),
			capTop: Math.round(d.capTop * ys),
			capH: Math.round(d.capH * ys),
			title: px(d.title),
			keyword: px(d.keyword),
			emojiBig: px(d.emojiBig),
			codeFont: px(d.codeFont),
			side: Math.round(d.side * (w / d.w)),
			safe: {
				top: Math.round(d.safe.top * ys),
				right: Math.round(d.safe.right * (w / d.w)),
				bottom: Math.round(d.safe.bottom * ys),
				left: Math.round(d.safe.left * (w / d.w))
			}
		};
	}
	// src/renderer/scenes.ts
	function rng(seed) {
		let a = seed >>> 0;
		return () => {
			a = a + 0x6d2b79f5 >>> 0;
			let t = a;
			t = Math.imul(t ^ t >>> 15, t | 1);
			t ^= t + Math.imul(t ^ t >>> 7, t | 61);
			return ((t ^ t >>> 14) >>> 0) / 4294967296;
		};
	}
	var vertical$1 = (L) => L.h > L.w * 1.15;
	var palette = {
		red: "#e6243a",
		green: "#2ecc71",
		cyan: "#26bede",
		purple: "#7e57d6",
		orange: "#ff7e36",
		yellow: "#ffd400",
		cream: "#faf4de",
		white: "#ffffff"
	};
	function shotScene(c, v) {
		const inner = visualScene(c, v);
		const media = [
			"image",
			"footage",
			"clip",
			"screen",
			"cutout"
		].includes(v.type);
		const zoom = v.zoom ?? (media && v.type !== "clip" && v.type !== "screen" ? "push" : "none");
		const fx = transitionFx(c, v.transition ?? "cut");
		return {
			html: `<div class="cam">${inner.html}</div>${fx.html}`,
			animate(q, tl, qa) {
				inner.animate(q, tl, qa);
				const cam = q(".cam");
				if (zoom === "push") tl.fromTo(cam, { scale: 1 }, {
					scale: 1.08,
					duration: c.dur,
					ease: "none"
				}, 0);
				if (zoom === "out") tl.fromTo(cam, { scale: 1.12 }, {
					scale: 1,
					duration: c.dur,
					ease: "none"
				}, 0);
				if (zoom === "punch") tl.fromTo(cam, { scale: 1 }, {
					scale: 1.18,
					duration: .18,
					ease: "power3.out"
				}, v.zoomAt ?? 0);
				fx.animate(q, tl, qa);
			}
		};
	}
	function transitionFx(c, kind) {
		const r = rng(c.seed * 7919 + 17);
		switch (kind) {
			case "glitch": return {
				html: `<div class="fx glitch">${Array.from({ length: 8 }, () => {
					return `<div class="gband" style="top:${Math.floor(r() * 92)}%;height:${2 + Math.floor(r() * 7)}%;background:${r() < .5 ? "rgba(255,0,80,0.55)" : "rgba(0,240,255,0.55)"}" data-dx="${Math.round((r() * 2 - 1) * 12)}"></div>`;
				}).join("")}</div>`,
				animate(q, tl, qa) {
					const cam = q(".cam");
					const fr = 1 / 30;
					[
						.06,
						-.04,
						.025
					].map((k) => k * c.L.w).forEach((x, i) => {
						tl.set(cam, {
							x,
							filter: `hue-rotate(${(i + 1) * 70}deg) saturate(2.4)`
						}, i * fr);
						for (const b of qa(".gband")) {
							const dx = Number(b.dataset.dx) * (i % 2 ? -1 : 1);
							tl.set(b, {
								xPercent: dx,
								autoAlpha: 1
							}, i * fr);
						}
					});
					tl.set(cam, {
						x: 0,
						filter: "none"
					}, 3 * fr);
					tl.set(qa(".gband"), { autoAlpha: 0 }, 3 * fr);
				}
			};
			case "bulge": return {
				html: "",
				animate(q, tl) {
					tl.fromTo(q(".cam"), {
						clipPath: "circle(0% at 50% 50%)",
						scale: 1.35
					}, {
						clipPath: "circle(80% at 50% 50%)",
						scale: 1,
						duration: .3,
						ease: "back.out(1.6)"
					}, 0);
				}
			};
			case "wipe": return {
				html: `<div class="fx wipebar"></div>`,
				animate(q, tl) {
					tl.fromTo(q(".cam"), { clipPath: "polygon(0% 0%, 0% 0%, -25% 100%, -25% 100%)" }, {
						clipPath: "polygon(0% 0%, 125% 0%, 100% 100%, -25% 100%)",
						duration: .25,
						ease: "power2.inOut"
					}, 0);
					tl.fromTo(q(".wipebar"), { xPercent: -160 }, {
						xPercent: 160,
						duration: .25,
						ease: "power2.inOut"
					}, 0);
					tl.set(q(".wipebar"), { autoAlpha: 0 }, .26);
				}
			};
			case "smear": return {
				html: "",
				animate(q, tl) {
					tl.fromTo(q(".cam"), {
						xPercent: -28,
						skewX: 22,
						filter: "blur(16px)"
					}, {
						xPercent: 0,
						skewX: 0,
						filter: "blur(0px)",
						duration: .35,
						ease: "power3.out"
					}, 0);
				}
			};
			case "flash": return {
				html: `<div class="fx flash"></div>`,
				animate(q, tl) {
					tl.fromTo(q(".flash"), { autoAlpha: 1 }, {
						autoAlpha: 0,
						duration: .1,
						ease: "none"
					}, 0);
				}
			};
			default: return {
				html: "",
				animate() {}
			};
		}
	}
	function visualScene(c, v) {
		switch (v.type) {
			case "title": return titleScene(v);
			case "kinetic": return kineticScene(c, v);
			case "keyword": return keywordScene(v);
			case "emoji": return emojiScene(v);
			case "code": return codeScene(c, v);
			case "image":
			case "clip":
			case "screen":
			case "footage": return mediaScene(c, v);
			case "cutout": return cutoutScene(c, v);
			case "cards": return cardsScene(c, v);
			case "diagram": return diagramScene(c, v);
			case "counter": return counterScene(c, v);
			case "logo": return logoScene(c, v);
			default: return {
				html: `<div class="stage"><div class="label missing">unknown visual “${esc(v.type)}”</div></div>`,
				animate() {}
			};
		}
	}
	function titleScene(v) {
		return {
			html: `<div class="stage"><div class="tcard"><h1 class="title">${esc(v.text ?? "")}</h1></div>${v.subtitle ? `<p class="subtitle">${esc(v.subtitle)}</p>` : ""}<div class="sweep"></div></div>`,
			animate(q, tl) {
				tl.from(q(".tcard"), {
					scale: .6,
					opacity: 0,
					duration: .35,
					ease: "back.out(1.8)"
				}, 0);
				if (v.subtitle) tl.from(q(".subtitle"), {
					y: 30,
					opacity: 0,
					duration: .25,
					ease: "power3.out"
				}, .2);
				tl.fromTo(q(".sweep"), { xPercent: -150 }, {
					xPercent: 150,
					duration: 1.2,
					ease: "power1.inOut"
				}, .15);
			}
		};
	}
	function kineticScene(c, v) {
		const font = v.font === "pixel" ? "pixel" : v.font === "condensed" ? "condensed" : "comic";
		const words = (v.text ?? "").split(/\s+/).filter(Boolean);
		const r = rng(c.seed);
		return {
			html: `<div class="stage"><h1 class="kinetic f-${font}">${words.map((w) => `<span class="kword">${esc(w)}</span>`).join(" ")}</h1></div>`,
			animate(q, tl, qa) {
				const ws = qa(".kword");
				const step = Math.min(.12, c.dur * .5 / Math.max(ws.length, 1));
				ws.forEach((w, i) => {
					tl.from(w, {
						scale: 1.8,
						opacity: 0,
						duration: .16,
						ease: "power4.out"
					}, i * step);
				});
				const t = ws.length * step;
				[
					0,
					1,
					2
				].forEach((k) => {
					tl.set(q(".kinetic"), {
						x: (r() * 2 - 1) * 10 * c.L.scale,
						y: (r() * 2 - 1) * 6 * c.L.scale
					}, t + k / 30);
				});
				tl.set(q(".kinetic"), {
					x: 0,
					y: 0
				}, t + .1);
			}
		};
	}
	function keywordScene(v) {
		return {
			html: `<div class="stage">${v.emoji ? `<div class="emoji kw-emoji">${esc(v.emoji)}</div>` : ""}<h1 class="kw">${esc(v.text ?? "")}</h1></div>`,
			animate(q, tl) {
				tl.from(q(".kw"), {
					scale: .7,
					opacity: 0,
					duration: .25,
					ease: "back.out(2)"
				}, 0);
				if (v.emoji) tl.from(q(".emoji"), {
					y: -80,
					rotation: -20,
					opacity: 0,
					duration: .3,
					ease: "back.out(2)"
				}, .08);
			}
		};
	}
	function emojiScene(v) {
		return {
			html: `<div class="stage"><div class="emoji big-emoji">${esc(v.emoji ?? "")}</div>${v.text ? `<div class="label">${esc(v.text)}</div>` : ""}</div>`,
			animate(q, tl) {
				tl.from(q(".emoji"), {
					scale: .3,
					rotation: -25,
					opacity: 0,
					duration: .3,
					ease: "back.out(2.5)"
				}, 0);
				tl.to(q(".emoji"), {
					y: -18,
					duration: .5,
					ease: "sine.inOut",
					yoyo: true,
					repeat: 3
				}, .35);
				if (v.text) tl.from(q(".label"), {
					y: 30,
					opacity: 0,
					duration: .25,
					ease: "power3.out"
				}, .15);
			}
		};
	}
	function codeScene(c, v) {
		const L = c.L;
		const lines = (v.code ?? "").replace(/\n+$/, "").split("\n");
		const hl = new Set(v.highlight ?? []);
		const avail = L.w - 2 * L.side - 80;
		const longest = Math.max(0, ...lines.map((l) => l.length));
		const font = longest > 0 ? Math.max(22, Math.min(c.doc.captions ? L.codeFont : Math.round(L.codeFont * 1.7), Math.floor(avail / (.6 * longest)))) : L.codeFont;
		const body = lines.map((ln, i) => `<span class="ln${hl.has(i + 1) ? " hl" : ""}" data-ln="${i}">${highlight(ln)}</span>`).join("");
		return {
			html: `<div class="stage"><div class="card"><div class="cbar"><span class="dot" style="background: var(--danger)"></span><span class="dot" style="background: var(--warning)"></span><span class="dot" style="background: var(--success)"></span>${v.lang ? `<span class="lang">${esc(v.lang)}</span>` : ""}</div><pre style="font-size: ${font}px">${body}</pre></div></div>`,
			animate(q, tl) {
				tl.from(q(".card"), {
					y: 80,
					opacity: 0,
					duration: .3,
					ease: "power3.out"
				}, 0);
				if (v.reveal !== "all" && lines.length > 1) {
					const step = Math.min(c.dur * .6 / lines.length, .6);
					lines.forEach((_, i) => {
						tl.from(q(`[data-ln="${i}"]`), {
							x: -30,
							opacity: 0,
							duration: .18,
							ease: "power2.out"
						}, .2 + step * i);
					});
				}
			}
		};
	}
	function missing(id) {
		return {
			html: `<div class="stage"><div class="label missing">missing asset “${esc(id ?? "")}”</div></div>`,
			animate() {}
		};
	}
	function mediaTag(c, id, cls, from = 0) {
		const m = c.doc.media[id];
		if (!m) return "";
		const src = esc(c.url(m.url));
		if (m.kind === "video") return `<video class="${cls}" src="${src}" playsinline muted preload="auto" data-from="${from}"${m.loop ? " data-loop" : ""}></video>`;
		return `<img class="${cls}" src="${src}" alt="" />`;
	}
	function mediaScene(c, v) {
		const m = v.asset ? c.doc.media[v.asset] : void 0;
		if (!m || !v.asset) return missing(v.asset);
		const fit = v.fit ?? (v.type === "footage" && !vertical$1(c.L) ? "cover" : "contain");
		const from = v.trim?.[0] ?? 0;
		return {
			html: `<div class="full">${fit === "contain" && m.kind === "image" ? mediaTag(c, v.asset, "bgblur") : ""}${mediaTag(c, v.asset, `fg fit-${fit}`, from)}</div>`,
			animate(q, tl) {
				if (v.type === "clip") tl.from(q(".fg"), {
					scale: .92,
					duration: .15,
					ease: "power3.out"
				}, 0);
			}
		};
	}
	function cutoutScene(c, v) {
		if (!v.asset || !c.doc.media[v.asset]) return missing(v.asset);
		const bg = v.bg && c.doc.media[v.bg] ? mediaTag(c, v.bg, "fg fit-cover") : "";
		const enter = v.enter ?? "bottom";
		return {
			html: `<div class="full">${bg}<div class="cutout">${mediaTag(c, v.asset, "cut-img")}</div></div>`,
			animate(q, tl) {
				const el = q(".cutout");
				const from = {
					left: { xPercent: -120 },
					right: { xPercent: 120 },
					bottom: { yPercent: 110 },
					pop: {
						scale: .4,
						opacity: 0
					}
				};
				tl.from(el, {
					...from[enter] ?? from.bottom,
					duration: .3,
					ease: "power3.out"
				}, 0);
			}
		};
	}
	var verifiedBadge = `<svg class="badge" viewBox="0 0 24 24"><path fill="#1d9bf0" d="M22.5 12.5c0-1.6-.9-2.9-2.2-3.6.2-.5.2-1 .2-1.5 0-2.5-2-4.5-4.4-4.5-.6 0-1.1.1-1.6.3C13.9 1.8 12.6 1 11 1S8.1 1.8 7.5 3.2c-.5-.2-1-.3-1.6-.3-2.5 0-4.4 2-4.4 4.5 0 .5.1 1 .2 1.5C.4 9.6-.5 10.9-.5 12.5s.9 2.9 2.2 3.6c-.2.5-.2 1-.2 1.5 0 2.5 2 4.5 4.4 4.5.6 0 1.1-.1 1.6-.3.6 1.4 1.9 2.2 3.5 2.2s2.9-.8 3.5-2.2c.5.2 1 .3 1.6.3 2.5 0 4.4-2 4.4-4.5 0-.5-.1-1-.2-1.5 1.3-.7 2.2-2 2.2-3.6z"/><path fill="#fff" d="M9.8 16.6 6 12.8l1.4-1.4 2.4 2.4 6.3-6.3 1.4 1.4z"/></svg>`;
	function marked(text, marks) {
		let html = esc(text);
		for (const [i, m] of (marks ?? []).entries()) {
			const e = esc(m);
			const at = html.indexOf(e);
			if (at < 0) continue;
			html = `${html.slice(0, at)}<span class="mark" data-mark="${i}">${e}</span>${html.slice(at + e.length)}`;
		}
		return html;
	}
	function cardHTML(c, card, i) {
		const n = (s) => esc(s ?? "");
		switch (card.style) {
			case "tweet": return `<div class="xcard tweet" data-card="${i}"><div class="thead">${card.avatar && c.doc.media[card.avatar] ? mediaTag(c, card.avatar, "avatar") : `<div class="avatar ph">${n((card.name ?? "?").slice(0, 1))}</div>`}<div class="who"><div class="name">${n(card.name)}${verifiedBadge}</div><div class="handle">${n(card.handle)}</div></div><div class="xmark">𝕏</div></div><div class="ttext">${marked(card.text ?? "", card.mark)}</div>${card.stats ? `<div class="stats"><span>💬 1.2K</span><span>🔁 4.8K</span><span>♥ 38K</span><span>📊 2.1M</span></div>` : ""}</div>`;
			case "headline": return `<div class="xcard headline" data-card="${i}">${card.outlet ? `<div class="outlet">${n(card.outlet)}</div>` : ""}<div class="htitle">${marked(card.title ?? "", card.mark)}</div>${card.text ? `<div class="dek">${n(card.text)}</div>` : ""}</div>`;
			default: return `<div class="xcard doc" data-card="${i}">${card.title ? `<div class="dtitle">${n(card.title)}</div>` : ""}<div class="dtext">${marked(card.text ?? "", card.mark)}</div></div>`;
		}
	}
	function cardsScene(c, v) {
		const cards = v.cards ?? [];
		const r = rng(c.seed + 3);
		const n = cards.length;
		return {
			html: `<div class="stage cards">${cards.map((card, i) => {
				return `<div class="cslot" style="transform: translate(${(i - (n - 1) / 2) * 4}%, ${(i - (n - 1) / 2) * 7}%) rotate(${((i % 2 ? 1 : -1) * (1.5 + r() * 2)).toFixed(2)}deg)">${cardHTML(c, card, i)}</div>`;
			}).join("")}</div>`,
			animate(q, tl, qa) {
				cards.forEach((card, i) => {
					const at = card.at ?? i * .6;
					tl.from(q(`[data-card="${i}"]`), {
						y: 140,
						scale: .85,
						opacity: 0,
						duration: .28,
						ease: "back.out(1.6)"
					}, at);
					qa(`[data-card="${i}"] .mark`).forEach((m, k) => {
						tl.fromTo(m, { backgroundSize: "0% 100%" }, {
							backgroundSize: "100% 100%",
							duration: .4,
							ease: "power1.inOut"
						}, at + .35 + k * .45);
					});
				});
			}
		};
	}
	function diagramScene(c, v) {
		const items = v.items ?? [];
		const byId = new Map(items.map((it) => [it.id, it]));
		const W = c.L.w;
		const H = c.L.h;
		const r = rng(c.seed + 11);
		const html = items.map((it) => {
			const w = it.w ?? 18;
			const h = it.h ?? 16;
			const col = palette[it.color ?? "white"] ?? it.color ?? "#fff";
			const kind = it.kind ?? "box";
			const pos = `left:${it.x - w / 2}%;top:${it.y - h / 2}%;width:${w}%;height:${h}%;--c:${col}`;
			if (kind === "label") return `<div class="ditem dlabel" data-item="${esc(it.id)}" style="left:${it.x}%;top:${it.y}%;--c:${col}">${esc(it.text ?? "")}</div>`;
			let cells = "";
			if (kind === "grid") {
				const cols = [
					"#e6243a",
					"#2ecc71",
					"#26bede",
					"#7e57d6",
					"#ff7e36",
					"#ffd400",
					"#ff96be"
				];
				cells = `<div class="dgrid">${Array.from({ length: 24 }, () => `<i style="background:${cols[Math.floor(r() * cols.length)]}"></i>`).join("")}</div>`;
			}
			return `<div class="ditem dbox" data-item="${esc(it.id)}" style="${pos}">${it.text ? `<div class="dcap">${esc(it.text)}</div>` : ""}${cells}</div>`;
		}).join("");
		const arrows = (v.arrows ?? []).map((a, i) => {
			const f = byId.get(a.from);
			const t = byId.get(a.to);
			if (!f || !t) return "";
			const [x1, y1, x2, y2] = [
				f.x / 100 * W,
				f.y / 100 * H,
				t.x / 100 * W,
				t.y / 100 * H
			];
			const dx = x2 - x1;
			const dy = y2 - y1;
			const len = Math.hypot(dx, dy) || 1;
			const trim = (it) => Math.min((it.w ?? 18) / 200 * W / Math.max(Math.abs(dx / len), .001), (it.h ?? 16) / 200 * H / Math.max(Math.abs(dy / len), .001)) + 18 * c.L.scale;
			const a1 = trim(f);
			const a2 = trim(t);
			const sx = x1 + dx / len * a1;
			const sy = y1 + dy / len * a1;
			const ex = x2 - dx / len * a2;
			const ey = y2 - dy / len * a2;
			const col = palette[a.color ?? "white"] ?? a.color ?? "#fff";
			const head = 26 * c.L.scale;
			const ang = Math.atan2(ey - sy, ex - sx);
			const hx = (k) => ex - head * Math.cos(ang + k);
			const hy = (k) => ey - head * Math.sin(ang + k);
			return `<g data-arrow="${i}"><path pathLength="1" d="M${sx.toFixed(1)},${sy.toFixed(1)} L${ex.toFixed(1)},${ey.toFixed(1)}" stroke="${col}" /><polygon points="${ex.toFixed(1)},${ey.toFixed(1)} ${hx(.45).toFixed(1)},${hy(.45).toFixed(1)} ${hx(-.45).toFixed(1)},${hy(-.45).toFixed(1)}" fill="${col}" /></g>`;
		}).join("");
		return {
			html: `<div class="full diagram">${v.title ? `<div class="dtitlebar">${esc(v.title)}</div>` : ""}${html}<svg class="darrows" viewBox="0 0 ${W} ${H}">${arrows}</svg></div>`,
			animate(q, tl) {
				if (v.title) tl.from(q(".dtitlebar"), {
					y: -40,
					opacity: 0,
					duration: .25,
					ease: "power3.out"
				}, 0);
				for (const it of items) {
					const el = q(`[data-item="${CSS.escape(it.id)}"]`);
					if (it.kind === "label" && el) gsap.set(el, {
						xPercent: -50,
						yPercent: -50
					});
					tl.from(el, {
						scale: .85,
						opacity: 0,
						duration: .25,
						ease: "back.out(1.8)"
					}, it.at ?? 0);
					if (it.kind === "grid") {
						const cells = el?.querySelectorAll("i");
						if (cells) tl.from(cells, {
							scale: 0,
							duration: .12,
							stagger: .015,
							ease: "back.out(2)"
						}, (it.at ?? 0) + .15);
					}
				}
				(v.arrows ?? []).forEach((a, i) => {
					const g = q(`[data-arrow="${i}"]`);
					if (!g) return;
					tl.fromTo(g.querySelector("path"), { strokeDashoffset: 1 }, {
						strokeDashoffset: 0,
						duration: .3,
						ease: "power2.out"
					}, a.at ?? 0);
					tl.from(g.querySelector("polygon"), {
						opacity: 0,
						duration: .05
					}, (a.at ?? 0) + .27);
				});
			}
		};
	}
	function counterScene(c, v) {
		const from = v.from ?? 0;
		const to = v.to ?? 0;
		const dec = v.decimals ?? 0;
		const fmtN = (x) => `${v.prefix ?? ""}${x.toLocaleString("en-US", {
			minimumFractionDigits: dec,
			maximumFractionDigits: dec
		})}${v.suffix ?? ""}`;
		return {
			html: `<div class="stage"><div class="cnum">${esc(fmtN(from))}</div>${v.text ? `<div class="clabel">${esc(v.text)}</div>` : ""}</div>`,
			animate(q, tl) {
				const el = q(".cnum");
				const o = { n: from };
				tl.from(el, {
					scale: .7,
					opacity: 0,
					duration: .25,
					ease: "back.out(2)"
				}, 0);
				tl.to(o, {
					n: to,
					duration: Math.max(c.dur * .7, .3),
					ease: "power2.out",
					onUpdate: () => {
						if (el) el.textContent = fmtN(o.n);
					}
				}, .1);
				if (v.text) tl.from(q(".clabel"), {
					y: 30,
					opacity: 0,
					duration: .25,
					ease: "power3.out"
				}, .15);
			}
		};
	}
	function logoScene(c, v) {
		if (!v.asset || !c.doc.media[v.asset]) return missing(v.asset);
		const vs = v.vs && c.doc.media[v.vs] ? v.vs : "";
		return {
			html: `<div class="stage"><div class="logorow"><div class="logo">${mediaTag(c, v.asset, "logo-img")}</div>${vs ? `<div class="vsword">VS</div><div class="logo">${mediaTag(c, vs, "logo-img")}</div>` : ""}</div>${v.text ? `<div class="logoname">${esc(v.text)}</div>` : ""}</div>`,
			animate(q, tl, qa) {
				const logos = qa(".logo");
				tl.from(logos[0], {
					x: vs ? -200 : 0,
					scale: vs ? 1 : .5,
					opacity: 0,
					duration: .3,
					ease: "back.out(1.8)"
				}, 0);
				if (logos[1]) {
					tl.from(logos[1], {
						x: 200,
						opacity: 0,
						duration: .3,
						ease: "back.out(1.8)"
					}, .12);
					tl.from(q(".vsword"), {
						scale: 2.5,
						opacity: 0,
						duration: .2,
						ease: "power4.out"
					}, .3);
				}
				if (v.text) tl.from(q(".logoname"), {
					y: 40,
					opacity: 0,
					duration: .25,
					ease: "power3.out"
				}, .2);
			}
		};
	}
	// src/renderer/overlays.ts
	var vertical = (L) => L.h > L.w * 1.15;
	function spot(L, o, i) {
		if (o.x && o.y) return [o.x, o.y];
		const v = vertical(L);
		const [x, y] = {
			sticker: v ? [50, 17] : [50, 16],
			emoji: v ? [76, 20] : [86, 20],
			label: v ? [30, 17] : [18, 14],
			pointer: [62, 55],
			image: v ? [72, 64] : [80, 68]
		}[o.type] ?? [50, 50];
		return [o.x || x, o.y || y + (o.type === "sticker" ? i % 3 * 7 : 0)];
	}
	function overlaysScene(c, overlays, beatDur) {
		const r = rng(c.seed + 101);
		const parts = overlays.map((o, i) => overlayHTML(c, o, i, r));
		return {
			html: parts.map((p) => p.html).join(""),
			animate(q, tl, qa) {
				overlays.forEach((o, i) => {
					const el = q(`[data-ov="${i}"]`);
					if (!el) return;
					const at = o.at ?? 0;
					if (o.type !== "nametag" && o.type !== "arrow") gsap.set(el, {
						xPercent: -50,
						yPercent: -50
					});
					tl.set(el, { autoAlpha: 1 }, at);
					parts[i].animate(el, tl, at, qa);
					if (o.dur && at + o.dur < beatDur) tl.set(el, { autoAlpha: 0 }, at + o.dur);
				});
			}
		};
	}
	function pop(el, tl, at, rot) {
		tl.fromTo(el, {
			scale: .6,
			rotation: rot - 8
		}, {
			scale: 1,
			rotation: rot,
			duration: .22,
			ease: "back.out(2.2)",
			immediateRender: false
		}, at);
	}
	function overlayHTML(c, o, i, r) {
		const L = c.L;
		const [x, y] = spot(L, o, i);
		const pos = `left:${x}%;top:${y}%`;
		const rot = o.rot ?? (o.type === "sticker" ? (r() * 2 - 1) * 4 : 0);
		const k = o.type === "image" ? 1 : (o.scale ?? 100) / 100;
		const wrap = (cls, inner, style = "") => `<div class="ov ${cls}" data-ov="${i}" style="${pos};${style}"><div class="ovk" style="transform:scale(${k})">${inner}</div></div>`;
		switch (o.type) {
			case "sticker": return {
				html: wrap(`stk stk-${o.style ?? "red"}`, `<span>${esc(o.text ?? "")}</span>`),
				animate: (el, tl, at) => pop(el, tl, at, rot)
			};
			case "label": return {
				html: wrap("stk stk-yellow", `<span>${esc(o.text ?? "")}</span>`),
				animate: (el, tl, at) => pop(el, tl, at, -3)
			};
			case "emoji": return {
				html: wrap("ov-emoji", esc(o.text ?? "")),
				animate: (el, tl, at) => pop(el, tl, at, rot)
			};
			case "nametag": return {
				html: `<div class="ov nametag" data-ov="${i}"><span>${esc(o.text ?? "")}</span></div>`,
				animate(el, tl, at) {
					tl.fromTo(el, { xPercent: -120 }, {
						xPercent: 0,
						duration: .25,
						ease: "power3.out",
						immediateRender: false
					}, at);
				}
			};
			case "pointer": return {
				html: wrap("pointer", esc(o.text || "👉")),
				animate(el, tl, at) {
					pop(el, tl, at, rot);
					tl.to(el, {
						x: 24 * L.scale,
						duration: .25,
						ease: "sine.inOut",
						yoyo: true,
						repeat: 5
					}, at + .25);
				}
			};
			case "image": {
				if (!o.asset || !c.doc.media[o.asset]) return {
					html: "",
					animate() {}
				};
				const w = o.scale ?? 30;
				const enter = o.enter ?? "pop";
				return {
					html: wrap("ov-img", mediaTag(c, o.asset, "ovm"), `width:${w}%`),
					animate(el, tl, at) {
						if (enter === "pop") return pop(el, tl, at, rot);
						const from = {
							left: { x: -L.w },
							right: { x: L.w },
							bottom: { y: L.h }
						};
						tl.fromTo(el, from[enter] ?? from.bottom, {
							x: 0,
							y: 0,
							duration: .3,
							ease: "power3.out",
							immediateRender: false
						}, at);
					}
				};
			}
			case "arrow": {
				const W = L.w;
				const H = L.h;
				const [x1, y1, x2, y2] = [
					x / 100 * W,
					y / 100 * H,
					(o.tx ?? 50) / 100 * W,
					(o.ty ?? 50) / 100 * H
				];
				const mx = (x1 + x2) / 2 - (y2 - y1) * .25;
				const my = (y1 + y2) / 2 + (x2 - x1) * .25;
				const ang = Math.atan2(y2 - my, x2 - mx);
				const hd = 46 * L.scale;
				const hp = (k) => `${(x2 - hd * Math.cos(ang + k)).toFixed(1)},${(y2 - hd * Math.sin(ang + k)).toFixed(1)}`;
				const col = palette[o.color ?? "red"] ?? o.color ?? palette.red;
				const d = `M${x1.toFixed(1)},${y1.toFixed(1)} Q${mx.toFixed(1)},${my.toFixed(1)} ${x2.toFixed(1)},${y2.toFixed(1)}`;
				const head = `M${hp(.5)} L${x2.toFixed(1)},${y2.toFixed(1)} L${hp(-.5)}`;
				const sw = 14 * L.scale;
				return {
					html: `<svg class="ov arrow" data-ov="${i}" viewBox="0 0 ${W} ${H}"><g fill="none" stroke-linecap="round" stroke-linejoin="round"><path class="ash" pathLength="1" d="${d}" stroke="#000" stroke-width="${sw + 10 * L.scale}"/><path class="aln" pathLength="1" d="${d}" stroke="${col}" stroke-width="${sw}"/><path class="ahd" d="${head}" stroke="#000" stroke-width="${sw + 10 * L.scale}"/><path class="ahd" d="${head}" stroke="${col}" stroke-width="${sw}"/></g></svg>`,
					animate(el, tl, at) {
						tl.fromTo(el.querySelectorAll(".ash, .aln"), { strokeDashoffset: 1 }, {
							strokeDashoffset: 0,
							duration: .3,
							ease: "power2.out",
							immediateRender: false
						}, at);
						tl.fromTo(el.querySelectorAll(".ahd"), { opacity: 0 }, {
							opacity: 1,
							duration: .05,
							immediateRender: false
						}, at + .28);
					}
				};
			}
			default: return {
				html: "",
				animate() {}
			};
		}
	}
	// src/renderer/index.ts
	var mounts = 0;
	function mount(host, doc, opts) {
		const scope = `m${++mounts}`;
		const L = layoutFor(doc.width, doc.height);
		const url = (u) => /^(https?:|data:|blob:|\/)/.test(u) ? u : (opts.base ?? "") + u;
		const exporting = opts.mode === "export";
		const style = document.createElement("style");
		style.textContent = cssFor(scope, doc, L);
		const root = document.createElement("div");
		root.dataset.mr = scope;
		host.append(style, root);
		const faces = [];
		const seen = /* @__PURE__ */ new Set();
		for (const f of Object.values(doc.fonts)) {
			if (!f.url || seen.has(f.family)) continue;
			seen.add(f.family);
			const face = new FontFace(f.family, `url("${url(f.url)}")`, {
				weight: "100 900",
				display: "block"
			});
			document.fonts.add(face);
			faces.push(face);
			if (!exporting) face.load().catch(() => opts.onError?.(`Could not load ${f.family}.`));
		}
		const applyFont = (el, id, selectors) => {
			if (!id || !Object.hasOwn(doc.fonts, id)) return;
			const family = JSON.stringify(doc.fonts[id].family);
			if (selectors) for (const child of el.querySelectorAll(selectors)) child.style.fontFamily = family;
			else el.style.fontFamily = family;
		};
		const views = [];
		const shots = [];
		const overlays = [];
		const build = (cls, html, start, end, fill, t0) => {
			const el = document.createElement("div");
			el.className = cls;
			el.style.visibility = "hidden";
			el.innerHTML = html;
			root.append(el);
			const view = {
				el,
				start,
				end,
				tl: gsap.timeline({ paused: true }),
				videos: []
			};
			fill(view);
			for (const v of el.querySelectorAll("video")) {
				if (!exporting) {
					v.preload = "metadata";
					v.addEventListener("error", () => opts.onError?.("A preview clip could not play. Check the media file and codec."));
				}
				if ("loop" in v.dataset) v.loop = true;
				view.videos.push({
					el: v,
					t0,
					from: Number(v.dataset.from ?? 0),
					loop: v.loop,
					unmuted: false
				});
			}
			views.push(view);
			(cls === "shot" ? shots : overlays).push(view);
			return view;
		};
		let seed = 1;
		doc.beats.forEach((b) => {
			const shots = [{
				at: 0,
				visual: b.visual
			}, ...b.shots ?? []];
			shots.forEach((sh, i) => {
				const start = b.start + sh.at;
				const end = i + 1 < shots.length ? b.start + shots[i + 1].at : b.end;
				const scene = shotScene({
					doc,
					L,
					url,
					dur: end - start,
					seed: seed++
				}, sh.visual);
				const main = build("shot", scene.html, start, end, (v) => {
					v.el.dataset.beat = b.id;
					v.el.dataset.ref = `${b.id}:shot:${i}`;
					applyFont(v.el, sh.visual.typeface, ".title, .subtitle, .kinetic, .kw, .label, pre, .lang, .cnum, .clabel, .logoname");
					scene.animate((sel) => v.el.querySelector(sel), v.tl, (sel) => [...v.el.querySelectorAll(sel)]);
				}, start).videos.find((r) => r.el.classList.contains("fg"));
				if (main) main.unmuted = sh.visual.muted === false;
			});
			const ovs = b.overlays ?? [];
			if (ovs.length > 0) {
				const scene = overlaysScene({
					doc,
					L,
					url,
					dur: b.end - b.start,
					seed: seed++
				}, ovs, b.end - b.start);
				const view = build("ovl", scene.html, b.start, b.end, (v) => scene.animate((sel) => v.el.querySelector(sel), v.tl, (sel) => [...v.el.querySelectorAll(sel)]), b.start);
				for (const el of view.el.querySelectorAll("[data-ov]")) {
					const index = Number(el.getAttribute("data-ov"));
					el.setAttribute("data-ref", `${b.id}:overlay:${index}`);
					if (el instanceof HTMLElement) applyFont(el, ovs[index]?.typeface, "span");
				}
				for (const r of view.videos) {
					const i = Number(r.el.closest("[data-ov]")?.dataset.ov ?? 0);
					r.t0 = b.start + (ovs[i]?.at ?? 0);
				}
			}
		});
		const capLines = [];
		if (doc.captions) {
			const band = document.createElement("div");
			band.className = "band";
			for (const ln of doc.captions.lines) {
				const el = document.createElement("div");
				el.className = "line";
				applyFont(el, doc.captions.style.typeface);
				el.style.visibility = "hidden";
				el.innerHTML = ln.words.map((w) => `<span class="w">${esc(w.text)}</span>`).join(" ");
				band.append(el);
				capLines.push({
					el,
					start: ln.start,
					end: ln.end,
					words: [...el.querySelectorAll(".w")],
					times: ln.words.map((w) => [w.start, w.end])
				});
			}
			root.append(band);
		}
		let narration = null;
		if (!exporting && doc.narration) {
			narration = new Audio(url(doc.narration));
			narration.preload = "auto";
			narration.volume = doc.narrationGain ?? 1;
			narration.addEventListener("error", () => opts.onError?.("Narration could not play. Try importing the recording again."));
		}
		const music = !exporting && doc.music ? new Audio(url(doc.music)) : null;
		if (music) {
			music.loop = true;
			music.volume = doc.musicGain ?? .141254;
			music.addEventListener("error", () => opts.onError?.("The background music could not play."));
		}
		const seekMusic = (t) => {
			if (music && Number.isFinite(music.duration) && music.duration > 0) music.currentTime = t % music.duration;
		};
		music?.addEventListener("loadedmetadata", () => seekMusic(time));
		const sfx = exporting ? [] : (doc.sfx ?? []).map((c) => {
			const a = new Audio(url(c.url));
			a.preload = "auto";
			a.volume = doc.effectsGain ?? .45;
			return {
				at: c.at,
				a
			};
		});
		let time = 0;
		let playing = false;
		let raf = 0;
		let clock0 = 0;
		const last = doc.duration;
		let activeViews = [];
		let activeLine;
		let activeWord = -1;
		function at(entries, t, includeEnd = false) {
			let lo = 0;
			let hi = entries.length;
			while (lo < hi) {
				const mid = lo + hi >>> 1;
				if (entries[mid].start <= t) lo = mid + 1;
				else hi = mid;
			}
			const entry = entries[lo - 1];
			return entry && (t < entry.end || includeEnd && entry.end === last && t === last) ? entry : void 0;
		}
		function draw(t) {
			if (playing) {
				for (const c of sfx) if (c.at > time && c.at <= t) {
					c.a.currentTime = 0;
					c.a.play().catch(() => {});
				}
			}
			time = t;
			const waits = [];
			const nextViews = [at(shots, t, true), at(overlays, t, true)].filter((v) => v !== void 0);
			for (const v of activeViews) {
				if (nextViews.includes(v)) continue;
				v.el.style.visibility = "hidden";
				for (const r of v.videos) if (!r.el.paused) r.el.pause();
			}
			for (const v of nextViews) {
				if (!activeViews.includes(v)) v.el.style.visibility = "visible";
				v.tl.seek(t - v.start, false);
				for (const r of v.videos) {
					if (t < r.t0) {
						if (!r.el.paused) r.el.pause();
						continue;
					}
					let want = r.from + (t - r.t0);
					if (r.loop && r.el.duration > 0) want %= r.el.duration;
					if (exporting) waits.push(seekVideo(r.el, want));
					else if (playing) {
						r.el.muted = !r.unmuted;
						r.el.volume = .6;
						if (r.el.paused) {
							r.el.currentTime = want;
							r.el.play().catch(() => {});
						} else if (!r.el.seeking && Math.abs(r.el.currentTime - want) > .2) r.el.currentTime = want;
					} else {
						if (!r.el.paused) r.el.pause();
						if (Math.abs(r.el.currentTime - want) > .01) r.el.currentTime = want;
					}
				}
			}
			activeViews = nextViews;
			if (doc.captions) {
				const line = at(capLines, t);
				const word = line?.times.findIndex(([start, end]) => t >= start && t < end) ?? -1;
				const st = doc.captions.style;
				if (line !== activeLine || word !== activeWord) {
					const previous = activeLine?.words[activeWord];
					if (previous) {
						previous.style.color = st.fill;
						previous.style.transform = "none";
					}
					if (line !== activeLine) {
						if (activeLine) activeLine.el.style.visibility = "hidden";
						if (line) line.el.style.visibility = "visible";
					}
					const current = line?.words[word];
					if (current) {
						current.style.color = st.active;
						current.style.transform = `scale(${st.activeScale})`;
					}
					activeLine = line;
					activeWord = word;
				}
			}
			player.onTime?.(t);
			return waits;
		}
		function tick() {
			if (!playing) return;
			let t = (performance.now() - clock0) / 1e3;
			if (narration && !narration.paused && !narration.seeking && narration.readyState >= 2 && Math.abs(narration.currentTime - t) > .15) narration.currentTime = t;
			if (t >= doc.duration) {
				t = doc.duration;
				draw(t);
				pause();
				return;
			}
			draw(t);
			raf = requestAnimationFrame(tick);
		}
		function pause() {
			playing = false;
			cancelAnimationFrame(raf);
			narration?.pause();
			music?.pause();
			for (const c of sfx) c.a.pause();
			player.onPlaying?.(false);
			for (const v of views) for (const r of v.videos) r.el.pause();
			draw(time);
		}
		const player = {
			get duration() {
				return doc.duration;
			},
			get time() {
				return time;
			},
			get playing() {
				return playing;
			},
			async ready() {
				await Promise.all(faces.map((f) => f.load().catch(() => {})));
				await document.fonts.ready;
				const imgs = [...root.querySelectorAll("img")].map((im) => im.decode().catch(() => {}));
				const vids = views.flatMap((v) => v.videos.map((r) => loaded(r.el)));
				await Promise.all([...imgs, ...vids]);
			},
			async seek(t) {
				t = Math.max(0, Math.min(t, doc.duration));
				if (narration) narration.currentTime = t;
				seekMusic(t);
				clock0 = performance.now() - t * 1e3;
				for (const c of sfx) c.a.pause();
				time = t;
				const waits = draw(t);
				if (exporting) {
					await Promise.all(waits);
					await nextPaint();
				}
			},
			play() {
				if (playing) return;
				if (time >= doc.duration) time = 0;
				playing = true;
				clock0 = performance.now() - time * 1e3;
				seekMusic(time);
				music?.play().catch(() => {});
				if (narration) {
					narration.currentTime = time;
					narration.play().catch(() => {});
				}
				player.onPlaying?.(true);
				raf = requestAnimationFrame(tick);
			},
			pause,
			hit(x, y) {
				for (const el of document.elementsFromPoint(x, y)) {
					if (!root.contains(el)) continue;
					const ref = el.closest("[data-ref]");
					if (ref && root.contains(ref)) return ref.dataset.ref ?? null;
				}
				return null;
			},
			box(ref) {
				for (const el of root.querySelectorAll("[data-ref]")) {
					if (el.dataset.ref !== ref) continue;
					if (getComputedStyle(el).visibility === "hidden") continue;
					const inner = el.querySelector(":scope > .ovk") ?? el;
					if (el.tagName.toLowerCase() === "svg") {
						const paths = [...el.querySelectorAll("path")].map((p) => p.getBoundingClientRect());
						if (paths.length === 0) return null;
						const l = Math.min(...paths.map((r) => r.left));
						const t = Math.min(...paths.map((r) => r.top));
						return new DOMRect(l, t, Math.max(...paths.map((r) => r.right)) - l, Math.max(...paths.map((r) => r.bottom)) - t);
					}
					return inner.getBoundingClientRect();
				}
				return null;
			},
			element(ref) {
				return root.querySelector(`[data-ref="${ref}"]`);
			},
			destroy() {
				playing = false;
				cancelAnimationFrame(raf);
				narration?.pause();
				music?.pause();
				for (const c of sfx) c.a.pause();
				for (const v of views) {
					v.tl.kill();
					for (const r of v.videos) r.el.pause();
				}
				for (const f of faces) document.fonts.delete(f);
				root.remove();
				style.remove();
			}
		};
		draw(0);
		return player;
	}
	function loaded(v) {
		if (v.readyState >= 2 || v.error) return Promise.resolve();
		return new Promise((res) => {
			const done = () => {
				clearTimeout(timer);
				v.removeEventListener("loadeddata", done);
				v.removeEventListener("error", done);
				res();
			};
			const timer = setTimeout(done, 5e3);
			v.addEventListener("loadeddata", done, { once: true });
			v.addEventListener("error", done, { once: true });
		});
	}
	function seekVideo(v, t) {
		const target = Math.min(Math.max(t, 0), Number.isFinite(v.duration) ? Math.max(v.duration - .001, 0) : t);
		if (Math.abs(v.currentTime - target) < 5e-4 && v.readyState >= 2) return Promise.resolve();
		return new Promise((res) => {
			const timer = setTimeout(res, 3e3);
			v.addEventListener("seeked", () => {
				clearTimeout(timer);
				res();
			}, { once: true });
			v.currentTime = target;
		});
	}
	function nextPaint() {
		return new Promise((res) => requestAnimationFrame(() => requestAnimationFrame(() => res())));
	}
	exports.mount = mount;
	return exports;
})({});
