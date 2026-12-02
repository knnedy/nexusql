import type { Index, Relation, Table } from "@/shared/types/schema";

export type KeyKind = "PRIMARY KEY" | "FOREIGN KEY" | "UNIQUE" | "INDEX" | "CHECK";

/** One row of the inspector's Indexes tab; name is "" when the database gives none. */
export interface KeyEntry {
  kind: KeyKind;
  name: string;
  detail: string;
}

const cols = (names: string[]) => `(${names.join(", ")})`;

/** Whether expr is one function call, f(…), which an index key needs no parentheses around. */
function isCall(expr: string): boolean {
  const open = expr.search(/\(/);
  if (open < 1 || !/^[\w.]+$/.test(expr.slice(0, open).trim()) || !expr.endsWith(")")) return false;
  let depth = 0;
  for (let i = open; i < expr.length; i++) {
    if (expr[i] === "(") depth++;
    else if (expr[i] === ")" && --depth === 0) return i === expr.length - 1;
  }
  return false;
}

/** An index's key parts and predicate as SQL writes them: (a DESC, (b + 1)) WHERE …. */
function indexDetail(ix: Index): string {
  const key = (expr: string) => (isCall(expr) ? expr : `(${expr})`);
  const parts = ix.parts.map((p) => (p.column ?? key(p.expr ?? "")) + (p.desc ? " DESC" : ""));
  return cols(parts) + (ix.where ? ` WHERE ${ix.where}` : "");
}

/** The keys, indexes and checks the server introspected for table, in DDL order. */
export function tableKeys(table: Table, relations: Relation[]): KeyEntry[] {
  const out: KeyEntry[] = [];
  const pk = table.fields.filter((f) => f.isPrimaryKey).map((f) => f.name);
  if (pk.length) out.push({ kind: "PRIMARY KEY", name: "", detail: cols(pk) });

  for (const r of relations) {
    if (r.sourceTable !== table.name) continue;
    const actions = [
      r.onDelete !== "NO ACTION" && `ON DELETE ${r.onDelete}`,
      r.onUpdate !== "NO ACTION" && `ON UPDATE ${r.onUpdate}`,
    ].filter(Boolean);
    const target = `${cols(r.sourceFields)} → ${r.targetTable} ${cols(r.targetFields)}`;
    out.push({
      kind: "FOREIGN KEY",
      name: r.constraintName,
      detail: [target, ...actions].join(" · "),
    });
  }
  for (const u of table.unique ?? []) out.push({ kind: "UNIQUE", name: "", detail: cols(u) });
  for (const i of table.indexes ?? []) out.push({ kind: i.unique ? "UNIQUE" : "INDEX", name: i.name, detail: indexDetail(i) });
  for (const c of table.checks ?? []) out.push({ kind: "CHECK", name: c.name, detail: c.expr });
  return out;
}
