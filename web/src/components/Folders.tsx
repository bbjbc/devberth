import { Folder, Plus, X } from "lucide-react";
import { useState } from "react";
import type { Actions } from "../App";
import { api } from "../api";
import { useT } from "../i18n";

export function Folders({ roots, actions, autoFocus }: { roots: string[]; actions: Actions; autoFocus?: boolean }) {
  const t = useT();
  const [path, setPath] = useState("");
  const add = () => {
    const p = path.trim();
    if (!p) return;
    actions.run("roots", async () => {
      await api.roots({ add: p });
      setPath("");
    });
  };
  return (
    <div className="folders">
      {roots.map((r) => (
        <div className="folder" key={r}>
          <Folder size={13} />
          <code title={r}>{r}</code>
          <button className="icon xs" title={t.remove} aria-label={t.remove} onClick={() => actions.run("roots", () => api.roots({ remove: r }))}>
            <X size={12} />
          </button>
        </div>
      ))}
      <form
        className="folder-add"
        onSubmit={(e) => {
          e.preventDefault();
          add();
        }}
      >
        <input
          value={path}
          onChange={(e) => setPath(e.target.value)}
          placeholder={t.addFolder}
          spellCheck={false}
          autoFocus={autoFocus}
        />
        <button type="submit" className="btn" disabled={!path.trim() || actions.pending("roots")}>
          <Plus size={13} />
          {t.add}
        </button>
      </form>
    </div>
  );
}
