import { FolderOpen, RefreshCw, Search, X } from "lucide-react";
import { useEffect, useRef } from "react";
import type { Actions } from "../App";
import { api } from "../api";
import { useT } from "../i18n";
import type { State } from "../types";
import { Folders } from "./Folders";
import { Popover } from "./Popover";

export type Tab = "apps" | "ports";

interface Props {
  state: State | null;
  tab: Tab;
  onTab: (t: Tab) => void;
  query: string;
  onQuery: (q: string) => void;
  lang: string;
  onLang: () => void;
  actions: Actions;
}

export function TopBar({ state, tab, onTab, query, onQuery, onLang, actions }: Props) {
  const t = useT();
  const input = useRef<HTMLInputElement>(null);
  const running = state?.units.filter((u) => u.alive).length ?? 0;
  const myPorts = state?.ports.filter((p) => p.mine).length ?? 0;

  // "/" jumps to the filter, Escape clears it.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const el = document.activeElement;
      const typing = el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement || el instanceof HTMLSelectElement;
      if (e.key === "/" && !typing) {
        e.preventDefault();
        input.current?.focus();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <header className="topbar">
      <div className="brand">
        <svg viewBox="0 0 16 16" width="18" height="18" aria-hidden>
          <rect width="16" height="16" rx="4" fill="var(--accent)" />
          <path
            d="M4.5 11.5V6.2c0-.4.4-.6.7-.4L8 7.8l2.8-2c.3-.2.7 0 .7.4v5.3"
            stroke="#fff"
            strokeWidth="1.6"
            strokeLinecap="round"
            strokeLinejoin="round"
            fill="none"
          />
        </svg>
        <span>devberth</span>
      </div>

      <nav className="tabs" role="tablist">
        <button role="tab" aria-selected={tab === "apps"} className={tab === "apps" ? "on" : ""} onClick={() => onTab("apps")}>
          {t.apps}
          {state && <span className="count">{running > 0 ? `${running}/${state.apps.length}` : state.apps.length}</span>}
        </button>
        <button role="tab" aria-selected={tab === "ports"} className={tab === "ports" ? "on" : ""} onClick={() => onTab("ports")}>
          {t.ports}
          {state && <span className="count">{myPorts}</span>}
        </button>
      </nav>

      <label className="search">
        <Search size={14} />
        <input
          ref={input}
          value={query}
          placeholder={tab === "apps" ? t.search : t.searchPorts}
          onChange={(e) => onQuery(e.target.value)}
          onKeyDown={(e) => e.key === "Escape" && (onQuery(""), e.currentTarget.blur())}
          spellCheck={false}
        />
        {query ? (
          <button className="icon xs" onClick={() => onQuery("")} aria-label="clear">
            <X size={12} />
          </button>
        ) : (
          <kbd>/</kbd>
        )}
      </label>

      <div className="tools">
        <button
          className="icon"
          title={t.rescan}
          aria-label={t.rescan}
          disabled={actions.pending("rescan")}
          onClick={() => actions.run("rescan", api.rescan)}
        >
          <RefreshCw size={15} className={actions.pending("rescan") ? "spin" : ""} />
        </button>
        <Popover
          align="end"
          trigger={(open, toggle) => (
            <button className={`icon ${open ? "on" : ""}`} title={t.folders} aria-label={t.folders} onClick={toggle}>
              <FolderOpen size={15} />
            </button>
          )}
        >
          {() => (
            <div className="folders-pop">
              <div className="pop-title">{t.folders}</div>
              <p className="hint">{t.foldersHint}</p>
              {state && <Folders roots={state.roots} actions={actions} />}
            </div>
          )}
        </Popover>
        <button className="text-btn" onClick={onLang} title={t.language} aria-label={t.language}>
          {t.langShort}
        </button>
      </div>
    </header>
  );
}
