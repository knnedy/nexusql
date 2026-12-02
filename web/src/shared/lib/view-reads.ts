const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

/** The names among `names` a view's query mentions as whole words, ignoring case; never the view itself. */
export function viewReads(view: string, definition: string, names: string[]): string[] {
  return names
    .filter((n) => n !== view && new RegExp(`(^|[^\\w$])${escape(n)}([^\\w$]|$)`, "i").test(definition))
    .sort((a, b) => a.localeCompare(b));
}
