import { Folder, FolderPlus, Plus, X } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import type { Actions } from "@/App";
import { api } from "@/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useT } from "@/i18n";
import type { State } from "@/types";

/** The folders devberth scans: list, remove, add with the system folder dialog or by typing a path. */
export function Folders({ state, actions, large }: { state: State; actions: Actions; large?: boolean }) {
  const t = useT();
  const [path, setPath] = useState("");
  const [typing, setTyping] = useState(!state.canPick);

  const pick = () =>
    actions.run("roots", async () => {
      const r = await api.pickRoot(t.folders);
      if (r.added) toast.success(t.folderAdded, { description: r.added });
    });
  const add = () => {
    const p = path.trim();
    if (!p) return;
    actions.run("roots", async () => {
      await api.roots({ add: p });
      setPath("");
      toast.success(t.folderAdded, { description: p });
    });
  };

  return (
    <div className="space-y-3">
      {state.roots.length > 0 && (
        <ul className="space-y-1">
          {state.roots.map((r) => (
            <li key={r} className="group flex h-8 items-center gap-2 rounded-md bg-muted/60 pr-1 pl-2.5 text-sm">
              <Folder className="size-3.5 shrink-0 text-muted-foreground" />
              <span className="min-w-0 flex-1 truncate font-mono text-xs [direction:rtl] text-left" title={r}>
                {r}
              </span>
              <Button
                variant="ghost"
                size="icon-xs"
                className="opacity-60 group-hover:opacity-100"
                aria-label={t.remove}
                onClick={() => actions.run("roots", () => api.roots({ remove: r }))}
              >
                <X />
              </Button>
            </li>
          ))}
        </ul>
      )}

      {state.canPick && (
        <Button className="w-full" size={large ? "default" : "sm"} onClick={pick} disabled={actions.pending("roots")}>
          <FolderPlus />
          {t.pickFolder}
        </Button>
      )}

      {typing ? (
        <form
          className="flex gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            add();
          }}
        >
          <Input
            value={path}
            onChange={(e) => setPath(e.target.value)}
            placeholder={t.addFolder}
            className="h-8 font-mono text-xs"
            spellCheck={false}
            autoFocus={!state.canPick}
          />
          <Button type="submit" variant="outline" size="sm" disabled={!path.trim() || actions.pending("roots")}>
            <Plus />
            {t.add}
          </Button>
        </form>
      ) : (
        <button className="w-full text-center text-xs text-muted-foreground hover:text-foreground" onClick={() => setTyping(true)}>
          {t.orType}
        </button>
      )}
    </div>
  );
}
