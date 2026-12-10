import { X } from "lucide-react";

export interface Toast {
  id: number;
  text: string;
}

export function Toasts({ items, onDismiss }: { items: Toast[]; onDismiss: (id: number) => void }) {
  if (items.length === 0) return null;
  return (
    <div className="toasts" role="status">
      {items.map((x) => (
        <div className="toast" key={x.id}>
          <span>{x.text}</span>
          <button className="icon xs" onClick={() => onDismiss(x.id)} aria-label="dismiss">
            <X size={12} />
          </button>
        </div>
      ))}
    </div>
  );
}
