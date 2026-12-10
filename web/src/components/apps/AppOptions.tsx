import { GitBranch, Link2 } from "lucide-react";
import type { ReactNode } from "react";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Toggle } from "@/components/ui/toggle";
import { useT } from "@/i18n";
import type { App } from "@/types";
import { type Launch, unitKey } from "./launch";
import type { Pref } from "./prefs";

const NO_API = "__none__";

interface Props {
  app: App;
  launch: Launch;
  setPref: (p: Pref) => void;
}

/** Worktree, toggles and API link — each shown only when there is a choice. */
export function AppOptions({ app, launch, setPref }: Props) {
  const t = useT();
  const { worktree, toggles, enabled, targets, link } = launch;
  const showWorktree = app.worktrees.length > 1;
  const showLink = !!app.link && (targets.length > 0 || !!link);
  if (!showWorktree && toggles.length === 0 && !showLink) return null;

  const flip = (name: string, on: boolean) => {
    const next = new Set(enabled);
    if (on) next.add(name);
    else next.delete(name);
    setPref({ toggles: [...next] });
  };

  return (
    <div className="flex flex-wrap items-center gap-1.5 px-4 pb-3">
      {showWorktree && (
        <ChipSelect
          icon={<GitBranch className="size-3.5" />}
          label={t.worktree}
          value={worktree?.name}
          onChange={(v) => setPref({ worktree: v })}
          options={app.worktrees.map((w) => ({ value: w.name, label: w.name }))}
        />
      )}

      {toggles.map((name) => (
        <Toggle
          key={name}
          size="sm"
          variant="outline"
          pressed={enabled.has(name)}
          onPressedChange={(on) => flip(name, on)}
          className="h-7 min-w-0 px-2 text-xs font-normal data-[state=on]:border-foreground/30 data-[state=on]:bg-foreground data-[state=on]:text-background"
          title={Object.entries(app.toggles?.[name] ?? {})
            .map(([k, v]) => `${k}=${v}`)
            .join("\n")}
        >
          {name}
        </Toggle>
      ))}

      {showLink && (
        <ChipSelect
          icon={<Link2 className="size-3.5" />}
          label={app.link?.env ?? t.api}
          value={link || NO_API}
          onChange={(v) => setPref({ link: v === NO_API ? "" : v })}
          options={[
            { value: NO_API, label: t.noApi },
            ...targets.map((u) => ({ value: unitKey(u), label: unitKey(u) })),
          ]}
        />
      )}
    </div>
  );
}

interface ChipSelectProps {
  icon: ReactNode;
  label: string;
  value: string | undefined;
  onChange: (v: string) => void;
  options: { value: string; label: string }[];
}

function ChipSelect({
  icon,
  label,
  value,
  onChange,
  options,
}: ChipSelectProps) {
  return (
    <Select value={value} onValueChange={onChange}>
      <SelectTrigger
        size="sm"
        className="h-7 max-w-48 gap-1.5 px-2 text-xs"
        aria-label={label}
      >
        {icon}
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {options.map((o) => (
          <SelectItem key={o.value} value={o.value} className="text-xs">
            {o.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
