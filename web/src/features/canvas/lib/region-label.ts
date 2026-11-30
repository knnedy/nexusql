import type { GroupNodeData } from "@/features/canvas/types";

// order_items, customer-addresses and userAccounts read as "Order items" and so on.
const asWords = (name: string) => {
  const words = name.replace(/([a-z0-9])([A-Z])/g, "$1 $2").replace(/[_\-\s]+/g, " ").trim().toLowerCase();
  return words.charAt(0).toUpperCase() + words.slice(1);
};

/** A region's label: its main table written as a subject, so it never reads as a table itself. */
export function regionLabel({ name, count, unlinked }: GroupNodeData): { title: string; count: string } {
  return { title: unlinked ? name : asWords(name) || name, count: `${count} ${count === 1 ? "table" : "tables"}` };
}
