// The video being made right now. It lives outside the screens, so you can
// leave the editor and come back while it goes on.
import { useSyncExternalStore } from "react";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { addStep, type Step } from "../components/ChainOfThought";
import { Api, errorText, type gui } from "./api";

export type Review = {
  stage: "script" | "shots";
  title: string;
  script?: string;
  words?: number;
  cost?: string;
  shots?: string;
  /** The character's moods, one line each: "- 1.2 **idea**: the words". */
  moods?: string;
  note?: string;
  /** Of a long video: how many parts are made like the one shown. */
  parts?: number;
};

export type Creation = {
  /** The project it goes into; empty until its folder exists. */
  dir: string;
  request: string;
  steps: Step[];
  startedAt: number;
  seconds?: number;
  running: boolean;
  /** What it needs to know, such as a link to an article it could not find. */
  question: string;
  /** What waits for approval, before anything is spent or downloaded. */
  review: Review | null;
  script: string;
  plan: { at: number; say: string; see: string }[];
  error: string;
  /** It adds a part to a video that was there already. */
  extends: boolean;
};

let current: Creation | null = null;
const listeners = new Set<() => void>();

function set(change: Partial<Creation>) {
  if (!current) return;
  current = { ...current, ...change };
  for (const f of listeners) f();
}

export const useCreation = () =>
  useSyncExternalStore(
    (f) => {
      listeners.add(f);
      return () => listeners.delete(f);
    },
    () => current,
  );

const readPlan = (text: string) =>
  text
    .split("\n")
    .filter(Boolean)
    .map((line) => {
      const [at, say, see] = line.split("\t");
      return { at: Number(at), say, see };
    });

/**
 * Starts a video. Resolves as soon as its project can be opened, which is long
 * before the video is done; rejects when it could not even start.
 */
export function startCreation(
  request: string,
  make: () => Promise<gui.ProjectInfo>,
  onProject: (p: gui.ProjectInfo) => void,
  into = "",
): Promise<void> {
  if (current?.running) return Promise.reject(new Error("Another video is still being made."));
  current = {
    dir: into,
    request,
    steps: [],
    startedAt: Date.now(),
    running: true,
    question: "",
    review: null,
    script: "",
    plan: [],
    error: "",
    extends: !!into,
  };
  set({});
  return new Promise((resolve, reject) => {
    if (into) resolve(); // the project is open: what happens shows there
    const off = EventsOn("create:event", (e: { kind: string; text: string }) => {
      if (e.kind === "project") {
        Api.OpenProject(e.text)
          .then((p) => {
            set({ dir: p.dir });
            onProject(p);
            resolve();
          })
          .catch(reject);
      } else if (e.kind === "ask") set({ question: e.text });
      else if (e.kind === "answered") set({ question: "" });
      else if (e.kind === "review") set({ review: JSON.parse(e.text) });
      else if (e.kind === "reviewed") set({ review: null });
      else if (e.kind === "script") set({ script: e.text });
      else if (e.kind === "plan") set({ plan: readPlan(e.text) });
      else set({ steps: addStep(current?.steps ?? [], e) });
    });
    make()
      .then(() => resolve())
      .catch((err) => {
        const message = errorText(err);
        const text = /context canceled|killed/.test(message) ? "Stopped." : message;
        set({ error: text });
        reject(new Error(text)); // no effect once the project is open
      })
      .finally(() => {
        off();
        set({
          running: false,
          question: "",
          review: null,
          seconds: Math.round((Date.now() - (current?.startedAt ?? 0)) / 1000),
        });
      });
  });
}

/** Adds a part to the open video. Resolves once it is on its way. */
export const startPart = (dir: string, part: gui.NewPart) =>
  startCreation(
    part.title || part.request || "Add my recording",
    () => Api.ExtendVideo(dir, part),
    () => {},
    dir,
  );

/** Goes on with a video or a part that was stopped. */
export const carryOn = (dir: string, engine: string) =>
  startCreation(
    "Carry on where it stopped",
    () => Api.CarryOn(dir, engine, localStorage.getItem("approve") !== "no"),
    () => {},
    dir,
  );
