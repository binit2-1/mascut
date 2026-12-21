import "@fontsource-variable/geist";
import "@fontsource-variable/geist-mono";
import React from "react";
import { createRoot } from "react-dom/client";
import App from "./App";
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
}
