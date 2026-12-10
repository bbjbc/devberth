import { FolderSearch, Play } from "lucide-react";
import { useMemo, useState } from "react";
import { toast } from "sonner";
import type { Actions } from "@/App";
import { api } from "@/api";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { useT } from "@/i18n";
import { load, save } from "@/storage";
import type { App, State } from "@/types";
import { AppCard } from "./AppCard";
import { Folders } from "./Folders";
import { usePrefs } from "./prefs";

type Filter = "all" | "running";

export function AppsView({ state, query, actions }: { state: State; query: string; actions: Actions }) {
  const t = useT();
  const prefs = usePrefs();
  const [filter, setFilter] = useState<Filter>(() => load<Filter>("devberth.filter", "all"));
  const q = query.trim().toLowerCase();

  const liveApps = useMemo(() => new Set(state.units.filter((u) => u.alive || u.status === "failed").map((u) => u.app)), [state.units]);
  const apps = useMemo(() => {
    const match = (a: App) =>
      !q || [a.name, a.repo, a.label, a.relDir, ...a.worktrees.map((w) => w.name)].some((s) => s.toLowerCase().includes(q));
    // Running apps first, then the rest in scan order.
    return state.apps
      .filter((a) => match(a) && (filter === "all" || liveApps.has(a.name)))
      .sort((x, y) => Number(liveApps.has(y.name)) - Number(liveApps.has(x.name)));
  }, [state.apps, q, filter, liveApps]);

  if (state.roots.length === 0 || state.apps.length === 0) {
    const first = state.roots.length === 0;
    return (
      <Card className="mx-auto mt-10 max-w-md gap-0 p-8">
        <div className="mb-4 grid size-10 place-items-center rounded-full bg-muted">
          <FolderSearch className="size-5 text-muted-foreground" />
        </div>
        <h2 className="text-lg font-semibold tracking-tight">{first ? t.welcomeTitle : t.noAppsTitle}</h2>
        <p className="mt-1 mb-6 text-sm text-muted-foreground">{first ? t.welcomeBody : t.noAppsBody}</p>
        <Folders state={state} actions={actions} large />
      </Card>
    );
  }

  const groups = Object.entries(state.groups ?? {});
  const apiUnits = state.units.filter((u) => u.alive && state.apps.find((a) => a.name === u.app)?.kind === "api");
  const runningCount = liveApps.size;

  return (
    <div className="space-y-4">
      {state.errors?.length ? (
        <div className="rounded-lg border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm text-destructive">
          {state.errors.map((e) => (
            <div key={e}>{e}</div>
          ))}
        </div>
      ) : null}

      <div className="flex flex-wrap items-center gap-2">
        <ToggleGroup
          type="single"
          variant="outline"
          size="sm"
          value={filter}
          onValueChange={(v) => {
            if (!v) return;
            setFilter(v as Filter);
            save("devberth.filter", v);
          }}
        >
          <ToggleGroupItem value="all" className="px-3">
            {t.allApps}
            <span className="ml-1 text-muted-foreground tabular-nums">{state.apps.length}</span>
          </ToggleGroupItem>
          <ToggleGroupItem value="running" className="px-3">
            {t.runningOnly}
            <span className="ml-1 text-muted-foreground tabular-nums">{runningCount}</span>
          </ToggleGroupItem>
        </ToggleGroup>

        {groups.length > 0 && (
          <div className="ml-auto flex flex-wrap items-center gap-2">
            <span className="text-xs text-muted-foreground">{t.groups}</span>
            {groups.map(([name, members]) => (
              <Button
                key={name}
                variant="outline"
                size="sm"
                title={members.join(", ")}
                disabled={actions.pending(`group:${name}`)}
                onClick={() =>
                  actions.run(`group:${name}`, async () => {
                    const r = await api.upGroup(name);
                    if (r.error) throw new Error(r.error);
                    toast.success(`${name} · ${t.started}`, { description: r.units.map((u) => `${u.app}:${u.port}`).join(", ") });
                  })
                }
              >
                <Play className="fill-current" />
                {name}
              </Button>
            ))}
          </div>
        )}
      </div>

      {apps.length === 0 ? (
        <div className="rounded-xl border border-dashed py-16 text-center text-sm text-muted-foreground">
          {filter === "running" && !q ? t.noRunning : t.noMatch}
        </div>
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {apps.map((a) => (
            <AppCard
              key={a.name}
              roots={state.roots}
              app={a}
              units={state.units.filter((u) => u.app === a.name)}
              apiUnits={apiUnits}
              bind={state.bind}
              pref={prefs.get(a.name)}
              setPref={(p) => prefs.set(a.name, p)}
              actions={actions}
            />
          ))}
        </div>
      )}
    </div>
  );
}
