import { FolderOpen } from "lucide-react";
import { IconTip } from "@/components/common/IconTip";
import { Button } from "@/components/ui/button";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { useT } from "@/i18n";
import type { State } from "@/types";
import { Folders } from "./Folders";

export function FoldersPopover({ state }: { state: State | null }) {
  const t = useT();
  return (
    <Popover>
      <IconTip label={t.folders}>
        <PopoverTrigger asChild>
          <Button variant="ghost" size="icon-sm" aria-label={t.folders}>
            <FolderOpen />
          </Button>
        </PopoverTrigger>
      </IconTip>
      <PopoverContent align="end" className="w-96">
        <div className="mb-3 space-y-1">
          <h4 className="text-sm leading-none font-medium">{t.folders}</h4>
          <p className="text-sm text-muted-foreground">{t.foldersHint}</p>
        </div>
        {state && <Folders state={state} />}
      </PopoverContent>
    </Popover>
  );
}
