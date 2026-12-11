import { api } from "@/shared/api/client";
import type { RowTable } from "@/shared/types/compare";
import type { Words } from "./compare";

export const compareRows = (id: string, schema: string | null) => api.compareRows(id, schema ?? undefined);

/** A line of a table's differences: rows changed alike, or a row on one side only. */
export type RowLine =
  | { kind: "changed"; keys: string[]; columns: string[]; here: unknown[]; there: unknown[] }
  | { kind: "here" | "there"; key: string; values: unknown[] };

const count = (n: number, one: string, many: string) => `${n.toLocaleString()} ${n === 1 ? one : many}`;

/** The summary line's parts; none when every compared table holds the same rows. */
export function rowSummary(tables: RowTable[], w: Pick<Words, "onlyHere" | "onlyThere">): string[] {
  const compared = tables.filter((t) => !t.leftOut);
  const sum = (k: keyof RowTable["counts"]) => compared.reduce((n, t) => n + t.counts[k], 0);
  const differ = compared.filter((t) => t.counts.changed + t.counts.onlyHere + t.counts.onlyThere > 0).length;
  if (differ === 0) return [];
  const leftOut = tables.length - compared.length;
  const [changed, onlyHere, onlyThere] = [sum("changed"), sum("onlyHere"), sum("onlyThere")];
  return [
    count(differ, "table differs", "tables differ"),
    changed && count(changed, "row changed", "rows changed"),
    onlyHere && `${onlyHere.toLocaleString()} ${w.onlyHere}`,
    onlyThere && `${onlyThere.toLocaleString()} ${w.onlyThere}`,
    leftOut && count(leftOut, "table left out", "tables left out"),
  ].filter((p): p is string => !!p);
}

/** What a table's differences read as: changed rows first, folded when changed alike. */
export function lines(t: RowTable): RowLine[] {
  const at = (n: string) => t.columns.indexOf(n);
  const keyOf = (row: unknown[]) => t.key.map((k) => shown(row[at(k)]).text).join(", ");
  const folded = new Map<string, Extract<RowLine, { kind: "changed" }>>();
  for (const c of t.changed) {
    const here = c.differs.map((n) => c.here[at(n)]);
    const there = c.differs.map((n) => c.there[at(n)]);
    const id = JSON.stringify([c.differs, here, there]);
    const line = folded.get(id);
    if (line) line.keys.push(keyOf(c.here));
    else folded.set(id, { kind: "changed", keys: [keyOf(c.here)], columns: c.differs, here, there });
  }
  const rest = t.columns.flatMap((n, i) => (t.key.includes(n) ? [] : [i]));
  const one = (kind: "here" | "there") => (row: unknown[]): RowLine => ({ kind, key: keyOf(row), values: rest.map((i) => row[i]) });
  return [...folded.values(), ...t.onlyThere.map(one("there")), ...t.onlyHere.map(one("here"))];
}

const LONG = 120;

/** A value as a cell shows it; quiet for NULL and empty text, which read as words. */
export function shown(v: unknown): { text: string; quiet: boolean } {
  if (v === null || v === undefined) return { text: "NULL", quiet: true };
  if (v === "") return { text: "empty", quiet: true };
  const text = typeof v === "object" ? JSON.stringify(v) : String(v);
  return { text: text.length > LONG ? `${text.slice(0, LONG)}…` : text, quiet: false };
}

/** Under a table's name: its rows on each side, what pairs them, and what isn't compared. */
export function tableNote(t: RowTable): string {
  const rows = t.hereRows === t.thereRows ? `${count(t.hereRows, "row", "rows")} each` : `${count(t.hereRows, "row", "rows")} here · ${t.thereRows.toLocaleString()} there`;
  const parts = [rows, `paired by ${t.key.join(", ")}`];
  if (t.notCompared.length) parts.push(`${t.notCompared.join(", ")} not compared`);
  return parts.join(" · ");
}
