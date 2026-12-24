import type { APIRoute } from "astro";

// Everybody may read the site, AI assistants by name too: some of them only
// look for their own line.
const AI = [
  "GPTBot",
  "OAI-SearchBot",
  "ChatGPT-User",
  "ClaudeBot",
  "Claude-User",
  "Claude-SearchBot",
  "PerplexityBot",
  "Perplexity-User",
  "Google-Extended",
  "Applebot-Extended",
  "CCBot",
];

export const GET: APIRoute = ({ site }) =>
  new Response(
    `${[...AI, "*"].map((a) => `User-agent: ${a}`).join("\n")}\nAllow: /\n\nSitemap: ${new URL("sitemap-index.xml", site)}\n`,
  );
