import type { ColumnDiff, ColumnFacts, SchemaDiff } from "@/shared/types/compare";

const count = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/** The summary line's parts: what differs and what is on one side only; none when nothing. */
export function summary(diff: SchemaDiff, here: string, there: string): string[] {
  const tables = diff.tables.filter((t) => t.side === "both").length;
  const onlyHere = diff.tables.filter((t) => t.side === "here").length;
  const onlyThere = diff.tables.filter((t) => t.side === "there").length;
  return [
    tables && count(tables, "table differs", "tables differ"),
    onlyHere && `${onlyHere} only in ${here}`,
    onlyThere && `${onlyThere} only in ${there}`,
    diff.views.length && count(diff.views.length, "view differs", "views differ"),
    diff.enums.length && count(diff.enums.length, "enum differs", "enums differ"),
  ].filter((p): p is string => !!p);
}

/** A column's facts as they read, each marked when it differs from the other side. */
export function factParts(f: ColumnFacts, differs: ColumnDiff["differs"] = []): { text: string; marked: boolean }[] {
  const parts: [string, NonNullable<ColumnDiff["differs"]>[number]][] = [
    [f.type, "type"],
    [f.required ? "required" : "nullable", "required"],
  ];
  if (f.default !== undefined) parts.push([`default ${f.default}`, "default"]);
  else if (differs.includes("default")) parts.push(["no default", "default"]);
  if (f.computes !== undefined) parts.push([`computes ${f.computes}`, "computes"]);
  else if (differs.includes("computes")) parts.push(["not computed", "computes"]);
  return parts.map(([text, what]) => ({ text, marked: differs.includes(what) }));
}

/** n of a thing: "1 statement", "3 statements". */
export const plural = (n: number, thing: string) => count(n, thing, `${thing}s`);

/** What a script deletes, in a line: "Deletes 1 table and 2 columns, with their data". */
export function deletesTitle(deletes: string[]): string {
  const columns = deletes.filter((d) => d.includes(".")).length;
  const tables = deletes.length - columns;
  const what = [tables && plural(tables, "table"), columns && plural(columns, "column")].filter(Boolean).join(" and ");
  return `Deletes ${what}, with their data`;
}
