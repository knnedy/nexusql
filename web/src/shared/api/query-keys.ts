import type { QueryClient } from "@tanstack/react-query";
import { studioSession } from "@/shared/lib/session-storage";

const CONNECTION = "connection";

// Everything read from the active connection is keyed under its project, so
// one project's cache can never answer for another.
function scope() {
  return [CONNECTION, studioSession.projectId() ?? ""] as const;
}

/** Query keys; prefixes double as invalidation targets. */
export const queryKeys = {
  // The program, whatever it is connected to.
  app: ["app"] as const,
  projects: ["projects"] as const,
  // Kept by the server per project, whatever the connection.
  savedQueries: (projectId: string | null) => ["projects", projectId, "queries"] as const,
  snapshots: (projectId: string | null) => ["projects", projectId, "snapshots"] as const,
  // The format list belongs to the server, not to a connection.
  exportFormats: ["export-formats"] as const,
  connection: () => scope(),
  schema: () => [...scope(), "schema"] as const,
  // Under schema, so whatever refreshes the schema refreshes the DDL too.
  tableDdl: (table: string) => [...scope(), "schema", "ddl", table] as const,
  // Under schema, so a refresh compares again; the target names the other project or a snapshot.
  compare: (target: string, schema: string | null) => [...scope(), "schema", "compare", target, schema] as const,
  match: (target: string, schema: string | null) => [...scope(), "schema", "match", target, schema] as const,
  migration: (target: string, schema: string | null) => [...scope(), "schema", "migration", target, schema] as const,
  seedPlan: () => [...scope(), "schema", "seed-plan"] as const,
  seedSample: (table: string, rows: number, nullChance: number, round: number) => [...scope(), "schema", "seed-sample", table, rows, nullChance, round] as const,
  rows: () => [...scope(), "rows"] as const,
  // Under rows, so a seed refreshes the counts; null cannot clash with a table name.
  rowCounts: () => [...scope(), "rows", null, "counts"] as const,
  // Under rows (null keeps them apart from table names), so a data edit compares again.
  compareRows: (project: string, schema: string | null) => [...scope(), "rows", null, "compare", project, schema] as const,
  matchRows: (project: string, schema: string | null) => [...scope(), "rows", null, "match", project, schema] as const,
  tableRows: (table: string) => [...scope(), "rows", table] as const,
  export: (target: string | null, tables: readonly string[] = []) => [...scope(), "export", target, ...tables] as const,
  dump: (schema: boolean, tables: readonly string[] = []) => [...scope(), "dump", schema, ...tables] as const,
  readOnly: () => [...scope(), "read-only"] as const,
  schemas: () => [...scope(), "schemas"] as const,
  editing: () => [...scope(), "editing"] as const,
  tableEditing: (table: string) => [...scope(), "table-editing", table] as const,
  // Not under schema: a refresh must not re-ask every preview.
  ddlPreview: (spec: unknown) => [...scope(), "ddl-preview", spec] as const,
};

/** Drops everything cached from any connection; call on connect and disconnect. */
export function forgetConnection(qc: QueryClient) {
  qc.removeQueries({ queryKey: [CONNECTION] });
}
