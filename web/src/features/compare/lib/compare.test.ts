import { describe, expect, it } from "vitest";
import type { SchemaDiff } from "@/shared/types/compare";
import { factParts, summary, words } from "./compare";

describe("compare", () => {
  it("counts what differs, by kind", () => {
    const diff: SchemaDiff = {
      tables: [
        { name: "a", side: "both" },
        { name: "b", side: "both" },
        { name: "c", side: "here" },
        { name: "d", side: "there" },
        { name: "e", side: "there" },
      ],
      views: [{ name: "v", side: "both" }],
      enums: [],
    };
    expect(summary(diff, words("shop", "staging", false))).toEqual(["2 tables differ", "1 only in shop", "2 only in staging", "1 view differs"]);
    expect(summary({ tables: [{ name: "a", side: "both" }], views: [], enums: [{ name: "m", side: "here" }, { name: "n", side: "both" }] }, words("x", "y", false))).toEqual([
      "1 table differs",
      "2 enums differ",
    ]);
    expect(summary(diff, words("shop", "before reviews", true))).toEqual(["2 tables differ", "1 added since", "2 gone since", "1 view differs"]);
    expect(summary({ tables: [], views: [], enums: [] }, words("x", "y", false))).toEqual([]);
  });

  it("reads a column's facts, marking the ones that differ", () => {
    expect(factParts({ type: "text", required: true }, ["type", "required"])).toEqual([
      { text: "text", marked: true },
      { text: "required", marked: true },
    ]);
    expect(factParts({ type: "integer", default: "0", computes: "a + 1" }, ["default"])).toEqual([
      { text: "integer", marked: false },
      { text: "nullable", marked: false },
      { text: "default 0", marked: true },
      { text: "computes a + 1", marked: false },
    ]);
    expect(factParts({ type: "integer" }, ["default", "computes"]).map((p) => p.text)).toEqual(["integer", "nullable", "no default", "not computed"]);
    expect(factParts({ type: "integer" })).toEqual([
      { text: "integer", marked: false },
      { text: "nullable", marked: false },
    ]);
  });
});
