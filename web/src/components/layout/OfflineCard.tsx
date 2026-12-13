import { Check, Copy, Power, Unplug } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { useCopy } from "@/hooks/useCopy";
import type { Conn } from "@/hooks/useDevberthState";
import { useT } from "@/i18n";

const loopback = (h: string) =>
  h === "" || h === "localhost" || h === "::1" || h.startsWith("127.");

/** Shown while devberth does not answer: after quitting, or when it went away. */
export function OfflineCard({ conn, bind }: { conn: Conn; bind?: string }) {
  const t = useT();
  const { copied, copy } = useCopy();
  const quit = conn === "quit";
  const Icon = quit ? Power : Unplug;
  // On a shared server devberth listens beyond loopback; starting it the same way keeps this link working.
  const cmd = bind && !loopback(bind) ? `devberth --host ${bind}` : "devberth";

  return (
    <Card className="mx-auto mt-10 max-w-md gap-0 p-8">
      <div className="mb-4 grid size-10 place-items-center rounded-full bg-muted">
        <Icon className="size-5 text-muted-foreground" />
      </div>
      <h2 className="text-lg font-semibold tracking-tight">
        {quit ? t.quitDoneTitle : t.offlineTitle}
      </h2>
      <p className="mt-1 mb-6 text-sm text-muted-foreground">{t.offlineBody}</p>
      <div className="flex items-center gap-2 rounded-md border bg-muted/50 py-1.5 pr-1.5 pl-3 font-mono text-sm">
        <span className="min-w-0 flex-1 truncate">{cmd}</span>
        <Button
          variant="ghost"
          size="icon-xs"
          aria-label={t.copy}
          onClick={() => copy(cmd)}
        >
          {copied ? <Check /> : <Copy />}
        </Button>
      </div>
    </Card>
  );
}
