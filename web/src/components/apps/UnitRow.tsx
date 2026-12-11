import { ArrowUpRight, ScrollText, Square, X } from "lucide-react";
import { toast } from "sonner";
import { api } from "@/api";
import { IconTip } from "@/components/common/IconTip";
import { StatusDot } from "@/components/common/StatusDot";
import { Button } from "@/components/ui/button";
import { useActions } from "@/hooks/actions";
import { useT } from "@/i18n";
import { cn } from "@/lib/utils";
import type { Unit } from "@/types";
import { unitKey } from "./launch";

/** One running (or finished) server inside an app card. */
export function UnitRow({
  unit: u,
  showWorktree,
}: {
  unit: Unit;
  showWorktree: boolean;
}) {
  const t = useT();
  const actions = useActions();
  const stopping = actions.pending(`down:${u.id}`);
  const failed = u.status === "failed" || u.status === "dead";
  const noPort = u.status === "no-port";
  const extra = [showWorktree ? u.worktree : "", ...(u.toggles ?? [])]
    .filter(Boolean)
    .join(" · ");

  const stop = () =>
    actions.run(`down:${u.id}`, async () => {
      await api.down(u.id);
      if (u.alive) toast(`${unitKey(u)} · ${t.stopped}`);
    });

  return (
    <li
      className={cn(
        "group flex h-8 items-center gap-2 rounded-md px-2 text-sm hover:bg-muted/60",
        stopping && "opacity-50",
      )}
    >
      <button
        type="button"
        className="flex min-w-0 flex-1 items-center gap-2 text-left"
        onClick={() => actions.openLog(u.id)}
        title={noPort ? t.noPortHint : u.state.error || u.cmd}
      >
        <StatusDot status={u.status} />
        <span className="font-mono text-xs font-medium tabular-nums">
          :{u.port}
        </span>
        {extra && (
          <span className="truncate text-xs text-muted-foreground">
            {extra}
          </span>
        )}
        {u.status !== "running" && (
          <span
            className={cn(
              "text-xs",
              failed
                ? "text-destructive"
                : noPort
                  ? "text-warning"
                  : "text-muted-foreground",
            )}
          >
            {t[u.status]}
          </span>
        )}
      </button>

      <div className="flex items-center opacity-70 transition-opacity group-hover:opacity-100">
        <IconTip label={t.logs}>
          <Button
            variant="ghost"
            size="icon-xs"
            onClick={() => actions.openLog(u.id)}
            aria-label={t.logs}
          >
            <ScrollText />
          </Button>
        </IconTip>
        {u.alive && (
          <IconTip label={t.open}>
            <Button variant="ghost" size="icon-xs" asChild>
              <a
                href={`http://${location.hostname}:${u.port}/`}
                target="_blank"
                rel="noopener"
                aria-label={t.open}
              >
                <ArrowUpRight />
              </a>
            </Button>
          </IconTip>
        )}
        <IconTip label={u.alive ? t.stop : t.dismiss}>
          <Button
            variant="ghost"
            size="icon-xs"
            disabled={stopping}
            aria-label={u.alive ? t.stop : t.dismiss}
            onClick={stop}
          >
            {u.alive ? <Square className="fill-current" /> : <X />}
          </Button>
        </IconTip>
      </div>
    </li>
  );
}
