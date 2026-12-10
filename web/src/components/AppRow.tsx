import { GitBranch, Link2 } from "lucide-react";
import type { Actions } from "../App";
import { api } from "../api";
import { useT } from "../i18n";
import type { App, Unit, UpRequest } from "../types";
import { Pill } from "./Pill";
import type { Pref } from "./prefs";
import { StartButton } from "./StartButton";

interface Props {
  app: App;
  units: Unit[];
  apiUnits: Unit[];
  bind: string;
  pref: Pref;
  setPref: (p: Pref) => void;
  actions: Actions;
}

function rowStatus(units: Unit[]): string {
  if (units.some((u) => u.alive && u.status === "running")) return "running";
  if (units.some((u) => u.alive)) return "starting";
  if (units.some((u) => u.status === "failed" || u.status === "dead")) return "failed";
  return "idle";
}

export function AppRow({ app, units, apiUnits, bind, pref, setPref, actions }: Props) {
  const t = useT();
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

  // What this launch adds to the environment, shown in the start panel.
  const envPreview: string[] = [];
  for (const name of on) for (const [k, v] of Object.entries(app.toggles?.[name] ?? {})) envPreview.push(`${k}=${v}`);
  if (app.link && link) {
    const lp = link.split(":")[1];
    const tmpl = app.link.tmpl || "http://{host}:{port}";
    envPreview.push(`${app.link.env}=${tmpl.replaceAll("{host}", location.hostname).replaceAll("{port}", lp)}`);
  }

  const start = (p: number) => {
    const req: UpRequest = { app: app.name, port: p, worktree: wt?.name, toggles: [...on] };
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

  return (
    <div className={`row ${rowStatus(units)}`}>
      <span className="dot" />
      <div className="ident">
        <span className="name">{app.name}</span>
        <span className="meta">
          {app.label}
          {app.relDir !== "." && <span className="dir"> · {app.relDir}</span>}
        </span>
      </div>

      <div className="controls">
        {app.worktrees.length > 1 && (
          <label className="select" title={t.worktree}>
            <GitBranch size={12} />
            <select value={wt?.name} onChange={(e) => setPref({ worktree: e.target.value })}>
              {app.worktrees.map((w) => (
                <option key={w.root} value={w.name}>
                  {w.name}
                </option>
              ))}
            </select>
          </label>
        )}
        {toggles.map((name) => (
          <button
            key={name}
            className={`toggle ${on.has(name) ? "on" : ""}`}
            aria-pressed={on.has(name)}
            title={Object.entries(app.toggles![name])
              .map(([k, v]) => `${k}=${v}`)
              .join("\n")}
            onClick={() => {
              const next = new Set(on);
              if (next.has(name)) next.delete(name);
              else next.add(name);
              setPref({ toggles: [...next] });
            }}
          >
            {name}
          </button>
        ))}
        {app.link && (
          <label className={`select ${link ? "set" : ""}`} title={app.link.env}>
            <Link2 size={12} />
            <select value={link ?? ""} onChange={(e) => setPref({ link: e.target.value })}>
              <option value="">{t.noApi}</option>
              {targets.map((u) => (
                <option key={u.id} value={`${u.app}:${u.port}`}>
                  {u.app}:{u.port}
                </option>
              ))}
            </select>
          </label>
        )}
      </div>

      <div className="pills">
        {units.map((u) => (
          <Pill key={u.id} unit={u} showWorktree={app.worktrees.length > 1} actions={actions} />
        ))}
      </div>

      <StartButton
        app={app}
        port={port}
        dir={wt?.dir ?? ""}
        bind={bind}
        env={envPreview}
        busy={actions.pending(`up:${app.name}`)}
        onPick={(p) => setPref({ port: p })}
        onStart={start}
      />
    </div>
  );
}
