"use client";

import { queryOptions, useQuery } from "@tanstack/react-query";
import { AlertTriangle, ChevronDown, Loader2, RefreshCw } from "lucide-react";
import Link from "next/link";
import { Fragment, type ReactNode } from "react";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import { useMounted } from "@/shared/hooks/use-mounted";
import { projectsQueryOptions } from "@/shared/hooks/use-projects";
import { cx } from "@/shared/lib/cx";
import { studioSession } from "@/shared/lib/session-storage";
import type { ColumnDiff, NamedDiff, Side, TableDiff } from "@/shared/types/compare";
import { PROVIDERS } from "@/shared/types/provider";
import { Button, buttonClass } from "@/shared/ui/button";
import { Segmented } from "@/shared/ui/segmented";
import { Select } from "@/shared/ui/select";
import { factParts, summary } from "../lib/compare";
import { MatchPanel } from "./match-panel";
import { Middle } from "./middle";

// Read once per choice: Compare again or a schema refresh reads it anew.
export const compareQueryOptions = (withId: string, schema: string | null) =>
  queryOptions({ queryKey: queryKeys.compare(withId, schema), queryFn: () => api.compare(withId, schema ?? undefined), staleTime: Infinity, retry: false });

interface CompareViewProps {
  /** The saved project to compare with; null until one is chosen. */
  withId: string | null;
  withSchema: string | null;
  onChange: (withId: string, schema: string | null) => void;
  /** Whether the SQL to match shows, rather than the differences. */
  sql: boolean;
  onSql: (sql: boolean) => void;
  /** After the SQL ran: the schema and row counts are read again. */
  onRan: () => void;
}

/** The open schema against another saved project's: what differs, and what is on one side only. */
export function CompareView({ withId, withSchema, onChange, sql, onSql, onRan }: CompareViewProps) {
  // sessionStorage is the browser's: read after hydration, so the first render is the server's.
  const mounted = useMounted();
  const here = (mounted && studioSession.projectName()) || "this project";
  const hereId = mounted ? studioSession.projectId() : null;
  const projects = useQuery(projectsQueryOptions).data?.projects;
  const others = (projects ?? []).filter((p) => p.id !== hereId);
  const there = others.find((p) => p.id === withId);
  const hereProvider = projects?.find((p) => p.id === hereId)?.provider;
  const cmp = useQuery({ ...compareQueryOptions(withId ?? "", withSchema), enabled: !!there });

  if (projects && others.length === 0) {
    return (
      <Middle title="Nothing to compare with">
        <p>Compare reads another saved project, such as staging or production, beside this one. Save one from Projects, then come back.</p>
        <Link href="/projects" className={cx(buttonClass(), "mt-4")}>
          Open Projects
        </Link>
      </Middle>
    );
  }

  const thereName = there?.name ?? "the other project";
  const result = cmp.data;
  const parts = result ? summary(result.diff, here, thereName) : [];
  return (
    <div className="h-full overflow-y-auto overscroll-contain px-6 py-5 max-sm:px-3.5">
      <div className="flex flex-wrap items-center gap-2 text-body text-fg-muted">
        <HereDot />
        <span translate="no" className="font-semibold text-fg">
          {here}
        </span>
        <span className="mx-1">compared with</span>
        <ThereDot />
        <Select
          aria-label="Project to compare with"
          placeholder="Choose a project"
          items={others.map((p) => ({ value: p.id, label: p.name, detail: PROVIDERS.find((x) => x.id === p.provider)?.label }))}
          value={withId ?? ""}
          onValueChange={(id) => onChange(id, null)}
          className="max-w-64"
        />
        {result && result.schemas.length > 1 && (
          <Select
            aria-label={`Schema in ${thereName}`}
            items={result.schemas.map((s) => ({ value: s.name, label: s.name }))}
            value={result.schema}
            onValueChange={(s) => onChange(result.there.id, s)}
            className="max-w-48"
          />
        )}
        {there && (
          <Button variant="ghost" size="sm" className="ml-auto" disabled={cmp.isFetching} onClick={() => cmp.refetch()}>
            <RefreshCw aria-hidden className={cx(cmp.isFetching && "motion-safe:animate-spin")} />
            Compare again
          </Button>
        )}
      </div>

      {!there && <p className="mt-6 max-w-xl text-body text-fg-muted">Pick a saved project to compare this schema with. NexusQL opens it only to read its schema, then closes it.</p>}
      {there && cmp.isPending && (
        <p role="status" className="mt-6 flex items-center gap-2 text-body text-fg-muted">
          <Loader2 aria-hidden className="size-4 motion-safe:animate-spin" />
          Reading {thereName}&apos;s schema…
        </p>
      )}
      {there && cmp.isError && (
        <div className="mt-6 max-w-2xl">
          <p role="alert" className="flex items-start gap-2 rounded-control bg-danger-tint px-3 py-2 text-label text-danger">
            <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
            Couldn&apos;t read {thereName}: {cmp.error instanceof Error ? cmp.error.message : String(cmp.error)}
          </p>
          <Button size="sm" className="mt-3" onClick={() => cmp.refetch()}>
            Try again
          </Button>
        </div>
      )}

      {result && parts.length === 0 && (
        <Middle title="Same schema" icon>
          <p>
            {here} and {thereName} have the same tables, columns, keys, views and enums. Column order, comments and the names of keys aren&apos;t compared.
          </p>
        </Middle>
      )}
      {result && parts.length > 0 && (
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
              { value: "sql", label: "SQL to match" },
            ]}
          />
          {sql ? (
            <MatchPanel
              key={`${result.there.id}:${result.schema}`}
              withId={result.there.id}
              schema={withSchema}
              here={here}
              there={thereName}
              kindsDiffer={hereProvider && hereProvider !== result.there.provider ? `${thereName} is a ${label(result.there.provider)} database and ${here} ${label(hereProvider)}.` : null}
              onRan={onRan}
            />
          ) : (
            <div className="mt-3">
              {result.diff.tables.map((t) => (
                <TableGroup key={t.name} table={t} here={here} there={thereName} />
              ))}
              <Named title="Views" items={result.diff.views} here={here} there={thereName} code />
              <Named title="Enums" items={result.diff.enums} here={here} there={thereName} />
            </div>
          )}
        </>
      )}
    </div>
  );
}

const label = (id: string) => PROVIDERS.find((x) => x.id === id)?.label ?? id;

const HereDot = () => <span aria-hidden className="inline-block size-2 shrink-0 rounded-full bg-accent" />;
const ThereDot = () => <span aria-hidden className="inline-block size-2 shrink-0 rounded-full border-2 border-fg-subtle" />;

const onlyIn = (side: Side, here: string, there: string) => (side === "here" ? `only in ${here}` : side === "there" ? `only in ${there}` : "differs");

function Badge({ side, here, there }: { side: Side; here: string; there: string }) {
  return (
    <span translate="no" className={cx("rounded-md border px-1.5 py-px text-caption font-medium", side === "here" ? "border-transparent bg-accent-tint text-accent" : "border-line text-fg-muted")}>
      {onlyIn(side, here, there)}
    </span>
  );
}

// label, here, there; on phones the two sides stack under the label
const ROW = "grid grid-cols-[minmax(0,10rem)_minmax(0,1fr)_minmax(0,1fr)] border-t border-line text-label max-sm:grid-cols-1";
const CELL = "min-w-0 px-3.5 py-1.75 [overflow-wrap:anywhere] max-sm:py-0.5";

function SidesHead({ label, here, there }: { label: string; here: string; there: string }) {
  return (
    <div className={cx(ROW, "bg-sunk font-medium text-fg-muted")}>
      <span className={cx(CELL, "max-sm:py-1.5")}>{label}</span>
      <span translate="no" className={cx(CELL, "flex items-center gap-1.5 max-sm:hidden")}>
        <HereDot /> {here}
      </span>
      <span translate="no" className={cx(CELL, "flex items-center gap-1.5 max-sm:hidden")}>
        <ThereDot /> {there}
      </span>
    </div>
  );
}

const Missing = ({ where }: { where: string }) => <span className="text-fg-subtle italic">{where}</span>;

function Value({ side, children, missing }: { side: "here" | "there"; children: ReactNode; missing: string }) {
  return (
    <span className={cx(CELL, "flex items-baseline gap-1.5 font-mono text-fg-muted max-sm:pb-1.5")}>
      <span className="sm:hidden">{side === "here" ? <HereDot /> : <ThereDot />}</span>
      <span className="min-w-0">{children ?? <Missing where={missing} />}</span>
    </span>
  );
}

function Facts({ col, side }: { col: ColumnDiff; side: "here" | "there" }) {
  const f = col[side];
  if (!f) return null;
  return factParts(f, col.differs).map((p, i) => (
    <Fragment key={p.text}>
      {i > 0 && " · "}
      {p.marked ? <Mark>{p.text}</Mark> : p.text}
    </Fragment>
  ));
}

const Mark = ({ children }: { children: ReactNode }) => <mark className="rounded-sm bg-warn-tint px-0.5 text-fg">{children}</mark>;

function TableGroup({ table, here, there }: { table: TableDiff; here: string; there: string }) {
  const columns = table.columns ?? [];
  const keys = table.keys ?? [];
  const what = [columns.length && `${columns.length} ${columns.length === 1 ? "column" : "columns"}`, keys.length && `${keys.length} ${keys.length === 1 ? "key" : "keys"}`].filter(Boolean).join(" · ");
  if (table.side !== "both") {
    return (
      <section aria-label={table.name} className="mb-3 flex items-center gap-2.5 rounded-panel border border-line bg-panel px-3.5 py-2.5">
        <h3 translate="no" className="font-mono text-body font-semibold">
          {table.name}
        </h3>
        <Badge side={table.side} here={here} there={there} />
      </section>
    );
  }
  return (
    <details open className="group mb-3 overflow-hidden rounded-panel border border-line bg-panel">
      <summary className="flex cursor-pointer list-none items-center gap-2.5 px-3.5 py-2.5 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent [&::-webkit-details-marker]:hidden">
        <h3 translate="no" className="font-mono text-body font-semibold">
          {table.name}
        </h3>
        <Badge side="both" here={here} there={there} />
        <span className="text-label text-fg-subtle">{what}</span>
        <ChevronDown aria-hidden className="ml-auto size-4 text-fg-subtle transition-transform duration-150 group-open:rotate-180" />
      </summary>
      <section aria-label={table.name}>
        {columns.length > 0 && <SidesHead label="Column" here={here} there={there} />}
        {columns.map((c) => (
          <div key={c.name} className={ROW}>
            <span translate="no" className={cx(CELL, "font-mono font-medium text-fg max-sm:pt-2")}>
              {c.name}
            </span>
            <Value side="here" missing="not here">
              {c.here && <Facts col={c} side="here" />}
            </Value>
            <Value side="there" missing="not there">
              {c.there && <Facts col={c} side="there" />}
            </Value>
          </div>
        ))}
        {keys.length > 0 && <SidesHead label="Key" here={here} there={there} />}
        {keys.map((k) => (
          <div key={`${k.kind}${k.here ?? ""}${k.there ?? ""}`} className={ROW}>
            <span className={cx(CELL, "text-fg max-sm:pt-2")}>{k.kind}</span>
            <Value side="here" missing="not here">
              {k.here && (k.side === "both" ? <Mark>{k.here}</Mark> : k.here)}
            </Value>
            <Value side="there" missing="not there">
              {k.there && (k.side === "both" ? <Mark>{k.there}</Mark> : k.there)}
            </Value>
          </div>
        ))}
      </section>
    </details>
  );
}

function Named({ title, items, here, there, code }: { title: string; items: NamedDiff[]; here: string; there: string; code?: boolean }) {
  if (items.length === 0) return null;
  return (
    <>
      <h2 className="mt-6 mb-2 flex items-baseline gap-2 text-body font-semibold">
        {title} <span className="text-label font-normal text-fg-subtle tabular-nums">{items.length}</span>
      </h2>
      {items.map((n) => (
        <section key={n.name} aria-label={n.name} className="mb-3 overflow-hidden rounded-panel border border-line bg-panel">
          <div className="flex items-center gap-2.5 px-3.5 py-2.5">
            <h3 translate="no" className="font-mono text-body font-semibold">
              {n.name}
            </h3>
            <Badge side={n.side} here={here} there={there} />
          </div>
          {n.side === "both" && (
            <div className="grid grid-cols-2 border-t border-line text-label max-sm:grid-cols-1">
              {(["here", "there"] as const).map((side) => (
                <div key={side} className="min-w-0 border-line px-3.5 py-2 not-last:border-r max-sm:not-last:border-r-0 max-sm:not-last:border-b">
                  <span translate="no" className="mb-1 flex items-center gap-1.5 font-medium text-fg-muted">
                    {side === "here" ? <HereDot /> : <ThereDot />} {side === "here" ? here : there}
                  </span>
                  {code ? (
                    <pre className="font-mono text-label whitespace-pre-wrap text-fg [overflow-wrap:anywhere]">{n[side]}</pre>
                  ) : (
                    <span className="font-mono">
                      <Mark>{n[side]}</Mark>
                    </span>
                  )}
                </div>
              ))}
            </div>
          )}
        </section>
      ))}
    </>
  );
}
