import { resolve } from "node:path";
import { defineConfig } from "vite";

// Builds the renderer as one script for the export page (see
// internal/compile/studio). Output is committed so `go build` works without
// Node; `make renderer` rebuilds it.
export default defineConfig({
  build: {
    outDir: resolve(__dirname, "../../assets/renderer"),
    emptyOutDir: true,
    minify: false,
    lib: {
      entry: resolve(__dirname, "src/renderer/index.ts"),
      name: "MascutRender",
      formats: ["iife"],
      fileName: () => "mascut-render.js",
    },
  },
});
