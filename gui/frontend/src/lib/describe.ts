// Says an edit in plain words, for the changes an agent suggests.
import type { plan } from "./api";
import type { PPlan } from "./editor";

export const typeNames: Record<string, string> = {
  kinetic: "big text",
  keyword: "keyword",
  title: "title",
  image: "picture",
  clip: "clip",
  footage: "footage",
  screen: "screen recording",
  cutout: "cutout",
  cards: "cards",
  diagram: "diagram",
  counter: "counter",
  logo: "logo",
  plain: "empty stage",
  code: "code",
  emoji: "emoji",
  sticker: "sticker",
  nametag: "name tag",
  arrow: "arrow",
  pointer: "pointer",
  label: "label",
  text: "text",
};

const quote = (s?: string) => (s ? ` “${s.length > 40 ? `${s.slice(0, 39)}…` : s}”` : "");
const thing = (v?: { type?: string; text?: string; asset?: string }) =>
  `${typeNames[v?.type ?? ""] ?? "item"}${quote(v?.text || v?.asset)}`;

/** The item an edit is about, looked up in the plan as it is now. */
function target(p: PPlan | null, e: plan.Edit): string {
  const beat = p?.beats?.find((b) => b.id === e.ref?.beat);
  if (!beat) return "item";
  const i = e.ref.index ?? 0;
  if (e.ref.kind === "overlay") return thing(beat.overlays?.[i]);
  return thing(i === 0 ? beat.visual : beat.shots?.[i - 1]?.visual);
}

export function describeEdit(p: PPlan | null, e: plan.Edit): { text: string; at?: number } {
  const beat = p?.beats?.find((b) => b.id === e.ref?.beat);
  const value = e.value as unknown;
  switch (e.op) {
    case "insert":
      return { text: `Add ${thing(e.visual ?? e.overlay)}`, at: e.start };
    case "set":
      return {
        text:
          value && typeof value === "object" && "type" in value
            ? `Change ${target(p, e)} to ${thing(value as { type: string })}`
            : `Change ${e.field ? `the ${e.field} of ` : ""}${target(p, e)}`,
        at: beat?.start,
      };
    case "delete":
      return { text: `Remove ${target(p, e)}`, at: beat?.start };
    case "split":
      return { text: "Split the clip", at: e.t };
    case "move":
      return { text: `Move ${target(p, e)}`, at: e.start };
    case "trim":
      return { text: `Change the length of ${target(p, e)}`, at: e.start };
    case "mark":
      return { text: `Add a marker${quote(typeof value === "string" ? value : "")}`, at: e.t };
    case "background":
      return { text: "Change the background of the whole video" };
    case "mix":
      return { text: "Change the sound levels" };
    default:
      return { text: `Change ${target(p, e)}`, at: beat?.start };
  }
}
