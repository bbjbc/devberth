import { FolderSearch } from "lucide-react";
import { Folders } from "@/components/folders/Folders";
import { Card } from "@/components/ui/card";
import { useT } from "@/i18n";
import type { State } from "@/types";

/** First run (no folders yet) or folders without any dev server. */
export function NoAppsCard({ state }: { state: State }) {
  const t = useT();
  const first = state.roots.length === 0;
  return (
    <Card className="mx-auto mt-10 max-w-md gap-0 p-8">
      <div className="mb-4 grid size-10 place-items-center rounded-full bg-muted">
        <FolderSearch className="size-5 text-muted-foreground" />
      </div>
      <h2 className="text-lg font-semibold tracking-tight">
        {first ? t.welcomeTitle : t.noAppsTitle}
      </h2>
      <p className="mt-1 mb-6 text-sm text-muted-foreground">
        {first ? t.welcomeBody : t.noAppsBody}
      </p>
      <Folders state={state} large />
    </Card>
  );
}
