var MascutRender = (function(exports) {
	Object.defineProperty(exports, Symbol.toStringTag, { value: "Module" });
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
	// src/renderer/lens.ts
	var usual = {
		in: 1.5,
		out: 1,
		over: 1.2
	};
	function soft(t) {
		const u = Math.min(1, Math.max(0, t)) ** .8;
		return u * u * u * (u * (u * 6 - 15) + 10);
	}
	var inside = (p, k) => Math.min(100 - 50 / k, Math.max(50 / k, p));
	function lens(points) {
		const at = (p) => {
			const k = Math.min(6, Math.max(1, p.closer || 1));
			return {
				k,
				x: inside(p.x, k),
				y: inside(p.y, k)
			};
		};
		const whole = {
			x: 50,
			y: 50,
			k: 1
		};
		return (t) => {
			let from = whole;
			let since = 0;
			let now = whole;
			for (const p of points) {
				const to = at(p);
				const way = p.dur || (to.k > from.k * 1.05 ? usual.in : to.k < from.k / 1.05 ? usual.out : usual.over);
				const start = Math.max(since, p.at - way);
				if (t < start) break;
				now = p.at <= start ? to : between(from, to, soft((t - start) / (p.at - start)));
				from = to;
				since = p.at;
			}
			return `translate(${(50 - now.x) * now.k}%, ${(50 - now.y) * now.k}%) scale(${now.k})`;
		};
	}
	function between(a, b, e) {
		const k = a.k * (b.k / a.k) ** e;
		const p = Math.abs(1 / a.k - 1 / b.k) < .02 ? e : (1 / a.k - 1 / k) / (1 / a.k - 1 / b.k);
		return {
			k,
			x: a.x + (b.x - a.x) * p,
			y: a.y + (b.y - a.y) * p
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
	var MOVABLE = /* @__PURE__ */ new Set([
		"title",
		"kinetic",
		"keyword",
		"emoji",
		"counter",
		"logo",
		"code"
	]);
	var placeStyle = (v) => `translate(${v.dx ?? 0}%, ${v.dy ?? 0}%) rotate(${v.rot ?? 0}deg) scale(${(v.scale ?? 100) / 100})`;
	function shotScene(c, v) {
		const inner = visualScene(c, v);
		const media = [
			"image",
			"footage",
			"clip",
			"screen",
			"cutout"
		].includes(v.type);
		const zoom = v.camera?.length ? "none" : v.zoom ?? (media && v.type !== "clip" && v.type !== "screen" ? "push" : "none");
		const fx = transitionFx(c, v.transition ?? "cut");
		const way = v.camera?.length ? lens(v.camera) : void 0;
		const body = MOVABLE.has(v.type) ? `<div class="place" style="transform:${placeStyle(v)}">${inner.html}</div>` : inner.html;
		return {
			html: `<div class="cam">${way ? `<div class="lens">${body}</div>` : body}</div>${fx.html}`,
			tick: way || inner.tick ? (el, t) => {
				inner.tick?.(el, t);
				const box = el.querySelector(".lens");
				if (box && way) box.style.transform = way(t - (c.start ?? 0));
			} : void 0,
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
			case "plain": return {
				html: `<div class="full"></div>`,
				animate() {}
			};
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
		if (m.kind === "video" && m.strip) return `<canvas class="${cls}" width="${m.strip.w}" height="${m.strip.h}" data-clip="${esc(id)}" data-from="${from}"></canvas>`;
		if (m.kind === "video") return `<video class="${cls}" src="${src}" playsinline muted preload="auto" data-from="${from}"${m.loop ? " data-loop" : ""}></video>`;
		return `<img class="${cls}" src="${src}" alt="" />`;
	}
	var clamp = (n, low, high) => Math.min(high, Math.max(low, n));
	function closeUp(v, near, tag) {
		if (!near) return tag;
		const x = clamp(v.focusX ?? 50, 0, 100);
		const y = clamp(v.focusY ?? 50, 0, 100);
		const k = clamp(v.closer || 1, 1, 6);
		const from = (p) => k > 1 ? clamp((p / 100 - .5 / k) / (1 - 1 / k), 0, 1) * 100 : 50;
		return `<div class="near" style="--at: ${x}% ${y}%; transform-origin: ${from(x)}% ${from(y)}%; transform: scale(${k})">${tag}</div>`;
	}
	function mediaScene(c, v) {
		const m = v.asset ? c.doc.media[v.asset] : void 0;
		if (!m || !v.asset) return missing(v.asset);
		const near = v.focusX !== void 0 || v.focusY !== void 0 || (v.closer ?? 1) > 1;
		const fit = v.fit || (near || v.type === "footage" && !vertical$1(c.L) ? "cover" : "contain");
		const from = v.trim?.[0] ?? 0;
		return {
			html: `<div class="full">${fit !== "contain" || m.kind !== "image" ? "" : m.blur ? `<img class="bgblur soft" src="${esc(c.url(m.blur))}" alt="" />` : mediaTag(c, v.asset, "bgblur")}${closeUp(v, near, mediaTag(c, v.asset, `fg fit-${fit}`, from))}</div>`,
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
			const col = !a.color || a.color === "white" ? "var(--line, #fff)" : palette[a.color] ?? a.color;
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
	// src/renderer/background.ts
	var plain = (b) => !b || !b.asset && (!b.color || b.color === "grid");
	/** The background a shot has, or undefined for the built-in stage. */
	function backgroundOf(doc, v) {
		const b = v.backdrop ?? doc.background;
		return plain(b) ? void 0 : b;
	}
	/** Whether the background is so light that words on it must be dark. */
	function isLight(doc, b) {
		if (!b) return false;
		const m = b.asset ? doc.media[b.asset] : void 0;
		if (m) return (m.luma ?? 0) * (1 - (b.dim ?? 0)) > .5;
		const n = Number.parseInt((b.color ?? "").slice(1), 16);
		if (Number.isNaN(n)) return false;
		const lin = [
			n >> 16,
			n >> 8 & 255,
			n & 255
		].map((c) => {
			const s = c / 255;
			return s <= .03928 ? s / 12.92 : ((s + .055) / 1.055) ** 2.4;
		});
		return .2126 * lin[0] + .7152 * lin[1] + .0722 * lin[2] > .179;
	}
	/** Neighbouring shots with the same background, joined into one stretch. */
	function stretches(doc) {
		const out = [];
		let last = "";
		for (const b of doc.beats) {
			const list = [{
				at: 0,
				visual: b.visual
			}, ...b.shots ?? []];
			list.forEach((sh, i) => {
				const background = backgroundOf(doc, sh.visual);
				const key = background ? JSON.stringify(background) : "";
				const start = b.start + sh.at;
				const end = i + 1 < list.length ? b.start + list[i + 1].at : b.end;
				const run = out[out.length - 1];
				if (key && key === last && run && Math.abs(run.end - start) < .05) run.end = end;
				else if (background) out.push({
					start,
					end,
					background
				});
				last = key;
			});
		}
		return out;
	}
	function backdropHTML(c, b, start) {
		const colour = b.color && b.color !== "grid" ? b.color : "#000000";
		const media = b.asset ? mediaTag(c, b.asset, "fg fit-cover", start) : "";
		const dim = media && b.dim ? `<div class="full" style="background:#000;opacity:${b.dim}"></div>` : "";
		return `<div class="full" style="background:${esc(colour)}">${media}${dim}</div>`;
	}
	var OPEN = /* @__PURE__ */ new Set([
		"plain",
		"title",
		"kinetic",
		"keyword",
		"emoji",
		"counter",
		"logo",
		"diagram",
		"code"
	]);
	/** Free text with no colour of its own turns dark where it lies on a light background. */
	function darkText(doc, beat, o) {
		if (o.type !== "text" || o.color || o.fill || o.outline) return false;
		const list = [{
			at: 0,
			visual: beat.visual
		}, ...beat.shots ?? []];
		const under = list.findLast((s) => s.at <= (o.at ?? 0) + .001) ?? list[0];
		return OPEN.has(under.visual.type) && isLight(doc, backgroundOf(doc, under.visual));
	}
	// src/renderer/clips.ts
	var IDLE_VIDEOS = 3;
	var STRIPS = 12;
	var ClipPool = class {
		idle = [];
		strips = /* @__PURE__ */ new Map();
		strip(url) {
			let s = this.strips.get(url);
			if (s) this.strips.delete(url);
			else {
				const made = {
					bitmap: null,
					ready: Promise.resolve()
				};
				made.ready = fetch(url).then((r) => r.blob()).then((b) => createImageBitmap(b)).then((b) => {
					if (this.strips.get(url) === made) made.bitmap = b;
					else b.close();
				}).catch(() => {});
				s = made;
			}
			this.strips.set(url, s);
			if (this.strips.size > STRIPS) {
				const oldest = this.strips.keys().next().value;
				if (oldest) this.forget(oldest);
			}
			return s;
		}
		forget(url) {
			this.strips.get(url)?.bitmap?.close();
			this.strips.delete(url);
		}
		take(url) {
			const i = this.idle.findIndex((v) => v.dataset.url === url);
			if (i >= 0) return this.idle.splice(i, 1)[0];
			const v = document.createElement("video");
			v.playsInline = true;
			v.muted = true;
			v.preload = "auto";
			v.dataset.url = url;
			v.src = url;
			return v;
		}
		give(v) {
			v.pause();
			v.remove();
			this.idle.push(v);
			while (this.idle.length > IDLE_VIDEOS) shut(this.idle.shift());
		}
		close() {
			for (const v of this.idle) shut(v);
			this.idle = [];
			for (const url of [...this.strips.keys()]) this.forget(url);
		}
	};
	function shut(v) {
		if (!v) return;
		v.pause();
		v.removeAttribute("src");
		v.load();
	}
	var Clip = class {
		pool;
		canvas;
		url;
		stripUrl;
		media;
		t0;
		video = null;
		unmuted = false;
		from;
		shown = -1;
		swapped = false;
		wanted = 0;
		waiting = null;
		constructor(pool, canvas, url, stripUrl, media, t0) {
			this.pool = pool;
			this.canvas = canvas;
			this.url = url;
			this.stripUrl = stripUrl;
			this.media = media;
			this.t0 = t0;
			this.from = Number(canvas.dataset.from ?? 0);
			pool.strip(stripUrl);
		}
		at(t) {
			const dur = this.media.strip?.dur ?? 0;
			const want = this.from + Math.max(0, t - this.t0);
			return this.media.loop && dur > 0 ? want % dur : Math.min(want, Math.max(0, dur - .05));
		}
		paint(want) {
			const st = this.media.strip;
			if (!st) return;
			const n = Math.max(0, Math.min(st.count - 1, Math.floor(want * st.fps)));
			if (n === this.shown) return;
			const strip = this.pool.strip(this.stripUrl);
			if (!strip.bitmap) {
				this.canvas.dataset.wait = "";
				this.wanted = want;
				if (this.waiting !== strip) {
					this.waiting = strip;
					strip.ready.then(() => {
						if (this.waiting === strip) this.waiting = null;
						if (strip.bitmap && !this.swapped) this.paint(this.wanted);
					});
				}
				return;
			}
			delete this.canvas.dataset.wait;
			this.shown = n;
			const sx = n % st.cols * st.w;
			const sy = Math.floor(n / st.cols) * st.h;
			const g = this.canvas.getContext("2d");
			if (this.media.clear) g?.clearRect(0, 0, st.w, st.h);
			g?.drawImage(strip.bitmap, sx, sy, st.w, st.h, 0, 0, st.w, st.h);
		}
		swap(toVideo) {
			if (toVideo === this.swapped || !this.video) return;
			this.swapped = toVideo;
			if (toVideo) {
				this.video.className = this.canvas.className;
				this.video.style.cssText = this.canvas.style.cssText;
				this.canvas.replaceWith(this.video);
			} else this.video.replaceWith(this.canvas);
		}
		scrub(t) {
			this.video?.pause();
			this.swap(false);
			this.paint(this.at(t));
		}
		settle(t) {
			if (this.media.clear) return this.paint(this.at(t));
			const want = this.at(t);
			const v = this.open();
			const ready = () => {
				if (this.video === v && Math.abs(v.currentTime - want) < .05 && v.readyState >= 2) this.swap(true);
			};
			if (v.readyState >= 1) {
				if (Math.abs(v.currentTime - want) > .01) v.currentTime = want;
				else ready();
			} else v.addEventListener("loadedmetadata", () => v.currentTime = want, { once: true });
			v.addEventListener("seeked", ready, { once: true });
			v.addEventListener("loadeddata", ready, { once: true });
		}
		play(t) {
			if (this.media.clear) return this.paint(this.at(t));
			const v = this.open();
			const want = this.at(t);
			if (t < this.t0) return;
			v.muted = !this.unmuted;
			v.volume = .6;
			if (!this.swapped) this.paint(want);
			if (v.readyState < 1 || v.seeking) return;
			if (Math.abs(v.currentTime - want) > .25) v.currentTime = want;
			else if (v.readyState >= 2) this.swap(true);
			if (v.paused) v.play().catch(() => {});
		}
		prepare() {
			if (this.video || this.media.clear) return;
			const v = this.open();
			const start = this.at(this.t0);
			const go = () => {
				if (v.paused && Math.abs(v.currentTime - start) > .01) v.currentTime = start;
			};
			if (v.readyState >= 1) go();
			else v.addEventListener("loadedmetadata", go, { once: true });
		}
		open() {
			this.video ??= this.pool.take(this.url);
			return this.video;
		}
		release() {
			if (!this.video) return;
			this.swap(false);
			this.pool.give(this.video);
			this.video = null;
		}
	};
	// src/renderer/css.ts
	var kebab = (k) => k.replace(/[A-Z]/g, (c) => `-${c.toLowerCase()}`);
	function cssFor(scope, doc, L) {
		const r = `[data-mr="${scope}"]`;
		const vars = Object.entries(doc.colors).map(([k, v]) => `--${kebab(k)}: ${v};`).join(" ");
		const fam = (role, fallback) => doc.fonts[role] ? `"${doc.fonts[role].family}", ${fallback}` : fallback;
		const px = (n) => `${Math.round(n * L.scale)}px`;
		const ink = (k) => `color-mix(in srgb, ${doc.colors[k] ?? "#111111"} 45%, #000)`;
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
${r} .logo-img { max-width: ${Math.round(L.w * (L.w > L.h ? .32 : .6))}px; max-height: ${Math.round(L.h * (L.w > L.h ? .42 : .26))}px; filter: drop-shadow(0 0 ${px(40)} rgba(255,255,255,0.18)); }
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
${r} .nametag { left: ${L.safe.left + Math.round(20 * L.scale)}px; bottom: ${Math.round(L.h * (L.w > L.h ? .1 : .3))}px; }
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
	// src/renderer/face.ts
	var atLeast = (e, top, tilt = 0) => [
		Math.max(e?.[0] ?? 0, top),
		e?.[1] ?? 0,
		tilt || (e?.[2] ?? 0)
	];
	var free = (e) => [
		0,
		e?.[1] ?? 0,
		0
	];
	var BROWS = {
		up: (l) => ({
			browL: [.3, 0],
			browR: [.34, -3],
			eyeL: free(l.eyeL),
			eyeR: free(l.eyeR)
		}),
		down: (l) => ({
			browL: [-.42, 4],
			browR: [-.4, 4],
			eyeL: atLeast(l.eyeL, .26),
			eyeR: atLeast(l.eyeR, .26)
		}),
		"left-up": (l) => ({
			browL: [.36, -5],
			browR: [-.44, 6],
			eyeL: free(l.eyeL),
			eyeR: atLeast(l.eyeR, .32, 3)
		}),
		"right-up": (l) => ({
			browL: [-.42, 6],
			browR: [.36, -5],
			eyeL: atLeast(l.eyeL, .32, 3),
			eyeR: free(l.eyeR)
		}),
		worried: (l) => ({
			browL: [.12, -20],
			browR: [.16, -18],
			eyeL: atLeast(l.eyeL, .18, -14),
			eyeR: atLeast(l.eyeR, .18, -14)
		}),
		angry: (l) => ({
			browL: [-.46, 18],
			browR: [-.44, 18],
			eyeL: atLeast(l.eyeL, .32, 16),
			eyeR: atLeast(l.eyeR, .32, 16)
		})
	};
	var EYES = {
		wide: () => ({
			open: 1.2,
			eyeL: [
				0,
				0,
				0
			],
			eyeR: [
				0,
				0,
				0
			],
			shut: "",
			pupil: .75
		}),
		squint: (l) => ({
			open: 1,
			shut: "",
			eyeL: [
				.34,
				.26,
				l.eyeL?.[2] ?? 0
			],
			eyeR: [
				.4,
				.26,
				l.eyeR?.[2] ?? 0
			]
		}),
		half: (l) => ({
			open: 1,
			shut: "",
			eyeL: [
				.44,
				0,
				l.eyeL?.[2] ?? 0
			],
			eyeR: [
				.4,
				0,
				l.eyeR?.[2] ?? 0
			]
		}),
		closed: () => ({ shut: "closed" }),
		happy: () => ({ shut: "happy" }),
		blank: () => ({
			open: 1,
			shut: "",
			blank: true,
			eyeL: [
				.3,
				.2,
				0
			],
			eyeR: [
				.3,
				.2,
				0
			]
		})
	};
	var GAZE = {
		viewer: [0, 0],
		content: [1, .05],
		up: [.35, -1],
		down: [.15, 1],
		away: [-1, .15]
	};
	function lookOf(base, words) {
		let l = { ...base };
		if (words?.brows) l = {
			...l,
			...BROWS[words.brows]?.(l)
		};
		if (words?.eyes) l = {
			...l,
			...EYES[words.eyes]?.(l)
		};
		if (words?.gaze) l.gaze = GAZE[words.gaze] ?? l.gaze;
		if (words?.mouth) l.mouth = words.mouth;
		return l;
	}
	var n$2 = (v) => +v.toFixed(1);
	var line = (ps) => ps.map(([x, y], i) => `${i ? "L" : "M"}${n$2(x)} ${n$2(y)}`).join("");
	/** The two lid lines of an eye, as they are drawn. */
	function lids(eye, side, look, blink = false) {
		const [a0, a1] = [eye.top[0], eye.top[eye.top.length - 1]];
		const len = Math.hypot(a1[0] - a0[0], a1[1] - a0[1]) || 1;
		const u = [(a1[0] - a0[0]) / len, (a1[1] - a0[1]) / len];
		const mid = [(a0[0] + a1[0]) / 2, (a0[1] + a1[1]) / 2];
		const into = ([x, y]) => [(x - mid[0]) * u[0] + (y - mid[1]) * u[1], (x - mid[0]) * u[1] - (y - mid[1]) * u[0]];
		const out = ([a, h]) => [mid[0] + a * u[0] + h * u[1], mid[1] + a * u[1] - h * u[0]];
		const open = look.open ?? 1;
		const grow = ([a, h]) => [a * (1 + (open - 1) * .35), h * open];
		let top = eye.top.map((p) => grow(into(p)));
		let bottom = eye.bottom.map((p) => grow(into(p)));
		const at = (ps, a) => {
			for (let i = 1; i < ps.length; i++) {
				const [[x0, y0], [x1, y1]] = [ps[i - 1], ps[i]];
				if (a >= Math.min(x0, x1) && a <= Math.max(x0, x1) && x1 !== x0) return y0 + (y1 - y0) * (a - x0) / (x1 - x0);
			}
			return a < ps[0][0] ? ps[0][1] : ps[ps.length - 1][1];
		};
		const high = Math.max(...top.map((p) => p[1]));
		const low = Math.min(...bottom.map((p) => p[1]));
		if (blink || look.shut) {
			const happy = look.shut === "happy" && !blink;
			const one = bottom.map(([a, h]) => [a, happy ? at(top, a) * .62 : h * .62 + at(top, a) * .06]);
			return {
				top: one.map(out),
				bottom: one.map(out)
			};
		}
		const [cutTop, cutBottom, tilt] = look[`eye${side}`] ?? [
			0,
			0,
			0
		];
		const fall = Math.tan(tilt * Math.PI / 180) * (side === "L" ? -1 : 1);
		const tall = high - low;
		const edge = (a) => cutTop > 0 ? high - cutTop * tall + fall * a : 1e400;
		const cheek = (a) => cutBottom > 0 ? low + cutBottom * tall - (a / len) ** 2 * tall * .5 : -1e400;
		const [t0, b0] = [top, bottom];
		top = t0.map(([a, h]) => [a, Math.max(Math.min(h, edge(a)), at(b0, a))]);
		bottom = b0.map(([a, h]) => [a, Math.min(Math.max(h, cheek(a)), at(t0, a), Math.max(edge(a), h))]);
		return {
			top: top.map(out),
			bottom: bottom.map(out)
		};
	}
	var SHAPES = [
		"closed",
		"slight",
		"wide",
		"round",
		"teeth",
		"open",
		"pucker",
		"lip"
	];
	var NEAREST = {
		slight: ["teeth", "open"],
		wide: ["open", "teeth"],
		round: ["open", "wide"],
		teeth: ["slight", "open"],
		open: ["wide", "slight"],
		pucker: ["round", "slight"],
		lip: ["teeth", "slight"]
	};
	function mouthOf(f, feeling, shape) {
		const name = SHAPES[shape];
		for (const set of [
			feeling === "smirk" ? "smile" : feeling,
			"flat",
			"smile",
			"frown"
		]) for (const s of [name, ...NEAREST[name] ?? []]) {
			const svg = f.mouths[set]?.[s];
			if (svg) return feeling === "smirk" ? smirk(f, svg) : svg;
		}
		return Object.values(Object.values(f.mouths)[0] ?? {})[0] ?? "";
	}
	var smirk = (f, svg) => `<g transform="translate(${n$2(f.mid[0] + 14)} ${n$2(f.mid[1])}) rotate(-7) scale(.8) translate(${n$2(-f.mid[0])} ${n$2(-f.mid[1])})">${svg}</g>`;
	/** The empty places of a face; poseFace fills them. uid keeps its clips apart from other figures. */
	function faceSVG(f, uid) {
		const stroke = `fill="none" stroke="#000" stroke-width="${f.line}" stroke-linecap="round" stroke-linejoin="round"`;
		const eye = (s) => `<clipPath id="${uid}-eye${s}"><path data-hole="${s}"/></clipPath><path data-hole="${s}" fill="#fff"/><g clip-path="url(#${uid}-eye${s})"><g data-iris="${s}">${f.eyes[s].iris}<g data-pupil="${s}">${f.eyes[s].pupil ?? ""}</g><g data-mark="eye${s}"></g></g></g><path data-lid="${s}" ${stroke}/>`;
		const brow = (s) => `<g data-brow="${s}">${f.brows[s].svg}</g>`;
		return `<g data-mark="under"></g>${eye("L")}${eye("R")}${brow("L")}${brow("R")}<g data-lips=""></g><g data-mark="over"></g>`;
	}
	/** Where its eyes and mouth are in this look, for the marks. */
	function spotsOf(f, look) {
		const eye = (s) => {
			const { top, bottom } = lids(f.eyes[s], s, look);
			const ys = [...top, ...bottom].map((p) => p[1]);
			const mid = bottom[Math.floor(bottom.length / 2)];
			return {
				from: top[0],
				to: top[top.length - 1],
				mid: f.eyes[s].mid,
				low: mid[1],
				high: Math.min(...ys)
			};
		};
		return {
			eyes: {
				L: eye("L"),
				R: eye("R")
			},
			mouth: f.mid,
			ink: "#1a1a22",
			whole: true
		};
	}
	/** Puts a face into a look. lift raises the brows a little, on a stressed word. */
	function poseFace(el, f, look, mouth, blink, lift = 0) {
		const key = JSON.stringify([
			look,
			mouth,
			blink,
			+lift.toFixed(2)
		]);
		const root = el;
		if (root.dataset.now === key) return;
		root.dataset.now = key;
		const set = (sel, name, value) => {
			for (const e of el.querySelectorAll(sel)) e.setAttribute(name, value);
		};
		for (const s of ["L", "R"]) {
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
			set(`[data-iris="${s}"]`, "transform", `translate(${n$2(gx * wide * .23)} ${n$2(gy * tall * .22)})`);
			const [px, py] = eye.mid;
			const k = look.pupil ?? 1;
			set(`[data-pupil="${s}"]`, "transform", `translate(${px} ${py}) scale(${k}) translate(${-px} ${-py})`);
			const [up, slant] = look[`brow${s}`] ?? [0, 0];
			const [bx, by] = f.brows[s].mid;
			set(`[data-brow="${s}"]`, "transform", `translate(0 ${n$2(-(up + lift) * tall)}) rotate(${n$2(s === "L" ? slant : -slant)} ${n$2(bx)} ${n$2(by)})`);
		}
		const lips = el.querySelector("[data-lips]");
		const feeling = look.mouth ?? "smile";
		if (lips && lips.dataset.lips !== `${feeling}${mouth}`) {
			lips.dataset.lips = `${feeling}${mouth}`;
			lips.innerHTML = mouthOf(f, feeling, mouth);
		}
	}
	// src/renderer/marks.ts
	/** The marks a mood has by itself. */
	var MOOD_MARKS = {
		angry: ["anger"],
		disappointed: ["gloom", "bags"],
		crying: ["tears"],
		proud: ["blush", "sparkle"],
		tired: ["weary", "tongue"]
	};
	var n$1 = (v) => +v.toFixed(1);
	var SIDES = ["L", "R"];
	var out = (s) => s === "L" ? -1 : 1;
	function eyeOf(s, side) {
		const { from, to, low } = s.eyes[side];
		const w = Math.hypot(to[0] - from[0], to[1] - from[1]) || 1;
		const u = [(to[0] - from[0]) / w, (to[1] - from[1]) / w];
		const cx = (from[0] + to[0]) / 2;
		const at = (a, d) => [cx + a * w * u[0] - d * w * u[1], low + a * w * u[1] + d * w * u[0]];
		return {
			w,
			at,
			turn: Math.atan2(u[1], u[0]) * 180 / Math.PI
		};
	}
	function faceOf(s) {
		const [l, r] = [s.eyes.L.mid, s.eyes.R.mid];
		const mid = [(l[0] + r[0]) / 2, (l[1] + r[1]) / 2];
		const a = Math.atan2(r[1] - l[1], r[0] - l[0]);
		const [dx, dy] = [s.mouth[0] - mid[0], s.mouth[1] - mid[1]];
		return {
			mid,
			turn: a * 180 / Math.PI,
			half: Math.hypot(r[0] - l[0], r[1] - l[1]) / 2,
			mouth: [dx * Math.cos(a) + dy * Math.sin(a), dy * Math.cos(a) - dx * Math.sin(a)]
		};
	}
	var xy = ([x, y]) => `${n$1(x)} ${n$1(y)}`;
	function star(x, y, r) {
		const q = r * .16;
		return `<path d="M${n$1(x)} ${n$1(y - r)}Q${n$1(x + q)} ${n$1(y - q)} ${n$1(x + r)} ${n$1(y)}Q${n$1(x + q)} ${n$1(y + q)} ${n$1(x)} ${n$1(y + r)}Q${n$1(x - q)} ${n$1(y + q)} ${n$1(x - r)} ${n$1(y)}Q${n$1(x - q)} ${n$1(y - q)} ${n$1(x)} ${n$1(y - r)}Z" fill="#fff"/>`;
	}
	/** One layer of the given marks. uid keeps its gradients apart from other figures. */
	function marksSVG(marks, layer, s, uid) {
		let svg = "";
		const w = (eyeOf(s, "L").w + eyeOf(s, "R").w) / 2;
		const has = (m) => marks.includes(m);
		if (layer === "under") {
			if (has("gloom")) {
				const { mid, turn } = faceOf(s);
				const g = `gradientUnits="userSpaceOnUse" x1="0" x2="0" y1="${n$1(-2.6 * w)}" y2="${n$1(.25 * w)}"`;
				const shade = s.whole ? `<linearGradient id="${uid}-gloom" ${g}><stop stop-color="#3d4262" stop-opacity=".78"/><stop offset=".7" stop-color="#4a4d6b" stop-opacity=".5"/><stop offset="1" stop-color="#5d5a72" stop-opacity="0"/></linearGradient><rect x="${n$1(-6 * w)}" y="${n$1(-6 * w)}" width="${n$1(12 * w)}" height="${n$1(6.2 * w)}" fill="url(#${uid}-gloom)"/>` : "";
				const lines = [
					-.62,
					-.38,
					-.1,
					.16,
					.44,
					.66
				].map((x, i) => {
					const top = (s.whole ? -1.62 : -1.42) * w;
					return `M${n$1(x * w * 1.6)} ${n$1(top)}v${n$1(w * [
						.5,
						.78,
						.6,
						.86,
						.66,
						.46
					][i])}`;
				}).join("");
				svg += `<g transform="translate(${xy(mid)}) rotate(${n$1(turn)})">${shade}<path d="${lines}" fill="none" stroke="#2f3350" stroke-opacity=".6" stroke-width="${n$1(w * .035)}" stroke-linecap="round"/></g>`;
			}
			if (has("weary")) {
				const { mid, turn, half, mouth } = faceOf(s);
				const [mx, my] = mouth;
				const pale = s.whole ? `<rect x="${n$1(-6 * w)}" y="${n$1(-6 * w)}" width="${n$1(12 * w)}" height="${n$1(14 * w)}" fill="#cfcbb8" fill-opacity=".5"/>` : "";
				const fold = (d, r) => `M${n$1(-r * w)} ${n$1(-d * w)}Q${n$1(-r * .4 * w)} ${n$1(-(d + .12) * w)} ${n$1(.05 * w)} ${n$1(-(d - .03) * w)}T${n$1(r * w)} ${n$1(-(d + .02) * w)}`;
				const brow = s.whole ? 1.05 : .95;
				let lines = fold(brow, .5) + fold(brow + .17, .42) + fold(brow + .33, .3);
				for (const k of [-1, 1]) {
					const from = k * half * .62;
					const corner = mx + k * w * .62;
					lines += `M${n$1(from)} ${n$1(my * .45)}C${n$1(from + k * .12 * w)} ${n$1(my * .7)} ${n$1(corner + k * .1 * w)} ${n$1(my * .8)} ${n$1(corner)} ${n$1(my + .3 * w)}`;
					lines += `M${n$1(corner + k * .24 * w)} ${n$1(my * .62)}q${n$1(k * .04 * w)} ${n$1(.25 * w)} ${n$1(-k * .05 * w)} ${n$1(.5 * w)}`;
					for (const [x, y, l] of [[
						.1,
						.52,
						.26
					], [
						.3,
						.56,
						.2
					]]) lines += `M${n$1(mx + k * x * w)} ${n$1(my - y * w)}v${n$1(l * w)}`;
				}
				svg += `<g transform="translate(${xy(mid)}) rotate(${n$1(turn)})">${pale}<path d="${lines}" fill="none" stroke="${s.ink}" stroke-opacity=".85" stroke-width="${n$1(w * .05)}" stroke-linecap="round"/></g>`;
			}
			for (const side of SIDES) {
				const { at, turn, w: ew } = eyeOf(s, side);
				if (has("weary")) {
					const ring = (d, r) => `M${xy(at(-r, d * .4))}C${xy(at(-r * .6, d + .1))} ${xy(at(r * .6, d + .1))} ${xy(at(r, d * .4))}`;
					const a = out(side);
					svg += `<path d="${ring(.2, .46)}Z" fill="#7a5a66" fill-opacity=".28"/><path d="${ring(.2, .46)}${ring(.36, .36)}M${xy(at(a * .6, -.12))}L${xy(at(a * .74, -.2))}M${xy(at(a * .6, 0))}L${xy(at(a * .76, 0))}M${xy(at(a * .58, .12))}L${xy(at(a * .72, .19))}" fill="none" stroke="${s.ink}" stroke-opacity=".85" stroke-width="${n$1(ew * .045)}" stroke-linecap="round"/>`;
				}
				if (has("bags")) {
					const k = out(side) * .05;
					const line = (a, b, d, sag) => `M${xy(at(a + k, d))}Q${xy(at((a + b) / 2 + k, d + sag))} ${xy(at(b + k, d))}`;
					svg += `<path d="M${xy(at(-.46, -.12))}Q${xy(at(-.34 + k, .38))} ${xy(at(k, .36))}Q${xy(at(.34 + k, .36))} ${xy(at(.46, -.12))}Z" fill="#6b3f58" fill-opacity=".42"/><path d="${line(-.34, .26, .13, .1)}${line(-.16, .34, .24, .07)}" fill="none" stroke="${s.ink}" stroke-opacity=".75" stroke-width="${n$1(ew * .035)}" stroke-linecap="round"/>`;
				}
				if (has("blush")) {
					const [x, y] = at(out(side) * (s.whole ? .16 : .6), s.whole ? .36 : .3);
					const lines = [
						-.2,
						0,
						.2
					].map((a) => `M${n$1((a + .05) * ew)} ${n$1(-.1 * ew)}l${n$1(-.1 * ew)} ${n$1(.2 * ew)}`).join("");
					svg += `<radialGradient id="${uid}-blush${side}"><stop stop-color="#ff5d6c" stop-opacity=".75"/><stop offset=".55" stop-color="#ff6b78" stop-opacity=".42"/><stop offset="1" stop-color="#ff7d88" stop-opacity="0"/></radialGradient><g transform="translate(${n$1(x)} ${n$1(y)}) rotate(${n$1(turn)})"><ellipse rx="${n$1(ew * .52)}" ry="${n$1(ew * .3)}" fill="url(#${uid}-blush${side})"/><path d="${lines}" fill="none" stroke="#d93a50" stroke-opacity=".85" stroke-width="${n$1(ew * .035)}" stroke-linecap="round"/></g>`;
				}
			}
		}
		if (layer === "eyeL" || layer === "eyeR") {
			if (!has("sparkle")) return "";
			const side = layer === "eyeL" ? "L" : "R";
			const e = s.eyes[side];
			const { w: ew } = eyeOf(s, side);
			const tall = Math.abs(e.low - e.high);
			const r = Math.min(ew, tall * 1.3) * .2;
			const [x, y] = e.mid;
			svg += `<g data-twinkle="0" data-at="${xy([x + r * .55, y - r * .6])}">${star(x + r * .55, y - r * .6, r * 1.15)}</g><g data-twinkle="1" data-at="${xy([x - r * .75, y + r * .75])}">${star(x - r * .75, y + r * .75, r * .7)}</g>`;
		}
		if (layer === "over" && has("tongue")) {
			const { turn } = faceOf(s);
			svg += `<g transform="translate(${xy(s.mouth)}) rotate(${n$1(turn)})"><path data-maw="" fill="#3a1f2b" stroke="${s.ink}" stroke-width="${n$1(w * .075)}" stroke-linejoin="round"/></g>`;
		}
		if (layer === "top" && has("tongue")) {
			const { turn } = faceOf(s);
			svg += `<g transform="translate(${xy(s.mouth)}) rotate(${n$1(turn)})"><path data-tongue="" fill="#e58a93" stroke="${s.ink}" stroke-width="${n$1(w * .06)}" stroke-linejoin="round" stroke-linecap="round"/><path data-groove="" fill="none" stroke="#b9596a" stroke-width="${n$1(w * .04)}" stroke-linecap="round"/></g>`;
		}
		if (layer === "over") for (const side of SIDES) {
			const { at, w: ew } = eyeOf(s, side);
			if (has("tears")) svg += `<g data-stream="${side}"><path data-water="" fill="#a9dcfa" fill-opacity=".93" stroke="#4d93c4" stroke-width="${n$1(ew * .03)}" stroke-linejoin="round"/><path data-shine="" fill="none" stroke="#fff" stroke-opacity=".9" stroke-width="${n$1(ew * .045)}" stroke-linecap="round"/></g>`;
			if (has("tear") && side === "L") {
				const [x, y] = at(-.2, -.02);
				const r = ew * .17;
				svg += `<g data-drop="${n$1(ew)}"><path d="M${n$1(x)} ${n$1(y - r * 1.5)}C${n$1(x + r * .5)} ${n$1(y - r * .5)} ${n$1(x + r)} ${n$1(y)} ${n$1(x + r)} ${n$1(y + r * .45)}A${n$1(r)} ${n$1(r)} 0 0 1 ${n$1(x - r)} ${n$1(y + r * .45)}C${n$1(x - r)} ${n$1(y)} ${n$1(x - r * .5)} ${n$1(y - r * .5)} ${n$1(x)} ${n$1(y - r * 1.5)}Z" fill="#a9dcfa" stroke="#4d93c4" stroke-width="${n$1(ew * .03)}"/><path d="M${n$1(x - r * .45)} ${n$1(y + r * .5)}a${n$1(r * .5)} ${n$1(r * .5)} 0 0 0 ${n$1(r * .35)} ${n$1(r * .45)}" fill="none" stroke="#fff" stroke-width="${n$1(ew * .03)}" stroke-linecap="round"/></g>`;
			}
		}
		if (layer === "top" && has("anger")) {
			const { at } = eyeOf(s, "R");
			const [x, y] = at(.42, s.whole ? -2.35 : -2.75);
			const r = w * (s.whole ? .5 : .62);
			const bows = [
				0,
				90,
				180,
				270
			].map((a) => `<path d="M${n$1(-.66 * r)} ${n$1(-r)}Q${n$1(0)} ${n$1(.02 * r)} ${n$1(.66 * r)} ${n$1(-r)}" transform="rotate(${a})"/>`).join("");
			svg += `<g data-vein="" data-at="${xy([x, y])}"><g fill="none"><g stroke="${s.ink}" stroke-width="${n$1(r * .44)}" stroke-linecap="square">${bows}</g><g stroke="#f23036" stroke-width="${n$1(r * .27)}">${bows}</g></g></g>`;
		}
		return svg;
	}
	/** Moves the marks: the vein throbs, tears run, stars twinkle. t counts from the
	* start of the mood; talk says how far the voice opens the mouth. */
	function moveMarks(root, s, t, talk = 0) {
		const maw = root.querySelector("[data-maw]");
		if (maw) {
			const k = (eyeOf(s, "L").w + eyeOf(s, "R").w) / 2 * (s.whole ? 1 : .8);
			const deep = k * (.34 + .2 * talk);
			const r = k * .5;
			maw.setAttribute("d", `M${n$1(-r)} ${n$1(deep * .45)}C${n$1(-r * .8)} ${n$1(-k * .17)} ${n$1(r * .8)} ${n$1(-k * .17)} ${n$1(r)} ${n$1(deep * .45)}C${n$1(r * .95)} ${n$1(deep * 1.15)} ${n$1(-r * .95)} ${n$1(deep * 1.15)} ${n$1(-r)} ${n$1(deep * .45)}Z`);
			const y = deep * .3;
			const long = k * (.92 + .04 * Math.sin(t * 2.2)) * Math.min(1, .4 + t * 2.5);
			const side = k * (.05 * Math.sin(t * 1.7) - .04);
			const q = k * .27;
			root.querySelector("[data-tongue]")?.setAttribute("d", `M${n$1(-q)} ${n$1(y)}C${n$1(-q * 1.1)} ${n$1(y + long * .4)} ${n$1(side - q * 1.35)} ${n$1(y + long * .65)} ${n$1(side - q * 1.15)} ${n$1(y + long * .8)}C${n$1(side - q)} ${n$1(y + long * 1.08)} ${n$1(side + q)} ${n$1(y + long * 1.08)} ${n$1(side + q * 1.15)} ${n$1(y + long * .8)}C${n$1(side + q * 1.35)} ${n$1(y + long * .65)} ${n$1(q * 1.1)} ${n$1(y + long * .4)} ${n$1(q)} ${n$1(y)}Q0 ${n$1(y - k * .08)} ${n$1(-q)} ${n$1(y)}Z`);
			root.querySelector("[data-groove]")?.setAttribute("d", `M0 ${n$1(y + long * .14)}Q${n$1(side * .4)} ${n$1(y + long * .4)} ${n$1(side)} ${n$1(y + long * .66)}`);
		}
		const vein = root.querySelector("[data-vein]");
		if (vein) {
			const pop = t < .3 ? 1 - Math.exp(-14 * t) * Math.cos(20 * t) : 1;
			const k = Math.max(.01, pop) * (1 + .1 * Math.max(0, Math.sin(t * 12.5)) ** 2);
			vein.setAttribute("transform", `translate(${vein.dataset.at}) rotate(8) scale(${k.toFixed(3)})`);
		}
		for (const g of root.querySelectorAll("[data-stream]")) {
			const side = g.dataset.stream;
			const { at, w } = eyeOf(s, side);
			const grown = Math.min(1, t / .35);
			const long = (s.whole ? 4 : 1.35) * grown;
			const wide = .2;
			const sway = (d, k) => Math.sin(d * 7.5 - t * 11 + k) * .035;
			const edge = (sideways, k) => {
				const ps = [];
				for (let i = 0; i <= 26; i++) {
					const d = -.03 + long * i / 26;
					const narrow = Math.min(1, .7 + d * 1.2);
					ps.push(at(-out(side) * .02 + sideways * narrow + sway(d, k), d));
				}
				return ps;
			};
			const [a, b] = [edge(-.2, 0), edge(wide, .9)];
			const end = b[b.length - 1];
			const tip = at(-out(side) * .02, long + wide * .9);
			g.querySelector("[data-water]")?.setAttribute("d", `M${a.map(xy).join("L")}Q${xy(tip)} ${xy(end)}L${b.reverse().map(xy).join("L")}Z`);
			g.querySelector("[data-shine]")?.setAttribute("d", `M${edge(-.2 * .45, .3).slice(2, -3).map(xy).join("L")}`);
			g.style.opacity = w > 0 ? "" : "0";
		}
		const drop = root.querySelector("[data-drop]");
		if (drop) {
			const turn = t / 2.4 % 1;
			const fall = Math.max(0, turn - .35) / .65;
			drop.setAttribute("transform", `translate(0 ${n$1(Number(drop.dataset.drop) * fall * fall * 1.5)})`);
			drop.style.opacity = String(n$1(turn < .12 ? turn / .12 : fall > .8 ? (1 - fall) / .2 : 1));
		}
		for (const el of root.querySelectorAll("[data-twinkle]")) {
			const i = Number(el.dataset.twinkle);
			const [x, y] = (el.dataset.at ?? "0 0").split(" ").map(Number);
			const k = .86 + .2 * Math.sin(t * 7 + i * 2.4);
			el.setAttribute("transform", `translate(${x} ${y}) rotate(${n$1(Math.sin(t * 3 + i) * 10)}) scale(${k.toFixed(3)}) translate(${-x} ${-y})`);
		}
	}
	// src/renderer/character.ts
	var nearest = {
		open: "explaining",
		idea: "explaining",
		worried: "unsure",
		proud: "happy",
		disappointed: "sad",
		crying: "sad",
		tired: "sad"
	};
	var moodOf = (c, name) => c.moods[name] ?? c.moods[nearest[name]] ?? c.moods.explaining ?? {};
	var parents = {
		head: "body",
		armL: "body",
		armR: "body",
		eyeL: "head",
		eyeR: "head",
		browL: "head",
		browR: "head",
		mouth: "head"
	};
	var mul = (a, b) => [
		a[0] * b[0] + a[2] * b[1],
		a[1] * b[0] + a[3] * b[1],
		a[0] * b[2] + a[2] * b[3],
		a[1] * b[2] + a[3] * b[3],
		a[0] * b[4] + a[2] * b[5] + a[4],
		a[1] * b[4] + a[3] * b[5] + a[5]
	];
	var about = (p, [px, py]) => {
		const r = (p.rot ?? 0) * Math.PI / 180;
		const [c, s, sx, sy] = [
			Math.cos(r),
			Math.sin(r),
			p.sx ?? 1,
			p.sy ?? 1
		];
		return mul([
			c * sx,
			s * sx,
			-s * sy,
			c * sy,
			px + (p.x ?? 0),
			py + (p.y ?? 0)
		], [
			1,
			0,
			0,
			1,
			-px,
			-py
		]);
	};
	var css = (m) => `matrix(${m.map((v) => +v.toFixed(4)).join(" ")})`;
	var n = (v) => +v.toFixed(2);
	/** The mouth in one of eight shapes, bent by the mood. */
	function mouthSVG(shape, curve, box, ink) {
		const [cx, cy, w] = box;
		const k = Math.max(-1, Math.min(1, curve));
		const line = `fill="none" stroke="${ink}" stroke-width="${n(w * .085)}" stroke-linecap="round" stroke-linejoin="round"`;
		const half = w / 2;
		const cornerY = cy - k * w * .13;
		if (shape === 0) return `<path d="M${n(cx - half)} ${n(cornerY)}Q${n(cx)} ${n(cy + k * w * .42)} ${n(cx + half)} ${n(cornerY)}" ${line}/>`;
		if (shape === 3 || shape === 6) {
			const [rx, ry] = shape === 3 ? [.27, .3] : [.15, .18];
			return `<ellipse cx="${n(cx)}" cy="${n(cy + w * .06)}" rx="${n(w * rx)}" ry="${n(w * ry)}" fill="#5b1622" stroke="${ink}" stroke-width="${n(w * .085)}"/>`;
		}
		const H = w * {
			1: .2,
			2: .64,
			4: .32,
			5: .42,
			7: .24
		}[shape];
		const hw = half * {
			1: .78,
			2: .96,
			4: 1,
			5: .9,
			7: .74
		}[shape];
		const top = cornerY + (k < 0 ? -H * (.5 - k * .7) : -H * .12 + k * w * .1);
		const bottom = cornerY + (k < 0 ? H * (1.5 + k * .7) : H * 1.75 + k * w * .1);
		const bow = (y1, y2) => `M${n(cx - hw)} ${n(cornerY)}Q${n(cx)} ${n(y1)} ${n(cx + hw)} ${n(cornerY)}Q${n(cx)} ${n(y2)} ${n(cx - hw)} ${n(cornerY)}Z`;
		const gap = bottom - top;
		return `${shape === 4 ? `<path d="${bow(top, bottom)}" fill="#fff"/><path d="M${n(cx - hw)} ${n(cornerY)}Q${n(cx)} ${n((top + bottom) / 2)} ${n(cx + hw)} ${n(cornerY)}" fill="none" stroke="${ink}" stroke-width="${n(w * .04)}"/>` : shape === 7 ? `<path d="${bow(top, bottom)}" fill="#e4616a"/><path d="${bow(top, top + gap * .62)}" fill="#fff"/>` : `<path d="${bow(top, bottom)}" fill="#5b1622"/><path d="${bow(bottom - gap * .42, bottom)}" fill="#e4616a"/><path d="${bow(top, top + gap * (shape === 2 ? .3 : .36))}" fill="#fff"/>`}<path d="${bow(top, bottom)}" ${line}/>`;
	}
	function shutEye(box, least, happy, ink) {
		const [x, y] = box;
		const [w, h] = [Math.max(box[2], least), Math.max(box[3], least)];
		const r = w * .46;
		const lift = Math.max(h, w) * .34 * (happy ? -1 : 1);
		return `<path d="M${n(x - r)} ${n(y - lift * .35)}Q${n(x)} ${n(y + lift * 1.5)} ${n(x + r)} ${n(y - lift * .35)}" fill="none" stroke="${ink}" stroke-width="${n(w * .15)}" stroke-linecap="round"/>`;
	}
	var partOf = (c) => {
		const of = {};
		for (const part of [
			"body",
			"armL",
			"armR",
			"head",
			"mouth",
			"browL",
			"browR",
			"eyeL",
			"eyeR"
		]) for (const u of c.parts[part]?.units ?? []) of[u] = part;
		return of;
	};
	/** The figure in one mood, as markup. poseFigure moves it. */
	function figureSVG(c, moodName, urls, uid = `${c.id}-${moodName}`) {
		const mood = moodOf(c, moodName);
		if (mood.art) {
			const [x, y, w, h] = c.view;
			return `<svg class="figure" viewBox="${c.view.join(" ")}" overflow="visible" xmlns="http://www.w3.org/2000/svg"><g data-all=""><image href="${urls[mood.art] ?? ""}" x="${x}" y="${y}" width="${w}" height="${h}" preserveAspectRatio="xMidYMax meet"/></g></svg>`;
		}
		const pose = c.bodies?.[mood.body ?? ""] ?? Object.values(c.bodies ?? {})[0];
		if (c.face && pose) {
			const [x, y] = pose.at ?? [0, 0];
			const extra = (under) => (mood.draw ?? []).filter((e) => !!e.under === under).map((e) => `<g data-x="${e.move ?? ""}">${e.svg}</g>`).join("");
			return `<svg class="figure" viewBox="${c.view.join(" ")}" overflow="visible" xmlns="http://www.w3.org/2000/svg"><defs>${pose.defs ?? ""}<clipPath id="${uid}-face">${pose.clip}</clipPath></defs><g data-all=""><g transform="translate(${x} ${y})">${extra(true)}${pose.back}<g clip-path="url(#${uid}-face)"><g data-face="" transform="matrix(${pose.face.join(" ")})">${faceSVG(c.face, uid)}</g></g>${pose.front}${extra(false)}<g data-mark="top" transform="matrix(${pose.face.join(" ")})"></g></g></g></svg>`;
		}
		const of = partOf(c);
		const hide = /* @__PURE__ */ new Set([...mood.hide ?? [], ...c.parts.mouth?.units ?? []]);
		const g = (part, inner, more = "") => `<g data-p="${part}"${more}>${inner}</g>`;
		const [vx, vy, vw, vh] = c.view;
		const units = c.art ? [`<image href="${urls[c.art] ?? ""}" x="${vx}" y="${vy}" width="${vw}" height="${vh}"/>`] : c.units.map((u) => u.svg);
		const extras = (under) => (mood.draw ?? []).filter((e) => !!e.under === under).map((e) => g(e.part ?? "body", `<g data-x="${e.move ?? ""}">${e.svg}</g>`)).join("");
		const eyes = ["eyeL", "eyeR"].map((side) => {
			const box = c.parts[side]?.box;
			if (!box) return "";
			const cover = c.parts[side]?.units?.length ? "" : `<ellipse cx="${n(box[0])}" cy="${n(box[1])}" rx="${n(box[2] * .62)}" ry="${n(box[3] * .62)}" fill="${c.parts[side]?.skin ?? c.skin}"/>`;
			return g("head", cover + shutEye(box, (c.parts.mouth?.box?.[2] ?? 0) * .42, mood.eyes === "happy", c.ink), ` data-shut=""`);
		}).join("");
		const mouthBox = c.parts.mouth?.box;
		const cover = mouthBox && !c.parts.mouth?.units?.length ? g("head", `<ellipse cx="${n(mouthBox[0])}" cy="${n(mouthBox[1])}" rx="${n(mouthBox[2] * .62)}" ry="${n(Math.max(mouthBox[3] * .8, mouthBox[2] * .3))}" fill="${c.parts.mouth?.skin ?? c.skin}"/>`) : "";
		const mouth = mouthBox ? cover + g("head", "", ` data-mouth=""`) : "";
		const drawnAt = Math.max(-1, ...c.parts.mouth?.units ?? []);
		const lastHead = Math.max(-1, ...units.map((_, i) => of[i] && of[i] !== "body" && !of[i].startsWith("arm") ? i : -1));
		const mouthAt = drawnAt >= 0 ? drawnAt : lastHead >= 0 ? lastHead : units.length - 1;
		const eyesAt = Math.max(-1, ...c.parts.eyeL?.units ?? [], ...c.parts.eyeR?.units ?? []);
		const body = units.map((svg, i) => (hide.has(i) ? "" : g(of[i] ?? "body", svg)) + (i === mouthAt ? mouth : "") + (i === (eyesAt >= 0 ? eyesAt : mouthAt) ? eyes + [
			"under",
			"eyeL",
			"eyeR",
			"over"
		].map((l) => g("head", "", ` data-mark="${l}"`)).join("") : "")).join("");
		return `<svg class="figure" viewBox="${c.view.join(" ")}" overflow="visible" xmlns="http://www.w3.org/2000/svg"><defs>${c.defs ?? ""}</defs><g data-all="">${extras(true)}${body}${extras(false)}${g("head", "", ` data-mark="top"`)}</g></svg>`;
	}
	var hash = (v) => {
		const s = Math.sin(v * 127.1) * 43758.5453;
		return s - Math.floor(s);
	};
	/** Blinks about every three seconds, never at an even beat. */
	function blinking(t) {
		const slot = Math.floor(t / 3.1);
		const at = slot * 3.1 + .9 + hash(slot + 3) * 1.8;
		return t >= at && t < at + .13;
	}
	/** A person blinks every two to six seconds, sometimes twice, and not at all while it stares. */
	function blinks(t) {
		const slot = Math.floor(t / 4.3);
		const at = slot * 4.3 + .4 + hash(slot + 11) * 3.2;
		const twice = hash(slot + 29) > .8 ? .27 : 0;
		return t >= at && t < at + .1 || twice > 0 && t >= at + twice && t < at + twice + .1;
	}
	/** A change to the face for characters made of parts. Their eyes cannot look around. */
	function older(c, mood, face) {
		const m = {
			...mood,
			poses: { ...mood.poses }
		};
		const eye = c.parts.eyeL?.box?.[3] ?? c.view[3] * .04;
		const l = lookOf({}, { brows: face.brows });
		for (const [part, b, turn] of [[
			"browL",
			l.browL,
			1
		], [
			"browR",
			l.browR,
			-1
		]]) if (b) m.poses[part] = {
			y: -b[0] * eye,
			rot: b[1] * turn
		};
		if (face.eyes) m.eyes = {
			squint: "half",
			blank: "closed"
		}[face.eyes] ?? face.eyes;
		if (face.mouth) m.mouth = {
			smile: .8,
			smirk: .4,
			flat: 0,
			frown: -.6
		}[face.mouth] ?? m.mouth;
		return m;
	}
	/** Eyes and mouth of a character made of parts, when it has all of them. */
	function partSpots(c) {
		const [l, r, m] = [
			c.parts.eyeL?.box,
			c.parts.eyeR?.box,
			c.parts.mouth?.box
		];
		if (!l || !r || !m) return null;
		const eye = ([x, y, w, h]) => {
			const wide = Math.max(w, m[2] * .42);
			return {
				from: [x - wide / 2, y],
				to: [x + wide / 2, y],
				mid: [x, y],
				low: y + h / 2,
				high: y - h / 2
			};
		};
		return {
			eyes: {
				L: eye(l),
				R: eye(r)
			},
			mouth: [m[0], m[1]],
			ink: c.ink,
			whole: false
		};
	}
	/** The signs of a feeling: the mood's own, and one more for this moment. */
	function mark(svg, moodName, mood, more, s, t, talk) {
		if (!s) return;
		const own = mood.marks ?? (mood.draw?.length ? [] : MOOD_MARKS[moodName] ?? []);
		const list = more === "none" ? [] : more && !own.includes(more) ? [...own, more] : own;
		const root = svg;
		const key = JSON.stringify([list, s]);
		if (root.dataset.marks !== key) {
			root.dataset.marks = key;
			for (const el of svg.querySelectorAll("[data-mark]")) el.innerHTML = marksSVG(list, el.dataset.mark, s, `m${svg.querySelector("clipPath")?.id ?? moodName}`);
		}
		for (const el of svg.querySelectorAll("[data-lips], [data-mouth]")) el.style.visibility = list.includes("tongue") ? "hidden" : "";
		if (list.length) moveMarks(svg, s, t, talk);
	}
	var TALK = [
		0,
		.35,
		1,
		.6,
		.4,
		.7,
		.35,
		.3
	];
	/** Puts the figure in its place for time t (seconds since the mood began). */
	function poseFigure(svg, c, moodName, t, mouth, clock = t, acting = {}) {
		let mood = moodOf(c, moodName);
		const spot = svg.querySelector("[data-face]");
		if (c.face && spot) {
			const look = lookOf(mood.look ?? {}, acting.face);
			if (acting.next) look.gaze = lookOf(moodOf(c, acting.next.mood).look ?? {}, acting.next.face).gaze;
			const blink = !look.shut && (look.open ?? 1) < 1.1 && t > .25 && blinks(clock);
			poseFace(spot, c.face, look, mouth, blink, (acting.lift ?? 0) * .14);
			const [, , w, h] = c.view;
			const shake = mood.motion === "shake" ? Math.sin(t * 58) * w * .005 : 0;
			const hop = mood.motion === "bounce" ? Math.abs(Math.sin(t * 6.5)) * h * .02 : 0;
			svg.querySelector("[data-all]")?.setAttribute("transform", `translate(${n(shake)} ${n(-hop)})`);
			extrasAt(svg, t, w, h);
			mark(svg, moodName, mood, acting.face?.mark, spotsOf(c.face, look), t, TALK[mouth]);
			return;
		}
		if (acting.face) mood = older(c, mood, acting.face);
		const [vx, vy, vw, vh] = c.view;
		const foot = [vx + vw / 2, vy + vh];
		const talk = TALK[mouth];
		const poses = {};
		for (const [part, p] of Object.entries(mood.poses ?? {})) poses[part] = {
			...p,
			rot: (p.rot ?? 0) + (p.swing ? Math.sin(t * 7.5) * p.swing : 0)
		};
		const head = { ...poses.head };
		head.rot = (head.rot ?? 0) + Math.sin(clock * 1.7) * .9;
		head.y = (head.y ?? 0) - talk * vh * .005;
		poses.head = head;
		const body = { ...poses.body };
		body.sy = (body.sy ?? 1) * (1 + Math.sin(clock * 2.1) * .006);
		poses.body = body;
		const made = {};
		const matrix = (part) => {
			if (made[part]) return made[part];
			const pivot = c.parts[part]?.pivot ?? (part === "body" ? foot : middle(c, part));
			const own = about(poses[part] ?? {}, pivot);
			const up = parents[part];
			made[part] = up ? mul(matrix(up), own) : own;
			return made[part];
		};
		const spring = .09 * Math.exp(-13 * t) * Math.cos(26 * t);
		const all = {
			sy: 1 - spring,
			sx: 1 + spring * .6
		};
		if (mood.art) all.y = -talk * vh * .012;
		switch (mood.motion) {
			case "bounce":
				all.y = (all.y ?? 0) - Math.abs(Math.sin(t * 6.5)) * vh * .035;
				break;
			case "shake":
				all.x = Math.sin(t * 58) * vw * .008;
				break;
			case "sway":
				all.rot = Math.sin(t * 2.4) * 1.6;
				break;
			case "sob": all.y = (all.y ?? 0) + Math.abs(Math.sin(t * 9)) * vh * .008;
		}
		svg.querySelector("[data-all]")?.setAttribute("transform", css(about(all, foot)));
		const shut = mood.eyes === "happy" || mood.eyes === "closed";
		const blink = !shut && blinking(clock);
		const open = mood.eyes === "wide" ? 1.14 : mood.eyes === "half" ? .62 : 1;
		for (const el of svg.querySelectorAll("[data-p]")) {
			const part = el.dataset.p ?? "body";
			let m = matrix(part);
			const box = c.parts[part]?.box;
			if ((part === "eyeL" || part === "eyeR") && box) {
				el.style.visibility = shut || blink ? "hidden" : "";
				if (open !== 1) m = mul(m, about({
					sx: open > 1 ? open : 1,
					sy: open
				}, [box[0], box[1]]));
			}
			if ("shut" in el.dataset) el.style.visibility = shut || blink ? "" : "hidden";
			el.setAttribute("transform", css(m));
		}
		const lips = svg.querySelector("[data-mouth]");
		const box = c.parts.mouth?.box;
		if (lips && box) {
			const key = `${mouth}${acting.face?.mouth ?? ""}`;
			if (lips.dataset.mouth !== key) {
				lips.dataset.mouth = key;
				lips.innerHTML = mouthSVG(mouth, mood.mouth ?? .4, box, c.ink);
			}
		}
		extrasAt(svg, t, vw, vh);
		mark(svg, moodName, mood, acting.face?.mark, partSpots(c), t, talk);
		for (const el of svg.querySelectorAll("[data-mark^=\"eye\"]")) el.style.visibility = shut || blink ? "hidden" : "";
	}
	/** Tears fall, sparks pulse. */
	function extrasAt(svg, t, vw, vh) {
		for (const el of svg.querySelectorAll("[data-x]")) {
			const turn = t * 1.1 % 1;
			switch (el.dataset.x) {
				case "fall":
					el.setAttribute("transform", `translate(0 ${n(turn * vh * .09)})`);
					el.style.opacity = String(n(1 - turn ** 3));
					break;
				case "rise":
					el.setAttribute("transform", `translate(0 ${n(-turn * vh * .07)})`);
					el.style.opacity = String(n(1 - turn ** 2));
					break;
				case "pulse":
					el.style.opacity = String(n(.65 + .35 * Math.sin(t * 8)));
					break;
				case "shake": el.setAttribute("transform", `translate(${n(Math.sin(t * 30) * vw * .006)} 0)`);
			}
		}
	}
	function middle(c, part) {
		const box = c.parts[part]?.box;
		return box ? [box[0], box[1]] : [c.view[0] + c.view[2] / 2, c.view[1] + c.view[3] / 2];
	}
	// src/renderer/overlays.ts
	var vertical = (L) => L.h > L.w * 1.15;
	function spot(L, o, i) {
		if (o.x && o.y) return [o.x, o.y];
		const v = vertical(L);
		const [x, y] = {
			text: [50, 50],
			sticker: v ? [50, 17] : [50, 16],
			emoji: v ? [76, 20] : [86, 20],
			label: v ? [30, 17] : [18, 14],
			pointer: [62, 55],
			image: v ? [72, 64] : [80, 68]
		}[o.type] ?? [50, 50];
		return [o.x || x, o.y || y + (o.type === "sticker" ? i % 3 * 7 : 0)];
	}
	function stands(d) {
		return d.beats.flatMap((b) => (b.overlays ?? []).filter((o) => o.type === "character").map((o) => {
			const from = b.start + (o.at ?? 0);
			return {
				o,
				from,
				to: o.dur ? Math.min(b.end, from + o.dur) : b.end
			};
		})).sort((a, b) => a.from - b.from);
	}
	/** Since when a figure has been there, and since when in this mood. */
	function since(d, asset, mood, from) {
		const list = stands(d).filter((s) => s.o.asset === asset);
		let [there, inMood] = [from, from];
		let same = true;
		for (let i = list.length - 1; i >= 0; i--) {
			const s = list[i];
			if (s.from >= there - .001 || Math.abs(s.to - there) > .07) continue;
			there = s.from;
			same = same && s.o.mood === mood;
			if (same) inMood = s.from;
		}
		return {
			there,
			inMood
		};
	}
	var GLANCE = .14;
	/** What a figure does right after this, when it stays on the screen. */
	function follows(d, o, from) {
		const list = stands(d).filter((s) => s.o.asset === o.asset);
		const me = list.find((s) => s.o === o || Math.abs(s.from - from) < .001);
		const next = me && list.find((s) => s.from > from + .001 && Math.abs(s.from - me.to) <= .07);
		return next && {
			from: next.from,
			mood: next.o.mood ?? "explaining",
			face: next.o.face
		};
	}
	/** How far a stressed word lifts the brows at time t: quickly up, slowly back. */
	function stress(d, t) {
		for (const at of d.stress ?? []) {
			const k = t - at;
			if (k >= 0 && k < .4) return k < .1 ? 1 : k < .27 ? .6 : .3;
		}
		return 0;
	}
	var mouthAt = (d, t) => {
		const cues = d.mouth ?? [];
		let [lo, hi] = [0, cues.length];
		while (lo < hi) {
			const mid = lo + hi >> 1;
			if (cues[mid].t <= t + 1e-4) lo = mid + 1;
			else hi = mid;
		}
		return cues[lo - 1]?.s ?? 0;
	};
	/** What the look of a sentence's figures depends on besides its overlays. */
	function figuresIn(d, b, overlays) {
		const own = overlays.filter((o) => o.type === "character");
		if (own.length === 0) return null;
		return [
			own.map((o) => [
				d.characters?.[o.asset ?? ""]?.rev,
				since(d, o.asset, o.mood, b.start + (o.at ?? 0)),
				follows(d, o, b.start + (o.at ?? 0))
			]),
			d.stress?.filter((t) => t >= b.start - 1 && t <= b.end),
			(d.mouth ?? []).filter((c) => c.t >= b.start - 1 && c.t <= b.end)
		];
	}
	function overlaysScene(c, overlays, beat) {
		const beatDur = beat.end - beat.start;
		const r = rng(c.seed + 101);
		const parts = overlays.map((o, i) => overlayHTML(c, o, i, r, beat.start));
		const ticks = parts.some((p) => p.tick);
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
					const end = o.dur ? Math.min(at + o.dur, beatDur) : beatDur;
					idle(c, o, el, tl, at + .32, end);
					if (o.exit) leave(c, o.exit, el, tl, end);
					if (o.dur && at + o.dur < beatDur) tl.set(el, { autoAlpha: 0 }, at + o.dur);
				});
			},
			tick: ticks ? (root, t) => {
				overlays.forEach((o, i) => {
					const at = t - beat.start - (o.at ?? 0);
					if (!parts[i].tick || at < -.05 || o.dur && at > o.dur + .05) return;
					const el = root.querySelector(`[data-ov="${i}"]`);
					if (el) parts[i].tick?.(el, t);
				});
			} : void 0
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
	function arrive(c, enter, el, tl, at, rot) {
		const { w, h } = c.L;
		if (enter === "pop") return pop(el, tl, at, rot);
		tl.set(el, { rotation: rot }, at);
		const go = (from, duration, ease, to = {}) => tl.fromTo(el, from, {
			x: 0,
			y: 0,
			...to,
			duration,
			ease,
			immediateRender: false
		}, at);
		switch (enter) {
			case "left": return go({ x: -w }, .3, "power3.out");
			case "right": return go({ x: w }, .3, "power3.out");
			case "top": return go({ y: -h }, .3, "power3.out");
			case "bottom": return go({ y: h }, .3, "power3.out");
			case "drop": return go({
				y: -h,
				rotation: rot - 14
			}, .5, "bounce.out", { rotation: rot });
			case "slam": return go({
				scale: 2.6,
				opacity: 0
			}, .16, "power3.in", {
				scale: 1,
				opacity: 1
			});
			case "spin": return go({
				scale: .1,
				rotation: rot - 270
			}, .38, "back.out(1.5)", {
				scale: 1,
				rotation: rot
			});
			case "fade": return go({ opacity: 0 }, .3, "power3.out", { opacity: 1 });
		}
	}
	function leave(c, exit, el, tl, end) {
		const to = {
			left: { x: -c.L.w },
			right: { x: c.L.w },
			top: { y: -c.L.h },
			bottom: { y: c.L.h },
			pop: { scale: 0 },
			fade: { opacity: 0 }
		};
		if (to[exit]) tl.to(el, {
			...to[exit],
			duration: .18,
			ease: "power2.in"
		}, end - .18);
	}
	function idle(c, o, el, tl, from, end) {
		const box = el.querySelector(".ovk > *");
		const len = end - from;
		if (!o.move || !box || len <= .1) return;
		const s = c.L.scale;
		const swing = (a, b, half, ease = "sine.inOut") => tl.fromTo(box, a, {
			...b,
			duration: half,
			ease,
			yoyo: true,
			repeat: Math.ceil(len / half),
			immediateRender: false
		}, from);
		switch (o.move) {
			case "float": return swing({
				y: 0,
				rotation: 0
			}, {
				y: -16 * s,
				rotation: 1.5
			}, .9);
			case "bob": return swing({ y: 0 }, { y: -34 * s }, .24, "power2.out");
			case "wiggle": return swing({ rotation: -5 }, { rotation: 5 }, .13);
			case "shake": return swing({ x: -7 * s }, { x: 7 * s }, .04, "none");
			case "spin": return tl.fromTo(box, { rotation: 0 }, {
				rotation: len * 180,
				duration: len,
				ease: "none",
				immediateRender: false
			}, from);
			case "grow": return tl.fromTo(box, { scale: 1 }, {
				scale: 1.18,
				duration: len,
				ease: "none",
				immediateRender: false
			}, from);
		}
	}
	function overlayHTML(c, o, i, r, beatStart) {
		const L = c.L;
		const [x, y] = spot(L, o, i);
		const pos = `left:${x}%;top:${y}%`;
		const rot = o.rot ?? (o.type === "sticker" ? (r() * 2 - 1) * 4 : 0);
		const k = o.type === "image" || o.type === "character" ? 1 : (o.scale ?? 100) / 100;
		const wrap = (cls, inner, style = "") => `<div class="ov ${cls}" data-ov="${i}" style="${pos};${style}"><div class="ovk" style="transform:scale(${k})">${inner}</div></div>`;
		switch (o.type) {
			case "sticker": return {
				html: wrap(`stk stk-${o.style ?? "red"}`, `<span>${esc(o.text ?? "")}</span>`),
				animate: (el, tl, at) => pop(el, tl, at, rot)
			};
			case "text": {
				const css = [
					`font-size:${(o.size ?? 90) * L.scale}px`,
					`font-weight:${o.weight ?? 800}`,
					`color:${palette[o.color ?? "white"] ?? o.color}`,
					`text-align:${o.align ?? "center"}`,
					`width:${o.w ? `${o.w / 100 * L.w}px` : "max-content"}`,
					o.outline ? `-webkit-text-stroke:${Math.max(2, (o.size ?? 90) * .12) * L.scale}px ${palette[o.outline] ?? o.outline}` : "",
					o.fill ? `background:${palette[o.fill] ?? o.fill};padding:0.12em 0.32em;border-radius:0.12em` : ""
				];
				const enter = o.enter ?? "pop";
				return {
					html: wrap("txt", `<span style="${esc(css.filter(Boolean).join(";"))}">${esc(o.text ?? "")}</span>`),
					animate(el, tl, at) {
						arrive(c, enter, el, tl, at, rot);
					}
				};
			}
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
					html: wrap(`ov-img im-${o.style ?? "none"}`, mediaTag(c, o.asset, "ovm"), `width:${w}%`),
					animate(el, tl, at) {
						arrive(c, enter, el, tl, at, rot);
					}
				};
			}
			case "character": {
				const fig = c.doc.characters?.[o.asset ?? ""];
				if (!fig) return {
					html: "",
					animate() {}
				};
				const w = o.scale || (vertical(L) ? 62 : 32);
				const [, , vw, vh] = fig.view;
				const tall = w / 100 * L.w * (vh / vw) * 100 / L.h;
				const top = o.y || 101.5 - tall / 2;
				const left = o.x || (vertical(L) ? 50 : 21);
				const mood = o.mood ?? "explaining";
				const from = beatStart + (o.at ?? 0);
				const { there, inMood } = since(c.doc, o.asset, o.mood, from);
				const svg = figureSVG(fig, mood, Object.fromEntries(Object.entries(fig.urls ?? {}).map(([k, u]) => [k, c.url(u)])), `fig${Math.round(from * 1e3)}-${i}`);
				const next = follows(c.doc, o, from);
				return {
					html: `<div class="ov ov-figure" data-ov="${i}" style="left:${left}%;top:${top.toFixed(3)}%;width:${w}%"><div class="ovk"><div><div style="transform:scaleX(${o.flip ? -1 : 1})">${svg}</div></div></div></div>`,
					animate(el, tl, at) {
						arrive(c, there < from - .001 ? "none" : o.enter ?? "bottom", el, tl, at, o.rot ?? 0);
					},
					tick(el, t) {
						const s = el.querySelector(".figure");
						if (!s) return;
						poseFigure(s, fig, mood, Math.max(0, t - inMood), mouthAt(c.doc, t), t, {
							face: o.face,
							next: next && t >= next.from - GLANCE ? next : void 0,
							lift: stress(c.doc, t)
						});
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
	// src/renderer/sounds.ts
	var OUT = .06;
	var IN = .4;
	/** How loud the music is at t: 1, or less around a pause for a punchline. */
	function hushAt(cues, t) {
		let k = 1;
		for (const s of cues) {
			if (!s.hush) continue;
			const in0 = (t - (s.at - OUT)) / OUT;
			const out0 = (s.at + s.hush + IN - t) / IN;
			k *= 1 - Math.max(0, Math.min(1, in0, out0));
		}
		return k;
	}
	var SoundPlayer = class {
		cues;
		src;
		pool = /* @__PURE__ */ new Map();
		on = /* @__PURE__ */ new Map();
		constructor(cues, src) {
			this.cues = cues;
			this.src = src;
			this.load();
		}
		load() {
			for (const s of this.cues) if (s.url && !this.pool.has(s.url)) this.pool.set(s.url, [this.open(s.url)]);
		}
		open(url) {
			const a = new Audio(this.src(url));
			a.preload = "auto";
			return a;
		}
		set(cues) {
			this.stop();
			this.cues = cues;
			this.load();
		}
		/** Called on every frame while the video plays. */
		play(t) {
			this.cues.forEach((s, i) => {
				if (!s.url) return;
				const key = `${i}`;
				const now = this.on.get(key);
				const due = t >= s.at && t < s.at + s.len;
				if (due && !now) {
					const idle = this.pool.get(s.url)?.pop() ?? this.open(s.url);
					idle.volume = Math.max(0, Math.min(1, s.gain));
					const late = t - s.at;
					idle.currentTime = (s.from ?? 0) + (late > .08 ? late : 0);
					this.on.set(key, idle);
					idle.play().catch(() => {});
				} else if (!due && now) this.end(key, s.url);
			});
		}
		end(key, url) {
			const a = this.on.get(key);
			if (!a) return;
			a.pause();
			this.on.delete(key);
			this.pool.set(url, [...this.pool.get(url) ?? [], a]);
		}
		stop() {
			for (const key of [...this.on.keys()]) this.end(key, this.cues[Number(key)]?.url ?? "");
		}
		close() {
			this.stop();
			for (const list of this.pool.values()) for (const a of list) {
				a.removeAttribute("src");
				a.load();
			}
			this.pool.clear();
		}
	};
	// src/renderer/index.ts
	var mounts = 0;
	var AHEAD = 3;
	var BEHIND = 2;
	var KEEP = 40;
	function mount(host, first, opts) {
		let doc = first;
		const scope = `m${++mounts}`;
		const L = layoutFor(doc.width, doc.height);
		const url = (u) => /^(https?:|data:|blob:|\/)/.test(u) ? u : (opts.base ?? "") + u;
		const exporting = opts.mode === "export";
		const style = document.createElement("style");
		style.textContent = cssFor(scope, doc, L);
		const root = document.createElement("div");
		root.dataset.mr = scope;
		const layers = {
			back: document.createElement("div"),
			shot: document.createElement("div"),
			ovl: document.createElement("div")
		};
		root.append(layers.back, layers.shot, layers.ovl);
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
		const hindi = doc.fonts.devanagari;
		const heavy = doc.fonts.devanagariHeavy;
		if (hindi?.url && heavy?.url) {
			const posters = [
				"condensed",
				"comic",
				"comic2",
				"chunky"
			].map((role) => doc.fonts[role]?.family);
			for (const family of [...seen, ...Object.values(doc.fonts).map((f) => f.family)].filter((f, i, all) => f !== hindi.family && f !== heavy.family && all.indexOf(f) === i)) {
				const face = new FontFace(family, `url("${url(posters.includes(family) ? heavy.url : hindi.url)}")`, {
					weight: "100 900",
					display: "block",
					unicodeRange: "U+0900-097F, U+1CD0-1CF9, U+200C-200D, U+20B9, U+25CC, U+A8E0-A8FF"
				});
				document.fonts.add(face);
				faces.push(face);
			}
		}
		const pool = new ClipPool();
		const applyFont = (el, id, selectors) => {
			if (!id || !Object.hasOwn(doc.fonts, id)) return;
			const family = JSON.stringify(doc.fonts[id].family);
			if (selectors) for (const child of el.querySelectorAll(selectors)) child.style.fontFamily = family;
			else el.style.fontFamily = family;
		};
		const build = (layer, html, start, end, fill, t0) => {
			const el = document.createElement("div");
			el.className = layer;
			el.style.visibility = "hidden";
			el.innerHTML = html;
			layers[layer].append(el);
			const view = {
				el,
				start,
				end,
				tl: gsap.timeline({ paused: true }),
				videos: [],
				clips: []
			};
			fill(view);
			if (!exporting) for (const img of el.querySelectorAll("img")) img.decoding = "async";
			for (const c of el.querySelectorAll("canvas[data-clip]")) {
				const m = doc.media[c.dataset.clip ?? ""];
				if (m?.strip) {
					const loop = m.loop || layer === "back";
					view.clips.push(new Clip(pool, c, url(m.url), url(m.strip.url), {
						...m,
						loop
					}, t0));
				}
			}
			for (const v of el.querySelectorAll("video")) {
				const ref = {
					el: v,
					t0,
					from: Number(v.dataset.from ?? 0),
					loop: "loop" in v.dataset || v.loop || layer === "back",
					unmuted: false,
					want: null
				};
				v.loop = ref.loop;
				if (!exporting) {
					v.preload = "auto";
					v.addEventListener("error", () => {
						if (v.getAttribute("src")) opts.onError?.("A preview clip could not play. Check the media file and codec.");
					});
					const next = () => {
						const want = ref.want;
						ref.want = null;
						if (want !== null && Math.abs(v.currentTime - want) > .02) chase(ref, want);
					};
					v.addEventListener("seeked", next);
					v.addEventListener("loadedmetadata", next);
				}
				view.videos.push(ref);
			}
			return view;
		};
		function chase(r, want) {
			if (r.el.seeking || r.el.readyState === 0) r.want = want;
			else {
				r.want = null;
				if (Math.abs(r.el.currentTime - want) > .01) r.el.currentTime = want;
			}
		}
		function specsOf(d) {
			const backs = stretches(d).map(({ start, end, background: b }) => {
				const ctx = {
					doc: d,
					L,
					url,
					dur: end - start,
					seed: 0
				};
				return {
					key: JSON.stringify([
						start,
						end,
						b,
						b.asset ? d.media[b.asset] : null
					]),
					layer: "back",
					start,
					end,
					build: () => build("back", backdropHTML(ctx, b, start), start, end, () => {}, start)
				};
			});
			const shots = [];
			const overlays = [];
			let seed = 1;
			const files = (ids) => ids.map((id) => id ? d.media[id] : null);
			for (const b of d.beats) {
				const list = [{
					at: 0,
					visual: b.visual
				}, ...b.shots ?? []];
				list.forEach((sh, i) => {
					const start = b.start + sh.at;
					const end = i + 1 < list.length ? b.start + list[i + 1].at : b.end;
					const ctx = {
						doc: d,
						L,
						url,
						dur: end - start,
						start,
						seed: seed++
					};
					const v = sh.visual;
					const avatars = (v.cards ?? []).map((c) => c.avatar);
					const light = isLight(d, backgroundOf(d, v));
					shots.push({
						key: JSON.stringify([
							b.id,
							i,
							start,
							end,
							ctx.seed,
							v,
							light,
							files([
								v.asset,
								v.bg,
								v.vs,
								...avatars
							])
						]),
						layer: "shot",
						start,
						end,
						build: () => {
							const scene = shotScene(ctx, v);
							const view = build("shot", scene.html, start, end, (w) => {
								w.el.dataset.beat = b.id;
								if (light) w.el.classList.add("onlight");
								w.el.dataset.ref = `${b.id}:shot:${i}`;
								applyFont(w.el, v.typeface, ".title, .subtitle, .kinetic, .kw, .label, pre, .lang, .cnum, .clabel, .logoname");
								scene.animate((sel) => w.el.querySelector(sel), w.tl, (sel) => [...w.el.querySelectorAll(sel)]);
							}, start);
							const main = view.videos.find((r) => r.el.classList.contains("fg"));
							if (main) main.unmuted = v.muted === false;
							const clip = view.clips.find((c) => c.canvas.classList.contains("fg"));
							if (clip) clip.unmuted = v.muted === false;
							if (scene.tick) view.tick = (t) => scene.tick?.(view.el, t);
							return view;
						}
					});
				});
				const ovs = (b.overlays ?? []).map((o) => darkText(d, b, o) ? {
					...o,
					color: "#111111"
				} : o);
				if (ovs.length === 0) continue;
				const ctx = {
					doc: d,
					L,
					url,
					dur: b.end - b.start,
					seed: seed++
				};
				overlays.push({
					key: JSON.stringify([
						b.id,
						b.start,
						b.end,
						ctx.seed,
						ovs,
						files(ovs.map((o) => o.asset)),
						figuresIn(d, b, ovs)
					]),
					layer: "ovl",
					start: b.start,
					end: b.end,
					build: () => {
						const scene = overlaysScene(ctx, ovs, b);
						const view = build("ovl", scene.html, b.start, b.end, (w) => scene.animate((sel) => w.el.querySelector(sel), w.tl, (sel) => [...w.el.querySelectorAll(sel)]), b.start);
						if (scene.tick) view.tick = (t) => scene.tick?.(view.el, t);
						for (const el of view.el.querySelectorAll("[data-ov]")) {
							const index = Number(el.getAttribute("data-ov"));
							el.setAttribute("data-ref", `${b.id}:overlay:${index}`);
							if (el instanceof HTMLElement) applyFont(el, ovs[index]?.typeface, "span");
						}
						for (const r of view.videos) {
							const i = Number(r.el.closest("[data-ov]")?.dataset.ov ?? 0);
							r.t0 = b.start + (ovs[i]?.at ?? 0);
						}
						for (const c of view.clips) {
							const i = Number(c.canvas.closest("[data-ov]")?.dataset.ov ?? 0);
							c.t0 = b.start + (ovs[i]?.at ?? 0);
						}
						return view;
					}
				});
			}
			return {
				backs,
				shots,
				overlays
			};
		}
		let { backs, shots, overlays } = specsOf(doc);
		const live = /* @__PURE__ */ new Set();
		const viewOf = (s) => {
			if (!s.view) s.view = s.build();
			live.delete(s);
			live.add(s);
			return s.view;
		};
		const drop = (s) => {
			live.delete(s);
			const v = s.view;
			s.view = void 0;
			if (!v) return;
			v.tl.kill();
			for (const c of v.clips) c.release();
			for (const r of v.videos) {
				r.want = null;
				r.el.pause();
				r.el.removeAttribute("src");
				r.el.load();
			}
			v.el.remove();
		};
		const near = (list, t) => {
			const i = indexAt(list, t);
			return list.slice(Math.max(0, i - BEHIND), i + 1 + AHEAD);
		};
		let tidy = 0;
		const warm = () => {
			tidy = 0;
			const keep = [
				...near(shots, time),
				...near(overlays, time),
				...near(backs, time)
			];
			let spare = live.size - KEEP;
			for (const s of [...live]) {
				if (keep.includes(s) || activeSpecs.includes(s)) continue;
				if (spare-- > 0 || (s.view?.videos.length ?? 0) > 0) drop(s);
			}
			const next = keep.find((s) => !s.view);
			if (next) {
				viewOf(next);
				tidy = window.setTimeout(warm, 16);
			} else if (playing) {
				const i = indexAt(shots, time) + 1;
				for (const c of shots[i]?.view?.clips ?? []) c.prepare();
			}
		};
		const later = (ms) => {
			if (exporting) return;
			clearTimeout(tidy);
			tidy = window.setTimeout(warm, ms);
		};
		let band = null;
		let capLines = [];
		let lineEl = null;
		let wordEls = [];
		const setCaptions = () => {
			band?.remove();
			band = lineEl = null;
			wordEls = [];
			activeLine = void 0;
			activeWord = -1;
			capLines = doc.captions?.lines ?? [];
			if (!doc.captions) return;
			band = document.createElement("div");
			band.className = "band";
			root.append(band);
		};
		const showLine = (ln) => {
			lineEl?.remove();
			lineEl = null;
			wordEls = [];
			if (!ln || !band || !doc.captions) return;
			lineEl = document.createElement("div");
			lineEl.className = "line";
			applyFont(lineEl, doc.captions.style.typeface);
			lineEl.style.visibility = "visible";
			lineEl.innerHTML = ln.words.map((w) => `<span class="w">${esc(w.text)}</span>`).join(" ");
			band.append(lineEl);
			wordEls = [...lineEl.querySelectorAll(".w")];
		};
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
		const effects = exporting ? null : new SoundPlayer(doc.sounds ?? [], url);
		const seekMusic = (t) => {
			if (music && Number.isFinite(music.duration) && music.duration > 0) music.currentTime = t % music.duration;
		};
		music?.addEventListener("loadedmetadata", () => seekMusic(time));
		let time = 0;
		let playing = false;
		let raf = 0;
		let clock0 = 0;
		let voiceAt = 0;
		let holdUntil = 0;
		let audioTimer = 0;
		let restTimer = 0;
		const rest = () => {
			delete root.dataset.moving;
			if (!playing) for (const s of activeSpecs) for (const c of s.view?.clips ?? []) c.settle(time);
		};
		let activeSpecs = [];
		let activeLine;
		let activeWord = -1;
		setCaptions();
		function indexAt(entries, t) {
			let lo = 0;
			let hi = entries.length;
			while (lo < hi) {
				const mid = lo + hi >>> 1;
				if (entries[mid].start <= t) lo = mid + 1;
				else hi = mid;
			}
			return lo - 1;
		}
		function at(entries, t, includeEnd = false) {
			const entry = entries[indexAt(entries, t)];
			const last = doc.duration;
			return entry && (t < entry.end || includeEnd && entry.end === last && t === last) ? entry : void 0;
		}
		function draw(t) {
			time = t;
			const waits = [];
			const next = [
				at(backs, t, true),
				at(shots, t, true),
				at(overlays, t, true)
			].filter((v) => v !== void 0);
			const moved = next.length !== activeSpecs.length || next.some((s) => !activeSpecs.includes(s));
			for (const s of activeSpecs) {
				if (next.includes(s) || !s.view) continue;
				s.view.el.style.visibility = "hidden";
				for (const c of s.view.clips) c.release();
				for (const r of s.view.videos) {
					r.want = null;
					if (!r.el.paused) r.el.pause();
				}
			}
			for (const s of next) {
				const fresh = !s.view;
				const v = viewOf(s);
				if (fresh && exporting) {
					waits.push(...v.videos.map((r) => loaded(r.el)));
					waits.push(...[...v.el.querySelectorAll("img")].map((im) => im.decode().catch(() => {})));
				}
				if (fresh || !activeSpecs.includes(s)) v.el.style.visibility = "visible";
				v.tl.seek(t - v.start + 1e-4, false);
				v.tick?.(t);
				for (const c of v.clips) if (playing) c.play(t);
				else c.scrub(t);
				for (const r of v.videos) {
					if (t < r.t0) {
						if (!r.el.paused) r.el.pause();
						continue;
					}
					let want = r.from + (t - r.t0);
					if (r.loop && r.el.duration > 0) want %= r.el.duration;
					if (exporting) waits.push(loaded(r.el).then(() => {
						const d = r.el.duration;
						return seekVideo(r.el, r.loop && d > 0 ? (r.from + (t - r.t0)) % d : want);
					}));
					else if (playing) {
						r.el.muted = !r.unmuted;
						r.el.volume = .6;
						if (r.el.paused) {
							chase(r, want);
							r.el.play().catch(() => {});
						} else if (!r.el.seeking && Math.abs(r.el.currentTime - want) > .2) chase(r, want);
					} else {
						if (!r.el.paused) r.el.pause();
						chase(r, want);
					}
				}
			}
			activeSpecs = next;
			if (moved) {
				if (exporting) {
					for (const s of [...live]) if (!next.includes(s)) drop(s);
				} else later(playing ? 60 : 120);
			}
			if (doc.captions) {
				const line = at(capLines, t);
				const word = line?.words.findIndex((w) => t >= w.start && t < w.end) ?? -1;
				const st = doc.captions.style;
				if (line !== activeLine || word !== activeWord) {
					if (line !== activeLine) showLine(line);
					else if (wordEls[activeWord]) {
						wordEls[activeWord].style.color = st.fill;
						wordEls[activeWord].style.transform = "none";
					}
					const current = wordEls[word];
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
			const now = performance.now();
			if (narration && !narration.seeking && narration.currentTime !== voiceAt) {
				voiceAt = narration.currentTime;
				const off = voiceAt - (now - clock0) / 1e3;
				clock0 -= off * 1e3 * (holdUntil || Math.abs(off) > .12 ? 1 : .15);
				holdUntil = 0;
			} else if (holdUntil) {
				clock0 = now - time * 1e3;
				if (now > holdUntil) holdUntil = 0;
			}
			let t = Math.max(0, (now - clock0) / 1e3);
			if (t >= doc.duration) {
				t = doc.duration;
				draw(t);
				pause();
				return;
			}
			draw(t);
			effects?.play(t);
			if (music) music.volume = (doc.musicGain ?? .141254) * hushAt(doc.sounds ?? [], t);
			raf = requestAnimationFrame(tick);
		}
		function startVoice(t) {
			if (!narration) return;
			narration.currentTime = t;
			voiceAt = narration.currentTime;
			holdUntil = performance.now() + 600;
		}
		function pause() {
			playing = false;
			cancelAnimationFrame(raf);
			clearTimeout(restTimer);
			restTimer = window.setTimeout(rest, 60);
			narration?.pause();
			music?.pause();
			effects?.stop();
			player.onPlaying?.(false);
			for (const s of live) for (const c of s.view?.clips ?? []) c.video?.pause();
			for (const s of live) for (const r of s.view?.videos ?? []) r.el.pause();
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
				await Promise.all(draw(time));
			},
			update(next) {
				const base = (d) => JSON.stringify([
					d.width,
					d.height,
					d.colors,
					d.fonts,
					d.captions?.style,
					d.narration,
					d.music,
					!!d.captions
				]);
				if (exporting || base(doc) !== base(next)) return false;
				if (JSON.stringify(doc.sounds) !== JSON.stringify(next.sounds)) effects?.set(next.sounds ?? []);
				const lines = JSON.stringify(doc.captions?.lines) !== JSON.stringify(next.captions?.lines);
				doc = next;
				const fresh = specsOf(doc);
				const byKey = new Map([
					...fresh.backs,
					...fresh.shots,
					...fresh.overlays
				].map((s) => [s.layer + s.key, s]));
				const wasActive = activeSpecs;
				activeSpecs = [];
				for (const s of [...live]) {
					const same = byKey.get(s.layer + s.key);
					if (same && s.view) {
						same.view = s.view;
						live.delete(s);
						live.add(same);
						if (wasActive.includes(s)) activeSpecs.push(same);
					} else drop(s);
				}
				({backs, shots, overlays} = fresh);
				if (lines) setCaptions();
				if (narration) narration.volume = doc.narrationGain ?? 1;
				if (music) music.volume = doc.musicGain ?? .141254;
				draw(Math.min(time, doc.duration));
				later(60);
				clearTimeout(restTimer);
				restTimer = window.setTimeout(rest, 60);
				return true;
			},
			async seek(t) {
				t = Math.max(0, Math.min(t, doc.duration));
				clock0 = performance.now() - t * 1e3;
				if (!exporting) {
					if (!exporting) root.dataset.moving = "";
					clearTimeout(restTimer);
					restTimer = window.setTimeout(rest, 140);
					effects?.stop();
					if (playing) startVoice(t);
					clearTimeout(audioTimer);
					audioTimer = window.setTimeout(() => {
						if (playing) return;
						if (narration && Math.abs(narration.currentTime - time) > .1) narration.currentTime = time;
						seekMusic(time);
					}, 150);
				}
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
					startVoice(time);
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
				const from = root.getBoundingClientRect();
				const to = (host.parentElement ?? host).getBoundingClientRect();
				const k = exporting || !from.width ? 1 : to.width / from.width;
				const rect = (els) => {
					const rs = els.map((e) => e.getBoundingClientRect()).filter((r) => r.width > 0 || r.height > 0);
					if (rs.length === 0) return null;
					const l = Math.min(...rs.map((r) => r.left));
					const t = Math.min(...rs.map((r) => r.top));
					const w = Math.max(...rs.map((r) => r.right)) - l;
					const h = Math.max(...rs.map((r) => r.bottom)) - t;
					return new DOMRect(to.left + (l - from.left) * k, to.top + (t - from.top) * k, w * k, h * k);
				};
				for (const el of root.querySelectorAll(`[data-ref="${ref}"]`)) {
					if (getComputedStyle(el).visibility === "hidden") continue;
					if (el.tagName.toLowerCase() === "svg") return rect([...el.querySelectorAll("path")]);
					const stage = el.querySelector(":scope .place > .stage");
					if (stage) return rect([...stage.children]);
					return rect([el.querySelector(":scope > .ovk") ?? el]);
				}
				return null;
			},
			element(ref) {
				return root.querySelector(`[data-ref="${ref}"]`);
			},
			destroy() {
				playing = false;
				cancelAnimationFrame(raf);
				clearTimeout(tidy);
				clearTimeout(audioTimer);
				clearTimeout(restTimer);
				for (const a of [narration, music]) {
					a?.pause();
					a?.removeAttribute("src");
					a?.load();
				}
				effects?.close();
				for (const s of [...live]) drop(s);
				pool.close();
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
	exports.figureSVG = figureSVG;
	exports.mount = mount;
	exports.poseFigure = poseFigure;
	return exports;
})({});
