import { ArrowDownToLine, ArrowUpRight, Square, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { Actions } from "../App";
import { api } from "../api";
import { useT } from "../i18n";
import type { Unit } from "../types";

const ANSI = /\x1b\[[0-9;?]*[A-Za-z]/g;
const MAX_CHARS = 400_000;

export function LogDrawer({ id, unit, actions, onClose }: { id: string; unit: Unit | null; actions: Actions; onClose: () => void }) {
  const t = useT();
  const [text, setText] = useState("");
  const [status, setStatus] = useState<Unit["status"] | null>(null);
  const [follow, setFollow] = useState(true);
  const offset = useRef(-1);
  const pre = useRef<HTMLPreElement>(null);

  useEffect(() => {
    offset.current = -1;
    setText("");
    let stopped = false;
    const poll = async () => {
      try {
        const r = await api.logs(id, offset.current);
        if (stopped) return;
        if (r.offset < offset.current) setText("");
        offset.current = r.offset;
        setStatus(r.status);
        if (r.text) setText((cur) => (cur + r.text.replace(ANSI, "")).slice(-MAX_CHARS));
      } catch {
        if (!stopped) setStatus("dead");
      }
    };
    poll();
    const timer = setInterval(poll, 1000);
    return () => {
      stopped = true;
      clearInterval(timer);
    };
  }, [id]);

  useEffect(() => {
    if (follow && pre.current) pre.current.scrollTop = pre.current.scrollHeight;
  }, [text, follow]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !document.querySelector(".pop")) onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const st = unit?.status ?? status ?? "dead";
  return (
    <aside className="drawer">
      <header>
        <span className={`pill-dot ${st}`} />
        <b>{unit ? `${unit.app}:${unit.port}` : id}</b>
        <span className="muted">{t[st]}</span>
        {unit?.worktree && <span className="muted">· {unit.worktree}</span>}
        <span className="grow" />
        <button className={`icon ${follow ? "on" : ""}`} title={t.follow} aria-pressed={follow} onClick={() => setFollow(!follow)}>
          <ArrowDownToLine size={14} />
        </button>
        {unit?.alive && (
          <>
            <a className="icon" href={`http://${location.hostname}:${unit.port}/`} target="_blank" rel="noopener" title={t.open}>
              <ArrowUpRight size={14} />
            </a>
            <button className="icon" title={t.stop} onClick={() => actions.run(`down:${unit.id}`, () => api.down(unit.id))}>
              <Square size={12} className="fill" />
            </button>
          </>
        )}
        <button className="icon" title={t.close} onClick={onClose}>
          <X size={15} />
        </button>
      </header>
      <pre
        ref={pre}
        onScroll={(e) => {
          const el = e.currentTarget;
          const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 24;
          if (atBottom !== follow) setFollow(atBottom);
        }}
      >
        {text}
      </pre>
    </aside>
  );
}
