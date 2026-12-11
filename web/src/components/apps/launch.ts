// Pure helpers behind an app card: what is selected, what will run.
import type { App, Unit, UpRequest, Worktree } from "@/types";
import type { Pref } from "./prefs";

/** The card's dot: the most important state among its servers. */
export function appStatus(units: Unit[]): string {
  if (units.some((u) => u.alive && u.status === "running")) return "running";
  if (units.some((u) => u.alive && u.status === "no-port")) return "no-port";
  if (units.some((u) => u.alive)) return "starting";
  if (units.some((u) => u.status === "failed" || u.status === "dead")) {
    return "failed";
  }
  return "idle";
}

export const unitKey = (u: Pick<Unit, "app" | "port">) => `${u.app}:${u.port}`;

export interface Launch {
  worktree: Worktree | undefined;
  toggles: string[];
  enabled: Set<string>;
  /** API servers this app can link to (running, not itself). */
  targets: Unit[];
  /** "app:port" of the linked API, "" for none. */
  link: string;
  port: number | undefined;
  /** Extra environment this launch adds, as KEY=value lines. */
  env: string[];
}

/** Resolves the user's remembered choices against what is available now. */
export function resolveLaunch(app: App, apiUnits: Unit[], pref: Pref): Launch {
  const worktree =
    app.worktrees.find((w) => w.name === pref.worktree) ??
    app.worktrees.find((w) => w.main) ??
    app.worktrees[0];
  const toggles = Object.keys(app.toggles ?? {}).sort();
  const enabled = new Set(
    (pref.toggles ?? []).filter((x) => toggles.includes(x)),
  );

  // An explicit pick wins; otherwise follow the API named in devberth.json.
  const targets = apiUnits.filter((u) => u.app !== app.name);
  let link = pref.link;
  if (link && !targets.some((u) => unitKey(u) === link)) link = undefined;
  if (link === undefined) {
    const hit = targets.find((u) => u.app === app.link?.to);
    link = hit ? unitKey(hit) : "";
  }

  const port =
    pref.port && app.freePorts.includes(pref.port)
      ? pref.port
      : app.freePorts[0];

  const env: string[] = [];
  for (const name of enabled) {
    for (const [k, v] of Object.entries(app.toggles?.[name] ?? {})) {
      env.push(`${k}=${v}`);
    }
  }
  if (app.link && link) {
    const tmpl = app.link.tmpl || "http://{host}:{port}";
    const url = tmpl
      .replaceAll("{host}", location.hostname)
      .replaceAll("{port}", link.split(":")[1]);
    env.push(`${app.link.env}=${url}`);
  }

  return { worktree, toggles, enabled, targets, link, port, env };
}

/** The command line as it will run, for display. */
export function previewCommand(
  cmd: string,
  port: number | undefined,
  bind: string,
) {
  return cmd
    .replaceAll("{port}", port ? String(port) : "…")
    .replaceAll("{bind}", bind)
    .replaceAll("{host}", location.hostname)
    .replaceAll("{origins:web:json}", "[…]")
    .replaceAll("{origins:web}", "…");
}

export function upRequest(app: App, launch: Launch, port: number): UpRequest {
  const req: UpRequest = {
    app: app.name,
    port,
    worktree: launch.worktree?.name,
    toggles: [...launch.enabled],
  };
  if (app.link && launch.link) {
    const [to, lp] = launch.link.split(":");
    req.linkTo = to;
    req.linkPort = Number(lp);
  }
  return req;
}
