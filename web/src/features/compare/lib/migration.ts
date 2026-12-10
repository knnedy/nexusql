import type { Matching } from "@/shared/types/compare";

export type MigrationTool = "goose" | "dbmate" | "golang-migrate" | "plain";

export const MIGRATION_TOOLS: { id: MigrationTool; label: string; shape: string }[] = [
  { id: "goose", label: "goose", shape: "One file, -- +goose Up / Down" },
  { id: "dbmate", label: "dbmate", shape: "One file, -- migrate:up / down" },
  { id: "golang-migrate", label: "golang-migrate", shape: "Two numbered files, .up.sql and .down.sql" },
  { id: "plain", label: "Plain SQL", shape: "Two files, no numbers or tool markers" },
];

/** Where a migration comes from, for the comment at the top of its files. */
export interface MigrationSource {
  here: string;
  there: string;
  /** The kind of database, as people call it. */
  provider: string;
  snapshot: boolean;
  at: Date;
}

/** A name as a file name holds it: lower case letters, digits and underscores. */
export const fileSlug = (s: string) =>
  s
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "_")
    .replace(/^_|_$/g, "");

/** The name a migration starts with, after what it matches. */
export const migrationName = (there: string, snapshot: boolean) => [snapshot ? "back_to" : "match", fileSlug(there)].filter(Boolean).join("_");

const pad = (n: number) => String(n).padStart(2, "0");

/** The files a tool wants for up and down; the SQL keeps its own BEGIN/COMMIT. */
export function migrationFiles(tool: MigrationTool, name: string, src: MigrationSource, m: { up: Matching; down: Matching }): { name: string; text: string }[] {
  const d = src.at;
  const day = `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
  const stamp = `${day.replaceAll("-", "")}${pad(d.getHours())}${pad(d.getMinutes())}${pad(d.getSeconds())}`;
  const from = src.snapshot ? `${src.here} and its snapshot ${src.there}` : `${src.here} and ${src.there}`;
  const head = `-- Written by NexusQL on ${day} ${pad(d.getHours())}:${pad(d.getMinutes())} from ${from} (${src.provider}).\n-- Review before running: rows a statement deletes don't come back with the other.\n`;
  const body = (s: Matching) => [...s.skipped.map((x) => `-- Not done here: ${x.replaceAll("\n", " ")}`), s.sql].join("\n");
  switch (tool) {
    case "goose":
      return [{ name: `${stamp}_${name}.sql`, text: `${head}\n-- +goose Up\n-- +goose NO TRANSACTION\n${body(m.up)}\n\n-- +goose Down\n-- +goose NO TRANSACTION\n${body(m.down)}\n` }];
    case "dbmate":
      return [{ name: `${stamp}_${name}.sql`, text: `${head}\n-- migrate:up transaction:false\n${body(m.up)}\n\n-- migrate:down transaction:false\n${body(m.down)}\n` }];
    default: {
      const prefix = tool === "golang-migrate" ? `${stamp}_` : "";
      return [
        { name: `${prefix}${name}.up.sql`, text: `${head}\n${body(m.up)}\n` },
        { name: `${prefix}${name}.down.sql`, text: `${head}\n${body(m.down)}\n` },
      ];
    }
  }
}
