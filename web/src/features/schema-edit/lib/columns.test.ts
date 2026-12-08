import { describe, expect, it } from "vitest";
import type { Relation, Table } from "@/shared/types/schema";
import {
  addColumnNote, blankColumn, changeCount, changeSpec, columnKind, currentDefault, dropNote, existingRows, idColumn, indexName, indexRows, keyTargets, newIndex, refusalNote,
  keyChanged, summary, toSpec, withKey, withKind, withReference, type ExistingRow,
} from "./columns";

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

const NONE = { kind: "none", value: "" } as const;
const col = (f: Partial<Table["fields"][number]> & { name: string }) =>
  ({ type: "integer", nativeType: "integer", nullable: true, isPrimaryKey: false, defaultValue: null, ...f }) as Table["fields"][number];
const shelf = {
  name: "books",
  schema: "public",
  primaryKey: ["id"],
  fields: [
    col({ name: "id", isPrimaryKey: true, nullable: false }),
    col({ name: "isbn", type: "varchar", nativeType: "varchar(20)" }),
    col({ name: "pages", nullable: false, defaultValue: "0" }),
    col({ name: "author_id" }),
    col({ name: "title", type: "text", nativeType: "text" }),
  ],
  unique: [["isbn"], ["title", "author_id"]],
  uniqueKeys: [
    { name: "books_isbn_key", columns: ["isbn"], constraint: true },
    { name: "books_title_author", columns: ["title", "author_id"] },
  ],
  indexes: [
    { name: "books_lower_title", columns: [], parts: [{ expr: "lower(title)" }] },
    { name: "books_pages", columns: ["pages"], parts: [{ column: "pages", desc: true }] },
  ],
} as Table;
const byAuthor = { constraintName: "books_author_id_fkey", sourceTable: "books", sourceField: "author_id", sourceFields: ["author_id"], targetTable: "authors", targetField: "id", targetFields: ["id"], onDelete: "CASCADE" } as Relation;
const byAuthorRef = { table: "authors", column: "id", onDelete: "CASCADE" } as const;
const row = (rows: ExistingRow[], name: string) => rows.find((r) => r.name === name)!;
const edit = (rows: ExistingRow[], name: string, next: Partial<ExistingRow>) => rows.map((r) => (r.name === name ? { ...r, ...next } : r));

describe("changes to a table", () => {
  const books = tables[0];
  it("starts from the table's columns as they are, so nothing changes", () => {
    const rows = existingRows(shelf, [byAuthor]);
    expect(row(rows, "isbn")).toMatchObject({ draft: "isbn", deleted: false, kind: "", required: false, default: NONE, unique: true, references: null });
    expect(row(rows, "isbn").was).toEqual({ kind: "short_text", required: false, default: NONE, unique: "books_isbn_key", references: null });
    expect(row(rows, "pages")).toMatchObject({ required: true, default: { kind: "value", value: "0" }, unique: false });
    expect(row(rows, "author_id").references).toEqual({ table: "authors", column: "id", onDelete: "CASCADE" });
    expect(row(rows, "title").unique).toBe(false); // part of a two-column key, which the index list shows
    const pair = { ...byAuthor, sourceFields: ["author_id", "title"], targetFields: ["id", "name"] };
    expect(row(existingRows(shelf, [pair]), "author_id").references).toBeNull();
    expect(row(existingRows(shelf, [{ ...byAuthor, onDelete: "RESTRICT" }]), "author_id").references?.onDelete).toBe("NO ACTION");
    expect(keyChanged(edit(rows, "pages", { unique: true })[2])).toBe(true);
    expect(keyChanged(rows[2])).toBe(false);
    const spec = changeSpec("books", rows, [], indexRows(shelf));
    expect(spec).toEqual({ dropIndexes: [], renames: [], drops: [], changes: [], adds: [], addIndexes: [] });
    expect(changeCount(spec)).toBe(0);
  });

  it("collects renames (trimmed, only real ones), deletes and adds", () => {
    let rows = existingRows({ ...books, fields: [...books.fields, col({ name: "title" }), col({ name: "pages" })] });
    rows = edit(rows, "id", { draft: " id " });
    rows = edit(rows, "isbn", { draft: "code " });
    rows = edit(rows, "title", { draft: "heading", deleted: true });
    rows = edit(rows, "pages", { deleted: true });
    const spec = changeSpec("books", rows, [{ ...blankColumn(), name: " in_print ", kind: "boolean" }]);
    expect(spec.renames).toEqual([{ from: "isbn", to: "code" }]);
    expect(spec.drops).toEqual(["title", "pages"]);
    expect(spec.adds.map((a) => a.name)).toEqual(["in_print"]);
    expect(changeCount(spec)).toBe(4);
  });

  it("sends only what differs, on the column's new name", () => {
    let rows = existingRows(shelf, [byAuthor]);
    rows = edit(rows, "pages", { draft: "page_count", kind: "decimal", required: false, default: { kind: "value", value: "0" } });
    rows = edit(rows, "author_id", { references: { table: "authors", column: "id", onDelete: "SET NULL" } });
    rows = edit(rows, "title", { default: { kind: "value", value: "untitled" } });
    const spec = changeSpec("books", rows, []);
    expect(spec.changes).toEqual([
      { column: "page_count", kind: "decimal", required: false },
      { column: "author_id", reference: { table: "authors", column: "id", onDelete: "SET NULL" } },
      { column: "title", default: { kind: "value", value: "untitled" } },
    ]);
    expect(changeCount(spec)).toBe(4);
  });

  it("drops a reference, or a default", () => {
    let rows = existingRows(shelf, [byAuthor]);
    rows = edit(rows, "author_id", { references: null, required: true });
    rows = edit(rows, "pages", { default: { kind: "value", value: "" } });
    expect(changeSpec("books", rows, []).changes).toEqual([
      { column: "pages", default: NONE },
      { column: "author_id", required: true, dropReference: true },
    ]);
  });

  it("a deleted column sends no change, and loses its unique key with it", () => {
    let rows = existingRows(shelf);
    rows = edit(rows, "isbn", { deleted: true, unique: false, required: true });
    const spec = changeSpec("books", rows, []);
    expect([spec.changes, spec.dropIndexes, spec.drops]).toEqual([[], [], ["isbn"]]);
  });

  it("makes a column unique by a new index on its new name, and stops by dropping its key", () => {
    let rows = existingRows(shelf);
    rows = edit(rows, "isbn", { unique: false });
    rows = edit(rows, "pages", { unique: true, draft: "page_count" });
    const spec = changeSpec("books", rows, []);
    expect(spec.dropIndexes).toEqual(["books_isbn_key"]);
    expect(spec.addIndexes).toEqual([{ name: "books_page_count_key", columns: ["page_count"], unique: true }]);
    expect(spec.changes).toEqual([]);
    expect(changeCount(spec)).toBe(3);
  });

  it("lists the indexes and many-column unique keys, which it drops or adds", () => {
    const ix = indexRows(shelf);
    expect(ix.map((i) => [i.existing, i.chips, i.unique])).toEqual([
      ["books_lower_title", ["lower(title)"], false],
      ["books_pages", ["pages DESC"], false],
      ["books_title_author", ["title", "author_id"], true],
    ]);
    const add = { ...newIndex(), name: " books_by_author ", columns: ["author_id", "title"] };
    const spec = changeSpec("books", existingRows(shelf), [], [{ ...ix[1], deleted: true }, ix[2], add]);
    expect(spec.dropIndexes).toEqual(["books_pages"]);
    expect(spec.addIndexes).toEqual([{ name: "books_by_author", columns: ["author_id", "title"], unique: false }]);
  });

  it("names an index after its table and columns, within what databases allow", () => {
    expect(indexName("books", ["author_id", "title"], false)).toBe("books_author_id_title_idx");
    expect(indexName("books", ["isbn"], true)).toBe("books_isbn_key");
    expect(indexName("t".repeat(70), ["a"], false)).toHaveLength(63);
  });

  it("reads the portable kind and the default as the form shows them", () => {
    expect(columnKind(col({ name: "a", type: "bigint" }))).toBe("big_integer");
    expect(columnKind(col({ name: "a", type: "varchar" }))).toBe("short_text");
    expect(columnKind(col({ name: "a", type: "timestamptz" }))).toBe("datetime");
    expect(columnKind(col({ name: "a", type: "char" }))).toBe("text");
    expect(currentDefault(col({ name: "a", type: "text", defaultValue: "'draft'::character varying" }))).toEqual({ kind: "value", value: "draft" });
    expect(currentDefault(col({ name: "a", type: "text", defaultValue: "'it''s'" }))).toEqual({ kind: "value", value: "it's" });
    expect(currentDefault(col({ name: "a", type: "timestamp", defaultValue: "CURRENT_TIMESTAMP" }))).toEqual({ kind: "now", value: "" });
    expect(currentDefault(col({ name: "a", type: "timestamptz", defaultValue: "now()" }))).toEqual({ kind: "now", value: "" });
    expect(currentDefault(col({ name: "a", type: "boolean", defaultValue: "1" }))).toEqual({ kind: "value", value: "true" });
    expect(currentDefault(col({ name: "a", type: "boolean", defaultValue: "'0'" }))).toEqual({ kind: "value", value: "false" });
    expect(currentDefault(col({ name: "a", defaultValue: "(-1)" }))).toEqual({ kind: "value", value: "-1" });
    expect(currentDefault(col({ name: "a" }))).toEqual(NONE);
  });

  it("warns what rows may refuse, and what the database then keeps", () => {
    let rows = existingRows(shelf, [byAuthor]);
    expect(refusalNote(rows, 40, true, "Postgres")).toBeNull();
    rows = edit(rows, "pages", { kind: "decimal", required: true });
    rows = edit(rows, "isbn", { required: true, unique: false });
    rows = edit(rows, "author_id", { references: { table: "people", column: "id", onDelete: "NO ACTION" } });
    expect(refusalNote(rows, 40, true, "Postgres")).toBe(
      "Some of the 40 rows may not fit: isbn must have a value in every row, pages must convert to Decimal, and each author_id must match a row in people. If one doesn't, Postgres refuses and nothing is changed.",
    );
    expect(refusalNote(edit(rows, "pages", { kind: "" }), 1, false, "MySQL")).toBe(
      "Its row may not fit: isbn must have a value, and author_id must match a row in people. If it doesn't, MySQL refuses at that change and the ones before it stay.",
    );
    expect(refusalNote(rows, 0, true, "Postgres")).toBeNull();
    expect(refusalNote(edit(existingRows(shelf, [byAuthor]), "author_id", { references: { ...byAuthorRef, onDelete: "SET NULL" } }), 40, true)).toBeNull();
    expect(refusalNote(edit(existingRows(shelf), "pages", { unique: true }), 2, true, "SQLite")).toBe(
      "Some of the 2 rows may not fit: pages must not repeat a value. If one doesn't, SQLite refuses and nothing is changed.",
    );
    expect(refusalNote(edit(rows, "isbn", { unique: true, required: false, deleted: false }).map((r) => ({ ...r, deleted: true })), 40, true)).toBeNull();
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
