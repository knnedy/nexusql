import type { View } from "@/shared/types/schema";

/** Why the grid's rows cannot be edited, and what to do instead; null when they can. */
export function readOnlyReason(view: View | undefined, readOnly: boolean): string | null {
  if (view?.materialized) {
    return "Materialized views are read-only: their rows are stored from a query. Edit the tables it reads, then run REFRESH MATERIALIZED VIEW.";
  }
  if (view) return "Views are read-only: their rows come from a query. Edit the tables it reads instead.";
  if (readOnly) return "The connection is read-only. Turn off Read-only in the top bar to edit rows.";
  return null;
}
