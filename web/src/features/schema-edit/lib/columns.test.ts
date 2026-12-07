import { describe, expect, it } from "vitest";
import type { Table } from "@/shared/types/schema";
import { addColumnNote, blankColumn, changeCount, changeSpec, dropNote, existingRows, idColumn, keyTargets, summary, toSpec, withKey, withKind, withReference } from "./columns";

const field = (name: string, nativeType: string, isPrimaryKey = false) => ({ name, nativeType, isPrimaryKey }) as Table["fields"][number];
const tables = [
  { name: "books", schema: "public", fields: [field("id", "integer", true), field("isbn", "text")], primaryKey: ["id"], unique: [["isbn"]] },
  { name: "authors", schema: "public", fields: [field("id", "bigint", true)], primaryKey: ["id"] },
  { name: "book_genres", schema: "public", fields: [field("book_id", "integer", true), field("genre_id", "integer", true)], primaryKey: ["book_id", "genre_id"] },
] as Table[];

describe("keyTargets", () => {
  it("lists every single-column primary key or unique column, by table", () => {
    expect(keyTargets(tables)).toEqual([
      { table: "authors", column: "id", type: "bigint" },
      { table: "books", column: "id", type: "integer" },
      { table: "books", column: "isbn", type: "text" },
    ]);
  });
});

describe("column drafts", () => {
  it("starts a table with an id numbered by the database", () => {
    expect(toSpec(idColumn())).toEqual({ name: "id", kind: "auto_number", required: true, default: { kind: "none", value: "" }, key: "primary" });
  });

  it("an auto number is always the required primary key, with no default", () => {
    const c = withKind({ ...blankColumn(), default: { kind: "value", value: "3" } }, "auto_number");
    expect([c.key, c.required, c.default.kind]).toEqual(["primary", true, "none"]);
  });

  it("taking the key off an auto number makes it a plain integer", () => {
    expect(withKey(idColumn(), "").kind).toBe("integer");
  });

  it("a primary key is required", () => {
    expect(withKey(blankColumn(), "primary").required).toBe(true);
  });

  it("only a date and time keeps the current time as its default", () => {
    const now = withKind({ ...blankColumn(), default: { kind: "now", value: "" } }, "datetime");
    expect(now.default.kind).toBe("now");
    expect(withKind(now, "date").default.kind).toBe("none");
  });

  it("a reference takes the key's type, so the kind goes, and clears primary or unique", () => {
    const c = withReference(withKey(blankColumn(), "unique"), { table: "books", column: "id", type: "integer" });
    expect(toSpec({ ...c, name: " book_id " })).toEqual({
      name: "book_id", kind: "", required: false, default: { kind: "none", value: "" }, key: "",
      references: { table: "books", column: "id", onDelete: "NO ACTION" },
    });
    expect(toSpec(withReference(c, null)).references).toBeUndefined();
  });

  it("an empty value is no default", () => {
    expect(toSpec({ ...blankColumn(), default: { kind: "value", value: "" } }).default).toEqual({ kind: "none", value: "" });
  });

  it("counts columns and references", () => {
    const ref = withReference(blankColumn(), { table: "books", column: "id", type: "integer" });
    expect(summary([idColumn(), ref, ref])).toBe("3 columns · 2 references");
    expect(summary([idColumn()])).toBe("1 column");
  });
});

describe("addColumnNote", () => {
  const rules = { unique: true, referenceDefault: true, timeDefault: true, requiredNeedsDefault: false };
  it("warns that rows need a value from a required column without a default", () => {
    expect(addColumnNote({ ...blankColumn(), required: true }, rules, "books", 40)).toBe("books has 40 rows, and a required column needs a default to fill them.");
    expect(addColumnNote({ ...blankColumn(), required: true }, rules, "books", 0)).toBeNull();
    expect(addColumnNote({ ...blankColumn(), required: true, default: { kind: "value", value: "x" } }, rules, "books", 40)).toBeNull();
  });
  it("says what this database cannot add before trying", () => {
    const lite = { unique: false, referenceDefault: false, timeDefault: false, requiredNeedsDefault: true };
    expect(addColumnNote(blankColumn(), lite, "books", 0, "SQLite")).toBe(
      "SQLite can't add a unique column, a required column without a default, a column whose default is the current time or a reference with a default to a table that exists.",
    );
    expect(addColumnNote(blankColumn(), { ...rules, requiredNeedsDefault: true }, "books", 0)).toBe("This database can't add a required column without a default to a table that exists.");
  });
});

describe("changes to a table", () => {
  const books = tables[0];
  it("starts from the table's columns, unchanged", () => {
    const rows = existingRows(books);
    expect(rows).toEqual([
      { name: "id", draft: "id", deleted: false },
      { name: "isbn", draft: "isbn", deleted: false },
    ]);
    expect(changeSpec(rows, [])).toEqual({ renames: [], drops: [], adds: [] });
    expect(changeCount(changeSpec(rows, []))).toBe(0);
  });

  it("collects renames (trimmed, only real ones), deletes and adds", () => {
    const rows = [
      { name: "id", draft: " id ", deleted: false },
      { name: "isbn", draft: "code ", deleted: false },
      { name: "title", draft: "heading", deleted: true },
      { name: "pages", draft: "pages", deleted: true },
    ];
    const spec = changeSpec(rows, [{ ...blankColumn(), name: " in_print ", kind: "boolean" }]);
    expect(spec.renames).toEqual([{ from: "isbn", to: "code" }]);
    expect(spec.drops).toEqual(["title", "pages"]);
    expect(spec.adds.map((a) => a.name)).toEqual(["in_print"]);
    expect(changeCount(spec)).toBe(4);
  });

  it("says up front what this database won't delete", () => {
    const none = { unique: false, indexed: false, ownReference: false, checked: false };
    expect(dropNote(none)).toBeNull();
    expect(dropNote({ unique: true, indexed: true, ownReference: true, checked: true }, "SQLite")).toBe(
      "SQLite can't delete a column that is unique, indexed, references another table or is used by a CHECK constraint.",
    );
    expect(dropNote({ ...none, ownReference: true, checked: true }, "MySQL")).toBe("MySQL can't delete a column that references another table or is used by a CHECK constraint.");
    expect(dropNote({ ...none, indexed: true })).toBe("This database can't delete a column that is indexed.");
    expect(dropNote({ ...none, unique: true, indexed: true })).toBe("This database can't delete a column that is unique or indexed.");
  });
});
