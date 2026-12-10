const normalize = (p: string) => p.replaceAll("\\", "/").replace(/\/+$/, "");

/**
 * Shows a folder relative to the scanned folder that holds it:
 * root "C:/dev/personal", path "C:/dev/personal/shop/web" -> "shop/web".
 * The root itself shows as its own name.
 */
export function relativeToRoots(path: string, roots: string[]): string {
  const p = normalize(path);
  const lp = p.toLowerCase();
  const sorted = roots.map(normalize).sort((a, b) => b.length - a.length);
  for (const r of sorted) {
    const lr = r.toLowerCase();
    if (lp === lr || lp.startsWith(`${lr}/`)) {
      const rest = p.slice(r.length).replace(/^\//, "");
      return rest || (r.split("/").pop() ?? r);
    }
  }
  return p;
}
