import type { Field } from "@/shared/types/schema";
import { emptyMeans } from "./new-row";

export const DELIMITERS = [
  { value: ",", label: "Comma" },
  { value: ";", label: "Semicolon" },
  { value: "\t", label: "Tab" },
  { value: "|", label: "Pipe" },
];

/** The columns a CSV column can go to: every one the database does not compute. */
export function importTargets(fields: Field[]): Field[] {
  return fields.filter((f) => !f.generated);
}

/** Required columns (no default, not numbered by the database) that no CSV column goes to. */
export function unfedRequired(fields: Field[], columns: string[]): string[] {
  const fed = new Set(columns.filter(Boolean));
  return fields.filter((f) => emptyMeans(f).kind === "required" && !fed.has(f.name)).map((f) => f.name);
}

/** The first values of CSV column i, for recognising it. */
export function sampleOf(sample: string[][], i: number, count = 3): string {
  const values = sample.slice(0, count).map((row) => (row[i] ? row[i] : "(empty)"));
  return values.length ? values.join(" · ") : "No rows";
}
