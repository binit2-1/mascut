// Pixel zones for a frame size (see DESIGNS.md, "Layout zones").

export interface Layout {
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
}

export function layoutFor(w: number, h: number): Layout {
  if (w > h) {
    return {
      w,
      h,
      stageTop: 0,
      stageH: 820,
      capTop: 840,
      capH: 200,
      title: 120,
      keyword: 140,
      emojiBig: 260,
      codeFont: 54,
      side: 140,
    };
  }
  return {
    w,
    h,
    stageTop: 120,
    stageH: 1000,
    capTop: 1180,
    capH: 300,
    title: 120,
    keyword: 132,
    emojiBig: 320,
    codeFont: 44,
    side: 72,
  };
}
