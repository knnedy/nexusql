import type { DatabaseProvider } from "./provider";

/** Where something is: only in the open project, only in the other, or in both but differently. */
export type Side = "here" | "there" | "both";

export interface ColumnFacts {
  type: string;
  required?: boolean;
  default?: string;
  computes?: string;
}

export interface ColumnDiff {
  name: string;
  side: Side;
  here?: ColumnFacts;
  there?: ColumnFacts;
  differs?: ("type" | "required" | "default" | "computes")[];
}

/** A key as text; indexes, unique keys and checks match by shape, references by their columns. */
export interface KeyDiff {
  kind: "primary key" | "unique" | "reference" | "index" | "check";
  side: Side;
  here?: string;
  there?: string;
}

export interface TableDiff {
  name: string;
  side: Side;
  columns?: ColumnDiff[];
  keys?: KeyDiff[];
}

export interface NamedDiff {
  name: string;
  side: Side;
  here?: string;
  there?: string;
}

export interface SchemaDiff {
  tables: TableDiff[];
  views: NamedDiff[];
  enums: NamedDiff[];
}

/** The open schema against one of another saved project's; schemas is [] with one per connection. */
export interface Comparison {
  there: { id: string; name: string; provider: DatabaseProvider };
  schema: string;
  schemas: { name: string; tables: number }[];
  diff: SchemaDiff;
}

/** The SQL that makes the open schema match another project's. */
export interface Matching {
  sql: string;
  /** In sql, BEGIN and COMMIT aside. */
  statements: number;
  /** What it can't do here, and why. */
  skipped: string[];
  /** Tables, and table.column, it removes with their data. */
  deletes: string[];
}

/** A project's schema saved at one moment: no rows. */
export interface Snapshot {
  id: string;
  projectId: string;
  name: string;
  /** The schema (MySQL: database) it was taken of. */
  schema: string;
  provider: DatabaseProvider;
  tables: number;
  views: number;
  takenAt: string;
}

/** The SQL to match as a migration: down undoes up. */
export interface Migration {
  up: Matching;
  down: Matching;
}
