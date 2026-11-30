import { expect, it } from "vitest";
import { regionLabel } from "./region-label";

it("names a region after the table it gathers around, and counts its tables", () => {
  expect(regionLabel({ name: "books", count: 8, tables: [] })).toEqual({ title: "Around books", count: "8 tables" });
  expect(regionLabel({ name: "users", count: 1, tables: [] })).toEqual({ title: "Around users", count: "1 table" });
});

it("leaves the unlinked region's own name alone", () => {
  expect(regionLabel({ name: "Not linked", count: 3, tables: [], unlinked: true })).toEqual({ title: "Not linked", count: "3 tables" });
});
