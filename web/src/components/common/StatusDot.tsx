import { cn } from "@/lib/utils";

const tone: Record<string, string> = {
  running: "bg-success shadow-[0_0_0_3px] shadow-success/15",
  starting: "animate-[pulse-dot_1.2s_ease-in-out_infinite] bg-warning",
  installing: "animate-[pulse-dot_1.2s_ease-in-out_infinite] bg-warning",
  "no-port": "bg-warning",
  failed: "bg-destructive",
  dead: "bg-destructive",
  exited: "bg-muted-foreground/30",
  idle: "bg-muted-foreground/30",
};

export function StatusDot({
  status,
  className,
}: {
  status: string;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-block size-2 shrink-0 rounded-full",
        tone[status] ?? tone.idle,
        className,
      )}
    />
  );
}
