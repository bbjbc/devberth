import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api } from "./api";
import { AppsView } from "./components/AppsView";
import { LogDrawer } from "./components/LogDrawer";
import { PortsView } from "./components/PortsView";
import { TopBar, type Tab } from "./components/TopBar";
import { Toasts, type Toast } from "./components/Toasts";
import { I18n, dicts, type Lang } from "./i18n";
import { load, save } from "./storage";
import type { State } from "./types";

const POLL_MS = 2500;

export interface Actions {
  /** Runs an action once at a time per key; errors become toasts; state refreshes after. */
  run: (key: string, fn: () => Promise<unknown>) => Promise<void>;
  pending: (key: string) => boolean;
  openLog: (id: string) => void;
  refresh: () => void;
}

export function App() {
  const [lang, setLang] = useState<Lang>(() =>
    load<Lang>("devberth.lang", navigator.language.startsWith("ko") ? "ko" : "en"),
  );
  const [tab, setTab] = useState<Tab>(() => load<Tab>("devberth.tab", "apps"));
  const [state, setState] = useState<State | null>(null);
  const [query, setQuery] = useState("");
  const [logId, setLogId] = useState<string | null>(null);
  const [pendingKeys, setPendingKeys] = useState<Set<string>>(new Set());
  const [toasts, setToasts] = useState<Toast[]>([]);
  const pendingRef = useRef(new Set<string>());
  const t = dicts[lang];

  useEffect(() => {
    document.documentElement.lang = lang;
    save("devberth.lang", lang);
  }, [lang]);
  useEffect(() => save("devberth.tab", tab), [tab]);

  const toast = useCallback((text: string) => {
    const id = Date.now() + Math.random();
    setToasts((ts) => [...ts.slice(-2), { id, text }]);
    setTimeout(() => setToasts((ts) => ts.filter((x) => x.id !== id)), 6000);
  }, []);

  const refresh = useCallback(async () => {
    try {
      setState(await api.state());
    } catch (e) {
      toast((e as Error).message);
    }
  }, [toast]);

  useEffect(() => {
    refresh();
    const timer = setInterval(() => {
      if (!document.hidden) refresh();
    }, POLL_MS);
    const onVisible = () => !document.hidden && refresh();
    document.addEventListener("visibilitychange", onVisible);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", onVisible);
    };
  }, [refresh]);

  const actions: Actions = useMemo(
    () => ({
      async run(key, fn) {
        if (pendingRef.current.has(key)) return;
        pendingRef.current.add(key);
        setPendingKeys(new Set(pendingRef.current));
        try {
          await fn();
        } catch (e) {
          toast((e as Error).message);
        } finally {
          pendingRef.current.delete(key);
          setPendingKeys(new Set(pendingRef.current));
          refresh();
        }
      },
      pending: (key) => pendingKeys.has(key),
      openLog: setLogId,
      refresh,
    }),
    [pendingKeys, refresh, toast],
  );

  const logUnit = state?.units.find((u) => u.id === logId) ?? null;

  return (
    <I18n.Provider value={t}>
      <div className="shell">
        <TopBar
          state={state}
          tab={tab}
          onTab={setTab}
          query={query}
          onQuery={setQuery}
          lang={lang}
          onLang={() => setLang(lang === "ko" ? "en" : "ko")}
          actions={actions}
        />
        <main className={logId ? "with-drawer" : ""}>
          {!state ? (
            <div className="loading" />
          ) : tab === "apps" ? (
            <AppsView state={state} query={query} actions={actions} />
          ) : (
            <PortsView state={state} query={query} actions={actions} />
          )}
        </main>
        {logId && <LogDrawer id={logId} unit={logUnit} actions={actions} onClose={() => setLogId(null)} />}
        <Toasts items={toasts} onDismiss={(id) => setToasts((ts) => ts.filter((x) => x.id !== id))} />
      </div>
    </I18n.Provider>
  );
}
