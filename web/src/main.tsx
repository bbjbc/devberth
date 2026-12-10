import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { takeTokenFromHash } from "./api";
import { App } from "./App";
import "./styles.css";

takeTokenFromHash();
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
