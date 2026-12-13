// Helpers for screen tests: providers the components expect, and data shaped like /api/state.
import { render } from "@testing-library/react";
import type { ReactNode } from "react";
import { TooltipProvider } from "@/components/ui/tooltip";
import { ActionsProvider } from "@/hooks/actions";
import { dicts, I18n } from "@/i18n";
import type { App, State, Unit } from "@/types";

export function renderScreen(ui: ReactNode) {
  return render(
    <I18n.Provider value={dicts.en}>
      <TooltipProvider>
        <ActionsProvider refresh={() => {}} openLog={() => {}}>
          {ui}
        </ActionsProvider>
      </TooltipProvider>
    </I18n.Provider>,
  );
}

export function app(name: string, over: Partial<App> = {}): App {
  const dir = `/dev/${name}`;
  return {
    name,
    recipe: "vite",
    label: "Vite",
    kind: "web",
    repo: name,
    repoRoot: dir,
    relDir: ".",
    worktrees: [{ name: "main", root: dir, dir, main: true }],
    cmd: "npm run dev -- --port {port}",
    ports: [5196, 5205],
    source: "auto",
    freePorts: [5196, 5197],
    ...over,
  };
}

export function unit(a: App, port: number): Unit {
  return {
    id: `${a.name}--${port}`,
    app: a.name,
    worktree: "main",
    dir: a.worktrees[0].dir,
    port,
    cmd: a.cmd.replace("{port}", String(port)),
    log: "",
    state: { status: "running" },
    alive: true,
    status: "running",
  };
}

export function state(over: Partial<State> = {}): State {
  return {
    version: "v0.1.8",
    me: "me",
    bind: "127.0.0.1",
    apps: [],
    units: [],
    ports: [],
    roots: ["/dev"],
    canPick: false,
    scannedAt: "2026-12-13T00:00:00Z",
    ...over,
  };
}
