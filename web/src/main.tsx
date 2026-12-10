import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { takeTokenFromHash } from "./api";
import { App } from "./App";
import "./styles.css";

// Follow the system light/dark setting.
const dark = window.matchMedia("(prefers-color-scheme: dark)");
const applyTheme = () => document.documentElement.classList.toggle("dark", dark.matches);
applyTheme();
dark.addEventListener("change", applyTheme);

takeTokenFromHash();
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
