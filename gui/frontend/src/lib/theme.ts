// Applies a Mascut theme (themes/*.json, the same files the video compiler
// uses) as semantic CSS custom properties. Components only ever use these
// variables, never palette names.
export type Colors = Record<string, string>;

const kebab = (s: string) => s.replace(/[A-Z]/g, (c) => `-${c.toLowerCase()}`);

export function applyTheme(colors: Colors, dark: boolean) {
  const root = document.documentElement;
  for (const [k, v] of Object.entries(colors)) {
    root.style.setProperty(`--${kebab(k)}`, v);
  }
  root.style.colorScheme = dark ? "dark" : "light";
}

// Resolve a caption-style colour: "#hex" or a semantic key such as "highlight".
export function resolve(colors: Colors, v: string): string {
  if (!v || v.startsWith("#")) return v;
  return colors[v] ?? "#ff00ff";
}
