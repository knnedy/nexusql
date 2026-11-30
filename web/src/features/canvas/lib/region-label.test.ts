import { expect, it } from "vitest";
import { regionLabel } from "./region-label";

const region = (name: string, count: number, unlinked?: true) => regionLabel({ name, count, tables: [], unlinked });

it("writes the table a region gathers around as a subject, and counts its tables", () => {
  expect(region("books", 8)).toEqual({ title: "Books", count: "8 tables" });
  expect(region("users", 1)).toEqual({ title: "Users", count: "1 table" });
});

it("turns identifiers into words", () => {
  expect(region("order_items", 5).title).toBe("Order items");
  expect(region("customer-addresses", 3).title).toBe("Customer addresses");
  expect(region("userAccounts", 3).title).toBe("User accounts");
  expect(region("__tmp__rows", 2).title).toBe("Tmp rows");
});

it("leaves the unlinked region's own name alone", () => {
  expect(region("Not linked", 3, true)).toEqual({ title: "Not linked", count: "3 tables" });
});
