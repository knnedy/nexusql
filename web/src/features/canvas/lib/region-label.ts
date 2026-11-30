import type { GroupNodeData } from "@/features/canvas/types";

/** A region's label: it gathers around its most-linked table, unless it is the unlinked rest. */
export function regionLabel({ name, count, unlinked }: GroupNodeData): { title: string; count: string } {
  return { title: unlinked ? name : `Around ${name}`, count: `${count} ${count === 1 ? "table" : "tables"}` };
}
