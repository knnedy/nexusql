import type { ChangeSpec, ColumnChangeSpec, ColumnKind, ColumnSpec, EditingInfo, OnDelete, Reference } from "@/shared/types/editing";
import type { Field, Relation, Table } from "@/shared/types/schema";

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

/** An existing column in the Edit table form: its name, the name typed, whether it goes, and its
 * facts as edited; was keeps them as they are (unique: the single-column key's name). */
export interface ExistingRow {
  name: string;
  draft: string;
  deleted: boolean;
  /** "" keeps the type. */
  kind: ColumnKind | "";
  required: boolean;
  default: ColumnSpec["default"];
  unique: boolean;
  references: Reference | null;
  was: { kind: ColumnKind; required: boolean; default: ColumnSpec["default"]; unique: string | null; references: Reference | null };
}

const ACTIONS: OnDelete[] = ["NO ACTION", "CASCADE", "SET NULL"];

export function existingRows(t: Table, relations: Relation[] = []): ExistingRow[] {
  return t.fields.map((f) => {
    const r = relations.find((x) => x.sourceTable === t.name && x.sourceFields.length === 1 && x.sourceField === f.name);
    const references = r ? { table: r.targetTable, column: r.targetField, onDelete: ACTIONS.includes(r.onDelete as OnDelete) ? (r.onDelete as OnDelete) : "NO ACTION" } : null;
    const unique = t.uniqueKeys?.find((k) => k.columns.length === 1 && k.columns[0] === f.name)?.name ?? null;
    const was = { kind: columnKind(f), required: !f.nullable, default: currentDefault(f), unique, references };
    return { name: f.name, draft: f.name, deleted: false, kind: "", required: was.required, default: was.default, unique: !!unique, references, was };
  });
}

/** The portable kind closest to f's type; it decides which default control the form shows. */
export function columnKind(f: Field): ColumnKind {
  const kinds: Partial<Record<Field["type"], ColumnKind>> = {
    smallint: "integer", integer: "integer", serial: "integer", bigint: "big_integer", bigserial: "big_integer",
    numeric: "decimal", real: "decimal", "double precision": "decimal", varchar: "short_text", boolean: "boolean",
    date: "date", timestamp: "datetime", timestamptz: "datetime", json: "json", jsonb: "json", uuid: "uuid",
  };
  return kinds[f.type] ?? "text";
}

/** f's default as the form edits it: a literal unquoted and uncast, true or false, or now. */
export function currentDefault(f: Field): ColumnSpec["default"] {
  if (f.defaultValue == null) return NONE;
  let v = f.defaultValue.trim();
  while (/^\(.*\)$/.test(v)) v = v.slice(1, -1).trim();
  if (/^(current_timestamp(\(\d*\))?|now\(\))$/i.test(v)) return { kind: "now", value: "" };
  const cast = /^('(?:[^']|'')*'|[^':]+)::.+$/.exec(v);
  if (cast) v = cast[1];
  const quoted = /^'((?:[^']|'')*)'$/.exec(v);
  if (quoted) v = quoted[1].replaceAll("''", "'");
  if (columnKind(f) === "boolean" && /^(true|1|false|0)$/i.test(v)) v = /^(true|1)$/i.test(v) ? "true" : "false";
  return { kind: "value", value: v };
}

const blankAsNone = (d: ColumnSpec["default"]) => (d.kind === "value" && d.value === "" ? NONE : d);
const sameDefault = (a: ColumnSpec["default"], b: ColumnSpec["default"]) => a.kind === b.kind && (a.kind !== "value" || a.value === b.value);
const sameRef = (a: Reference | null, b: Reference | null) => a === b || (!!a && !!b && a.table === b.table && a.column === b.column && a.onDelete === b.onDelete);

export const defaultChanged = (r: ExistingRow) => !sameDefault(blankAsNone(r.default), r.was.default);
export const keyChanged = (r: ExistingRow) => r.unique !== !!r.was.unique || !sameRef(r.references, r.was.references);

/** What changes in r, on its new name; null when nothing does. */
function columnChange(r: ExistingRow): ColumnChangeSpec | null {
  const c: ColumnChangeSpec = { column: r.draft.trim() };
  if (r.kind) c.kind = r.kind;
  if (r.required !== r.was.required) c.required = r.required;
  const d = blankAsNone(r.default);
  if (!sameDefault(d, r.was.default)) c.default = { ...d };
  if (!sameRef(r.references, r.was.references)) {
    if (r.references) c.reference = { ...r.references };
    else c.dropReference = true;
  }
  return Object.keys(c).length > 1 ? c : null;
}

/** An index in the Edit table form: one there (existing names it) or a new one. */
export interface IndexDraft {
  id: number;
  name: string;
  /** The user typed the name; until then it follows the columns. */
  named: boolean;
  columns: string[];
  unique: boolean;
  existing: string | null;
  /** How an existing index's parts read: columns, expressions, DESC. */
  chips: string[];
  deleted: boolean;
}

/** The table's indexes, then its unique keys over several columns (one-column ones are the column's Key). */
export function indexRows(t: Table): IndexDraft[] {
  const old = (name: string, columns: string[], unique: boolean, chips: string[]): IndexDraft => ({ id: next++, name, named: true, columns, unique, existing: name, chips, deleted: false });
  return [
    ...(t.indexes ?? []).map((ix) => old(ix.name, ix.columns, !!ix.unique, ix.parts.map((p) => `${p.column ?? p.expr ?? ""}${p.desc ? " DESC" : ""}`))),
    ...(t.uniqueKeys ?? []).filter((k) => k.columns.length > 1).map((k) => old(k.name, k.columns, true, k.columns)),
  ];
}

export function newIndex(): IndexDraft {
  return { id: next++, name: "", named: false, columns: [], unique: false, existing: null, chips: [], deleted: false };
}

/** table_col1_col2_idx, or _key when unique, cut to the 63 characters Postgres keeps. */
export function indexName(table: string, columns: string[], unique: boolean): string {
  return `${table}_${columns.join("_")}_${unique ? "key" : "idx"}`.slice(0, 63);
}

/** The form's rows and indexes as the changes the server runs. */
export function changeSpec(table: string, rows: ExistingRow[], adds: ColumnDraft[], indexes: IndexDraft[] = []): ChangeSpec {
  const live = rows.filter((r) => !r.deleted);
  return {
    dropIndexes: [
      ...live.filter((r) => r.was.unique && !r.unique).map((r) => r.was.unique as string),
      ...indexes.filter((i) => i.existing && i.deleted).map((i) => i.existing as string),
    ],
    renames: live.filter((r) => r.draft.trim() !== r.name).map((r) => ({ from: r.name, to: r.draft.trim() })),
    drops: rows.filter((r) => r.deleted).map((r) => r.name),
    changes: live.map(columnChange).filter((c): c is ColumnChangeSpec => !!c),
    adds: adds.map(toSpec),
    addIndexes: [
      ...live.filter((r) => r.unique && !r.was.unique).map((r) => ({ name: indexName(table, [r.draft.trim()], true), columns: [r.draft.trim()], unique: true })),
      ...indexes.filter((i) => !i.existing).map((i) => ({ name: i.name.trim(), columns: [...i.columns], unique: i.unique })),
    ],
  };
}

export function changeCount(spec: ChangeSpec): number {
  return spec.dropIndexes.length + spec.renames.length + spec.drops.length + spec.changes.length + spec.adds.length + spec.addIndexes.length;
}

/** What rows may refuse in the changes, and what the database keeps then; null when nothing may. */
export function refusalNote(rows: ExistingRow[], count: number, atomic: boolean, dialect = "This database"): string | null {
  if (count === 0) return null;
  const one = count === 1;
  const clauses: string[] = [];
  for (const r of rows.filter((x) => !x.deleted)) {
    const name = r.draft.trim();
    if (r.required && !r.was.required) clauses.push(`${name} must have a value${one ? "" : " in every row"}`);
    if (r.kind) clauses.push(`${name} must convert to ${KIND_LABELS[r.kind]}`);
    if (r.unique && !r.was.unique) clauses.push(`${name} must not repeat a value`);
    if (r.references && (r.references.table !== r.was.references?.table || r.references.column !== r.was.references.column)) {
      clauses.push(`${one ? "" : "each "}${name} must match a row in ${r.references.table}`);
    }
  }
  if (!clauses.length) return null;
  const list = clauses.length > 1 ? `${clauses.slice(0, -1).join(", ")}, and ${clauses.at(-1)}` : clauses[0];
  const then = atomic ? "refuses and nothing is changed" : "refuses at that change and the ones before it stay";
  return `${one ? "Its row" : `Some of the ${count.toLocaleString()} rows`} may not fit: ${list}. If ${one ? "it" : "one"} doesn't, ${dialect} ${then}.`;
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
