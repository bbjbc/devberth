export type Status =
  | "starting"
  | "installing"
  | "running"
  | "exited"
  | "failed"
  | "dead"
  | "no-port";

export interface Link {
  env: string;
  to?: string;
  tmpl?: string;
}

export interface Worktree {
  name: string;
  root: string;
  dir: string;
  main: boolean;
}

export interface App {
  name: string;
  recipe: string;
  label: string;
  kind: "web" | "api" | "other" | string;
  repo: string;
  repoRoot: string;
  relDir: string;
  worktrees: Worktree[];
  cmd: string;
  env?: Record<string, string>;
  ports: [number, number];
  toggles?: Record<string, Record<string, string>>;
  link?: Link;
  source: string;
  freePorts: number[];
}

export interface Unit {
  id: string;
  app: string;
  worktree: string;
  dir: string;
  port: number;
  cmd: string;
  env?: Record<string, string>;
  toggles?: string[];
  linkTo?: string;
  log: string;
  state: {
    status: string;
    childPid?: number;
    exitCode?: number;
    error?: string;
    started?: string;
    ended?: string;
  };
  alive: boolean;
  status: Status;
}

export interface Port {
  port: number;
  addr: string;
  pid?: number;
  user?: string;
  mine: boolean;
  name?: string;
  unit?: string;
}

export interface State {
  version: string;
  me: string;
  bind: string;
  apps: App[];
  units: Unit[];
  ports: Port[];
  groups?: Record<string, string[]>;
  roots: string[];
  canPick: boolean;
  errors?: string[];
  scannedAt: string;
}

export interface UpRequest {
  app: string;
  port?: number;
  worktree?: string;
  toggles?: string[];
  linkTo?: string;
  linkPort?: number;
}
