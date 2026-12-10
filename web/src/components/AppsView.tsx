import { Play } from "lucide-react";
import { useMemo } from "react";
import type { Actions } from "../App";
import { api } from "../api";
import { useT } from "../i18n";
import type { App, State } from "../types";
import { AppRow } from "./AppRow";
import { Folders } from "./Folders";
import { usePrefs } from "./prefs";

export function AppsView({ state, query, actions }: { state: State; query: string; actions: Actions }) {
  const t = useT();
  const prefs = usePrefs();
  const q = query.trim().toLowerCase();

  const repos = useMemo(() => {
    const match = (a: App) =>
      !q || [a.name, a.repo, a.label, a.relDir, ...a.worktrees.map((w) => w.name)].some((s) => s.toLowerCase().includes(q));
    const map = new Map<string, App[]>();
    for (const a of state.apps.filter(match)) {
      const list = map.get(a.repoRoot) ?? [];
      list.push(a);
      map.set(a.repoRoot, list);
    }
    return [...map.entries()];
  }, [state.apps, q]);

  if (state.roots.length === 0 || state.apps.length === 0) {
    const first = state.roots.length === 0;
    return (
      <div className="empty-card">
        <h2>{first ? t.welcomeTitle : t.noAppsTitle}</h2>
        <p>{first ? t.welcomeBody : t.noAppsBody}</p>
        <Folders roots={state.roots} actions={actions} autoFocus />
      </div>
    );
  }

  const groups = Object.entries(state.groups ?? {});
  const apiUnits = state.units.filter((u) => u.alive && state.apps.find((a) => a.name === u.app)?.kind === "api");

  return (
    <div className="apps">
      {state.errors?.length ? (
        <div className="problems">
          <b>{t.problems}</b>
          {state.errors.map((e) => (
            <div key={e}>{e}</div>
          ))}
        </div>
      ) : null}

      {groups.length > 0 && (
        <div className="groups">
          <span className="label">{t.groups}</span>
          {groups.map(([name, members]) => (
            <button
              key={name}
              className="chip"
              title={`${t.startGroup}: ${members.join(", ")}`}
              disabled={actions.pending(`group:${name}`)}
              onClick={() =>
                actions.run(`group:${name}`, async () => {
                  const r = await api.upGroup(name);
                  if (r.error) throw new Error(r.error);
                })
              }
            >
              <Play size={11} className="fill" />
              {name}
              <span className="muted">{members.length}</span>
            </button>
          ))}
        </div>
      )}

      {repos.length === 0 && <div className="none">{t.noMatch}</div>}

      {repos.map(([root, apps]) => {
        const live = state.units.filter((u) => u.alive && apps.some((a) => a.name === u.app)).length;
        return (
          <section className="repo" key={root}>
            <header>
              <span className="repo-name">{apps[0].repo}</span>
              <span className="repo-path" title={root}>
                {shortPath(root, state.roots)}
              </span>
              {live > 0 && <span className="live">{live}</span>}
            </header>
            {apps.map((a) => (
              <AppRow
                key={a.name}
                app={a}
                units={state.units.filter((u) => u.app === a.name)}
                apiUnits={apiUnits}
                bind={state.bind}
                pref={prefs.get(a.name)}
                setPref={(p) => prefs.set(a.name, p)}
                actions={actions}
              />
            ))}
          </section>
        );
      })}
    </div>
  );
}

/** Shows a repository path relative to the scanned folder that holds it ("~/dev" + "shop" -> "dev/shop"). */
function shortPath(path: string, roots: string[]): string {
  const norm = (p: string) => p.replace(/\\/g, "/").replace(/\/+$/, "");
  const p = norm(path);
  for (const r of roots.map(norm).sort((a, b) => b.length - a.length)) {
    if (p.toLowerCase() === r.toLowerCase() || p.toLowerCase().startsWith(r.toLowerCase() + "/")) {
      const base = r.split("/").pop() ?? r;
      const rest = p.slice(r.length).replace(/^\//, "");
      return rest ? `${base}/${rest}` : base;
    }
  }
  return p;
}
