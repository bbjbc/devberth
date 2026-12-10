/** Placeholder cards while the first state arrives. */
export function LoadingGrid() {
  return (
    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
      {["a", "b", "c"].map((k) => (
        <div
          key={k}
          className="h-40 animate-pulse rounded-xl border bg-muted/40"
        />
      ))}
    </div>
  );
}
