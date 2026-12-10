import { Loader2, Play } from "lucide-react";
import { api } from "@/api";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useActions } from "@/hooks/actions";
import { useT } from "@/i18n";
import type { App } from "@/types";
import { CommandPopover } from "./CommandPopover";
import { type Launch, previewCommand, upRequest } from "./launch";
import type { Pref } from "./prefs";

interface Props {
  app: App;
  launch: Launch;
  bind: string;
  setPref: (p: Pref) => void;
}

/** Card footer: pick a free port, peek at the command, start. */
export function StartBar({ app, launch, bind, setPref }: Props) {
  const t = useT();
  const actions = useActions();
  const { port } = launch;
  const busy = actions.pending(`up:${app.name}`);

  const start = () => {
    if (!port) return;
    setPref({ port: undefined });
    actions.run(`up:${app.name}`, async () => {
      const unit = await api.up(upRequest(app, launch, port));
      actions.openLog(unit.id);
    });
  };

  return (
    <div className="mt-auto flex items-center gap-2 border-t bg-muted/30 px-4 py-2.5">
      <Select
        value={port ? String(port) : undefined}
        onValueChange={(v) => setPref({ port: Number(v) })}
        disabled={!port}
      >
        <SelectTrigger
          size="sm"
          className="h-8 w-[5.5rem] bg-background font-mono text-xs tabular-nums"
          aria-label={t.port}
        >
          <SelectValue placeholder={t.noFree} />
        </SelectTrigger>
        <SelectContent>
          {app.freePorts.map((p) => (
            <SelectItem key={p} value={String(p)} className="font-mono text-xs">
              :{p}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      <CommandPopover
        env={launch.env}
        cmd={previewCommand(app.cmd, port, bind)}
        dir={launch.worktree?.dir ?? ""}
      />

      <Button
        size="sm"
        variant="outline"
        className="ml-auto min-w-20 hover:border-primary hover:bg-primary hover:text-primary-foreground dark:hover:bg-primary dark:hover:text-primary-foreground"
        disabled={!port || busy}
        onClick={start}
      >
        {busy ? (
          <Loader2 className="animate-spin" />
        ) : (
          <Play className="size-3 fill-current" />
        )}
        {t.start}
      </Button>
    </div>
  );
}
