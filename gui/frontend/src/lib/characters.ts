// The saved characters, shared by the home screen, the create dialog and the
// editor. The Characters window itself is opened from any of them.
import { useEffect, useSyncExternalStore } from "react";
import type { Character } from "../renderer/character";
import { Api } from "./api";

export type Figure = Character & { urls?: Record<string, string> };
export type Mood = { id: string; name: string; about: string };

let list: Figure[] = [];
let moods: Mood[] = [];
let loaded = false;
let shown = false;
const listeners = new Set<() => void>();
const tell = () => {
  for (const f of listeners) f();
};
const listen = (f: () => void) => {
  listeners.add(f);
  return () => {
    listeners.delete(f);
  };
};

export const parse = (i: { data: string }) => JSON.parse(i.data) as Figure;

export async function loadCharacters() {
  loaded = true;
  const [found, all] = await Promise.all([Api.Characters(), Api.CharacterMoods()]);
  list = (found ?? []).map(parse);
  moods = all ?? [];
  tell();
}

export function useCharacters() {
  useEffect(() => {
    if (!loaded) loadCharacters().catch(() => {});
  }, []);
  return useSyncExternalStore(listen, () => list);
}
export const useMoods = () => useSyncExternalStore(listen, () => moods);

export const useCharactersOpen = () => useSyncExternalStore(listen, () => shown);
export function showCharacters(open = true) {
  shown = open;
  tell();
}
