var MascutRender = (function(exports) {
	Object.defineProperty(exports, Symbol.toStringTag, { value: "Module" });
	// src/renderer/css.ts
	var kebab = (k) => k.replace(/[A-Z]/g, (c) => `-${c.toLowerCase()}`);
	function cssFor(scope, doc, L) {
		const r = `[data-mr="${scope}"]`;
		const vars = Object.entries(doc.colors).map(([k, v]) => `--${kebab(k)}: ${v};`).join(" ");
		const fam = (role, fallback) => `"${doc.fonts[role].family}", ${fallback}`;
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
${r} .emoji-o { font-size: ${Math.round(140 * L.scale)}px; right: ${L.side}px; top: ${L.stageTop + 20}px; }
${r} .label-o { left: ${L.side}px; top: ${L.stageTop + 20}px; font-size: ${Math.round(48 * L.scale)}px; padding: 10px 24px; border-radius: 14px; background: var(--highlight); color: var(--on-accent); transform: rotate(-3deg); }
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
	function sceneFor(doc, L, b, url) {
		const v = b.visual;
		const dur = b.end - b.start;
		let s;
		switch (v.type) {
			case "title":
				s = {
					html: `<div class="stage"><div class="bar"></div><h1 class="title">${esc(v.text ?? "")}</h1>${v.subtitle ? `<p class="subtitle">${esc(v.subtitle)}</p>` : ""}</div>`,
					animate(q, tl) {
						tl.from(q(".bar"), {
							scaleX: 0,
							duration: .25,
							ease: "power3.out"
						}, 0);
						tl.from(q(".title"), {
							y: 60,
							opacity: 0,
							duration: .3,
							ease: "power3.out"
						}, .05);
						if (v.subtitle) tl.from(q(".subtitle"), {
							y: 30,
							opacity: 0,
							duration: .25,
							ease: "power3.out"
						}, .2);
					}
				};
				break;
			case "keyword":
				s = {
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
				break;
			case "emoji":
				s = {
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
				break;
			case "code":
				s = codeScene(L, b, dur);
				break;
			case "image":
			case "clip":
			case "screen":
				s = mediaScene(doc, b, dur, url);
				break;
			default: s = {
				html: `<div class="stage"><div class="label missing">unknown visual “${esc(v.type)}”</div></div>`,
				animate() {}
			};
		}
		const overlays = b.overlays ?? [];
		if (overlays.length === 0) return s;
		return {
			html: s.html + overlays.map((o, i) => `<div class="overlay ${o.type === "label" ? "label-o" : "emoji-o"}" data-ov="${i}">${esc(o.text)}</div>`).join(""),
			animate(q, tl) {
				s.animate(q, tl);
				overlays.forEach((o, i) => {
					tl.fromTo(q(`[data-ov="${i}"]`), {
						scale: 0,
						opacity: 0
					}, {
						scale: 1,
						opacity: 1,
						duration: .2,
						ease: "back.out(3)",
						immediateRender: true
					}, o.at ?? 0);
				});
			}
		};
	}
	function codeScene(L, b, dur) {
		const v = b.visual;
		const lines = (v.code ?? "").replace(/\n+$/, "").split("\n");
		const hl = new Set(v.highlight ?? []);
		const avail = L.w - 2 * L.side - 80;
		const longest = Math.max(0, ...lines.map((l) => l.length));
		const font = longest > 0 ? Math.max(22, Math.min(L.codeFont, Math.floor(avail / (.6 * longest)))) : L.codeFont;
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
					const step = Math.min(dur * .6 / lines.length, .6);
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
	function mediaScene(doc, b, dur, url) {
		const v = b.visual;
		const m = v.asset ? doc.media[v.asset] : void 0;
		if (!m) return {
			html: `<div class="stage"><div class="label missing">missing asset “${esc(v.asset ?? "")}”</div></div>`,
			animate() {}
		};
		if (m.kind !== "video") return {
			html: `<div class="frame"><img class="media img" src="${esc(url(m.url))}" alt="" /></div>`,
			animate(q, tl) {
				tl.from(q(".media"), {
					scale: .85,
					opacity: 0,
					duration: .25,
					ease: "power3.out"
				}, 0);
				tl.to(q(".media"), {
					scale: 1.06,
					duration: Math.max(dur - .25, .1),
					ease: "none"
				}, .25);
			}
		};
		return {
			html: `<div class="frame"><video class="media" src="${esc(url(m.url))}" playsinline muted preload="auto"></video></div>`,
			animate(q, tl) {
				tl.from(q(".media"), {
					scale: .9,
					opacity: 0,
					duration: .2,
					ease: "power3.out"
				}, 0);
			}
		};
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
		}
		const beats = doc.beats.map((b) => {
			const el = document.createElement("div");
			el.className = "beat";
			el.dataset.beat = b.id;
			const scene = sceneFor(doc, L, b, url);
			el.innerHTML = scene.html;
			root.append(el);
			const tl = gsap.timeline({ paused: true });
			scene.animate((sel) => el.querySelector(sel), tl);
			const video = el.querySelector("video");
			if (video && b.visual.asset && doc.media[b.visual.asset]?.loop) video.loop = true;
			return {
				el,
				start: b.start,
				end: b.end,
				tl,
				video,
				from: b.visual.trim?.[0] ?? 0,
				unmuted: b.visual.muted === false,
				loop: !!(b.visual.asset && doc.media[b.visual.asset]?.loop)
			};
		});
		const capLines = [];
		if (doc.captions) {
			const band = document.createElement("div");
			band.className = "band";
			for (const ln of doc.captions.lines) {
				const el = document.createElement("div");
				el.className = "line";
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
		}
		let time = 0;
		let playing = false;
		let raf = 0;
		let clock0 = 0;
		const isActive = (b, t, i) => t >= b.start && (t < b.end || i === beats.length - 1 && t <= b.end);
		function draw(t) {
			time = t;
			const waits = [];
			beats.forEach((b, i) => {
				const on = isActive(b, t, i);
				b.el.style.visibility = on ? "visible" : "hidden";
				if (on) b.tl.seek(t - b.start, false);
				if (!b.video) return;
				let want = b.from + (t - b.start);
				if (b.loop && b.video.duration > 0) want %= b.video.duration;
				if (!on) {
					if (!b.video.paused) b.video.pause();
					return;
				}
				if (exporting) waits.push(seekVideo(b.video, want));
				else if (playing) {
					b.video.muted = !b.unmuted;
					b.video.volume = .6;
					if (b.video.paused) {
						b.video.currentTime = want;
						b.video.play().catch(() => {});
					} else if (Math.abs(b.video.currentTime - want) > .2) b.video.currentTime = want;
				} else {
					if (!b.video.paused) b.video.pause();
					if (Math.abs(b.video.currentTime - want) > .01) b.video.currentTime = want;
				}
			});
			if (doc.captions) {
				const st = doc.captions.style;
				for (const ln of capLines) {
					const on = t >= ln.start && t < ln.end;
					ln.el.style.visibility = on ? "visible" : "hidden";
					if (!on) continue;
					ln.words.forEach((w, i) => {
						const [s, e] = ln.times[i];
						const active = t >= s && t < e;
						w.style.color = active ? st.active : st.fill;
						w.style.transform = active ? `scale(${st.activeScale})` : "none";
					});
				}
			}
			player.onTime?.(t);
			return waits;
		}
		function tick() {
			if (!playing) return;
			let t = narration ? narration.currentTime : (performance.now() - clock0) / 1e3;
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
			for (const b of beats) b.video?.pause();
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
				const vids = beats.filter((b) => b.video).map((b) => loaded(b.video));
				await Promise.all([...imgs, ...vids]);
			},
			async seek(t) {
				t = Math.max(0, Math.min(t, doc.duration));
				if (narration) narration.currentTime = t;
				clock0 = performance.now() - t * 1e3;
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
				if (narration) {
					narration.currentTime = time;
					narration.play().catch(() => {});
				}
				raf = requestAnimationFrame(tick);
			},
			pause,
			destroy() {
				playing = false;
				cancelAnimationFrame(raf);
				narration?.pause();
				for (const b of beats) {
					b.tl.kill();
					b.video?.pause();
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
		if (v.readyState >= 2) return Promise.resolve();
		return new Promise((res) => {
			const done = () => res();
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
