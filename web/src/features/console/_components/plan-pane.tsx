"use client";

import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { AlertTriangle, Check, CircleCheck, Copy, Gauge, Loader2, PenLine } from "lucide-react";
import type { PlanResult } from "@/shared/types/plan";
import { cx } from "@/shared/lib/cx";
import { Button } from "@/shared/ui/button";
import { Segmented } from "@/shared/ui/segmented";
import { details, flatten, num, ownShare, rowsCell, total, verdict, type PlanRow, type Words } from "../lib/plan";

const key = (path: number[]) => path.join(".");
const INDENT = 16;

function Sentence({ words }: { words: Words }) {
  return (
    <>
      {words.map((w, i) =>
        typeof w === "string" ? (
          w
        ) : w.kind === "strong" ? (
          <strong key={i} className="font-semibold tabular-nums">
            {w.text}
          </strong>
        ) : (
          <code key={i} translate="no" className="font-mono">
            {w.text}
          </code>
        ),
      )}
    </>
  );
}

/** The plan of one statement: what is worth saying, where the cost goes, and each step. */
export function PlanPane({
  plan,
  change,
  selected,
  onSelect,
  onMeasure,
  measuring,
  onWrite,
}: {
  plan: PlanResult;
  /** How the cost moved since the statement's last Explain. */
  change: string | null;
  selected: string;
  onSelect: (path: string) => void;
  /** Explain again, measured or not. */
  onMeasure: (measure: boolean) => void;
  measuring: boolean;
  /** Puts SQL into the editor; it is never run from here. */
  onWrite: (sql: string) => void;
}) {
  const [view, setView] = useState<"plan" | "raw">("plan");
  const [copied, setCopied] = useState(false);
  const rows = flatten(plan.steps);
  const v = verdict(plan);
  const timed = plan.measured && rows.some((r) => r.step.time !== undefined);
  const shares = rows.map((r) => ownShare(plan, r.step));
  const known = shares.some((s) => s !== null);
  const hot = known ? shares.indexOf(Math.max(...shares.map((s) => s ?? 0))) : -1;
  const whole = total(plan);
  const hasRows = rows.some((r) => r.step.rows !== undefined || r.step.actual !== undefined);
  const at = Math.max(
    0,
    rows.findIndex((r) => key(r.path) === selected),
  );
  const listRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    listRef.current?.querySelector(`[data-path="${selected}"]`)?.scrollIntoView?.({ block: "nearest" });
  }, [selected]);

  function onKey(e: KeyboardEvent<HTMLDivElement>) {
    const to = { ArrowDown: at + 1, ArrowUp: at - 1, Home: 0, End: rows.length - 1 }[e.key];
    if (to === undefined) return;
    e.preventDefault();
    onSelect(key(rows[Math.min(Math.max(to, 0), rows.length - 1)].path));
  }

  const state = plan.measured ? `measured · ran in ${num(plan.time ?? whole ?? 0)} ms` : plan.costs ? "estimated · not run" : "steps only";
  const columns = cx("grid gap-x-3", known ? (plan.measured ? "grid-cols-[minmax(0,1fr)_9rem_4.5rem_3rem]" : "grid-cols-[minmax(0,1fr)_6.5rem_4.5rem_3rem]") : hasRows ? "grid-cols-[minmax(0,1fr)_6.5rem]" : "grid-cols-1");

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex shrink-0 items-center gap-2 border-b border-line py-1.5 pr-2 pl-3">
        <span className="text-body font-semibold text-fg">Plan</span>
        <span className="mr-auto truncate text-label text-fg-subtle">{state}</span>
        <Segmented
          label="Show"
          value={view}
          onChange={setView}
          segments={[
            { value: "plan", label: "Plan" },
            { value: "raw", label: "Raw" },
          ]}
        />
        {plan.canMeasure && (
          <Button size="sm" variant="ghost" disabled={measuring} onClick={() => onMeasure(!plan.measured)}>
            {measuring ? <Loader2 aria-hidden className="motion-safe:animate-spin" /> : <Gauge aria-hidden />}
            {plan.measured ? "Estimate only" : "Run and measure"}
          </Button>
        )}
      </div>

      {view === "raw" ? (
        <div className="relative min-h-0 flex-1 overflow-auto bg-sunk">
          <Button
            size="sm"
            variant="ghost"
            className="absolute top-2 right-2"
            onClick={() =>
              navigator.clipboard.writeText(plan.raw).then(() => {
                setCopied(true);
                setTimeout(() => setCopied(false), 1500);
              }, () => undefined)
            }>
            {copied ? <Check aria-hidden /> : <Copy aria-hidden />}
            {copied ? "Copied" : "Copy"}
          </Button>
          <pre translate="no" className="p-3 pr-24 font-mono text-label leading-relaxed whitespace-pre text-fg">
            {plan.raw}
          </pre>
        </div>
      ) : (
        <div className="flex min-h-0 flex-1 flex-col overflow-auto">
          <div className={cx("m-3 mb-2 rounded-control border px-3 py-2.5 text-body text-fg", v.tone === "warn" ? "border-warn/40 bg-warn-tint" : "border-line bg-sunk")}>
            <p className="flex gap-2">
              {v.tone === "warn" ? <AlertTriangle aria-hidden className="mt-0.5 size-3.75 shrink-0 text-warn" /> : <CircleCheck aria-hidden className="mt-0.5 size-3.75 shrink-0 text-fg-muted" />}
              <span>
                <Sentence words={v.words} />
              </span>
            </p>
            {(v.fix || change) && (
              <div className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 pl-5.75">
                {v.fix && (
                  <>
                    <Button size="sm" onClick={() => onWrite(v.fix!.sql)}>
                      <PenLine aria-hidden />
                      {v.fix.label}
                    </Button>
                    {v.fix.label === "Write the index into the editor" && (
                      <code translate="no" className="min-w-0 truncate font-mono text-label text-fg-muted">
                        {v.fix.sql}
                      </code>
                    )}
                  </>
                )}
                {change && <span className="ml-auto text-label text-fg tabular-nums">{change}</span>}
              </div>
            )}
          </div>

          {known && (
            <div className="mx-3 mb-2">
              <div aria-hidden className="flex h-2 gap-px overflow-hidden rounded-full bg-sunk">
                {rows.map((r, i) =>
                  shares[i] ? (
                    <span
                      key={key(r.path)}
                      title={`${r.step.op}${r.step.table ? ` ${r.step.table}` : ""}: ${Math.round(shares[i]! * 100)}%`}
                      onClick={() => onSelect(key(r.path))}
                      style={{ flexGrow: shares[i]! }}
                      className={cx("min-w-0.5 cursor-pointer", i === hot ? "bg-warn" : key(r.path) === selected ? "bg-accent" : "bg-line-strong hover:bg-fg-subtle")}
                    />
                  ) : null,
                )}
              </div>
              <p className="mt-1 flex text-caption text-fg-subtle">
                Own share of the {timed ? "time" : "cost"}, by step
                <span className="ml-auto tabular-nums">{timed ? `${num(whole ?? 0)} ms` : `total cost ${num(whole ?? 0)}`}</span>
              </p>
            </div>
          )}

          <div className={cx(columns, "sticky top-0 z-1 border-y border-line bg-panel px-3 py-1 text-caption text-fg-subtle")}>
            <span>Step</span>
            {(known || hasRows) && <span className="text-right">{plan.measured ? "Rows real / guess" : "Rows expected"}</span>}
            {known && <span className="text-right">{timed ? "Time" : "Cost"}</span>}
            {known && <span className="text-right">Share</span>}
          </div>
          <div
            ref={listRef}
            role="listbox"
            aria-label="Steps"
            tabIndex={0}
            aria-activedescendant={`plan-step-${selected}`}
            onKeyDown={onKey}
            className="pb-1 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent">
            {rows.map((r, i) => (
              <Step key={key(r.path)} row={r} plan={plan} columns={columns} share={shares[i]} hot={i === hot} known={known} hasRows={hasRows} timed={timed} selected={key(r.path) === selected} onSelect={onSelect} />
            ))}
          </div>
          <p className="mt-auto border-t border-line px-3 py-1.5 text-caption text-fg-subtle">
            {plan.measured
              ? "Measured by running it once, read-only. Only statements that read can be measured."
              : known || hasRows
                ? "↑ ↓ moves through the steps; the statement lights the chosen one."
                : "This database tells the steps it takes, not what they cost."}
          </p>
        </div>
      )}
    </div>
  );
}

function Step({
  row,
  plan,
  columns,
  share,
  hot,
  known,
  hasRows,
  timed,
  selected,
  onSelect,
}: {
  row: PlanRow;
  plan: PlanResult;
  columns: string;
  share: number | null;
  hot: boolean;
  known: boolean;
  hasRows: boolean;
  timed: boolean;
  selected: boolean;
  onSelect: (path: string) => void;
}) {
  const { step, depth, path } = row;
  const a = plan.advice;
  const flagged = !!a && key(a.step) === key(path);
  const flag = flagged ? (a!.kind === "index" ? "Reads every row" : a!.kind === "stale" ? `Guessed ${num(a!.guess ?? 0)}, got ${num(a!.got ?? 0)}` : null) : null;
  const line = details(step, plan);
  const value = timed ? step.time : step.cost;
  return (
    <div
      id={`plan-step-${key(path)}`}
      data-path={key(path)}
      role="option"
      aria-selected={selected}
      onClick={() => onSelect(key(path))}
      className={cx(columns, "relative cursor-pointer px-3 py-1.5", selected ? "bg-accent-tint" : "hover:bg-hover")}>
      <div className="relative min-w-0" style={{ paddingLeft: depth * INDENT }}>
        {Array.from({ length: depth }, (_, d) => (
          <span key={d} aria-hidden className="absolute -inset-y-1.5 w-px bg-line" style={{ left: d * INDENT + 4 }} />
        ))}
        <p className="truncate text-body">
          <span className="font-semibold text-fg">{step.op}</span>
          {step.table && (
            <span translate="no" className="font-mono text-fg-muted">
              {" "}
              {step.table}
              {step.alias && step.alias !== step.table ? ` ${step.alias}` : ""}
            </span>
          )}
        </p>
        {line && (
          <p translate="no" className="truncate font-mono text-label text-fg-subtle" title={line}>
            {line}
          </p>
        )}
        {flag && (
          <p className="mt-0.5 flex items-center gap-1.5 text-label text-warn">
            <span aria-hidden className="size-1.5 rounded-full bg-warn" />
            {flag}
          </p>
        )}
      </div>
      {(known || hasRows) && <span className="text-right font-mono text-label text-fg-muted tabular-nums">{rowsCell(step, plan)}</span>}
      {known && <span className="text-right font-mono text-label text-fg-muted tabular-nums">{value === undefined ? "" : timed ? `${num(value)} ms` : num(value)}</span>}
      {known && <span className={cx("text-right font-mono text-label tabular-nums", hot ? "font-semibold text-warn" : "text-fg-subtle")}>{share === null ? "" : `${Math.round(share * 100)}%`}</span>}
    </div>
  );
}
