import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { toast } from "sonner";
import { api } from "./api";
import { AppsView } from "./components/AppsView";
import { LogPanel } from "./components/LogPanel";
import { PortsView } from "./components/PortsView";
import { TopBar, type Tab } from "./components/TopBar";
import { Toaster } from "./components/ui/sonner";
import { TooltipProvider } from "./components/ui/tooltip";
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
  const pendingRef = useRef(new Set<string>());
  const t = dicts[lang];

  useEffect(() => {
    document.documentElement.lang = lang;
    save("devberth.lang", lang);
  }, [lang]);
  useEffect(() => save("devberth.tab", tab), [tab]);

  const refresh = useCallback(async () => {
    try {
      setState(await api.state());
    } catch (e) {
      toast.error((e as Error).message, { id: "state" });
    }
  }, []);

  useEffect(() => {
    refresh();
    const timer = setInterval(() => !document.hidden && refresh(), POLL_MS);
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
          toast.error((e as Error).message);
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
    [pendingKeys, refresh],
  );

  const logUnit = state?.units.find((u) => u.id === logId) ?? null;

  return (
    <I18n.Provider value={t}>
      <TooltipProvider delayDuration={300}>
        <div className="min-h-screen">
          <TopBar
            state={state}
            tab={tab}
            onTab={setTab}
            query={query}
            onQuery={setQuery}
            onLang={() => setLang(lang === "ko" ? "en" : "ko")}
            actions={actions}
          />
          <main className="mx-auto max-w-6xl px-4 py-6" style={logId ? { paddingBottom: "calc(42vh + 24px)" } : undefined}>
            {!state ? (
              <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {[0, 1, 2].map((i) => (
                  <div key={i} className="h-40 animate-pulse rounded-xl border bg-muted/40" />
                ))}
              </div>
            ) : tab === "apps" ? (
              <AppsView state={state} query={query} actions={actions} />
            ) : (
              <PortsView state={state} query={query} actions={actions} />
            )}
          </main>
          {logId && <LogPanel id={logId} unit={logUnit} actions={actions} onClose={() => setLogId(null)} />}
          <Toaster position="bottom-right" />
        </div>
      </TooltipProvider>
    </I18n.Provider>
  );
}
