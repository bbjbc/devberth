import { useState } from "react";
import { AppsView } from "./components/apps/AppsView";
import { ErrorBoundary } from "./components/common/ErrorBoundary";
import { RenderError } from "./components/common/RenderError";
import { LoadingGrid } from "./components/layout/LoadingGrid";
import { OfflineCard } from "./components/layout/OfflineCard";
import { type Tab, TopBar } from "./components/layout/TopBar";
import { UpdateBanner } from "./components/layout/UpdateBanner";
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
  const { state, conn, refresh, markQuit } = useDevberthState();
  const offline = conn !== "ok";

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
              offline={offline}
              onQuit={markQuit}
            />
            <main
              className="mx-auto max-w-6xl px-4 py-6"
              style={
                logId && !offline
                  ? { paddingBottom: "calc(42vh + 24px)" }
                  : undefined
              }
            >
              {offline ? (
                <OfflineCard conn={conn} bind={state?.bind} />
              ) : !state ? (
                <LoadingGrid />
              ) : (
                <>
                  <UpdateBanner key={state.version} />
                  <ErrorBoundary
                    key={tab}
                    fallback={(error, reset) => (
                      <RenderError
                        title={dicts[lang].screenBroken}
                        error={error}
                        onRetry={reset}
                        className="mx-auto mt-10 max-w-md"
                      />
                    )}
                  >
                    {tab === "apps" ? (
                      <AppsView state={state} query={query} />
                    ) : (
                      <PortsView state={state} query={query} />
                    )}
                  </ErrorBoundary>
                </>
              )}
            </main>
            {logId && !offline && (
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
