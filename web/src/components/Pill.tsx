import { ArrowUpRight, X } from "lucide-react";
import type { Actions } from "../App";
import { api } from "../api";
import { useT } from "../i18n";
import type { Unit } from "../types";

/** A running (or finished) server: click to see its log, ↗ to open it, × to stop it. */
export function Pill({ unit: u, showWorktree, actions }: { unit: Unit; showWorktree: boolean; actions: Actions }) {
  const t = useT();
  const url = `http://${location.hostname}:${u.port}/`;
  const extra = [showWorktree ? u.worktree : "", ...(u.toggles ?? [])].filter(Boolean).join(" · ");
  const status = u.status;
  const stopping = actions.pending(`down:${u.id}`);
  return (
    <span className={`pill ${status} ${stopping ? "stopping" : ""}`} title={u.state.error || `${t[status]} · ${u.cmd}`}>
      <button className="pill-main" onClick={() => actions.openLog(u.id)} title={t.logs}>
        <span className="dot" />
        <span className="port">{u.port}</span>
        {extra && <span className="extra">{extra}</span>}
        {status !== "running" && <span className="extra">{t[status]}</span>}
      </button>
      {u.alive && (
        <a className="pill-act" href={url} target="_blank" rel="noopener" title={`${t.open} ${url}`}>
          <ArrowUpRight size={12} />
        </a>
      )}
      <button
        className="pill-act"
        title={u.alive ? t.stop : t.dismiss}
        disabled={stopping}
        onClick={() => actions.run(`down:${u.id}`, () => api.down(u.id))}
      >
        <X size={12} />
      </button>
    </span>
  );
}
