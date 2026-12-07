/** A portable column type: the same on every database. */
export type ColumnKind =
  | "text" | "short_text" | "integer" | "big_integer" | "auto_number" | "decimal"
  | "boolean" | "date" | "datetime" | "json" | "uuid";

/** What the schema editor offers on this connection: each kind's type here, and add-column limits. */
export interface EditingInfo {
  types: { kind: ColumnKind; type: string }[];
  add: { unique: boolean; referenceDefault: boolean; timeDefault: boolean; requiredNeedsDefault: boolean };
}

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
