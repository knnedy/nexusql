"use client";

import { queryOptions, useMutation, useQuery } from "@tanstack/react-query";
import { AlertTriangle, Check, Copy, Download, Loader2, Play } from "lucide-react";
import { useState } from "react";
import { queryKeys } from "@/shared/api/query-keys";
import { useReadOnly } from "@/shared/hooks/use-read-only";
import { rowCountsQueryOptions } from "@/shared/hooks/use-row-counts";
import { cx } from "@/shared/lib/cx";
import type { RowCount } from "@/shared/types/schema";
import { Button } from "@/shared/ui/button";
import { SqlCode } from "@/shared/ui/sql-code";
import { useToast } from "@/shared/ui/toast";
import { deletesTitle, matchTarget, plural, runTarget, targetKey, type Target } from "../lib/compare";
import { Middle } from "./middle";
import { MigrationPopover } from "./migration";

export const matchQueryOptions = (target: Target) =>
  queryOptions({ queryKey: queryKeys.match(targetKey(target), target.kind === "project" ? target.schema : null), queryFn: () => matchTarget(target), staleTime: Infinity, retry: false });

interface MatchPanelProps {
  target: Target;
  here: string;
  there: string;
  /** When the snapshot compared with was taken; absent for a project. */
  takenAt?: string;
  /** The kind of database, as people call it. */
  provider: string;
  /** Why no SQL can be written between the two kinds of database; null when they are one kind. */
  kindsDiffer: string | null;
  onRan: () => void;
}

/** The SQL that makes the open project match the other, what it deletes, and Run. */
export function MatchPanel({ target, here, there, takenAt, provider, kindsDiffer, onRan }: MatchPanelProps) {
  const back = target.kind === "snapshot";
  const match = useQuery({ ...matchQueryOptions(target), enabled: !kindsDiffer });
  const counts = useQuery(rowCountsQueryOptions()).data?.counts;
  const { readOnly } = useReadOnly();
  const toast = useToast();
  const [confirmed, setConfirmed] = useState(false);
  const [copied, setCopied] = useState(false);
  const [exporting, setExporting] = useState<HTMLElement | null>(null);
  const [stale, setStale] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const [ran, setRan] = useState<{ statements: number; skipped: number } | null>(null);
  const run = useMutation({
    mutationFn: (sql: string) => runTarget(target, sql),
    onMutate: () => {
      setStale(false);
      setFailure(null);
    },
    onSuccess: (m) => {
      setRan({ statements: m.statements, skipped: m.skipped.length });
      onRan();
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
        <p>{kindsDiffer} SQL to match needs both the same kind; the differences still show.</p>
      </Middle>
    );
  }
  if (ran) {
    return ran.skipped === 0 ? (
      <Middle title={back ? `${here} is back as it was in ${there}` : `${here} matches ${there}`} icon>
        <p>Ran {plural(ran.statements, "statement")}.</p>
      </Middle>
    ) : (
      <Middle title={`Ran ${plural(ran.statements, "statement")} on ${here}`} icon>
        <p>
          {plural(ran.skipped, "difference")} this database can&apos;t change in place still {ran.skipped === 1 ? "shows" : "show"} under Differences.
        </p>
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
        <p>Every difference left needs something this database can&apos;t do in place:</p>
        <div className="w-full text-left">{skipped}</div>
      </Middle>
    );
  }

  const needsConfirm = m.deletes.length > 0;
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
      {back ? (
        <p className="mt-4 text-body text-pretty text-fg-muted">
          Runs on <b className="font-semibold text-fg">{here}</b> to put its schema back as it was in <b className="font-semibold text-fg">{there}</b>
          {takenAt && <span className="tabular-nums"> ({takenAt})</span>}. A snapshot holds no rows: anything it brings back comes back empty.
        </p>
      ) : (
        <p className="mt-4 text-body text-pretty text-fg-muted">
          Runs on <b className="font-semibold text-fg">{here}</b> to make it match <b className="font-semibold text-fg">{there}</b>, which is only read. To change {there} instead, open it and compare with {here}.
        </p>
      )}
      {stale && (
        <p role="alert" className="mt-3 flex items-start gap-2 rounded-control bg-danger-tint px-3 py-2 text-label text-danger">
          <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />A schema changed since this SQL was written, so it didn&apos;t run. Here is the SQL for the schemas as they are now: review it, then run again.
        </p>
      )}
      {needsConfirm && (
        <section aria-label="Deletes" className="mt-3 rounded-panel bg-danger-tint px-3.5 py-2.5 text-label text-danger">
          <h3 className="flex items-center gap-1.5 font-semibold">
            <AlertTriangle aria-hidden className="size-3.5 shrink-0" />
            {deletesTitle(m.deletes)}
          </h3>
          <p className="mt-1 flex flex-wrap gap-x-3 gap-y-0.5">
            {m.deletes.map((d) => (
              <span key={d}>
                <span translate="no" className="font-mono">
                  {d}
                </span>
                {!d.includes(".") && counts?.[d] && <span className="ml-1.5 text-danger/80 tabular-nums">{rows(counts[d])}</span>}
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
          <Button size="sm" variant="ghost" onClick={(e) => setExporting(e.currentTarget)} className="ml-auto" aria-label="Download migration">
            <Download aria-hidden />
            <span className="max-sm:hidden">Download migration</span>
            <span className="sm:hidden">Migration</span>
          </Button>
          <Button size="sm" variant="ghost" onClick={copy} className={cx(copied && "text-relation hover:text-relation")}>
            {copied ? <Check aria-hidden /> : <Copy aria-hidden />}
            {copied ? "Copied" : "Copy"}
          </Button>
          <span role="status" className="sr-only">
            {copied ? "Copied to the clipboard" : ""}
          </span>
        </div>
        {exporting && <MigrationPopover anchor={exporting} target={target} here={here} there={there} provider={provider} onClose={() => setExporting(null)} />}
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
          {back ? "Go back" : "Run"} on {here}
        </Button>
        <span className="text-label text-fg-subtle">
          {readOnly
            ? "Read-only: switch to Read-write to run it, or copy it."
            : needsConfirm && !confirmed
              ? "Tick “Delete them when this runs” first."
              : m.sql.split("\n").includes("BEGIN;")
                ? "All or nothing: if one statement fails, nothing changes."
                : "Each statement commits as it runs; a refusal says which already did."}
        </span>
      </div>
    </div>
  );
}

function rows(c: RowCount): string {
  if (c.rows === 0) return "empty";
  const n = c.rows.toLocaleString();
  return c.kind === "exact" ? `${n} ${c.rows === 1 ? "row" : "rows"}` : c.kind === "atLeast" ? `${n}+ rows` : `about ${n} rows`;
}
