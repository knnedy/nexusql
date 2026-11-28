import type { RowCount } from "@/shared/types/schema";

const compact = new Intl.NumberFormat("en", { notation: "compact" });

/** The short form beside a table: 1,204, 52K, ~1.2M, 100K+ or empty. */
export function formatRows({ rows, kind }: RowCount): string {
  if (kind === "exact" && rows === 0) return "empty";
  const n = rows < 10_000 ? rows.toLocaleString("en") : compact.format(rows);
  return kind === "estimate" ? `~${n}` : kind === "atLeast" ? `${n}+` : n;
}

export function describeRows({ rows, kind }: RowCount): string {
  const n = rows.toLocaleString("en");
  if (kind === "estimate") return `About ${n} rows (estimate)`;
  if (kind === "atLeast") return `More than ${n} rows`;
  return rows === 0 ? "No rows" : rows === 1 ? "1 row" : `${n} rows`;
}

/** Bar width in percent of the largest table; any rows at all stay visible. */
export function rowShare({ rows }: RowCount, max: number): number {
  return rows > 0 && max > 0 ? Math.max(8, Math.round((rows / max) * 100)) : 0;
}
