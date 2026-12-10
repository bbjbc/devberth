import { Check, Copy, SquareTerminal } from "lucide-react";
import { IconTip } from "@/components/common/IconTip";
import { Button } from "@/components/ui/button";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { useCopy } from "@/hooks/useCopy";
import { useT } from "@/i18n";

interface Props {
  env: string[];
  cmd: string;
  dir: string;
}

/** Shows exactly what will run: added environment, command and folder. */
export function CommandPopover({ env, cmd, dir }: Props) {
  const t = useT();
  const { copied, copy } = useCopy();

  return (
    <Popover>
      <IconTip label={t.command}>
        <PopoverTrigger asChild>
          <Button variant="ghost" size="icon-sm" aria-label={t.command}>
            <SquareTerminal />
          </Button>
        </PopoverTrigger>
      </IconTip>
      <PopoverContent align="start" className="w-[22rem] p-3">
        <div className="mb-2 flex items-center justify-between">
          <span className="text-xs font-medium text-muted-foreground">
            {t.command}
          </span>
          <Button
            variant="ghost"
            size="icon-xs"
            aria-label={t.copy}
            onClick={() => copy([...env, cmd].join("\n"))}
          >
            {copied ? <Check /> : <Copy />}
          </Button>
        </div>
        <pre className="rounded-md border bg-muted/50 p-2.5 font-mono text-xs leading-relaxed break-all whitespace-pre-wrap">
          {env.map((e) => (
            <span key={e} className="block text-success">
              {e}
            </span>
          ))}
          {cmd}
        </pre>
        <div className="mt-3 mb-1 text-xs font-medium text-muted-foreground">
          {t.folder}
        </div>
        <p className="font-mono text-[11px] break-all text-muted-foreground">
          {dir}
        </p>
      </PopoverContent>
    </Popover>
  );
}
