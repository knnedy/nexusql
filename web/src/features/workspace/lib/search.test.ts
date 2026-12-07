import { describe, expect, it } from "vitest";
import { rankItems, type SearchItem } from "./search";

const table = (label: string): SearchItem => ({ id: `table:${label}`, kind: "table", label });
const column = (label: string, detail: string): SearchItem => ({ id: `column:${detail}.${label}`, kind: "column", label, detail });
const action = (label: string, keywords = ""): SearchItem => ({ id: `action:${label}`, kind: "action", label, keywords });

describe("rankItems", () => {
  it("lists everything but columns when there is no query", () => {
    const items = [table("orders"), column("id", "orders"), action("Toggle SQL")];
    expect(rankItems("  ", items).map((i) => i.label)).toEqual(["orders", "Toggle SQL"]);
  });

  it("puts the exact name first, then names that start with it, then words that do, then the rest", () => {
    const items = ["reorders", "users", "customer_orders", "orders_archive", "orders"].map(table);
    expect(rankItems("Orders", items).map((i) => i.label)).toEqual(["orders", "orders_archive", "customer_orders", "reorders"]);
  });

  it("finds columns by name, after tables that match as well, and actions by their keywords", () => {
    const items = [column("customer_id", "orders"), table("customers"), action("Switch theme", "dark light")];
    expect(rankItems("customer", items).map((i) => i.id)).toEqual(["table:customers", "column:orders.customer_id"]);
    expect(rankItems("dark", items).map((i) => i.id)).toEqual(["action:Switch theme"]);
  });

  it("lists saved queries with no query, after tables and columns but before actions on a tie", () => {
    const query: SearchItem = { id: "query:q1", kind: "query", label: "orders by month", detail: "SELECT …" };
    const items = [action("orders report"), query, column("orders", "users"), table("orders_archive")];
    expect(rankItems("", items).map((i) => i.id)).toContain("query:q1");
    expect(rankItems("orders", items).map((i) => i.id)).toEqual(["column:users.orders", "table:orders_archive", "query:q1", "action:orders report"]);
  });
});
