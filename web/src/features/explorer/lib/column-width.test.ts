import { describe, expect, it } from "vitest";
import { columnWidths, type ColumnSpec } from "./column-width";

const col = (name: string, type: string | null, sub = type ?? ""): ColumnSpec => ({ name, type, sub });

describe("columnWidths", () => {
  it("starts each column from its type", () => {
    const w = columnWidths([col("ok", "boolean"), col("n", "integer"), col("d", "date"), col("at", "timestamp"), col("u", "uuid"), col("t", "text")], 0);
    expect(w).toEqual({ ok: 80, n: 96, d: 120, at: 184, u: 296, t: 240 });
  });

  it("widens a column whose header needs more room than its type", () => {
    const w = columnWidths([col("customer_id", "integer", "integer · → customers")], 0);
    expect(w.customer_id).toBeGreaterThanOrEqual(168);
    expect(w.customer_id).toBeLessThanOrEqual(200);
    expect(columnWidths([col("a_very_long_column_name_here", "boolean")], 0).a_very_long_column_name_here).toBeGreaterThan(200);
  });

  it("gives the room left in the view to text and JSON columns, up to 560 each", () => {
    const specs = [col("id", "integer"), col("body", "text"), col("meta", "jsonb"), col("at", "timestamp")];
    expect(columnWidths(specs, 1000)).toEqual({ id: 96, body: 360, meta: 360, at: 184 });
    expect(columnWidths(specs, 3000)).toEqual({ id: 96, body: 560, meta: 560, at: 184 });
  });

  it("leaves widths alone when the view is full or nothing is text", () => {
    const specs = [col("id", "integer"), col("body", "text")];
    expect(columnWidths(specs, 200)).toEqual({ id: 96, body: 240 });
    expect(columnWidths([col("id", "integer")], 1000)).toEqual({ id: 96 });
  });

  it("gives types it does not know, such as enums, a middle width", () => {
    expect(columnWidths([col("status", "order_status")], 1000)).toEqual({ status: 160 });
  });
});
