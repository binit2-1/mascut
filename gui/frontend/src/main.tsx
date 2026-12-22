import "@fontsource-variable/geist";
import "@fontsource-variable/geist-mono";
import React from "react";
import { createRoot } from "react-dom/client";
import App from "./App";
import { Api } from "./lib/api";
import "./shadcn.css";
import "./styles.css";
import "./home.css";
import "./workspace.css";

const el = document.getElementById("root");
if (el) {
  createRoot(el).render(
    <React.StrictMode>
      <App />
    </React.StrictMode>,
  );
  // The speed test drives the app itself (scripts/bench/run.sh).
  void Api.BenchMode()
    .then(async (on) => {
      if (on) await (await import("./lib/bench")).runBench();
    })
    .catch(() => {});
}
