import { useCallback, useState } from "react";
import { load, save } from "../storage";

/** What the user last picked for an app, remembered per browser. */
export interface Pref {
  worktree?: string;
  toggles?: string[];
  /** "app:port" of the API to link, "" for none, undefined for "pick automatically". */
  link?: string;
  port?: number;
}

const KEY = "devberth.prefs";

export function usePrefs() {
  const [all, setAll] = useState<Record<string, Pref>>(() => load(KEY, {}));
  const get = useCallback((app: string): Pref => all[app] ?? {}, [all]);
  const set = useCallback((app: string, p: Pref) => {
    setAll((cur) => {
      const next = { ...cur, [app]: { ...cur[app], ...p } };
      save(KEY, next);
      return next;
    });
  }, []);
  return { get, set };
}
