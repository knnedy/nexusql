import { describe, expect, it } from "vitest";
import type { View } from "@/shared/types/schema";
import { readOnlyReason } from "./read-only-reason";

const view = (materialized?: boolean): View => ({ name: "v", schema: "", fields: [], definition: "SELECT 1", materialized });

describe("readOnlyReason", () => {
  it("says why rows cannot be edited, and what to do instead", () => {
    expect(readOnlyReason(view(), false)).toBe("Views are read-only: their rows come from a query. Edit the tables it reads instead.");
    expect(readOnlyReason(view(true), false)).toBe(
      "Materialized views are read-only: their rows are stored from a query. Edit the tables it reads, then run REFRESH MATERIALIZED VIEW.",
    );
    expect(readOnlyReason(undefined, true)).toBe("The connection is read-only. Turn off Read-only in the top bar to edit rows.");
    expect(readOnlyReason(undefined, false)).toBeNull();
  });
});
