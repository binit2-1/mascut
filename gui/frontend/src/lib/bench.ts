// The editor's speed test (scripts/bench/run.sh). It drives the real desktop
// app with pointer and key events, measures what a person would feel, and
// hands the numbers to Go. Loaded only when MASCUT_BENCH is set.
import { Api } from "./api";

// The next drawn frame. Twelve seconds without one means the window is covered.
const frame = () =>
  new Promise<number>((r, no) => {
    const t = setTimeout(() => no(new Error("no frame drawn for 12 s (window covered?)")), 12000);
    requestAnimationFrame((now) => {
      clearTimeout(t);
      r(now);
    });
  });
const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

async function until(ok: () => unknown, ms = 12000): Promise<number> {
  const t0 = performance.now();
  while (!ok()) {
    if (performance.now() - t0 > ms) throw new Error(`timed out: ${ok}`);
    await frame();
  }
  return performance.now() - t0;
}

function stats(xs: number[]) {
  const s = [...xs].sort((a, b) => a - b);
  const at = (p: number) => Math.round((s[Math.min(s.length - 1, Math.floor(p * s.length))] ?? 0) * 10) / 10;
  return { n: s.length, p50: at(0.5), p95: at(0.95), max: at(1) };
}

const root = () => document.querySelector<HTMLElement>("[data-mr]");
// Strips still waiting for their picture count as a late picture too.
const waiting = () =>
  [...(root()?.querySelectorAll("canvas[data-wait]") ?? [])].some(
    (c) => getComputedStyle(c).visibility === "visible",
  );
const visibleVideos = () =>
  [...(root()?.querySelectorAll("video") ?? [])].filter(
    (v) => getComputedStyle(v).visibility === "visible" && v.getAttribute("src"),
  );

function point(el: Element, type: string, x: number, y: number) {
  el.dispatchEvent(
    new PointerEvent(type, {
      bubbles: true,
      cancelable: true,
      clientX: x,
      clientY: y,
      button: 0,
      buttons: type === "pointerup" ? 0 : 1,
      pointerId: 1,
    }),
  );
}

// Drag across the ruler, one move per frame, and record how late frames are.
async function scrub(seconds: number, sweeps: number) {
  const ruler = document.querySelector(".tl-ruler") as HTMLElement;
  const view = (document.querySelector(".tl-scroll") as HTMLElement).getBoundingClientRect();
  const y = view.top + 8;
  const gaps: number[] = [];
  const handler: number[] = [];
  // How long the video picture is stuck behind the playhead: runs of frames
  // in which a visible clip is still seeking.
  const stuck: number[] = [];
  let since = 0;
  let behind = 0;
  point(ruler, "pointerdown", view.left + 2, y);
  const t0 = performance.now();
  let last = await frame();
  while (performance.now() - t0 < seconds * 1000) {
    const k = ((performance.now() - t0) / (seconds * 1000)) * sweeps;
    const saw = Math.abs(((k + 1) % 2) - 1);
    const a = performance.now();
    point(ruler, "pointermove", view.left + 2 + (1 - saw) * (view.width - 30), y);
    handler.push(performance.now() - a);
    const now = await frame();
    gaps.push(now - last);
    last = now;
    if (waiting() || visibleVideos().some((v) => v.seeking || v.readyState < 2)) {
      behind++;
      since ||= now;
    } else if (since) {
      stuck.push(now - since);
      since = 0;
    }
  }
  if (since) stuck.push(last - since);
  const release = performance.now();
  point(ruler, "pointerup", view.left + 40, y);
  await until(() => !waiting() && visibleVideos().every((v) => !v.seeking && v.readyState >= 2), 10000).catch(
    () => 0,
  );
  const settle = performance.now() - release;
  const total = gaps.reduce((s, g) => s + g, 0);
  return {
    fps: Math.round((gaps.length / total) * 10000) / 10,
    gap: stats(gaps),
    handler: stats(handler),
    stuck: stats(stuck),
    behind: `${Math.round((100 * behind) / gaps.length)}%`,
    settle: Math.round(settle),
  };
}

// Click separate places on the ruler; time until the right picture shows.
async function jumps(n: number) {
  const ruler = document.querySelector(".tl-ruler") as HTMLElement;
  const view = (document.querySelector(".tl-scroll") as HTMLElement).getBoundingClientRect();
  const out: number[] = [];
  for (let i = 0; i < n; i++) {
    const x = view.left + 5 + (((i * 37) % 97) / 97) * (view.width - 40);
    const t0 = performance.now();
    point(ruler, "pointerdown", x, view.top + 8);
    point(ruler, "pointerup", x, view.top + 8);
    await frame();
    await frame();
    await until(
      () => !waiting() && visibleVideos().every((v) => !v.seeking && v.readyState >= 2),
      5000,
    ).catch(() => 0);
    out.push(performance.now() - t0);
    await sleep(80);
  }
  return stats(out);
}

// Nudge an overlay by a frame: time until the timeline shows it, and until
// the preview has a drawn picture again.
async function edits(n: number) {
  const timeline: number[] = [];
  const preview: number[] = [];
  const block = () => document.querySelector<HTMLElement>(".tl-block.tl-overlays[data-primary]");
  const first = document.querySelector<HTMLElement>(".tl-block.tl-overlays");
  if (!first) return null;
  const r = first.getBoundingClientRect();
  point(first, "pointerdown", r.left + r.width / 2, r.top + 5);
  point(first, "pointerup", r.left + r.width / 2, r.top + 5);
  await until(block);
  // Park the playhead on the item, so the preview has something to change.
  const ruler = document.querySelector(".tl-ruler") as HTMLElement;
  point(ruler, "pointerdown", r.left + r.width / 2, ruler.getBoundingClientRect().top + 8);
  point(ruler, "pointerup", r.left + r.width / 2, ruler.getBoundingClientRect().top + 8);
  await sleep(600);
  for (let i = 0; i < n; i++) {
    void Api.BenchStage(`edit ${i + 1}`);
    const before = block()?.style.left;
    const oldRoot = root();
    let changed = false;
    const mo = new MutationObserver(() => {
      changed = true;
    });
    if (oldRoot) mo.observe(oldRoot, { subtree: true, childList: true, attributes: true });
    const t0 = performance.now();
    document.body.dispatchEvent(
      new KeyboardEvent("keydown", { key: i % 2 ? "ArrowLeft" : "ArrowRight", altKey: true, bubbles: true }),
    );
    await until(() => block() && block()?.style.left !== before, 15000);
    timeline.push(performance.now() - t0);
    await until(() => (root() && root() !== oldRoot) || changed, 15000);
    await frame();
    await until(
      () => !waiting() && visibleVideos().every((v) => !v.seeking && v.readyState >= 2),
      5000,
    ).catch(() => 0);
    preview.push(performance.now() - t0);
    mo.disconnect();
    await sleep(500);
  }
  return { timeline: stats(timeline), preview: stats(preview) };
}

async function playback(ms: number) {
  const gaps: number[] = [];
  document.querySelector<HTMLElement>(".mc-play")?.click();
  let last = await frame();
  const t0 = last;
  while (last - t0 < ms) {
    const now = await frame();
    gaps.push(now - last);
    last = now;
  }
  document.querySelector<HTMLElement>(".mc-play")?.click();
  return { gap: stats(gaps), dropped: gaps.filter((g) => g > 34).length };
}

export async function runBench() {
  const out: Record<string, unknown> = { agent: navigator.userAgent };
  const stage = (s: string) => Api.BenchStage(s);
  window.addEventListener("error", (e) => void stage(`page error: ${e.message}`));
  try {
    void stage(`start visible=${document.visibilityState} focus=${document.hasFocus()}`);
    await frame();
    void stage("first frame");
    // Do not probe VideoDecoder here: on WebKitGTK 2.54 isConfigSupported()
    // aborts the web process (six core dumps, 2026-12-22).
    await until(() => document.querySelector(".home, .workspace-header"));
    await sleep(500);
    void stage("open");
    const t0 = performance.now();
    if (!document.querySelector(".workspace-header"))
      [...document.querySelectorAll<HTMLElement>(".home-nav-item")]
        .find((b) => /editor/i.test(b.textContent ?? ""))
        ?.click();
    await until(() => root() && document.querySelector(".tl-ruler"));
    out.open = Math.round(performance.now() - t0);
    await sleep(3000);
    out.dom = {
      nodes: document.querySelectorAll("*").length,
      videos: document.querySelectorAll("video").length,
    };
    void stage("scrubSlow");
    out.scrubSlow = await scrub(4, 1);
    await sleep(500);
    void stage("scrubFast");
    out.scrubFast = await scrub(4, 8);
    await sleep(500);
    void stage("jumps");
    out.jumps = await jumps(24);
    void stage("edits");
    out.edits = await edits(6);
    void stage("playback");
    out.playback = await playback(3000);
    // Can a person get back to their projects?
    const back = document.querySelector<HTMLElement>("[data-back], .home-button");
    const r = back?.getBoundingClientRect();
    const top = r && document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
    out.back = { found: !!back, reachable: !!back && !!top && back.contains(top) };
    back?.click();
    await sleep(600);
    out.backWorks = !!document.querySelector(".home");
  } catch (e) {
    out.error = String(e);
  }
  await Api.BenchReport(JSON.stringify(out));
}
