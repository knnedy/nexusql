import type { ChangeSpec, ColumnKind, ColumnSpec, EditingInfo, OnDelete } from "@/shared/types/editing";
import type { Table } from "@/shared/types/schema";

/** A column being written in the editor; key tells drafts apart while names are blank. */
export type ColumnDraft = Omit<ColumnSpec, "references"> & { id: number; references: Required<ColumnSpec>["references"] | null };

/** A column another can reference: a single-column primary key or unique column. */
export interface KeyTarget {
  table: string;
  column: string;
  type: string;
}

export const KIND_LABELS: Record<ColumnKind, string> = {
  text: "Text",
  short_text: "Short text",
  integer: "Integer",
  big_integer: "Big integer",
  auto_number: "Auto number",
  decimal: "Decimal",
  boolean: "True / false",
  date: "Date",
  datetime: "Date & time",
  json: "JSON",
  uuid: "UUID",
};

export const ON_DELETE: { value: OnDelete; label: string }[] = [
  { value: "NO ACTION", label: "Refuse while rows point to it" },
  { value: "CASCADE", label: "Delete with it" },
  { value: "SET NULL", label: "Set to null" },
];

let next = 1;
const NONE = { kind: "none", value: "" } as const;

export function blankColumn(): ColumnDraft {
  return { id: next++, name: "", kind: "text", required: false, default: NONE, key: "", references: null };
}

export function idColumn(): ColumnDraft {
  return { ...blankColumn(), name: "id", kind: "auto_number", required: true, key: "primary" };
}

/** Changes the kind; an auto number is the required primary key, and only a date and time keeps "now". */
export function withKind(c: ColumnDraft, kind: ColumnKind): ColumnDraft {
  if (kind === "auto_number") return { ...c, kind, key: "primary", required: true, default: NONE, references: null };
  const keepsNow = kind === "datetime" || c.default.kind !== "now";
  return { ...c, kind, default: keepsNow ? c.default : NONE };
}

/** Changes the key; a primary key is required, and an auto number without one is an integer. */
export function withKey(c: ColumnDraft, key: ColumnDraft["key"]): ColumnDraft {
  const kind = c.kind === "auto_number" && key !== "primary" ? "integer" : c.kind;
  return { ...c, key, kind, required: key === "primary" || c.required, references: key ? null : c.references };
}

/** Points the column at a key (its type follows the key's), or at nothing. */
export function withReference(c: ColumnDraft, target: KeyTarget | null, onDelete: OnDelete = "NO ACTION"): ColumnDraft {
  if (!target) return { ...c, references: null, kind: c.kind || "integer" };
  const kind = c.kind === "auto_number" ? "integer" : c.kind;
  return { ...c, kind, key: "", references: { table: target.table, column: target.column, onDelete } };
}

/** What the server is sent: names trimmed, no kind on a reference, an empty value as no default. */
export function toSpec(c: ColumnDraft): ColumnSpec {
  const value = c.default.kind === "value" && c.default.value === "" ? NONE : c.default;
  const spec: ColumnSpec = { name: c.name.trim(), kind: c.references ? "" : c.kind, required: c.required, default: { ...value }, key: c.key };
  if (c.references) spec.references = { ...c.references };
  return spec;
}

/** Single-column keys of every table, which a new column may reference. */
export function keyTargets(tables: Table[]): KeyTarget[] {
  const out: KeyTarget[] = [];
  for (const t of [...tables].sort((a, b) => a.name.localeCompare(b.name))) {
    const singles = [t.primaryKey, ...(t.unique ?? [])].filter((k): k is string[] => k?.length === 1).map((k) => k[0]);
    for (const col of singles) {
      const f = t.fields.find((x) => x.name === col);
      if (f) out.push({ table: t.name, column: col, type: f.nativeType });
    }
  }
  return out;
}

export function summary(cols: ColumnDraft[]): string {
  const refs = cols.filter((c) => c.references).length;
  const n = `${cols.length} ${cols.length === 1 ? "column" : "columns"}`;
  return refs ? `${n} · ${refs} ${refs === 1 ? "reference" : "references"}` : n;
}

/** What to know before adding c to a table that has rows: the database's limits, or rows to fill. */
export function addColumnNote(c: ColumnDraft, rules: EditingInfo["add"], table: string, rows: number, dialect = "This database"): string | null {
  const limits = [
    !rules.unique && "a unique column",
    rules.requiredNeedsDefault && "a required column without a default",
    !rules.timeDefault && "a column whose default is the current time",
    !rules.referenceDefault && "a reference with a default",
  ].filter(Boolean);
  if (limits.length) {
    const list = limits.length > 1 ? `${limits.slice(0, -1).join(", ")} or ${limits.at(-1)}` : limits[0];
    return `${dialect} can't add ${list} to a table that exists.`;
  }
  const noDefault = c.default.kind === "none" || (c.default.kind === "value" && c.default.value === "");
  if (c.required && noDefault && rows > 0) {
    return `${table} has ${rows.toLocaleString()} ${rows === 1 ? "row" : "rows"}, and a required column needs a default to fill them.`;
  }
  return null;
}

/** An existing column in the Edit table form: its name, the name typed, and whether it goes. */
export interface ExistingRow {
  name: string;
  draft: string;
  deleted: boolean;
}

export function existingRows(t: Table): ExistingRow[] {
  return t.fields.map((f) => ({ name: f.name, draft: f.name, deleted: false }));
}

/** The form's rows as the changes the server runs. */
export function changeSpec(rows: ExistingRow[], adds: ColumnDraft[]): ChangeSpec {
  return {
    renames: rows.filter((r) => !r.deleted && r.draft.trim() !== r.name).map((r) => ({ from: r.name, to: r.draft.trim() })),
    drops: rows.filter((r) => r.deleted).map((r) => r.name),
    adds: adds.map(toSpec),
  };
}

export function changeCount(spec: ChangeSpec): number {
  return spec.renames.length + spec.drops.length + spec.adds.length;
}

/** What this database won't delete, said before trying; null when it only refuses keys. */
export function dropNote(rules: EditingInfo["drop"], dialect = "This database"): string | null {
  const adjectives = [rules.unique && "unique", rules.indexed && "indexed"].filter((a): a is string => !!a);
  const clauses = [rules.ownReference && "references another table", rules.checked && "is used by a CHECK constraint"].filter((c): c is string => !!c);
  const parts = [...(adjectives.length ? [`is ${adjectives.join(clauses.length ? ", " : " or ")}`] : []), ...clauses];
  if (!parts.length) return null;
  const list = parts.length > 1 ? `${parts.slice(0, -1).join(", ")} or ${parts.at(-1)}` : parts[0];
  return `${dialect} can't delete a column that ${list}.`;
}
