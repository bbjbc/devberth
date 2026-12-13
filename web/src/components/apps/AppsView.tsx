import { useMemo } from "react";
import { ErrorBoundary } from "@/components/common/ErrorBoundary";
import { RenderError } from "@/components/common/RenderError";
import { usePersistentState } from "@/hooks/usePersistentState";
import { useT } from "@/i18n";
import type { App, State } from "@/types";
import { AppCard } from "./AppCard";
import { type AppFilter, AppsToolbar } from "./AppsToolbar";
import { NoAppsCard } from "./NoAppsCard";
import { usePrefs } from "./prefs";

function matches(app: App, q: string) {
  if (!q) return true;
  const fields = [
    app.name,
    app.repo,
    app.label,
    app.relDir,
    ...app.worktrees.map((w) => w.name),
  ];
  return fields.some((s) => s.toLowerCase().includes(q));
}

export function AppsView({ state, query }: { state: State; query: string }) {
  const t = useT();
  const prefs = usePrefs();
  const [filter, setFilter] = usePersistentState<AppFilter>(
    "devberth.filter",
    "all",
  );
  const q = query.trim().toLowerCase();

  // Apps with something to look at: running, starting or just failed.
  const active = useMemo(
    () =>
      new Set(
        state.units
          .filter((u) => u.alive || u.status === "failed")
          .map((u) => u.app),
      ),
    [state.units],
  );

  // Active apps first, then the rest in scan order.
  const apps = useMemo(
    () =>
      state.apps
        .filter((a) => matches(a, q))
        .filter((a) => filter === "all" || active.has(a.name))
        .sort(
          (x, y) => Number(active.has(y.name)) - Number(active.has(x.name)),
        ),
    [state.apps, q, filter, active],
  );

  const apiUnits = useMemo(() => {
    const apis = new Set(
      state.apps.filter((a) => a.kind === "api").map((a) => a.name),
    );
    return state.units.filter((u) => u.alive && apis.has(u.app));
  }, [state.apps, state.units]);

  if (state.roots.length === 0 || state.apps.length === 0) {
    return <NoAppsCard state={state} />;
  }

  return (
    <div className="space-y-4">
      {state.errors?.length ? (
        <div className="rounded-lg border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm text-destructive">
          {state.errors.map((e) => (
            <div key={e}>{e}</div>
          ))}
        </div>
      ) : null}

      <AppsToolbar
        filter={filter}
        onFilter={setFilter}
        total={state.apps.length}
        active={active.size}
        groups={state.groups ?? {}}
      />

      {apps.length === 0 ? (
        <div className="rounded-xl border border-dashed py-16 text-center text-sm text-muted-foreground">
          {filter === "running" && !q ? t.noRunning : t.noMatch}
        </div>
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {apps.map((a) => (
            // One card that cannot render must not take the others with it.
            <ErrorBoundary
              key={a.name}
              fallback={(error, reset) => (
                <RenderError
                  title={t.cardBroken(a.name)}
                  error={error}
                  onRetry={reset}
                />
              )}
            >
              <AppCard
                app={a}
                units={state.units.filter((u) => u.app === a.name)}
                apiUnits={apiUnits}
                roots={state.roots}
                bind={state.bind}
                pref={prefs.get(a.name)}
                setPref={(p) => prefs.set(a.name, p)}
              />
            </ErrorBoundary>
          ))}
        </div>
      )}
    </div>
  );
}
