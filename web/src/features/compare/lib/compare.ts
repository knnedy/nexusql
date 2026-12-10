import { api } from "@/shared/api/client";
import type { ColumnDiff, ColumnFacts, Comparison, Matching, Migration, SchemaDiff } from "@/shared/types/compare";

/** What the open schema is compared with: another saved project, or a snapshot of this one. */
export type Target = { kind: "project"; id: string; schema: string | null } | { kind: "snapshot"; project: string; id: string };

/** The target as one cache key part; a snapshot can't clash with a project id. */
export const targetKey = (t: Target) => (t.kind === "project" ? t.id : `snapshot:${t.id}`);

export const compareTarget = (t: Target): Promise<Comparison> => (t.kind === "project" ? api.compare(t.id, t.schema ?? undefined) : api.snapshots.compare(t.project, t.id));
export const matchTarget = (t: Target): Promise<Matching> => (t.kind === "project" ? api.match(t.id, t.schema ?? undefined) : api.snapshots.match(t.project, t.id));
export const migrationTarget = (t: Target): Promise<Migration> => (t.kind === "project" ? api.migration(t.id, t.schema ?? undefined) : api.snapshots.migration(t.project, t.id));
export const runTarget = (t: Target, sql: string): Promise<Matching> =>
  t.kind === "project" ? api.runMatch(t.id, t.schema ?? undefined, sql) : api.snapshots.runMatch(t.project, t.id, sql);

/** How each side reads: a project by name; against a snapshot, "now" and what came or went since. */
export interface Words {
  here: string;
  there: string;
  onlyHere: string;
  onlyThere: string;
  /** What a column the other side lacks reads as, on each side. */
  missingHere: string;
  missingThere: string;
  sqlTab: string;
}

export function words(here: string, there: string, snapshot: boolean): Words {
  return snapshot
    ? { here: "now", there, onlyHere: "added since", onlyThere: "gone since", missingHere: "gone since", missingThere: "not there yet", sqlTab: "SQL to go back" }
    : { here, there, onlyHere: `only in ${here}`, onlyThere: `only in ${there}`, missingHere: "not here", missingThere: "not there", sqlTab: "SQL to match" };
}

/** When a snapshot was taken, as the picker and list show it: "Dec 9, 14:02". */
export function takenAt(iso: string, locale?: string): string {
  return new Intl.DateTimeFormat(locale, { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit", hourCycle: "h23" }).format(new Date(iso));
}

const count = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/** The summary line's parts: what differs and what is on one side only; none when nothing. */
export function summary(diff: SchemaDiff, w: Pick<Words, "onlyHere" | "onlyThere">): string[] {
  const tables = diff.tables.filter((t) => t.side === "both").length;
  const onlyHere = diff.tables.filter((t) => t.side === "here").length;
  const onlyThere = diff.tables.filter((t) => t.side === "there").length;
  return [
    tables && count(tables, "table differs", "tables differ"),
    onlyHere && `${onlyHere} ${w.onlyHere}`,
    onlyThere && `${onlyThere} ${w.onlyThere}`,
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
