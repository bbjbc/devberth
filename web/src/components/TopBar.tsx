import { FolderOpen, RefreshCw, Search, X } from "lucide-react";
import { useEffect, useRef } from "react";
import type { Actions } from "@/App";
import { api } from "@/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useT } from "@/i18n";
import type { State } from "@/types";
import { Folders } from "./Folders";

export type Tab = "apps" | "ports";

interface Props {
  state: State | null;
  tab: Tab;
  onTab: (t: Tab) => void;
  query: string;
  onQuery: (q: string) => void;
  onLang: () => void;
  actions: Actions;
}

function Logo() {
  return (
    <svg viewBox="0 0 16 16" className="size-5" aria-hidden>
      <rect width="16" height="16" rx="4" className="fill-foreground" />
      <path
        d="M4.5 11.5V6.2c0-.4.4-.6.7-.4L8 7.8l2.8-2c.3-.2.7 0 .7.4v5.3"
        className="stroke-background"
        strokeWidth="1.6"
        strokeLinecap="round"
        strokeLinejoin="round"
        fill="none"
      />
    </svg>
  );
}

export function IconTip({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>{children}</TooltipTrigger>
      <TooltipContent>{label}</TooltipContent>
    </Tooltip>
  );
}

export function TopBar({ state, tab, onTab, query, onQuery, onLang, actions }: Props) {
  const t = useT();
  const input = useRef<HTMLInputElement>(null);
  const running = state?.units.filter((u) => u.alive).length ?? 0;

  // "/" jumps to the filter.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const el = document.activeElement;
      const typing = el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement;
      if (e.key === "/" && !typing) {
        e.preventDefault();
        input.current?.focus();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <header className="sticky top-0 z-30 border-b bg-background/80 backdrop-blur supports-[backdrop-filter]:bg-background/60">
      <div className="mx-auto flex h-14 max-w-6xl items-center gap-3 px-4">
        <div className="flex items-center gap-2 font-semibold tracking-tight">
          <Logo />
          <span className="hidden sm:inline">devberth</span>
        </div>

        <Tabs value={tab} onValueChange={(v) => onTab(v as Tab)} className="ml-2">
          <TabsList>
            <TabsTrigger value="apps" className="px-3">
              {t.apps}
              {running > 0 && (
                <span className="ml-1 rounded-full bg-success/15 px-1.5 text-[11px] font-medium text-success tabular-nums">
                  {running}
                </span>
              )}
            </TabsTrigger>
            <TabsTrigger value="ports" className="px-3">
              {t.ports}
            </TabsTrigger>
          </TabsList>
        </Tabs>

        <div className="ml-auto flex items-center gap-1">
          <div className="relative mr-1 hidden sm:block">
            <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              ref={input}
              value={query}
              onChange={(e) => onQuery(e.target.value)}
              onKeyDown={(e) => e.key === "Escape" && (onQuery(""), e.currentTarget.blur())}
              placeholder={tab === "apps" ? t.search : t.searchPorts}
              className="h-8 w-56 pr-8 pl-8"
              spellCheck={false}
            />
            {query ? (
              <button
                className="absolute top-1/2 right-2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
                onClick={() => onQuery("")}
                aria-label="clear"
              >
                <X className="size-3.5" />
              </button>
            ) : (
              <kbd className="pointer-events-none absolute top-1/2 right-2 -translate-y-1/2 rounded border bg-muted px-1.5 font-mono text-[10px] text-muted-foreground">
                /
              </kbd>
            )}
          </div>

          <IconTip label={t.rescan}>
            <Button
              variant="ghost"
              size="icon-sm"
              disabled={actions.pending("rescan")}
              onClick={() => actions.run("rescan", api.rescan)}
              aria-label={t.rescan}
            >
              <RefreshCw className={actions.pending("rescan") ? "animate-spin" : ""} />
            </Button>
          </IconTip>

          <Popover>
            <IconTip label={t.folders}>
              <PopoverTrigger asChild>
                <Button variant="ghost" size="icon-sm" aria-label={t.folders}>
                  <FolderOpen />
                </Button>
              </PopoverTrigger>
            </IconTip>
            <PopoverContent align="end" className="w-96">
              <div className="mb-3 space-y-1">
                <h4 className="text-sm font-medium leading-none">{t.folders}</h4>
                <p className="text-sm text-muted-foreground">{t.foldersHint}</p>
              </div>
              {state && <Folders state={state} actions={actions} />}
            </PopoverContent>
          </Popover>

          <IconTip label={t.language}>
            <Button variant="ghost" size="sm" className="w-9 px-0 text-xs" onClick={onLang}>
              {t.langShort}
            </Button>
          </IconTip>
        </div>
      </div>
    </header>
  );
}
