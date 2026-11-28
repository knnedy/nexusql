import { expect, it } from "vitest";
import { describeRows, formatRows, rowShare } from "./row-count";

it("shortens a row count and says how sure it is", () => {
  expect(formatRows({ rows: 0, kind: "exact" })).toBe("empty");
  expect(formatRows({ rows: 1204, kind: "exact" })).toBe("1,204");
  expect(formatRows({ rows: 52_310, kind: "exact" })).toBe("52K");
  expect(formatRows({ rows: 1_234_567, kind: "estimate" })).toBe("~1.2M");
  expect(formatRows({ rows: 10_000, kind: "atLeast" })).toBe("10K+");
});

it("spells the count out in full", () => {
  expect(describeRows({ rows: 0, kind: "exact" })).toBe("No rows");
  expect(describeRows({ rows: 1, kind: "exact" })).toBe("1 row");
  expect(describeRows({ rows: 1_234_567, kind: "estimate" })).toBe("About 1,234,567 rows (estimate)");
  expect(describeRows({ rows: 10_000, kind: "atLeast" })).toBe("More than 10,000 rows");
});

it("sizes a bar against the largest table, keeping small ones visible", () => {
  expect(rowShare({ rows: 60, kind: "exact" }, 120)).toBe(50);
  expect(rowShare({ rows: 1, kind: "exact" }, 120)).toBe(8);
  expect(rowShare({ rows: 0, kind: "exact" }, 120)).toBe(0);
});
