import { ArrowUpRight, Square } from "lucide-react";
import { useState } from "react";
import type { Actions } from "@/App";
import { api } from "@/api";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { useT } from "@/i18n";
import { cn } from "@/lib/utils";
import { load, save } from "@/storage";
import type { State } from "@/types";
import { IconTip } from "./TopBar";

export function PortsView({ state, query, actions }: { state: State; query: string; actions: Actions }) {
  const t = useT();
  const [all, setAll] = useState(() => load("devberth.allPorts", false));
  const q = query.trim().toLowerCase();
  const mine = state.ports.filter((p) => p.mine).length;
  const rows = state.ports
    .filter((p) => all || p.mine)
    .filter((p) => !q || [String(p.port), p.name ?? "", p.user ?? "", p.unit ?? "", p.addr].some((s) => s.toLowerCase().includes(q)))
    .sort((a, b) => Number(!!b.unit) - Number(!!a.unit) || a.port - b.port);

  return (
    <div className="space-y-4">
      <ToggleGroup
        type="single"
        variant="outline"
        size="sm"
        value={all ? "all" : "mine"}
        onValueChange={(v) => {
          if (!v) return;
          setAll(v === "all");
          save("devberth.allPorts", v === "all");
        }}
      >
        <ToggleGroupItem value="mine" className="px-3">
          {t.mine}
          <span className="ml-1 text-muted-foreground tabular-nums">{mine}</span>
        </ToggleGroupItem>
        <ToggleGroupItem value="all" className="px-3">
          {t.all}
          <span className="ml-1 text-muted-foreground tabular-nums">{state.ports.length}</span>
        </ToggleGroupItem>
      </ToggleGroup>

      <Card className="gap-0 overflow-hidden py-0">
        {rows.length === 0 ? (
          <div className="py-16 text-center text-sm text-muted-foreground">{q ? t.noMatch : t.nothingListening}</div>
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="bg-muted/40 hover:bg-muted/40">
                <TableHead className="w-24 pl-4">{t.port}</TableHead>
                <TableHead>{t.process}</TableHead>
                <TableHead>{t.server}</TableHead>
                <TableHead className="hidden md:table-cell">{t.address}</TableHead>
                <TableHead className="hidden md:table-cell">{t.user}</TableHead>
                <TableHead className="w-20" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((p) => (
                <TableRow key={`${p.port}-${p.pid ?? p.user}`} className={cn(!p.mine && "text-muted-foreground")}>
                  <TableCell className="pl-4 font-mono font-medium tabular-nums">{p.port}</TableCell>
                  <TableCell>
                    {p.mine && p.name}
                    {p.mine && p.pid ? <span className="ml-1.5 text-xs text-muted-foreground tabular-nums">{p.pid}</span> : null}
                  </TableCell>
                  <TableCell>
                    {p.unit && (
                      <Badge variant="outline" className="gap-1.5 font-mono font-normal">
                        <span className="size-1.5 rounded-full bg-success" />
                        {p.unit.replace(/--(\d+)$/, ":$1")}
                      </Badge>
                    )}
                  </TableCell>
                  <TableCell className="hidden font-mono text-xs text-muted-foreground md:table-cell">{p.addr}</TableCell>
                  <TableCell className="hidden text-muted-foreground md:table-cell">{p.user || "?"}</TableCell>
                  <TableCell className="pr-3 text-right">
                    <div className="flex justify-end">
                      {p.mine && (
                        <IconTip label={t.open}>
                          <Button variant="ghost" size="icon-xs" asChild>
                            <a href={`http://${location.hostname}:${p.port}/`} target="_blank" rel="noopener" aria-label={t.open}>
                              <ArrowUpRight />
                            </a>
                          </Button>
                        </IconTip>
                      )}
                      {p.unit && (
                        <IconTip label={t.stop}>
                          <Button variant="ghost" size="icon-xs" onClick={() => actions.run(`down:${p.unit}`, () => api.down(p.unit!))} aria-label={t.stop}>
                            <Square className="fill-current" />
                          </Button>
                        </IconTip>
                      )}
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </Card>
    </div>
  );
}
