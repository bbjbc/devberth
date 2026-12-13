import { RefreshCw } from "lucide-react";
import { api } from "@/api";
import { IconTip } from "@/components/common/IconTip";
import { FoldersPopover } from "@/components/folders/FoldersPopover";
import { Button } from "@/components/ui/button";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useActions } from "@/hooks/actions";
import type { Theme } from "@/hooks/useTheme";
import { useT } from "@/i18n";
import type { State } from "@/types";
import { Logo } from "./Logo";
import { QuitButton } from "./QuitButton";
import { SearchBox } from "./SearchBox";
import { ThemeToggle } from "./ThemeToggle";

export type Tab = "apps" | "ports";

interface Props {
  state: State | null;
  tab: Tab;
  onTab: (t: Tab) => void;
  query: string;
  onQuery: (q: string) => void;
  onLang: () => void;
  theme: Theme;
  onTheme: (t: Theme) => void;
  offline: boolean;
  onQuit: () => void;
}

export function TopBar({
  state,
  tab,
  onTab,
  query,
  onQuery,
  onLang,
  theme,
  onTheme,
  offline,
  onQuit,
}: Props) {
  const t = useT();
  const actions = useActions();
  const running = state?.units.filter((u) => u.alive).length ?? 0;
  const rescanning = actions.pending("rescan");

  return (
    <header className="sticky top-0 z-30 border-b bg-background/80 backdrop-blur supports-[backdrop-filter]:bg-background/60">
      {/* Phones: logo and buttons on the first row, tabs and search on the second.
          Wider screens: everything on one row, buttons last. */}
      <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-3 gap-y-2 px-4 py-2 sm:h-14 sm:flex-nowrap sm:py-0">
        <div className="flex shrink-0 items-center">
          <Logo />
        </div>

        <div className="order-last flex w-full min-w-0 items-center gap-3 sm:order-none sm:w-auto sm:flex-1">
          <Tabs
            value={tab}
            onValueChange={(v) => onTab(v as Tab)}
            className="shrink-0 sm:ml-2"
          >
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

          <SearchBox
            value={query}
            onChange={onQuery}
            placeholder={tab === "apps" ? t.search : t.searchPorts}
          />
        </div>

        <div className="ml-auto flex shrink-0 items-center gap-0.5 sm:ml-0 sm:gap-1">
          <IconTip label={t.rescan}>
            <Button
              variant="ghost"
              size="icon-sm"
              disabled={rescanning}
              onClick={() => actions.run("rescan", api.rescan)}
              aria-label={t.rescan}
            >
              <RefreshCw className={rescanning ? "animate-spin" : ""} />
            </Button>
          </IconTip>

          <FoldersPopover state={state} />

          <ThemeToggle theme={theme} onChange={onTheme} />

          <IconTip label={t.language}>
            <Button
              variant="ghost"
              size="sm"
              className="w-9 px-0 text-xs"
              onClick={onLang}
            >
              {t.langShort}
            </Button>
          </IconTip>

          <QuitButton running={running} disabled={offline} onQuit={onQuit} />
        </div>
      </div>
    </header>
  );
}
