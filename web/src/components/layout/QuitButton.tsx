import { Power } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { api } from "@/api";
import { IconTip } from "@/components/common/IconTip";
import { Button } from "@/components/ui/button";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { useT } from "@/i18n";

interface Props {
  running: number;
  disabled: boolean;
  onQuit: () => void;
}

/** Stops devberth itself after a confirmation. Servers it started keep running. */
export function QuitButton({ running, disabled, onQuit }: Props) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);

  const quit = async () => {
    setBusy(true);
    try {
      await api.shutdown();
      setOpen(false);
      onQuit();
    } catch (e) {
      toast.error((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <IconTip label={t.quit}>
        <PopoverTrigger asChild>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={t.quit}
            disabled={disabled}
          >
            <Power />
          </Button>
        </PopoverTrigger>
      </IconTip>
      <PopoverContent align="end" className="w-72">
        <h4 className="text-sm leading-none font-medium">{t.quitTitle}</h4>
        <p className="mt-2 text-sm text-muted-foreground">
          {t.quitBody(running)}
        </p>
        <div className="mt-4 flex justify-end gap-2">
          <Button variant="ghost" size="sm" onClick={() => setOpen(false)}>
            {t.close}
          </Button>
          <Button
            variant="destructive"
            size="sm"
            disabled={busy}
            onClick={quit}
          >
            <Power />
            {t.quitConfirm}
          </Button>
        </div>
      </PopoverContent>
    </Popover>
  );
}
