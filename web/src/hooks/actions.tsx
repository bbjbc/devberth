import {
  createContext,
  type ReactNode,
  useContext,
  useMemo,
  useRef,
  useState,
} from "react";
import { toast } from "sonner";

export interface Actions {
  /**
   * Runs an action at most once at a time per key. Errors become toasts and
   * the screen refreshes afterwards.
   */
  run: (key: string, fn: () => Promise<unknown>) => Promise<void>;
  pending: (key: string) => boolean;
  openLog: (id: string) => void;
  refresh: () => void;
}

const ActionsContext = createContext<Actions | null>(null);

interface ProviderProps {
  refresh: () => void;
  openLog: (id: string) => void;
  children: ReactNode;
}

export function ActionsProvider({ refresh, openLog, children }: ProviderProps) {
  const running = useRef(new Set<string>());
  const [pendingKeys, setPendingKeys] = useState<ReadonlySet<string>>(
    new Set(),
  );

  const value = useMemo<Actions>(() => {
    const sync = () => setPendingKeys(new Set(running.current));
    return {
      async run(key, fn) {
        if (running.current.has(key)) return;
        running.current.add(key);
        sync();
        try {
          await fn();
        } catch (e) {
          toast.error((e as Error).message);
        } finally {
          running.current.delete(key);
          sync();
          refresh();
        }
      },
      pending: (key) => pendingKeys.has(key),
      openLog,
      refresh,
    };
  }, [pendingKeys, refresh, openLog]);

  return (
    <ActionsContext.Provider value={value}>{children}</ActionsContext.Provider>
  );
}

export function useActions(): Actions {
  const ctx = useContext(ActionsContext);
  if (!ctx) throw new Error("useActions must be used inside ActionsProvider");
  return ctx;
}
