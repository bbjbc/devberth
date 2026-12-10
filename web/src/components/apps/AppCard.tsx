import { StatusDot } from "@/components/common/StatusDot";
import { Badge } from "@/components/ui/badge";
import { Card } from "@/components/ui/card";
import { relativeToRoots } from "@/lib/paths";
import type { App, Unit } from "@/types";
import { AppOptions } from "./AppOptions";
import { appStatus, resolveLaunch } from "./launch";
import type { Pref } from "./prefs";
import { StartBar } from "./StartBar";
import { UnitRow } from "./UnitRow";

interface Props {
  app: App;
  units: Unit[];
  apiUnits: Unit[];
  roots: string[];
  bind: string;
  pref: Pref;
  setPref: (p: Pref) => void;
}

export function AppCard({
  app,
  units,
  apiUnits,
  roots,
  bind,
  pref,
  setPref,
}: Props) {
  const launch = resolveLaunch(app, apiUnits, pref);
  const dir = launch.worktree?.dir ?? app.repoRoot;

  return (
    <Card className="gap-0 overflow-hidden py-0">
      <div className="flex items-start gap-3 px-4 pt-4 pb-3">
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <StatusDot status={appStatus(units)} />
            <h3 className="truncate text-sm font-semibold" title={app.name}>
              {app.name}
            </h3>
          </div>
          <p
            className="mt-1 truncate pl-4 text-xs text-muted-foreground"
            title={dir}
          >
            {relativeToRoots(dir, roots)}
          </p>
        </div>
        <Badge variant="secondary" className="shrink-0 font-normal">
          {app.label}
        </Badge>
      </div>

      <AppOptions app={app} launch={launch} setPref={setPref} />

      {units.length > 0 && (
        <ul className="border-t px-2 py-1.5">
          {units.map((u) => (
            <UnitRow
              key={u.id}
              unit={u}
              showWorktree={app.worktrees.length > 1}
            />
          ))}
        </ul>
      )}

      <StartBar app={app} launch={launch} bind={bind} setPref={setPref} />
    </Card>
  );
}
