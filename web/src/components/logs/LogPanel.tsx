import { ArrowDownToLine, ArrowUpRight, Square, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { api } from "@/api";
import { IconTip } from "@/components/common/IconTip";
import { StatusDot } from "@/components/common/StatusDot";
import { Button } from "@/components/ui/button";
import { useActions } from "@/hooks/actions";
import { useT } from "@/i18n";
import { cn } from "@/lib/utils";
import type { Unit } from "@/types";
import { useLogStream } from "./useLogStream";

interface Props {
  id: string;
  unit: Unit | null;
  onClose: () => void;
}

/** Bottom panel with a server's live log. */
export function LogPanel({ id, unit, onClose }: Props) {
  const t = useT();
  const actions = useActions();
  const { text, status } = useLogStream(id);
  const [follow, setFollow] = useState(true);
  const pre = useRef<HTMLPreElement>(null);

  // Keep the newest line in view while following.
  useEffect(() => {
    const el = pre.current;
    if (follow && text && el) el.scrollTop = el.scrollHeight;
  }, [text, follow]);

  // Escape closes the panel, unless a popover or menu is open.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const popupOpen = document.querySelector(
        "[data-radix-popper-content-wrapper]",
      );
      if (e.key === "Escape" && !popupOpen) onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  const st = unit?.status ?? status ?? "dead";
  const title = unit ? `${unit.app}:${unit.port}` : id;

  return (
    <aside className="fade-in slide-in-from-bottom-4 fixed inset-x-0 bottom-0 z-40 flex h-[42vh] animate-in flex-col border-t bg-background shadow-[0_-8px_30px_rgba(0,0,0,0.08)] duration-200">
      <div className="mx-auto flex h-11 w-full max-w-6xl shrink-0 items-center gap-2 px-4">
        <StatusDot status={st} />
        <span className="font-mono text-sm font-medium">{title}</span>
        <span className="text-xs text-muted-foreground">
          {t[st]}
          {unit?.worktree ? ` · ${unit.worktree}` : ""}
        </span>

        <div className="ml-auto flex items-center gap-0.5">
          <IconTip label={t.follow}>
            <Button
              variant="ghost"
              size="icon-sm"
              className={cn(follow && "bg-accent")}
              aria-pressed={follow}
              onClick={() => setFollow(!follow)}
            >
              <ArrowDownToLine />
            </Button>
          </IconTip>
          {unit?.alive && (
            <>
              <IconTip label={t.open}>
                <Button variant="ghost" size="icon-sm" asChild>
                  <a
                    href={`http://${location.hostname}:${unit.port}/`}
                    target="_blank"
                    rel="noopener"
                    aria-label={t.open}
                  >
                    <ArrowUpRight />
                  </a>
                </Button>
              </IconTip>
              <IconTip label={t.stop}>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  aria-label={t.stop}
                  onClick={() =>
                    actions.run(`down:${unit.id}`, () => api.down(unit.id))
                  }
                >
                  <Square className="size-3.5 fill-current" />
                </Button>
              </IconTip>
            </>
          )}
          <IconTip label={t.close}>
            <Button
              variant="ghost"
              size="icon-sm"
              onClick={onClose}
              aria-label={t.close}
            >
              <X />
            </Button>
          </IconTip>
        </div>
      </div>

      <pre
        ref={pre}
        onScroll={(e) => {
          const el = e.currentTarget;
          const atBottom =
            el.scrollHeight - el.scrollTop - el.clientHeight < 24;
          if (atBottom !== follow) setFollow(atBottom);
        }}
        className="flex-1 overflow-auto border-t bg-muted/30 px-4 py-3 font-mono text-xs leading-relaxed break-words whitespace-pre-wrap"
      >
        <div className="mx-auto max-w-6xl">{text}</div>
      </pre>
    </aside>
  );
}
