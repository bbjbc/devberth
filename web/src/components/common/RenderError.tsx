import { TriangleAlert } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { useT } from "@/i18n";
import { cn } from "@/lib/utils";

interface Props {
  title: string;
  error: Error;
  onRetry: () => void;
  className?: string;
}

/** Shown in place of a part of the screen that failed to render. */
export function RenderError({ title, error, onRetry, className }: Props) {
  const t = useT();
  return (
    <Card role="alert" className={cn("gap-2 p-4", className)}>
      <div className="flex items-center gap-2 text-sm font-medium text-destructive">
        <TriangleAlert className="size-4 shrink-0" />
        <span className="min-w-0 truncate">{title}</span>
      </div>
      <p className="font-mono text-xs break-all text-muted-foreground">
        {error.message}
      </p>
      <div>
        <Button variant="outline" size="sm" onClick={onRetry}>
          {t.retry}
        </Button>
      </div>
    </Card>
  );
}
