"use client";

import { queryOptions, useMutation, useQuery, useQueryClient, type UseQueryResult } from "@tanstack/react-query";
import { AlertTriangle, Check, ChevronDown, Copy, Loader2, Play } from "lucide-react";
import { useState, type ReactNode } from "react";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import { useReadOnly } from "@/shared/hooks/use-read-only";
import { cx } from "@/shared/lib/cx";
import type { RowComparison, RowTable } from "@/shared/types/compare";
import { Button } from "@/shared/ui/button";
import { Segmented } from "@/shared/ui/segmented";
import { SqlCode } from "@/shared/ui/sql-code";
import { useToast } from "@/shared/ui/toast";
import { plural } from "../lib/compare";
import { compareRows, lines, rowSummary, shown, tableNote, type RowLine } from "../lib/rows";
import { HereDot, Mark, ThereDot } from "./marks";
import { Middle } from "./middle";

// Read once per choice: Compare again, or a change to the data, reads them anew.
export const compareRowsQueryOptions = (id: string, schema: string | null) =>
  queryOptions({ queryKey: queryKeys.compareRows(id, schema), queryFn: () => compareRows(id, schema), staleTime: Infinity, retry: false });

const matchRowsQueryOptions = (id: string, schema: string | null) =>
  queryOptions({ queryKey: queryKeys.matchRows(id, schema), queryFn: () => api.matchRows(id, schema ?? undefined), staleTime: Infinity, retry: false });

interface RowsViewProps {
  query: UseQueryResult<RowComparison>;
  /** The other project, and the schema of it read. */
  id: string;
  schema: string | null;
  here: string;
  there: string;
  sql: boolean;
  onSql: (sql: boolean) => void;
  /** Why no SQL can be written between the two kinds of database; null when they are one kind. */
  kindsDiffer: string | null;
}

/** The open project's rows against another's: what differs table by table, and the SQL to match. */
export function RowsView({ query, id, schema, here, there, sql, onSql, kindsDiffer }: RowsViewProps) {
  if (query.isPending) {
    return (
      <div className="mt-6">
        <p role="status" className="flex items-center gap-2 text-body text-fg-muted">
          <Loader2 aria-hidden className="size-4 motion-safe:animate-spin" />
          Reading the rows of the tables {here} and {there} share…
        </p>
        <p className="mt-1.5 max-w-md text-label text-fg-subtle">Both sides are only read. Big tables take a while.</p>
      </div>
    );
  }
  if (query.isError) {
    return (
      <div className="mt-6 max-w-2xl">
        <p role="alert" className="flex items-start gap-2 rounded-control bg-danger-tint px-3 py-2 text-label text-danger">
          <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
          Couldn&apos;t compare the rows: {query.error instanceof Error ? query.error.message : String(query.error)}
        </p>
        <Button size="sm" className="mt-3" onClick={() => query.refetch()}>
          Try again
        </Button>
      </div>
    );
  }

  const tables = query.data.tables;
  const w = { onlyHere: `only in ${here}`, onlyThere: `only in ${there}` };
  const parts = rowSummary(tables, w);
  const leftOut = tables.filter((t) => t.leftOut);
  const differ = tables.filter((t) => !t.leftOut && t.counts.changed + t.counts.onlyHere + t.counts.onlyThere > 0);

  if (parts.length === 0) {
    const compared = tables.length - leftOut.length;
    return (
      <Middle title={compared === 0 ? "No rows compared" : "Same rows"} icon={compared > 0}>
        <p>
          {tables.length === 0
            ? `${here} and ${there} share no tables to compare.`
            : compared > 0 && `${here} and ${there} hold the same rows in ${compared === 1 ? "the 1 table" : `all ${compared} tables`} compared.`}
        </p>
        {leftOut.length > 0 && (
          <ul className="mt-2 space-y-0.5 text-label">
            {leftOut.map((t) => (
              <li key={t.name}>
                <span translate="no" className="font-mono text-fg">
                  {t.name}
                </span>{" "}
                left out: {t.leftOut}
              </li>
            ))}
          </ul>
        )}
      </Middle>
    );
  }

  return (
    <>
      <p className="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-body text-fg-muted tabular-nums">
        {parts.map((p) => (
          <span key={p}>{p}</span>
        ))}
      </p>
      <Segmented
        label="Show"
        className="mt-3.5 mb-1"
        value={sql ? "sql" : "differences"}
        onChange={(v) => onSql(v === "sql")}
        segments={[
          { value: "differences", label: "Differences" },
          { value: "sql", label: "SQL to match rows" },
        ]}
      />
      {sql ? (
        <RowsMatch key={`${id}:${schema}`} id={id} schema={schema} here={here} there={there} kindsDiffer={kindsDiffer} />
      ) : (
        <div className="mt-3 pb-6">
          {differ.map((t) => (
            <TableRows key={t.name} table={t} here={here} there={there} />
          ))}
          {leftOut.map((t) => (
            <section key={t.name} aria-label={t.name} className="mb-3 flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5 rounded-panel border border-line bg-panel px-3.5 py-2.5">
              <h3 translate="no" className="font-mono text-body font-semibold text-fg-muted">
                {t.name}
              </h3>
              <span className="text-label text-fg-subtle">left out: {t.leftOut}</span>
            </section>
          ))}
        </div>
      )}
    </>
  );
}

// row, here, there; on phones the two sides stack under the row
const ROW = "grid grid-cols-[minmax(0,13rem)_minmax(0,1fr)_minmax(0,1fr)] border-t border-line text-label max-sm:grid-cols-1";
const CELL = "min-w-0 px-3.5 py-1.75 [overflow-wrap:anywhere] max-sm:py-0.5";
const FIRST = 50;
const MORE = 200;

function TableRows({ table, here, there }: { table: RowTable; here: string; there: string }) {
  const [limit, setLimit] = useState(FIRST);
  const all = lines(table); // empty when too many to list
  const n = table.counts.changed + table.counts.onlyHere + table.counts.onlyThere;
  return (
    <details open className="group mb-3 overflow-hidden rounded-panel border border-line bg-panel">
      <summary className="flex cursor-pointer list-none flex-wrap items-center gap-x-2.5 gap-y-0.5 px-3.5 py-2.5 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent [&::-webkit-details-marker]:hidden">
        <h3 translate="no" className="font-mono text-body font-semibold">
          {table.name}
        </h3>
        <span className="rounded-md border border-line px-1.5 py-px text-caption font-medium text-fg-muted">differs</span>
        <span className="text-label text-fg-subtle tabular-nums">{tableNote(table)}</span>
        <ChevronDown aria-hidden className="ml-auto size-4 text-fg-subtle transition-transform duration-150 group-open:rotate-180" />
      </summary>
      <section aria-label={table.name}>
        {table.tooMany ? (
          <p className="border-t border-line px-3.5 py-2 text-label text-fg-muted">
            {n.toLocaleString()} rows differ, too many to list. The SQL to match rows leaves this table alone: copy its rows from {there} with Export, SQL data, instead.
          </p>
        ) : (
          <>
            <div className={cx(ROW, "bg-sunk font-medium text-fg-muted")}>
              <span className={cx(CELL, "max-sm:py-1.5")}>Row</span>
              <span translate="no" className={cx(CELL, "flex items-center gap-1.5 max-sm:hidden")}>
                <HereDot /> {here}
              </span>
              <span translate="no" className={cx(CELL, "flex items-center gap-1.5 max-sm:hidden")}>
                <ThereDot /> {there}
              </span>
            </div>
            {all.slice(0, limit).map((l) => (
              <Line key={l.kind === "changed" ? `c${l.keys[0]}` : `${l.kind}${l.key}`} line={l} here={here} there={there} />
            ))}
            {all.length > limit && (
              <div className="flex items-center gap-3 border-t border-line px-3.5 py-1.5 text-label text-fg-subtle tabular-nums">
                {(all.length - limit).toLocaleString()} more lines
                <Button size="sm" variant="ghost" onClick={() => setLimit((l) => l + MORE)}>
                  Show {Math.min(MORE, all.length - limit).toLocaleString()} more
                </Button>
              </div>
            )}
          </>
        )}
      </section>
    </details>
  );
}

const KEYS = 12;

function Line({ line, here, there }: { line: RowLine; here: string; there: string }) {
  if (line.kind !== "changed") {
    const own = <Whole values={line.values} />;
    const missing = <span className="font-sans text-fg-subtle italic">not in {line.kind === "here" ? there : here}</span>;
    return (
      <div className={ROW}>
        <span translate="no" className={cx(CELL, "font-mono font-medium text-fg max-sm:pt-2")}>
          {line.key}
        </span>
        <Side side="here">{line.kind === "here" ? own : missing}</Side>
        <Side side="there">{line.kind === "there" ? own : missing}</Side>
      </div>
    );
  }
  const what = line.columns.join(", ");
  const many = line.keys.length > 1;
  return (
    <div className={ROW}>
      <span translate="no" className={cx(CELL, "font-mono font-medium text-fg max-sm:pt-2")}>
        {many ? <span className="font-sans">{line.keys.length.toLocaleString()} rows</span> : line.keys[0]} <span className="font-normal text-fg-subtle">· {what}</span>
        {many && (
          <span className="block font-normal text-fg-subtle">
            {line.keys.slice(0, KEYS).join(", ")}
            {line.keys.length > KEYS && <span className="font-sans"> and {(line.keys.length - KEYS).toLocaleString()} more</span>}
          </span>
        )}
      </span>
      <Side side="here">
        <Changed values={line.here} />
      </Side>
      <Side side="there">
        <Changed values={line.there} />
      </Side>
    </div>
  );
}

function Side({ side, children }: { side: "here" | "there"; children: ReactNode }) {
  return (
    <span translate="no" className={cx(CELL, "flex items-baseline gap-1.5 font-mono text-fg-muted max-sm:pb-1.5")}>
      <span className="sm:hidden">{side === "here" ? <HereDot /> : <ThereDot />}</span>
      <span className="min-w-0">{children}</span>
    </span>
  );
}

const Value = ({ v }: { v: unknown }) => {
  const s = shown(v);
  return s.quiet ? <span className="font-sans text-fg-subtle italic">{s.text}</span> : <>{s.text}</>;
};

function Changed({ values }: { values: unknown[] }) {
  return values.map((v, i) => (
    <span key={i}>
      {i > 0 && " · "}
      <Mark>
        <Value v={v} />
      </Mark>
    </span>
  ));
}

function Whole({ values }: { values: unknown[] }) {
  if (values.length === 0) return <span className="font-sans text-fg-subtle italic">key only</span>;
  return values.map((v, i) => (
    <span key={i} className={cx(i === 0 && "text-fg")}>
      {i > 0 && " · "}
      <Value v={v} />
    </span>
  ));
}

interface RowsMatchProps {
  id: string;
  schema: string | null;
  here: string;
  there: string;
  kindsDiffer: string | null;
}

/** The SQL that gives the open project the other's rows, what it deletes, and Run. */
function RowsMatch({ id, schema, here, there, kindsDiffer }: RowsMatchProps) {
  const qc = useQueryClient();
  const match = useQuery({ ...matchRowsQueryOptions(id, schema), enabled: !kindsDiffer });
  const { readOnly } = useReadOnly();
  const toast = useToast();
  const [confirmed, setConfirmed] = useState(false);
  const [copied, setCopied] = useState(false);
  const [stale, setStale] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const [ran, setRan] = useState<{ statements: number; skipped: number } | null>(null);
  const run = useMutation({
    mutationFn: (sql: string) => api.runMatchRows(id, schema ?? undefined, sql),
    onMutate: () => {
      setStale(false);
      setFailure(null);
    },
    onSuccess: (m) => {
      setRan({ statements: m.statements, skipped: m.skipped.length });
      void qc.invalidateQueries({ queryKey: queryKeys.rows() });
    },
    onError: async (e, sent) => {
      const now = await match.refetch();
      if (now.data && now.data.sql !== sent) {
        setStale(true);
        setConfirmed(false);
      } else setFailure(e instanceof Error ? e.message : String(e));
    },
  });

  if (kindsDiffer) {
    return (
      <Middle title="No SQL across kinds">
        <p>{kindsDiffer} SQL to match rows needs both the same kind; the differences still show.</p>
      </Middle>
    );
  }
  if (ran) {
    return (
      <Middle title={ran.skipped === 0 ? `${here} holds ${there}'s rows` : `Ran ${plural(ran.statements, "statement")} on ${here}`} icon>
        <p>{ran.skipped === 0 ? `Ran ${plural(ran.statements, "statement")}.` : `${plural(ran.skipped, "table")} with too many differences to list still differ.`}</p>
      </Middle>
    );
  }
  if (match.isPending) {
    return (
      <p role="status" className="mt-6 flex items-center gap-2 text-body text-fg-muted">
        <Loader2 aria-hidden className="size-4 motion-safe:animate-spin" />
        Writing the SQL…
      </p>
    );
  }
  if (match.isError) {
    return (
      <p role="alert" className="mt-6 flex max-w-2xl items-start gap-2 rounded-control bg-danger-tint px-3 py-2 text-label text-danger">
        <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
        Couldn&apos;t write the SQL: {match.error instanceof Error ? match.error.message : String(match.error)}
      </p>
    );
  }
  const m = match.data;
  const skipped = m.skipped.length > 0 && (
    <section aria-label="Not done here" className="mt-3 rounded-panel bg-sunk px-3.5 py-2.5 text-label text-fg-muted">
      <h3 className="mb-1 font-semibold text-fg">Not done here ({m.skipped.length})</h3>
      <ul className="list-disc space-y-0.5 pl-4.5">
        {m.skipped.map((s) => (
          <li key={s} translate="no" className="[overflow-wrap:anywhere]">
            {s}
          </li>
        ))}
      </ul>
    </section>
  );
  if (!m.sql) {
    return (
      <Middle title="Nothing to run here">
        <p>Every table that differs has too many differences to write as SQL:</p>
        <div className="w-full text-left">{skipped}</div>
      </Middle>
    );
  }

  const deleting = m.deletes.reduce((n, d) => n + d.rows, 0);
  const needsConfirm = deleting > 0;
  const canRun = !readOnly && (!needsConfirm || confirmed) && !run.isPending;
  async function copy() {
    try {
      await navigator.clipboard.writeText(m.sql);
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
    } catch {
      toast({ title: "Could not copy", description: "This browser blocked the clipboard. Select the SQL and copy it instead.", tone: "danger" });
    }
  }

  return (
    <div className="max-w-4xl">
      <p className="mt-4 text-body text-pretty text-fg-muted">
        Runs on <b className="font-semibold text-fg">{here}</b> to make its rows match <b className="font-semibold text-fg">{there}</b>, which is only read. Only the tables that differ are touched; to change {there} instead, open it and compare with {here}.
      </p>
      {stale && (
        <p role="alert" className="mt-3 flex items-start gap-2 rounded-control bg-danger-tint px-3 py-2 text-label text-danger">
          <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
          The rows changed since this SQL was written, so it didn&apos;t run. Here is the SQL for the rows as they are now: review it, then run again.
        </p>
      )}
      {needsConfirm && (
        <section aria-label="Deletes" className="mt-3 rounded-panel bg-danger-tint px-3.5 py-2.5 text-label text-danger">
          <h3 className="flex items-center gap-1.5 font-semibold">
            <AlertTriangle aria-hidden className="size-3.5 shrink-0" />
            Deletes {plural(deleting, "row")}
          </h3>
          <p className="mt-1 flex flex-wrap gap-x-4 gap-y-0.5">
            {m.deletes.map((d) => (
              <span key={d.table} className="tabular-nums">
                <span translate="no" className="font-mono">
                  {d.table}
                </span>{" "}
                {plural(d.rows, "row")}
                <span translate="no" className="text-danger/80">
                  {" "}
                  ({d.keys.join("; ")}
                  {d.rows > d.keys.length && "…"})
                </span>
              </span>
            ))}
          </p>
          <label className="mt-2 flex w-fit cursor-pointer items-center gap-2 text-fg">
            <input type="checkbox" checked={confirmed} disabled={readOnly} onChange={(e) => setConfirmed(e.target.checked)} className="size-3.5 cursor-pointer accent-danger" />
            Delete them when this runs
          </label>
        </section>
      )}
      {skipped}
      <div className="mt-3 overflow-hidden rounded-panel border border-line bg-sunk">
        <div className="flex items-center gap-2 border-b border-line py-1 pr-1.5 pl-3.5 text-label font-medium text-fg-muted">
          <span className="tabular-nums">SQL · {plural(m.statements, "statement")}</span>
          <Button size="sm" variant="ghost" onClick={copy} className={cx("ml-auto", copied && "text-relation hover:text-relation")}>
            {copied ? <Check aria-hidden /> : <Copy aria-hidden />}
            {copied ? "Copied" : "Copy"}
          </Button>
          <span role="status" className="sr-only">
            {copied ? "Copied to the clipboard" : ""}
          </span>
        </div>
        <SqlCode sql={m.sql} className="max-h-[50vh] overflow-y-auto max-sm:[&_pre]:whitespace-pre-wrap max-sm:[&_pre]:[overflow-wrap:anywhere]" />
      </div>
      {failure && (
        <p role="alert" className="mt-3 flex items-start gap-2 rounded-control bg-danger-tint px-3 py-2 text-label text-danger">
          <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
          Didn&apos;t run: {failure}
        </p>
      )}
      <div className="mt-3 flex flex-wrap items-center gap-x-3 gap-y-2 pb-6">
        <Button variant="primary" disabled={!canRun} onClick={() => run.mutate(m.sql)} className="max-sm:w-full">
          {run.isPending ? <Loader2 aria-hidden className="motion-safe:animate-spin" /> : <Play aria-hidden />}
          Run on {here}
        </Button>
        <span className="text-label text-fg-subtle">
          {readOnly
            ? "Read-only: switch to Read-write to run it, or copy it."
            : needsConfirm && !confirmed
              ? "Tick “Delete them when this runs” first."
              : m.statements > 1
                ? "All or nothing: if one statement fails, nothing changes."
                : "One statement: it changes everything or nothing."}
        </span>
      </div>
    </div>
  );
}
