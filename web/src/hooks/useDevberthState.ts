import { useCallback, useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { api, OfflineError } from "@/api";
import type { State } from "@/types";

const POLL_MS = 2500;
// Right after quitting, devberth may still answer for a moment; don't take that as "back".
const QUIT_GRACE_MS = 5000;

/** "ok", "offline" (devberth stopped answering) or "quit" (stopped from this screen). */
export type Conn = "ok" | "offline" | "quit";

/**
 * Polls the server state while the tab is visible. Polling goes on while devberth is
 * unreachable, so the screen comes back by itself once devberth is started again.
 */
export function useDevberthState() {
  const [state, setState] = useState<State | null>(null);
  const [conn, setConn] = useState<Conn>("ok");
  const quitAt = useRef(0);

  const refresh = useCallback(async () => {
    try {
      const s = await api.state();
      if (Date.now() - quitAt.current < QUIT_GRACE_MS) return;
      setState(s);
      setConn("ok");
    } catch (e) {
      if (e instanceof OfflineError) {
        setConn((c) => (c === "quit" ? c : "offline"));
        return;
      }
      toast.error((e as Error).message, { id: "state" });
    }
  }, []);

  const markQuit = useCallback(() => {
    quitAt.current = Date.now();
    setConn("quit");
  }, []);

  useEffect(() => {
    refresh();
    const tick = () => {
      if (!document.hidden) refresh();
    };
    const timer = setInterval(tick, POLL_MS);
    document.addEventListener("visibilitychange", tick);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", tick);
    };
  }, [refresh]);

  return { state, conn, refresh, markQuit };
}
