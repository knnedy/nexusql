import type { PlanResult, PlanStep } from "@/shared/types/plan";

export interface PlanRow {
  step: PlanStep;
  path: number[];
  depth: number;
}

/** The steps in reading order: each before its inputs. */
export function flatten(steps: PlanStep[], depth = 0, path: number[] = []): PlanRow[] {
  return steps.flatMap((step, i) => {
    const p = [...path, i];
    return [{ step, path: p, depth }, ...flatten(step.children ?? [], depth + 1, p)];
  });
}

const grouped = new Intl.NumberFormat("en-US", { maximumFractionDigits: 0 });
const small = new Intl.NumberFormat("en-US", { maximumFractionDigits: 1 });

/** 120,000 · 1,436 · 6.5 */
export function num(n: number): string {
  return (Math.abs(n) >= 100 ? grouped : small).format(n);
}

/** Time when measured and timed, else cost; undefined when the plan has neither. */
function measureOf(plan: PlanResult): ((s: PlanStep) => number | undefined) | null {
  if (plan.measured && plan.steps.some((s) => s.time !== undefined)) return (s) => s.time;
  return plan.costs ? (s) => s.cost : null;
}

/** The whole plan's cost, or time when measured. */
export function total(plan: PlanResult): number | null {
  const of = measureOf(plan);
  return of ? plan.steps.reduce((sum, s) => sum + (of(s) ?? 0), 0) : null;
}

/** The step's own part of the whole, 0 to 1: its cost or time less its inputs'. */
export function ownShare(plan: PlanResult, step: PlanStep): number | null {
  const of = measureOf(plan);
  const whole = total(plan);
  const own = of?.(step);
  if (!of || !whole || own === undefined) return null;
  const inputs = (step.children ?? []).reduce((sum, c) => sum + (of(c) ?? 0), 0);
  return Math.max(own - inputs, 0) / whole;
}

/** Plain words, a number to stand out, or a name from the schema. */
export type Words = (string | { text: string; kind: "strong" | "code" })[];

export interface Verdict {
  tone: "warn" | "ok";
  words: Words;
  fix?: { label: string; sql: string };
}

const strong = (text: string) => ({ text, kind: "strong" as const });
const code = (text: string) => ({ text, kind: "code" as const });
const pct = (share: number) => `${Math.round(share * 100)}%`;

/** The one thing worth saying about the plan, from the server's advice. */
export function verdict(plan: PlanResult): Verdict {
  const a = plan.advice;
  if (!a) return { tone: "ok", words: ["Nothing here stands out: no table that needs an index is read whole."] };
  const what = plan.measured && plan.steps.some((s) => s.time !== undefined) ? "time" : "cost";
  if (a.kind === "index") {
    const all = strong(num(a.tableRows ?? 0));
    const keep: Words = a.rows !== undefined ? [" to keep about ", num(a.rows)] : [];
    const head: Words = !a.share
      ? ["All ", all, " rows of ", code(a.table), " are read to find the ones it needs."]
      : a.share >= 0.5
        ? [`Most of the ${what} (`, strong(pct(a.share)), ") is reading all ", all, " rows of ", code(a.table), ...keep, "."]
        : ["Reading all ", all, " rows of ", code(a.table), ...keep, ` takes `, strong(pct(a.share)), ` of the ${what}.`];
    return {
      tone: "warn",
      words: [...head, " An index on ", code(`${a.table} (${a.column})`), " would let it go straight to them."],
      fix: a.sql ? { label: "Write the index into the editor", sql: a.sql } : undefined,
    };
  }
  if (a.kind === "stale") {
    return {
      tone: "warn",
      words: [
        "The database guessed ",
        strong(num(a.guess ?? 0)),
        " rows of ",
        code(a.table),
        " and got ",
        strong(num(a.got ?? 0)),
        ": its statistics are out of date, so it may pick a slow plan as the data grows. Refreshing them takes a moment.",
      ],
      fix: a.sql ? { label: `Write ${a.sql} into the editor`, sql: a.sql } : undefined,
    };
  }
  const size: Words = a.tableRows ? [", but at ", strong(num(a.tableRows)), " rows that is the fast way."] : [", which is the fast way for a small table."];
  return { tone: "ok", words: [code(a.table), " is read whole", ...size, " Nothing here needs an index."] };
}

const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
const quoted = (name: string) => `(?:"${escape(name)}"|\`${escape(name)}\`|\\[${escape(name)}\\]|\\b${escape(name)}\\b)`;

/** The text of a clause: from its keyword to the next clause or the end. */
function clause(sql: string, keyword: RegExp, until: RegExp): [number, number] | null {
  const m = keyword.exec(sql);
  if (!m) return null;
  const rest = sql.slice(m.index);
  const stop = until.exec(rest.slice(m[0].length));
  const end = m.index + (stop ? m[0].length + stop.index : rest.length);
  return [m.index, m.index + sql.slice(m.index, end).trimEnd().length];
}

/** Where in sql the step comes from: its table, the conditions on it, or its clause. */
export function stepRanges(sql: string, step: PlanStep): [number, number][] {
  const out: [number, number][] = [];
  if (/sort/i.test(step.op)) {
    const c = clause(sql, /\bORDER\s+BY\b/i, /\bLIMIT\b|\bOFFSET\b|\bFETCH\b|;/i);
    if (c) out.push(c);
  }
  if (/group/i.test(step.op) || step.detail?.some((d) => /^group by/i.test(d))) {
    const c = clause(sql, /\bGROUP\s+BY\b/i, /\bHAVING\b|\bORDER\s+BY\b|\bLIMIT\b|\bWINDOW\b|;/i);
    if (c) out.push(c);
  }
  const table = step.table;
  if (table) {
    const alias = step.alias && step.alias !== table ? `(?:\\s+(?:AS\\s+)?${quoted(step.alias)})?` : "";
    const ref = new RegExp(`(?:\\bFROM|\\bJOIN|,)\\s*((?:[\\w"\`\\[\\]]+\\.)?${quoted(table)}${alias})`, "i").exec(sql);
    if (ref) {
      const start = ref.index + ref[0].length - ref[1].length;
      out.push([start, start + ref[1].length]);
    }
    const where = clause(sql, /\bWHERE\b/i, /\bGROUP\s+BY\b|\bHAVING\b|\bORDER\s+BY\b|\bLIMIT\b|\bWINDOW\b|;/i);
    if (where) {
      const names = [table, step.alias].filter(Boolean).map((n) => quoted(n!));
      const qualified = new RegExp(`(?:${names.join("|")})\\.`, "i");
      const body = sql.slice(where[0] + 5, where[1]);
      let at = where[0] + 5;
      for (const part of body.split(/(\bAND\b|\bOR\b)/i)) {
        const lead = part.length - part.trimStart().length;
        const cond = part.trim().replace(/^\(+|\)+$/g, "");
        const from = at + part.indexOf(cond, lead);
        const first = /^[\w"`[\]]+/.exec(cond)?.[0].replace(/["`[\]]/g, "");
        const onStep = qualified.test(cond) || (!/[\w"`\]]\.[\w"`[]/.test(cond) && !!first && !!step.filter && new RegExp(`\\b${escape(first)}\\b`, "i").test(step.filter));
        if (cond && !/^(AND|OR)$/i.test(cond) && onStep) out.push([from, from + cond.length]);
        at += part.length;
      }
    }
  }
  return out.sort((a, b) => a[0] - b[0]);
}

/** How the whole cost moved since the statement's last Explain; null when it did not. */
export function change(before: PlanResult, after: PlanResult): string | null {
  const was = before.steps.reduce((s, x) => s + (x.cost ?? 0), 0);
  const now = after.steps.reduce((s, x) => s + (x.cost ?? 0), 0);
  if (!was || Math.round(was) === Math.round(now)) return null;
  const by = Math.round(((now - was) / was) * 100);
  return `Cost ${num(was)} → ${num(now)} since the last Explain (${by < 0 ? "−" : "+"}${Math.abs(by)}%)`;
}

/** One line under the step's name: how it reads and what it keeps. */
export function details(step: PlanStep, plan: PlanResult): string {
  const same = (d: string) => d.toLowerCase() === step.op.toLowerCase() || d === step.filter;
  const named = step.index && step.detail?.some((d) => d.includes(step.index!));
  const parts = [step.index && !named && `using ${step.index}`, step.filter && `filter: ${step.filter.replace(/^\((.*)\)$/, "$1")}`, ...(step.detail ?? []).filter((d) => !same(d))];
  const a = plan.advice;
  if (a?.kind === "index" && a.rows !== undefined && a.tableRows && step.table === a.table && step.fullScan) parts.push(`keeps ${num(a.rows)} of ${num(a.tableRows)}`);
  if (step.loops && step.loops > 1) parts.push(`ran ${num(step.loops)} times`);
  return parts.filter(Boolean).join(" · ");
}

/** Rows expected, or real / guessed when measured; "each" when the step ran more than once. */
export function rowsCell(step: PlanStep, plan: PlanResult): string {
  const each = step.loops && step.loops > 1 ? " each" : "";
  if (plan.measured && step.actual !== undefined) return `${num(step.actual)}${step.rows !== undefined ? ` / ${num(step.rows)}` : ""}${each}`;
  return step.rows !== undefined ? num(step.rows) + each : "";
}
