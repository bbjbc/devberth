import { ArrowUpCircle, Check, Copy, X } from "lucide-react";
import { useEffect, useState } from "react";
import { api, type UpdateInfo } from "@/api";
import { Button } from "@/components/ui/button";
import { useCopy } from "@/hooks/useCopy";
import { usePersistentState } from "@/hooks/usePersistentState";
import { useT } from "@/i18n";

const CMD = "devberth update";

/**
 * Says when a newer devberth release exists. devberth asks GitHub for it (at most every
 * few hours); closing the notice hides it until the next release. The parent keys this by
 * the running version, so after an update it asks again and the notice goes away.
 */
export function UpdateBanner() {
  const t = useT();
  const { copied, copy } = useCopy();
  const [info, setInfo] = useState<UpdateInfo | null>(null);
  const [hidden, setHidden] = usePersistentState<string>(
    "devberth.updateHidden",
    "",
  );

  useEffect(() => {
    let live = true;
    api
      .update()
      .then((v) => live && setInfo(v))
      .catch(() => live && setInfo(null));
    return () => {
      live = false;
    };
  }, []);

  if (!info?.newer || !info.latest || hidden === info.latest) return null;

  return (
    <div
      role="status"
      className="mb-4 flex flex-wrap items-center gap-x-3 gap-y-2 rounded-lg border bg-muted/40 px-4 py-3 text-sm"
    >
      <ArrowUpCircle className="size-4 shrink-0 text-primary" />
      <span className="min-w-0">
        {t.updateAvailable(info.latest, info.current)}
      </span>
      <span className="flex min-w-0 items-center gap-1 rounded-md border bg-background py-0.5 pr-0.5 pl-2 font-mono text-xs">
        {CMD}
        <Button
          variant="ghost"
          size="icon-xs"
          aria-label={t.copy}
          onClick={() => copy(CMD)}
        >
          {copied ? <Check /> : <Copy />}
        </Button>
      </span>
      {info.url && (
        <a
          href={info.url}
          target="_blank"
          rel="noreferrer"
          className="text-muted-foreground underline-offset-4 hover:text-foreground hover:underline"
        >
          {t.releaseNotes}
        </a>
      )}
      <Button
        variant="ghost"
        size="icon-xs"
        className="ml-auto"
        aria-label={t.close}
        onClick={() => setHidden(info.latest ?? "")}
      >
        <X />
      </Button>
    </div>
  );
}
