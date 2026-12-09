/** A portable column type: the same on every database. */
export type ColumnKind =
  | "text" | "short_text" | "integer" | "big_integer" | "auto_number" | "decimal"
  | "boolean" | "date" | "datetime" | "json" | "uuid";

/** What the schema editor offers on this connection: each kind's type here, and its limits. */
export interface EditingInfo {
  types: { kind: ColumnKind; type: string }[];
  add: { unique: boolean; referenceDefault: boolean; timeDefault: boolean; requiredNeedsDefault: boolean };
  /** What DROP COLUMN refuses here, beyond keys and columns other tables point to. */
  drop: { unique: boolean; indexed: boolean; ownReference: boolean; checked: boolean };
  /** A run of changes undoes together when one is refused. */
  atomic: boolean;
  /** Existing columns' type, Required, default and reference can change. */
  change: { columns: boolean };
  /** Those changes copy the table into its new shape rather than altering it in place. */
  rebuild: boolean;
}

/** What stands in the way of changing one table. */
export interface TableEditing {
  /** Column: why it can't be deleted. */
  locked: Record<string, string>;
  /** Unique key: why it can't be dropped. */
  lockedIndexes: Record<string, string>;
  pointedToBy: { table: string; columns: string[]; to: string[] }[];
}

/** The Edit table form's changes, run in this order; changes and new indexes use new names. */
export interface ChangeSpec {
  /** Indexes and unique keys, by name. */
  dropIndexes: string[];
  renames: { from: string; to: string }[];
  drops: string[];
  changes: ColumnChangeSpec[];
  adds: ColumnSpec[];
  addIndexes: IndexSpec[];
}

/** What changes in one existing column; what's left out stays. */
export interface ColumnChangeSpec {
  column: string;
  kind?: ColumnKind;
  required?: boolean;
  default?: ColumnSpec["default"];
  reference?: Reference;
  dropReference?: boolean;
}

export interface IndexSpec {
  name: string;
  columns: string[];
  unique: boolean;
}

export type Reference = NonNullable<ColumnSpec["references"]>;

export type OnDelete = "NO ACTION" | "CASCADE" | "SET NULL";

export interface ColumnSpec {
  name: string;
  kind: ColumnKind | "";
  required: boolean;
  default: { kind: "none" | "value" | "now"; value: string };
  key: "" | "primary" | "unique";
  references?: { table: string; column: string; onDelete: OnDelete };
}

export interface TableSpec {
  name: string;
  columns: ColumnSpec[];
}
