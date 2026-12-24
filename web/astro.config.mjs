import react from "@astrojs/react";
import sitemap from "@astrojs/sitemap";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "astro/config";

// The site's final address. Set SITE_URL when building, or change it here
// once the domain is chosen: canonical links, the sitemap, robots.txt,
// llms.txt and the structured data all follow it.
const site = process.env.SITE_URL ?? "https://mascut.example";

export default defineConfig({
  site,
  output: "static",
  trailingSlash: "never",
  build: { format: "file", inlineStylesheets: "always" },
  integrations: [react(), sitemap()],
  vite: { plugins: [tailwindcss()] },
});
