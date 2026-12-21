// Applies an app theme (themes/*.json) as semantic CSS custom properties.
// Components only ever use these variables, never palette names.
import { WindowSetBackgroundColour } from "../../wailsjs/runtime/runtime";

export type Colors = Record<string, string>;

const kebab = (s: string) => s.replace(/[A-Z]/g, (c) => `-${c.toLowerCase()}`);

export function applyTheme(colors: Colors, dark: boolean) {
  const root = document.documentElement;
  for (const [k, v] of Object.entries(colors)) {
    root.style.setProperty(`--${kebab(k)}`, v);
  }
  root.dataset.theme = dark ? "dark" : "light";
  root.style.colorScheme = dark ? "dark" : "light";
  // Keep the native window behind the web view in step (no flash on resize).
  const m = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})/i.exec(colors.bg ?? "");
  if (m) {
    try {
      WindowSetBackgroundColour(parseInt(m[1], 16), parseInt(m[2], 16), parseInt(m[3], 16), 255);
    } catch {
      // not running inside Wails (e.g. a plain browser): nothing to do
    }
  }
}

// Resolve a caption-style colour: "#hex" or a semantic key such as "highlight".
export function resolve(colors: Colors, v: string): string {
  if (!v || v.startsWith("#")) return v;
  return colors[v] ?? "#ff00ff";
}
