import { useState } from "react";
import { AppsView } from "./components/apps/AppsView";
import { LoadingGrid } from "./components/layout/LoadingGrid";
import { type Tab, TopBar } from "./components/layout/TopBar";
import { LogPanel } from "./components/logs/LogPanel";
import { PortsView } from "./components/ports/PortsView";
import { Toaster } from "./components/ui/sonner";
import { TooltipProvider } from "./components/ui/tooltip";
import { ActionsProvider } from "./hooks/actions";
import { useDevberthState } from "./hooks/useDevberthState";
import { usePersistentState } from "./hooks/usePersistentState";
import { useTheme } from "./hooks/useTheme";
import { dicts, I18n, type Lang } from "./i18n";

const defaultLang = (): Lang =>
  navigator.language.startsWith("ko") ? "ko" : "en";

export function App() {
  const [lang, setLang] = usePersistentState<Lang>(
    "devberth.lang",
    defaultLang,
  );
  const [tab, setTab] = usePersistentState<Tab>("devberth.tab", "apps");
  const [query, setQuery] = useState("");
  const [logId, setLogId] = useState<string | null>(null);
  const [theme, setTheme] = useTheme();
  const { state, refresh } = useDevberthState();

  const logUnit = state?.units.find((u) => u.id === logId) ?? null;

  return (
    <I18n.Provider value={dicts[lang]}>
      <TooltipProvider delayDuration={300}>
        <ActionsProvider refresh={refresh} openLog={setLogId}>
          <div className="min-h-screen">
            <TopBar
              state={state}
              tab={tab}
              onTab={setTab}
              query={query}
              onQuery={setQuery}
              onLang={() => setLang(lang === "ko" ? "en" : "ko")}
              theme={theme}
              onTheme={setTheme}
            />
            <main
              className="mx-auto max-w-6xl px-4 py-6"
              style={logId ? { paddingBottom: "calc(42vh + 24px)" } : undefined}
            >
              {!state ? (
                <LoadingGrid />
              ) : tab === "apps" ? (
                <AppsView state={state} query={query} />
              ) : (
                <PortsView state={state} query={query} />
              )}
            </main>
            {logId && (
              <LogPanel
                id={logId}
                unit={logUnit}
                onClose={() => setLogId(null)}
              />
            )}
            <Toaster position="bottom-right" theme={theme} />
          </div>
        </ActionsProvider>
      </TooltipProvider>
    </I18n.Provider>
  );
}
