import { ArrowUpRight, X } from "lucide-react";
import { useState } from "react";
import type { Actions } from "../App";
import { api } from "../api";
import { useT } from "../i18n";
import { load, save } from "../storage";
import type { State } from "../types";

export function PortsView({ state, query, actions }: { state: State; query: string; actions: Actions }) {
  const t = useT();
  const [all, setAll] = useState(() => load("devberth.allPorts", false));
  const q = query.trim().toLowerCase();
  const rows = state.ports
    .filter((p) => all || p.mine)
    .filter((p) => !q || [String(p.port), p.name ?? "", p.user ?? "", p.unit ?? "", p.addr].some((s) => s.toLowerCase().includes(q)))
    .sort((a, b) => Number(!!b.unit) - Number(!!a.unit) || a.port - b.port);

  return (
    <div className="ports">
      <div className="seg">
        {[false, true].map((v) => (
          <button
            key={String(v)}
            className={all === v ? "on" : ""}
            onClick={() => {
              setAll(v);
              save("devberth.allPorts", v);
            }}
          >
            {v ? t.all : t.mine}
            <span className="count">{v ? state.ports.length : state.ports.filter((p) => p.mine).length}</span>
          </button>
        ))}
      </div>
      {rows.length === 0 ? (
        <div className="none">{q ? t.noMatch : t.nothingListening}</div>
      ) : (
        <table>
          <thead>
            <tr>
              <th className="num">{t.port}</th>
              <th>{t.process}</th>
              <th>{t.server}</th>
              <th>{t.address}</th>
              <th>{t.user}</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {rows.map((p) => (
              <tr key={`${p.port}-${p.pid ?? p.user}`} className={p.mine ? "" : "other"}>
                <td className="num">{p.port}</td>
                <td>
                  {p.mine ? p.name : ""}
                  {p.mine && p.pid ? <span className="muted"> {p.pid}</span> : null}
                </td>
                <td>{p.unit && <span className="tag">{p.unit.replace(/--(\d+)$/, ":$1")}</span>}</td>
                <td className="muted mono">{p.addr}</td>
                <td className="muted">{p.user || "?"}</td>
                <td className="acts">
                  {p.mine && (
                    <a className="icon xs" href={`http://${location.hostname}:${p.port}/`} target="_blank" rel="noopener" title={t.open}>
                      <ArrowUpRight size={12} />
                    </a>
                  )}
                  {p.unit && (
                    <button className="icon xs" title={t.stop} onClick={() => actions.run(`down:${p.unit}`, () => api.down(p.unit!))}>
                      <X size={12} />
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
