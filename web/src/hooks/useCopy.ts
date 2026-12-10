import { useState } from "react";

/** Copies text to the clipboard and reports `copied` for a moment. */
export function useCopy(resetMs = 1200) {
  const [copied, setCopied] = useState(false);
  const copy = (text: string) =>
    navigator.clipboard?.writeText(text).then(() => {
      setCopied(true);
      setTimeout(() => setCopied(false), resetMs);
    });
  return { copied, copy };
}
