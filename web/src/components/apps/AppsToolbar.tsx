import { Play } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/api";
import { Button } from "@/components/ui/button";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { useActions } from "@/hooks/actions";
import { useT } from "@/i18n";
import { unitKey } from "./launch";

export type AppFilter = "all" | "running";

interface Props {
  filter: AppFilter;
  onFilter: (f: AppFilter) => void;
  total: number;
  active: number;
  groups: Record<string, string[]>;
}

/** All / Running filter on the left, group launch buttons on the right. */
export function AppsToolbar({
  filter,
  onFilter,
  total,
  active,
  groups,
}: Props) {
  const t = useT();
  const actions = useActions();
  const entries = Object.entries(groups);

  const startGroup = (name: string) =>
    actions.run(`group:${name}`, async () => {
      const r = await api.upGroup(name);
      if (r.error) throw new Error(r.error);
      toast.success(`${name} · ${t.started}`, {
        description: r.units.map(unitKey).join(", "),
      });
    });

  return (
    <div className="flex flex-wrap items-center gap-2">
      <ToggleGroup
        type="single"
        variant="outline"
        size="sm"
        value={filter}
        onValueChange={(v) => v && onFilter(v as AppFilter)}
      >
        <ToggleGroupItem value="all" className="px-3">
          {t.allApps}
          <Count n={total} />
        </ToggleGroupItem>
        <ToggleGroupItem value="running" className="px-3">
          {t.runningOnly}
          <Count n={active} />
        </ToggleGroupItem>
      </ToggleGroup>

      {entries.length > 0 && (
        <div className="ml-auto flex flex-wrap items-center gap-2">
          <span className="text-xs text-muted-foreground">{t.groups}</span>
          {entries.map(([name, members]) => (
            <Button
              key={name}
              variant="outline"
              size="sm"
              title={members.join(", ")}
              disabled={actions.pending(`group:${name}`)}
              onClick={() => startGroup(name)}
            >
              <Play className="fill-current" />
              {name}
            </Button>
          ))}
        </div>
      )}
    </div>
  );
}

function Count({ n }: { n: number }) {
  return <span className="ml-1 text-muted-foreground tabular-nums">{n}</span>;
}
