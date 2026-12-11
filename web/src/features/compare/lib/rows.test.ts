import { describe, expect, it } from "vitest";
import type { RowTable } from "@/shared/types/compare";
import { lines, rowSummary, shown, tableNote } from "./rows";

const table = (t: Partial<RowTable>): RowTable => ({
  name: "orders",
  key: ["id"],
  columns: ["id", "status", "total"],
  notCompared: [],
  hereRows: 3000,
  thereRows: 3000,
  counts: { changed: 0, onlyHere: 0, onlyThere: 0 },
  changed: [],
  onlyHere: [],
  onlyThere: [],
  ...t,
});

const w = { onlyHere: "only in staging", onlyThere: "only in prod" };

describe("rowSummary", () => {
  it("adds the tables up, and says how many were left out", () => {
    const got = rowSummary(
      [
        table({ counts: { changed: 6, onlyHere: 1, onlyThere: 0 } }),
        table({ name: "customers", counts: { changed: 3, onlyHere: 1, onlyThere: 3 } }),
        table({ name: "same" }),
        table({ name: "audit_log", leftOut: "no primary key to pair its rows by" }),
      ],
      w,
    );
    expect(got).toEqual(["2 tables differ", "9 rows changed", "2 only in staging", "3 only in prod", "1 table left out"]);
  });

  it("is empty when every table holds the same rows", () => {
    expect(rowSummary([table({})], w)).toEqual([]);
    expect(rowSummary([table({ counts: { changed: 1, onlyHere: 0, onlyThere: 0 } })], w)).toEqual(["1 table differs", "1 row changed"]);
  });
});

describe("lines", () => {
  it("folds rows changed the same way into one line, in the order they came", () => {
    const t = table({
      changed: [
        { here: [500, "refunded", 10], there: [500, "paid", 10], differs: ["status"] },
        { here: [7, "open", 1], there: [7, "open", 2], differs: ["total"] },
        { here: [1000, "refunded", 99], there: [1000, "paid", 99], differs: ["status"] },
        { here: [1500, "refunded", 5], there: [1500, "void", 5], differs: ["status"] },
      ],
    });
    expect(lines(t)).toEqual([
      { kind: "changed", keys: ["500", "1000"], columns: ["status"], here: ["refunded"], there: ["paid"] },
      { kind: "changed", keys: ["7"], columns: ["total"], here: [1], there: [2] },
      { kind: "changed", keys: ["1500"], columns: ["status"], here: ["refunded"], there: ["void"] },
    ]);
  });

  it("names a row by its whole key and shows one-sided rows without it", () => {
    const t = table({
      key: ["book_id", "tag"],
      columns: ["book_id", "tag", "note"],
      onlyHere: [[1, "c", "z"]],
      onlyThere: [[2, "a", null]],
    });
    expect(lines(t)).toEqual([
      { kind: "there", key: "2, a", values: [null] },
      { kind: "here", key: "1, c", values: ["z"] },
    ]);
  });
});

describe("shown", () => {
  it("tells NULL and empty text apart from the words themselves", () => {
    expect(shown(null)).toEqual({ text: "NULL", quiet: true });
    expect(shown("")).toEqual({ text: "empty", quiet: true });
    expect(shown("NULL")).toEqual({ text: "NULL", quiet: false });
    expect(shown({ a: 1 })).toEqual({ text: '{"a":1}', quiet: false });
    expect(shown(12.5)).toEqual({ text: "12.5", quiet: false });
  });

  it("cuts long values short", () => {
    const got = shown("x".repeat(300)).text;
    expect(got).toHaveLength(121);
    expect(got.endsWith("…")).toBe(true);
  });
});

describe("tableNote", () => {
  it("gives the counts on each side, the key and what isn't compared", () => {
    expect(tableNote(table({}))).toBe("3,000 rows each · paired by id");
    expect(tableNote(table({ hereRows: 1198, thereRows: 1200, key: ["a", "b"], notCompared: ["vip", "email"] }))).toBe(
      "1,198 rows here · 1,200 there · paired by a, b · vip, email not compared",
    );
    expect(tableNote(table({ hereRows: 1, thereRows: 1 }))).toBe("1 row each · paired by id");
  });
});
