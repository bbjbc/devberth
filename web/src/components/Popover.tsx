import { useEffect, useRef, useState, type ReactNode } from "react";

interface Props {
  trigger: (open: boolean, toggle: () => void) => ReactNode;
  children: (close: () => void) => ReactNode;
  align?: "start" | "end";
}

/** A small anchored panel that closes on outside click and Escape. */
export function Popover({ trigger, children, align = "start" }: Props) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    document.addEventListener("mousedown", onDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  return (
    <div className="pop-anchor" ref={ref}>
      {trigger(open, () => setOpen((o) => !o))}
      {open && <div className={`pop al-${align}`}>{children(() => setOpen(false))}</div>}
    </div>
  );
}
