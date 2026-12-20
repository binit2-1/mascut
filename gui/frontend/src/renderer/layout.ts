// Pixel zones for a frame size (see DESIGNS.md, "Layout zones"). Zones are
// designed at a base size per aspect ratio and scaled to the real frame, so
// one plan renders well at every preset (9:16, 16:9, 4:5, 1:1).

export interface Layout {
  w: number;
  h: number;
  scale: number; // real size / design size: multiply fixed pixel values by this
  stageTop: number;
  stageH: number;
  capTop: number;
  capH: number;
  title: number;
  keyword: number;
  emojiBig: number;
  codeFont: number;
  side: number;
  // Areas a platform's own UI may cover (buttons, captions, progress bar).
  // The editor draws them as guides; nothing important should sit there.
  safe: { top: number; right: number; bottom: number; left: number };
}

interface Design {
  w: number;
  h: number;
  stageTop: number;
  stageH: number;
  capTop: number;
  capH: number;
  title: number;
  keyword: number;
  emojiBig: number;
  codeFont: number;
  side: number;
  safe: Layout["safe"];
}

const designs: Record<"vertical" | "portrait" | "square" | "landscape", Design> = {
  // Shorts / Reels / TikTok: right-side buttons and a bottom caption area.
  vertical: {
    w: 1080,
    h: 1920,
    stageTop: 120,
    stageH: 1000,
    capTop: 1180,
    capH: 300,
    title: 120,
    keyword: 132,
    emojiBig: 320,
    codeFont: 44,
    side: 72,
    safe: { top: 120, right: 140, bottom: 380, left: 40 },
  },
  // Instagram feed 4:5.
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
    safe: { top: 60, right: 60, bottom: 120, left: 60 },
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
    safe: { top: 50, right: 50, bottom: 80, left: 50 },
  },
  // YouTube 16:9: the progress bar and controls at the bottom.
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
    safe: { top: 54, right: 96, bottom: 100, left: 96 },
  },
};

export function designFor(w: number, h: number): keyof typeof designs {
  const a = h / w;
  if (a >= 1.5) return "vertical";
  if (a >= 1.15) return "portrait";
  if (a >= 0.85) return "square";
  return "landscape";
}

export function layoutFor(w: number, h: number): Layout {
  const d = designs[designFor(w, h)];
  const s = Math.min(w / d.w, h / d.h);
  const px = (n: number) => Math.round(n * s);
  // Vertical zones stretch with the frame height; sizes scale with s.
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
      left: Math.round(d.safe.left * (w / d.w)),
    },
  };
}
