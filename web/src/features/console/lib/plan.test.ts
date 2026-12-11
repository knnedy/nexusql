import { describe, expect, it } from "vitest";
import type { PlanResult, PlanStep } from "@/shared/types/plan";
import { change, details, flatten, num, ownShare, rowsCell, stepRanges, verdict, type Words } from "./plan";

const sql = `SELECT c.name, count(*) AS orders
FROM customers c
JOIN orders o ON o.customer_id = c.id
WHERE c.country = 'Kenya' AND o.total > 10
GROUP BY c.name
ORDER BY orders DESC;`;

const scan: PlanStep = { op: "Seq scan", table: "customers", alias: "c", filter: "(country = 'Kenya'::text)", fullScan: true, rows: 1900, cost: 1436 };
const lookup: PlanStep = { op: "Index scan", table: "orders", alias: "o", index: "orders_customer_idx", rows: 6.5, cost: 258 };
const estimated: PlanResult = {
  steps: [{ op: "Sort", rows: 1900, cost: 1880, children: [{ op: "Aggregate", rows: 1900, cost: 1870, children: [{ op: "Nested loop", rows: 12400, cost: 1850, children: [scan, lookup] }] }] }],
  raw: "",
  costs: true,
  measured: false,
  canMeasure: true,
  advice: { kind: "index", step: [0, 0, 0, 0], table: "customers", column: "country", sql: `CREATE INDEX "customers_country_idx" ON "customers" ("country")`, share: 0.76, tableRows: 120000, rows: 1900 },
};
const text = (w: Words) => w.map((p) => (typeof p === "string" ? p : p.text)).join("");

describe("flatten", () => {
  it("lists the steps in reading order with their depth and path", () => {
    const rows = flatten(estimated.steps);
    expect(rows.map((r) => [r.step.op, r.depth, r.path.join(".")])).toEqual([
      ["Sort", 0, "0"],
      ["Aggregate", 1, "0.0"],
      ["Nested loop", 2, "0.0.0"],
      ["Seq scan", 3, "0.0.0.0"],
      ["Index scan", 3, "0.0.0.1"],
    ]);
  });
});

describe("ownShare", () => {
  it("is the step's cost less its inputs', over the whole", () => {
    expect(ownShare(estimated, scan)).toBeCloseTo(1436 / 1880);
    expect(ownShare(estimated, estimated.steps[0].children![0].children![0])).toBeCloseTo((1850 - 1436 - 258) / 1880);
  });
  it("uses time when measured, and is unknown without numbers", () => {
    const timed: PlanResult = { ...estimated, measured: true, steps: [{ op: "Sort", cost: 10, time: 8, children: [{ op: "Scan", cost: 9, time: 2 }] }] };
    expect(ownShare(timed, timed.steps[0])).toBeCloseTo(6 / 8);
    expect(ownShare({ ...estimated, costs: false, steps: [{ op: "Scan" }] }, { op: "Scan" })).toBeNull();
  });
});

describe("verdict", () => {
  it("names the cost of a big table read whole and the index that skips it", () => {
    const v = verdict(estimated);
    expect(v.tone).toBe("warn");
    expect(text(v.words)).toBe("Most of the cost (76%) is reading all 120,000 rows of customers to keep about 1,900. An index on customers (country) would let it go straight to them.");
    expect(v.fix).toEqual({ label: "Write the index into the editor", sql: estimated.advice!.sql });
  });
  it("says what it can without costs", () => {
    const v = verdict({ ...estimated, costs: false, advice: { ...estimated.advice!, share: 0, rows: undefined } });
    expect(text(v.words)).toBe("All 120,000 rows of customers are read to find the ones it needs. An index on customers (country) would let it go straight to them.");
  });
  it("calls a guess far off stale statistics", () => {
    const v = verdict({ ...estimated, measured: true, advice: { kind: "stale", step: [0], table: "customers", guess: 12, got: 1904, sql: `ANALYZE "customers"` } });
    expect(text(v.words)).toBe("The database guessed 12 rows of customers and got 1,904: its statistics are out of date, so it may pick a slow plan as the data grows. Refreshing them takes a moment.");
    expect(v.fix?.label).toBe(`Write ANALYZE "customers" into the editor`);
  });
  it("says a small table read whole is fine", () => {
    const v = verdict({ ...estimated, advice: { kind: "small", step: [0], table: "books", tableRows: 40 } });
    expect(v.tone).toBe("ok");
    expect(text(v.words)).toBe("books is read whole, but at 40 rows that is the fast way. Nothing here needs an index.");
    expect(v.fix).toBeUndefined();
  });
  it("has nothing to say without advice", () => {
    expect(text(verdict({ ...estimated, advice: undefined }).words)).toBe("Nothing here stands out: no table that needs an index is read whole.");
  });
});

describe("stepRanges", () => {
  const at = (ranges: [number, number][]) => ranges.map(([a, b]) => sql.slice(a, b));
  it("marks a step's table and the conditions on it", () => {
    expect(at(stepRanges(sql, scan))).toEqual(["customers c", "c.country = 'Kenya'"]);
    expect(at(stepRanges(sql, lookup))).toEqual(["orders o", "o.total > 10"]);
  });
  it("marks the clause a sort or a grouping comes from", () => {
    expect(at(stepRanges(sql, { op: "Sort" }))).toEqual(["ORDER BY orders DESC"]);
    expect(at(stepRanges(sql, { op: "Aggregate", detail: ["group by c.name"] }))).toEqual(["GROUP BY c.name"]);
    expect(stepRanges(sql, { op: "Nested loop" })).toEqual([]);
  });
  it("marks an unqualified condition on a column the filter names", () => {
    const one = "SELECT * FROM big WHERE tag = 'x' AND id > 3";
    expect(stepRanges(one, { op: "Scan", table: "big", filter: "(tag = 'x')" }).map(([a, b]) => one.slice(a, b))).toEqual(["big", "tag = 'x'"]);
  });
});

describe("change", () => {
  it("compares the whole cost with the last Explain of the statement", () => {
    expect(change(estimated, { ...estimated, steps: [{ op: "Sort", cost: 96 }] })).toBe("Cost 1,880 → 96 since the last Explain (−95%)");
    expect(change(estimated, estimated)).toBeNull();
    expect(change({ ...estimated, costs: false }, estimated)).toBeNull();
  });
});

describe("num", () => {
  it("groups big numbers and keeps one decimal on small ones", () => {
    expect([num(120000), num(6.5), num(1436.2), num(0.04)]).toEqual(["120,000", "6.5", "1,436", "0"]);
  });
});

describe("details", () => {
  it("says how the step reads and what it keeps, once", () => {
    expect(details(scan, estimated)).toBe("filter: country = 'Kenya'::text · keeps 1,900 of 120,000");
    expect(details({ ...scan, detail: ["(country = 'Kenya'::text)"] }, { ...estimated, advice: undefined })).toBe("filter: country = 'Kenya'::text");
    expect(details({ op: "Use temp b-tree for order by", detail: ["USE TEMP B-TREE FOR ORDER BY"] }, estimated)).toBe("");
    expect(details({ op: "Search", index: "pets_name_idx", detail: ["using covering index pets_name_idx (name=?)"] }, estimated)).toBe("using covering index pets_name_idx (name=?)");
    expect(details({ ...lookup, loops: 1904, detail: ["(customer_id = c.id)"] }, estimated)).toBe("using orders_customer_idx · (customer_id = c.id) · ran 1,904 times");
  });
});

describe("rowsCell", () => {
  it("shows real over guessed rows when measured, per run", () => {
    expect(rowsCell(scan, estimated)).toBe("1,900");
    expect(rowsCell({ ...lookup, actual: 6, loops: 1904 }, { ...estimated, measured: true })).toBe("6 / 6.5 each");
    expect(rowsCell({ op: "Scan" }, estimated)).toBe("");
  });
});
