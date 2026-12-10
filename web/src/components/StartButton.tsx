import { Check, ChevronDown, Copy, LoaderCircle, Play } from "lucide-react";
import { useState } from "react";
import { useT } from "../i18n";
import type { App } from "../types";
import { Popover } from "./Popover";

interface Props {
  app: App;
  port?: number;
  dir: string;
  bind: string;
  env: string[];
  busy: boolean;
  onPick: (port: number) => void;
  onStart: (port: number) => void;
}

function fill(cmd: string, port: number | undefined, bind: string) {
  return cmd
    .replaceAll("{port}", port ? String(port) : "…")
    .replaceAll("{bind}", bind)
    .replaceAll("{host}", location.hostname)
    .replaceAll("{origins:web:json}", "[…]")
    .replaceAll("{origins:web}", "…");
}

export function StartButton({ app, port, dir, bind, env, busy, onPick, onStart }: Props) {
  const t = useT();
  const [copied, setCopied] = useState(false);
  const cmd = fill(app.cmd, port, bind);
  const full = [...env, cmd].join("\n");

  return (
    <div className="start">
      <button className="go" disabled={!port || busy} onClick={() => port && onStart(port)} title={port ? `${t.start} :${port}` : t.noFree}>
        {busy ? <LoaderCircle size={12} className="spin" /> : <Play size={11} className="fill" />}
        <span>{port ?? "—"}</span>
      </button>
      <Popover
        align="end"
        trigger={(open, toggle) => (
          <button className={`more ${open ? "on" : ""}`} onClick={toggle} aria-label={t.startOn}>
            <ChevronDown size={13} />
          </button>
        )}
      >
        {(close) => (
          <div className="start-pop">
            <div className="pop-title">{t.startOn}</div>
            {app.freePorts.length === 0 ? (
              <p className="hint">{t.noFree}</p>
            ) : (
              <div className="port-grid">
                {app.freePorts.map((p) => (
                  <button
                    key={p}
                    className={p === port ? "on" : ""}
                    onClick={() => onPick(p)}
                    onDoubleClick={() => {
                      close();
                      onStart(p);
                    }}
                  >
                    {p}
                  </button>
                ))}
              </div>
            )}
            <div className="pop-title row-title">
              {t.command}
              <button
                className="icon xs"
                title={t.copy}
                onClick={() => {
                  navigator.clipboard?.writeText(full).then(() => {
                    setCopied(true);
                    setTimeout(() => setCopied(false), 1200);
                  });
                }}
              >
                {copied ? <Check size={12} /> : <Copy size={12} />}
              </button>
            </div>
            <pre className="cmd">
              {env.map((e) => (
                <span key={e} className="env">
                  {e}
                  {"\n"}
                </span>
              ))}
              {cmd}
            </pre>
            <div className="pop-title">{t.folder}</div>
            <code className="path">{dir}</code>
            <button
              className="btn primary wide"
              disabled={!port || busy}
              onClick={() => {
                close();
                if (port) onStart(port);
              }}
            >
              <Play size={11} className="fill" />
              {t.start} :{port}
            </button>
          </div>
        )}
      </Popover>
    </div>
  );
}
