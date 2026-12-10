import { ArrowUpRight, Check, Copy, GitBranch, Link2, Loader2, Play, ScrollText, Square, SquareTerminal, X } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import type { Actions } from "@/App";
import { api } from "@/api";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Toggle } from "@/components/ui/toggle";
import { useT } from "@/i18n";
import { cn } from "@/lib/utils";
import type { App, Unit, UpRequest } from "@/types";
import type { Pref } from "./prefs";
import { IconTip } from "./TopBar";

interface Props {
  roots: string[];
  app: App;
  units: Unit[];
  apiUnits: Unit[];
  bind: string;
  pref: Pref;
  setPref: (p: Pref) => void;
  actions: Actions;
}

const NONE = "__none__";

export function StatusDot({ status, className }: { status: string; className?: string }) {
  return (
    <span
      className={cn(
        "inline-block size-2 shrink-0 rounded-full",
        status === "running" && "bg-success shadow-[0_0_0_3px] shadow-success/15",
        (status === "starting" || status === "installing") && "animate-[pulse-dot_1.2s_ease-in-out_infinite] bg-warning",
        (status === "failed" || status === "dead") && "bg-destructive",
        (status === "exited" || status === "idle") && "bg-muted-foreground/30",
        className,
      )}
    />
  );
}

function cardStatus(units: Unit[]): string {
  if (units.some((u) => u.alive && u.status === "running")) return "running";
  if (units.some((u) => u.alive)) return "starting";
  if (units.some((u) => u.status === "failed" || u.status === "dead")) return "failed";
  return "idle";
}

function fill(cmd: string, port: number | undefined, bind: string) {
  return cmd
    .replaceAll("{port}", port ? String(port) : "…")
    .replaceAll("{bind}", bind)
    .replaceAll("{host}", location.hostname)
    .replaceAll("{origins:web:json}", "[…]")
    .replaceAll("{origins:web}", "…");
}

export function AppCard({ roots, app, units, apiUnits, bind, pref, setPref, actions }: Props) {
  const t = useT();
  const [copied, setCopied] = useState(false);
  const wt = app.worktrees.find((w) => w.name === pref.worktree) ?? app.worktrees.find((w) => w.main) ?? app.worktrees[0];
  const toggles = Object.keys(app.toggles ?? {}).sort();
  const on = new Set((pref.toggles ?? []).filter((x) => toggles.includes(x)));

  // API link: an explicit pick wins; otherwise follow the API named in devberth.json if it is running.
  const targets = apiUnits.filter((u) => u.app !== app.name);
  let link = pref.link;
  if (link && !targets.some((u) => `${u.app}:${u.port}` === link)) link = undefined;
  if (link === undefined && app.link?.to) {
    const hit = targets.find((u) => u.app === app.link?.to);
    link = hit ? `${hit.app}:${hit.port}` : "";
  }

  const port = pref.port && app.freePorts.includes(pref.port) ? pref.port : app.freePorts[0];
  const busy = actions.pending(`up:${app.name}`);
  const status = cardStatus(units);

  const env: string[] = [];
  for (const name of on) for (const [k, v] of Object.entries(app.toggles?.[name] ?? {})) env.push(`${k}=${v}`);
  if (app.link && link) {
    const tmpl = app.link.tmpl || "http://{host}:{port}";
    env.push(`${app.link.env}=${tmpl.replaceAll("{host}", location.hostname).replaceAll("{port}", link.split(":")[1])}`);
  }
  const cmd = fill(app.cmd, port, bind);

  const start = () => {
    if (!port) return;
    const req: UpRequest = { app: app.name, port, worktree: wt?.name, toggles: [...on] };
    if (app.link && link) {
      const [to, lp] = link.split(":");
      req.linkTo = to;
      req.linkPort = Number(lp);
    }
    setPref({ port: undefined });
    actions.run(`up:${app.name}`, async () => {
      const u = await api.up(req);
      actions.openLog(u.id);
    });
  };

  const showLink = !!app.link && (targets.length > 0 || !!link);
  const hasOptions = app.worktrees.length > 1 || toggles.length > 0 || showLink;

  return (
    <Card className="group/card gap-0 overflow-hidden py-0 transition-shadow hover:shadow-md">
      {/* Title */}
      <div className="flex items-start gap-3 px-4 pt-4 pb-3">
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <StatusDot status={status} />
            <h3 className="truncate text-sm font-semibold" title={app.name}>
              {app.name}
            </h3>
          </div>
          <p className="mt-1 truncate pl-4 text-xs text-muted-foreground" title={wt?.dir}>
            {subtitle(wt?.dir ?? app.repoRoot, roots)}
          </p>
        </div>
        <Badge variant="secondary" className="shrink-0 font-normal">
          {app.label}
        </Badge>
      </div>

      {/* Options */}
      {hasOptions && (
        <div className="flex flex-wrap items-center gap-1.5 px-4 pb-3">
          {app.worktrees.length > 1 && (
            <Select value={wt?.name} onValueChange={(v) => setPref({ worktree: v })}>
              <SelectTrigger size="sm" className="h-7 max-w-44 gap-1.5 px-2 text-xs" aria-label={t.worktree}>
                <GitBranch className="size-3.5" />
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {app.worktrees.map((w) => (
                  <SelectItem key={w.root} value={w.name} className="text-xs">
                    {w.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
          {toggles.map((name) => (
            <Toggle
              key={name}
              size="sm"
              variant="outline"
              pressed={on.has(name)}
              onPressedChange={(p) => {
                const next = new Set(on);
                if (p) next.add(name);
                else next.delete(name);
                setPref({ toggles: [...next] });
              }}
              className="h-7 min-w-0 px-2 text-xs font-normal data-[state=on]:border-foreground/30 data-[state=on]:bg-foreground data-[state=on]:text-background"
              title={Object.entries(app.toggles![name])
                .map(([k, v]) => `${k}=${v}`)
                .join("\n")}
            >
              {name}
            </Toggle>
          ))}
          {app.link && showLink && (
            <Select value={link || NONE} onValueChange={(v) => setPref({ link: v === NONE ? "" : v })}>
              <SelectTrigger size="sm" className="h-7 max-w-48 gap-1.5 px-2 text-xs" aria-label={app.link.env}>
                <Link2 className="size-3.5" />
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={NONE} className="text-xs">
                  {t.noApi}
                </SelectItem>
                {targets.map((u) => (
                  <SelectItem key={u.id} value={`${u.app}:${u.port}`} className="text-xs">
                    {u.app}:{u.port}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
        </div>
      )}

      {/* Running servers */}
      {units.length > 0 && (
        <ul className="border-t px-2 py-1.5">
          {units.map((u) => (
            <UnitRow key={u.id} unit={u} showWorktree={app.worktrees.length > 1} actions={actions} />
          ))}
        </ul>
      )}

      {/* Start */}
      <div className="mt-auto flex items-center gap-2 border-t bg-muted/30 px-4 py-2.5">
        <Select value={port ? String(port) : undefined} onValueChange={(v) => setPref({ port: Number(v) })} disabled={!port}>
          <SelectTrigger size="sm" className="h-8 w-[5.5rem] bg-background font-mono text-xs tabular-nums" aria-label={t.port}>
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

        <Popover>
          <IconTip label={t.command}>
            <PopoverTrigger asChild>
              <Button variant="ghost" size="icon-sm" aria-label={t.command}>
                <SquareTerminal />
              </Button>
            </PopoverTrigger>
          </IconTip>
          <PopoverContent align="start" className="w-[22rem] p-3">
            <div className="mb-2 flex items-center justify-between">
              <span className="text-xs font-medium text-muted-foreground">{t.command}</span>
              <Button
                variant="ghost"
                size="icon-xs"
                aria-label={t.copy}
                onClick={() =>
                  navigator.clipboard?.writeText([...env, cmd].join("\n")).then(() => {
                    setCopied(true);
                    setTimeout(() => setCopied(false), 1200);
                  })
                }
              >
                {copied ? <Check /> : <Copy />}
              </Button>
            </div>
            <pre className="rounded-md border bg-muted/50 p-2.5 font-mono text-xs leading-relaxed break-all whitespace-pre-wrap">
              {env.map((e) => (
                <span key={e} className="block text-success">
                  {e}
                </span>
              ))}
              {cmd}
            </pre>
            <div className="mt-3 mb-1 text-xs font-medium text-muted-foreground">{t.folder}</div>
            <p className="font-mono text-[11px] break-all text-muted-foreground">{wt?.dir}</p>
          </PopoverContent>
        </Popover>

        <Button
          size="sm"
          variant="outline"
          className="ml-auto min-w-20 group-hover/card:border-primary group-hover/card:bg-primary group-hover/card:text-primary-foreground dark:group-hover/card:bg-primary dark:group-hover/card:text-primary-foreground"
          disabled={!port || busy}
          onClick={start}
        >
          {busy ? <Loader2 className="animate-spin" /> : <Play className="size-3 fill-current" />}
          {t.start}
        </Button>
      </div>
    </Card>
  );
}

function UnitRow({ unit: u, showWorktree, actions }: { unit: Unit; showWorktree: boolean; actions: Actions }) {
  const t = useT();
  const url = `http://${location.hostname}:${u.port}/`;
  const stopping = actions.pending(`down:${u.id}`);
  const extra = [showWorktree ? u.worktree : "", ...(u.toggles ?? [])].filter(Boolean).join(" · ");
  return (
    <li
      className={cn(
        "group flex h-8 items-center gap-2 rounded-md px-2 text-sm hover:bg-muted/60",
        stopping && "opacity-50",
      )}
    >
      <button className="flex min-w-0 flex-1 items-center gap-2 text-left" onClick={() => actions.openLog(u.id)} title={u.state.error || u.cmd}>
        <StatusDot status={u.status} />
        <span className="font-mono text-xs font-medium tabular-nums">:{u.port}</span>
        {extra && <span className="truncate text-xs text-muted-foreground">{extra}</span>}
        {u.status !== "running" && (
          <span className={cn("text-xs", u.status === "failed" || u.status === "dead" ? "text-destructive" : "text-muted-foreground")}>
            {t[u.status]}
          </span>
        )}
      </button>
      <div className="flex items-center opacity-70 transition-opacity group-hover:opacity-100">
        <IconTip label={t.logs}>
          <Button variant="ghost" size="icon-xs" onClick={() => actions.openLog(u.id)} aria-label={t.logs}>
            <ScrollText />
          </Button>
        </IconTip>
        {u.alive && (
          <IconTip label={t.open}>
            <Button variant="ghost" size="icon-xs" asChild>
              <a href={url} target="_blank" rel="noopener" aria-label={t.open}>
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
            onClick={() =>
              actions.run(`down:${u.id}`, async () => {
                await api.down(u.id);
                if (u.alive) toast(`${u.app}:${u.port} · ${t.stopped}`);
              })
            }
          >
            {u.alive ? <Square className="fill-current" /> : <X />}
          </Button>
        </IconTip>
      </div>
    </li>
  );
}

/** A folder shown relative to the scanned folder that holds it ("C:/dev/personal" + "shop/web" -> "personal/shop/web"). */
function subtitle(path: string, roots: string[]): string {
  const norm = (p: string) => p.replaceAll("\\", "/").replace(/\/+$/, "");
  const p = norm(path);
  for (const r of roots.map(norm).sort((a, b) => b.length - a.length)) {
    const lp = p.toLowerCase(), lr = r.toLowerCase();
    if (lp === lr || lp.startsWith(lr + "/")) {
      const base = r.split("/").pop() ?? r;
      const rest = p.slice(r.length).replace(/^\//, "");
      return rest || base;
    }
  }
  return p;
}
