import { useEffect } from "react";
import { load } from "@/storage";
import { usePersistentState } from "./usePersistentState";

export type Theme = "system" | "light" | "dark";

const KEY = "devberth.theme";
const prefersDark = () =>
  window.matchMedia("(prefers-color-scheme: dark)").matches;

/**
 * Puts the theme on <html>: the `dark` class drives Tailwind's dark variant.
 * `systemDark` overrides the OS lookup (a change event knows the new value).
 */
export function applyTheme(theme: Theme, systemDark = prefersDark()) {
  const dark = theme === "dark" || (theme === "system" && systemDark);
  const root = document.documentElement;
  root.classList.toggle("dark", dark);
  root.style.colorScheme = dark ? "dark" : "light";
}

/** Applies the saved theme before the first render, so there is no flash. */
export function applySavedTheme() {
  applyTheme(load<Theme>(KEY, "system"));
}

/** The chosen theme, remembered per browser; "system" follows the OS live. */
export function useTheme() {
  const [theme, setTheme] = usePersistentState<Theme>(KEY, "system");

  useEffect(() => {
    applyTheme(theme);
    if (theme !== "system") return;
    const media = window.matchMedia("(prefers-color-scheme: dark)");
    // Read the new value from the event: re-querying here can still return
    // the previous state while the change is being dispatched.
    const onChange = (e: MediaQueryListEvent) =>
      applyTheme("system", e.matches);
    media.addEventListener("change", onChange);
    return () => media.removeEventListener("change", onChange);
  }, [theme]);

  return [theme, setTheme] as const;
}
