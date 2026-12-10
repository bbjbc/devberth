import { ArrowUpRight, Square } from "lucide-react";
import { api } from "@/api";
import { IconTip } from "@/components/common/IconTip";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { TableCell, TableRow } from "@/components/ui/table";
import { useActions } from "@/hooks/actions";
import { useT } from "@/i18n";
import { cn } from "@/lib/utils";
import type { Port } from "@/types";

/** One listening port. Other people's ports show only account and number. */
export function PortRow({ port: p }: { port: Port }) {
  const t = useT();
  const actions = useActions();
  const unit = p.unit;

  return (
    <TableRow className={cn(!p.mine && "text-muted-foreground")}>
      <TableCell className="pl-4 font-mono font-medium tabular-nums">
        {p.port}
      </TableCell>
      <TableCell>
        {p.mine && p.name}
        {p.mine && p.pid ? (
          <span className="ml-1.5 text-xs text-muted-foreground tabular-nums">
            {p.pid}
          </span>
        ) : null}
      </TableCell>
      <TableCell>
        {unit && (
          <Badge variant="outline" className="gap-1.5 font-mono font-normal">
            <span className="size-1.5 rounded-full bg-success" />
            {unit.replace(/--(\d+)$/, ":$1")}
          </Badge>
        )}
      </TableCell>
      <TableCell className="hidden font-mono text-xs text-muted-foreground md:table-cell">
        {p.addr}
      </TableCell>
      <TableCell className="hidden text-muted-foreground md:table-cell">
        {p.user || "?"}
      </TableCell>
      <TableCell className="pr-3 text-right">
        <div className="flex justify-end">
          {p.mine && (
            <IconTip label={t.open}>
              <Button variant="ghost" size="icon-xs" asChild>
                <a
                  href={`http://${location.hostname}:${p.port}/`}
                  target="_blank"
                  rel="noopener"
                  aria-label={t.open}
                >
                  <ArrowUpRight />
                </a>
              </Button>
            </IconTip>
          )}
          {unit && (
            <IconTip label={t.stop}>
              <Button
                variant="ghost"
                size="icon-xs"
                aria-label={t.stop}
                onClick={() =>
                  actions.run(`down:${unit}`, () => api.down(unit))
                }
              >
                <Square className="fill-current" />
              </Button>
            </IconTip>
          )}
        </div>
      </TableCell>
    </TableRow>
  );
}
