import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { takeTokenFromHash } from "./api";
import { applySavedTheme } from "./hooks/useTheme";
import "./styles.css";

applySavedTheme();

takeTokenFromHash();

const root = document.getElementById("root");
if (!root) throw new Error("missing #root element");
createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
