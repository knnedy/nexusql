import { describe, expect, it } from "vitest";
import type { Field, Relation, Table } from "@/shared/types/schema";
import { tableKeys } from "./table-keys";

const field = (name: string, extra: Partial<Field> = {}): Field =>
  ({ name, type: "integer", nullable: false, isPrimaryKey: false, isForeignKey: false, ...extra }) as Field;

const fk = (name: string, table: string, from: string[], to: string, cols: string[]): Relation => ({
  constraintName: name,
  sourceTable: table,
  sourceField: from[0],
  targetTable: to,
  targetField: cols[0],
  sourceFields: from,
  targetFields: cols,
  onDelete: "CASCADE",
  onUpdate: "NO ACTION",
});

const orders: Table = {
  name: "orders",
  schema: "public",
  fields: [
    field("id", { isPrimaryKey: true }),
    field("shop_id", { isForeignKey: true }),
    field("shop_region", { isForeignKey: true }),
    field("code"),
    field("total"),
  ],
  primaryKey: ["id"],
  unique: [["shop_id", "code"]],
  indexes: [{ name: "orders_total_idx", columns: ["total"], parts: [{ column: "total" }] }],
  checks: [{ name: "orders_total_check", expr: "(total >= 0)" }],
};

describe("tableKeys", () => {
  it("lists the keys, indexes and checks the server introspected, with their real names", () => {
    const relations = [
      fk("orders_shop_fk", "orders", ["shop_id", "shop_region"], "shops", ["id", "region"]),
      fk("other_fk", "lines", ["order_id"], "orders", ["id"]),
    ];
    expect(tableKeys(orders, relations)).toEqual([
      { kind: "PRIMARY KEY", name: "", detail: "(id)" },
      { kind: "FOREIGN KEY", name: "orders_shop_fk", detail: "(shop_id, shop_region) → shops (id, region) · ON DELETE CASCADE" },
      { kind: "UNIQUE", name: "", detail: "(shop_id, code)" },
      { kind: "INDEX", name: "orders_total_idx", detail: "(total)" },
      { kind: "CHECK", name: "orders_total_check", detail: "(total >= 0)" },
    ]);
  });

  it("writes a composite primary key in key order, which may differ from column order", () => {
    const standings: Table = {
      name: "standings",
      schema: "public",
      fields: [field("season", { isPrimaryKey: true }), field("team", { isPrimaryKey: true })],
      primaryKey: ["team", "season"],
    };
    expect(tableKeys(standings, [])).toEqual([{ kind: "PRIMARY KEY", name: "", detail: "(team, season)" }]);
  });

  it("spells an index the way SQL does: sort order, expressions, WHERE, and UNIQUE when it is", () => {
    const users: Table = {
      name: "users",
      schema: "public",
      fields: [field("email"), field("a"), field("b"), field("gone")],
      indexes: [
        { name: "users_desc", columns: ["a", "b"], parts: [{ column: "a", desc: true }, { column: "b" }] },
        { name: "users_live", columns: ["email"], parts: [{ column: "email" }], unique: true, where: "gone IS NULL" },
        { name: "users_lower", columns: [], parts: [{ expr: "lower(email)" }], unique: true },
        { name: "users_mixed", columns: ["a"], parts: [{ column: "a" }, { expr: "b + 1", desc: true }] },
        { name: "users_two", columns: [], parts: [{ expr: "lower(a) || lower(b)" }] },
      ],
    };
    expect(tableKeys(users, [])).toEqual([
      { kind: "INDEX", name: "users_desc", detail: "(a DESC, b)" },
      { kind: "UNIQUE", name: "users_live", detail: "(email) WHERE gone IS NULL" },
      { kind: "UNIQUE", name: "users_lower", detail: "(lower(email))" },
      { kind: "INDEX", name: "users_mixed", detail: "(a, (b + 1) DESC)" },
      { kind: "INDEX", name: "users_two", detail: "((lower(a) || lower(b)))" },
    ]);
  });

  it("shows nothing it cannot name or source: no primary key, no extras", () => {
    const bare: Table = { name: "log", schema: "public", fields: [field("msg")] };
    expect(tableKeys(bare, [])).toEqual([]);
  });
});
