import { describe, expect, it } from "vitest";
import type { Matching } from "@/shared/types/compare";
import { fileSlug, migrationFiles, migrationName, type MigrationSource } from "./migration";

const up: Matching = { sql: 'BEGIN;\nDROP TABLE "loans";\nCOMMIT;', statements: 1, skipped: [], deletes: ["loans"] };
const down: Matching = { sql: 'CREATE TABLE "loans" ("id" integer);', statements: 1, skipped: ["mood: values can't be reordered here"], deletes: [] };
const source: MigrationSource = { here: "bookshop", there: "staging", provider: "PostgreSQL", snapshot: false, at: new Date(2026, 11, 11, 9, 30, 5) };
const HEAD = "-- Written by NexusQL on 2026-12-11 09:30 from bookshop and staging (PostgreSQL).\n-- Review before running: rows a statement deletes don't come back with the other.\n";

describe("migration files", () => {
  it("names a migration after what it matches, as a file name can hold it", () => {
    expect(migrationName("staging", false)).toBe("match_staging");
    expect(migrationName("Before reviews: v1.0!", true)).toBe("back_to_before_reviews_v1_0");
    expect(migrationName("приложение", false)).toBe("match");
    expect(fileSlug("  Add ISBN -- now ")).toBe("add_isbn_now");
  });

  it("writes goose and dbmate as one file, leaving the transaction to the SQL", () => {
    expect(migrationFiles("goose", "match_staging", source, { up, down })).toEqual([
      {
        name: "20261211093005_match_staging.sql",
        text: `${HEAD}\n-- +goose Up\n-- +goose NO TRANSACTION\n${up.sql}\n\n-- +goose Down\n-- +goose NO TRANSACTION\n-- Not done here: mood: values can't be reordered here\n${down.sql}\n`,
      },
    ]);
    expect(migrationFiles("dbmate", "match_staging", source, { up, down })).toEqual([
      {
        name: "20261211093005_match_staging.sql",
        text: `${HEAD}\n-- migrate:up transaction:false\n${up.sql}\n\n-- migrate:down transaction:false\n-- Not done here: mood: values can't be reordered here\n${down.sql}\n`,
      },
    ]);
  });

  it("writes golang-migrate as numbered up and down files, and plain SQL without numbers", () => {
    expect(migrationFiles("golang-migrate", "match_staging", source, { up, down })).toEqual([
      { name: "20261211093005_match_staging.up.sql", text: `${HEAD}\n${up.sql}\n` },
      { name: "20261211093005_match_staging.down.sql", text: `${HEAD}\n-- Not done here: mood: values can't be reordered here\n${down.sql}\n` },
    ]);
    expect(migrationFiles("plain", "match_staging", source, { up, down }).map((f) => f.name)).toEqual(["match_staging.up.sql", "match_staging.down.sql"]);
  });

  it("says when the other side is a snapshot", () => {
    const [f] = migrationFiles("goose", "back_to_v1", { ...source, there: "v1", snapshot: true }, { up, down });
    expect(f.text.split("\n")[0]).toBe("-- Written by NexusQL on 2026-12-11 09:30 from bookshop and its snapshot v1 (PostgreSQL).");
  });
});
