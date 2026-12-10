import { useEffect, useRef, useState } from "react";
import { api } from "@/api";
import type { Unit } from "@/types";

const POLL_MS = 1000;
const MAX_CHARS = 400_000;
// Terminal colour codes (ESC [ ... m) — built from a char code to keep the
// regex free of a literal control character.
const ANSI = new RegExp(`${String.fromCharCode(27)}\\[[0-9;?]*[A-Za-z]`, "g");

/** Follows a server's log: the last chunk first, then whatever is appended. */
export function useLogStream(id: string) {
  const [text, setText] = useState("");
  const [status, setStatus] = useState<Unit["status"] | null>(null);
  const offset = useRef(-1);

  useEffect(() => {
    offset.current = -1;
    setText("");
    let stopped = false;

    const poll = async () => {
      try {
        const r = await api.logs(id, offset.current);
        if (stopped) return;
        if (r.offset < offset.current) setText(""); // the log rolled over
        offset.current = r.offset;
        setStatus(r.status);
        if (r.text) {
          const chunk = r.text.replace(ANSI, "");
          setText((cur) => (cur + chunk).slice(-MAX_CHARS));
        }
      } catch {
        if (!stopped) setStatus("dead");
      }
    };

    poll();
    const timer = setInterval(poll, POLL_MS);
    return () => {
      stopped = true;
      clearInterval(timer);
    };
  }, [id]);

  return { text, status };
}
