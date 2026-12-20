// A tiny, language-agnostic syntax colourer: comments, strings, numbers and
// common keywords. Good enough for 5-line explainer snippets.

const keywords = new Set(
  `fn let mut const var func function return if else for while loop match
  struct enum impl trait pub use mod import from export default class new type interface package
  async await go defer chan select switch case break continue true false nil null None True False
  def self this in of try catch throw where as static void int string bool`.split(/\s+/),
);

export function esc(s: string): string {
  return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&#34;");
}

const isWord = (c: string) => /[A-Za-z0-9_]/.test(c);

export function highlight(line: string): string {
  let out = "";
  let i = 0;
  while (i < line.length) {
    const c = line[i];
    if (line.startsWith("//", i) || c === "#") {
      return `${out}<span class="tok-c">${esc(line.slice(i))}</span>`;
    }
    if (c === '"' || c === "'" || c === "`") {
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
