import { useMemo } from "react";
import { Card } from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { usePersistentState } from "@/hooks/usePersistentState";
import { useT } from "@/i18n";
import type { Port, State } from "@/types";
import { PortRow } from "./PortRow";

function matches(p: Port, q: string) {
  if (!q) return true;
  const fields = [String(p.port), p.name ?? "", p.user ?? "", p.unit ?? ""];
  return [...fields, p.addr].some((s) => s.toLowerCase().includes(q));
}

export function PortsView({ state, query }: { state: State; query: string }) {
  const t = useT();
  const [all, setAll] = usePersistentState("devberth.allPorts", false);
  const q = query.trim().toLowerCase();
  const mine = state.ports.filter((p) => p.mine).length;

  // devberth's own servers first, then by port.
  const rows = useMemo(
    () =>
      state.ports
        .filter((p) => (all || p.mine) && matches(p, q))
        .sort((a, b) => Number(!!b.unit) - Number(!!a.unit) || a.port - b.port),
    [state.ports, all, q],
  );

  return (
    <div className="space-y-4">
      <ToggleGroup
        type="single"
        variant="outline"
        size="sm"
        value={all ? "all" : "mine"}
        onValueChange={(v) => v && setAll(v === "all")}
      >
        <ToggleGroupItem value="mine" className="px-3">
          {t.mine}
          <span className="ml-1 text-muted-foreground tabular-nums">
            {mine}
          </span>
        </ToggleGroupItem>
        <ToggleGroupItem value="all" className="px-3">
          {t.all}
          <span className="ml-1 text-muted-foreground tabular-nums">
            {state.ports.length}
          </span>
        </ToggleGroupItem>
      </ToggleGroup>

      <Card className="gap-0 overflow-hidden py-0">
        {rows.length === 0 ? (
          <div className="py-16 text-center text-sm text-muted-foreground">
            {q ? t.noMatch : t.nothingListening}
          </div>
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="bg-muted/40 hover:bg-muted/40">
                <TableHead className="w-24 pl-4">{t.port}</TableHead>
                <TableHead>{t.process}</TableHead>
                <TableHead>{t.server}</TableHead>
                <TableHead className="hidden md:table-cell">
                  {t.address}
                </TableHead>
                <TableHead className="hidden md:table-cell">{t.user}</TableHead>
                <TableHead className="w-20" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((p) => (
                <PortRow key={`${p.port}-${p.pid ?? p.user}`} port={p} />
              ))}
            </TableBody>
          </Table>
        )}
      </Card>
    </div>
  );
}
