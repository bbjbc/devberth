import { ArrowDownToLine, ArrowUpRight, Square, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { Actions } from "@/App";
import { api } from "@/api";
import { Button } from "@/components/ui/button";
import { useT } from "@/i18n";
import { cn } from "@/lib/utils";
import type { Unit } from "@/types";
import { StatusDot } from "./AppCard";
import { IconTip } from "./TopBar";

const ANSI = /\x1b\[[0-9;?]*[A-Za-z]/g;
const MAX_CHARS = 400_000;

export function LogPanel({ id, unit, actions, onClose }: { id: string; unit: Unit | null; actions: Actions; onClose: () => void }) {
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
      if (e.key === "Escape" && !document.querySelector("[data-radix-popper-content-wrapper]")) onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const st = unit?.status ?? status ?? "dead";
  return (
    <aside className="fixed inset-x-0 bottom-0 z-40 flex h-[42vh] flex-col border-t bg-background shadow-[0_-8px_30px_rgba(0,0,0,0.08)] animate-in slide-in-from-bottom-4 fade-in duration-200">
      <div className="mx-auto flex h-11 w-full max-w-6xl shrink-0 items-center gap-2 px-4">
        <StatusDot status={st} />
        <span className="font-mono text-sm font-medium">{unit ? `${unit.app}:${unit.port}` : id}</span>
        <span className="text-xs text-muted-foreground">
          {t[st]}
          {unit?.worktree ? ` · ${unit.worktree}` : ""}
        </span>
        <div className="ml-auto flex items-center gap-0.5">
          <IconTip label={t.follow}>
            <Button variant="ghost" size="icon-sm" className={cn(follow && "bg-accent")} aria-pressed={follow} onClick={() => setFollow(!follow)}>
              <ArrowDownToLine />
            </Button>
          </IconTip>
          {unit?.alive && (
            <>
              <IconTip label={t.open}>
                <Button variant="ghost" size="icon-sm" asChild>
                  <a href={`http://${location.hostname}:${unit.port}/`} target="_blank" rel="noopener" aria-label={t.open}>
                    <ArrowUpRight />
                  </a>
                </Button>
              </IconTip>
              <IconTip label={t.stop}>
                <Button variant="ghost" size="icon-sm" onClick={() => actions.run(`down:${unit.id}`, () => api.down(unit.id))} aria-label={t.stop}>
                  <Square className="size-3.5 fill-current" />
                </Button>
              </IconTip>
            </>
          )}
          <IconTip label={t.close}>
            <Button variant="ghost" size="icon-sm" onClick={onClose} aria-label={t.close}>
              <X />
            </Button>
          </IconTip>
        </div>
      </div>
      <pre
        ref={pre}
        onScroll={(e) => {
          const el = e.currentTarget;
          const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 24;
          if (atBottom !== follow) setFollow(atBottom);
        }}
        className="flex-1 overflow-auto border-t bg-muted/30 px-4 py-3 font-mono text-xs leading-relaxed break-words whitespace-pre-wrap"
      >
        <div className="mx-auto max-w-6xl">{text}</div>
      </pre>
    </aside>
  );
}
