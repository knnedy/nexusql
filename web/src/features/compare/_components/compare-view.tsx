"use client";

import { queryOptions, useQuery } from "@tanstack/react-query";
import { AlertTriangle, Camera, ChevronDown, Database, Loader2, RefreshCw } from "lucide-react";
import Link from "next/link";
import { Fragment, useRef, useState, type ReactNode } from "react";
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
import { compareTarget, factParts, summary, takenAt, targetKey, words, type Target, type Words } from "../lib/compare";
import { HereDot, Mark, ThereDot } from "./marks";
import { MatchPanel } from "./match-panel";
import { compareRowsQueryOptions, RowsView } from "./rows-view";
import { Middle } from "./middle";
import { ConfirmDelete, refocus, SnapshotIcon, SnapshotList, snapshotsQueryOptions, TakeSnapshot, TakeSnapshotButton, useDeleteSnapshot } from "./snapshots";

// Read once per choice: Compare again or a schema refresh reads it anew.
export const compareQueryOptions = (target: Target) =>
  queryOptions({ queryKey: queryKeys.compare(targetKey(target), target.kind === "project" ? target.schema : null), queryFn: () => compareTarget(target), staleTime: Infinity, retry: false });

/** What Compare shows, as the address keeps it; all null until something is chosen. */
export interface CompareChoice {
  with: string | null;
  withSchema: string | null;
  snapshot: string | null;
}

interface CompareViewProps extends CompareChoice {
  onChange: (choice: CompareChoice) => void;
  /** Whether the rows are compared rather than the schema; only with another project. */
  rows: boolean;
  onRows: (rows: boolean) => void;
  /** Whether the SQL to match shows, rather than the differences. */
  sql: boolean;
  onSql: (sql: boolean) => void;
  /** After the SQL ran: the schema and row counts are read again. */
  onRan: () => void;
  /** Where Take snapshot opens: its header button, the button pressed; null when closed. */
  taking: TakeAnchor | null;
  onTaking: (at: TakeAnchor | null) => void;
}

export type TakeAnchor = "header" | HTMLElement;

const NONE: CompareChoice = { with: null, withSchema: null, snapshot: null };

/** The open schema against another saved project's or a snapshot of it: what differs, and the SQL. */
export function CompareView({ with: withId, withSchema, snapshot: snapshotId, onChange, rows, onRows, sql, onSql, onRan, taking, onTaking }: CompareViewProps) {
  // sessionStorage is the browser's: read after hydration, so the first render is the server's.
  const mounted = useMounted();
  const here = (mounted && studioSession.projectName()) || "this project";
  const hereId = mounted ? studioSession.projectId() : null;
  const projects = useQuery(projectsQueryOptions).data?.projects;
  const snapshots = useQuery(snapshotsQueryOptions(hereId)).data?.snapshots;
  const others = (projects ?? []).filter((p) => p.id !== hereId);
  const project = withId ? others.find((p) => p.id === withId) : undefined;
  const snap = snapshotId ? snapshots?.find((s) => s.id === snapshotId) : undefined;
  const hereProvider = projects?.find((p) => p.id === hereId)?.provider;
  const target: Target | null = snap && hereId ? { kind: "snapshot", project: hereId, id: snap.id } : project ? { kind: "project", id: project.id, schema: withSchema } : null;
  const cmp = useQuery({ ...compareQueryOptions(target ?? { kind: "project", id: "", schema: null }), enabled: !!target });
  // A snapshot holds no rows, so only another project compares by them.
  const byRows = rows && target?.kind === "project";
  const rowsCmp = useQuery({ ...compareRowsQueryOptions(project?.id ?? "", withSchema), enabled: byRows });
  const shown = byRows ? rowsCmp : cmp;

  const takeRef = useRef<HTMLSpanElement>(null);
  const [askingDelete, setAskingDelete] = useState(false);
  const del = useDeleteSnapshot(hereId ?? "", (id) => {
    setAskingDelete(false);
    if (id === snapshotId) onChange(NONE);
  });

  const thereName = snap?.name ?? project?.name ?? "the other project";
  const w = words(here, thereName, !!snap);
  const result = cmp.data;
  const parts = result ? summary(result.diff, w) : [];
  const loaded = !!projects && !!snapshots;
  const nothing = loaded && others.length === 0 && snapshots.length === 0;
  const items = [
    ...(snapshots ?? []).map((s) => ({ value: `s:${s.id}`, label: s.name, note: takenAt(s.takenAt), icon: <SnapshotIcon />, group: `Snapshots of ${here}` })),
    ...others.map((p) => ({ value: `p:${p.id}`, label: p.name, note: label(p.provider), icon: <Database aria-hidden />, group: "Other projects" })),
  ];
  const pick = (v: string) => (v.startsWith("s:") ? onChange({ ...NONE, snapshot: v.slice(2) }) : onChange({ ...NONE, with: v.slice(2) }));
  const take = <TakeSnapshotButton onOpen={onTaking} />;

  return (
    <div className="h-full overflow-y-auto overscroll-contain px-6 py-5 max-sm:px-3.5">
      <div className="flex flex-wrap items-center gap-2 text-body text-fg-muted">
        <HereDot />
        <span translate="no" className="font-semibold text-fg">
          {here}
        </span>
        <span className="mx-1">compared with</span>
        <Select
          aria-label="Snapshot or project to compare with"
          placeholder={snapshots?.length ? "Choose a snapshot or project" : "Choose a project"}
          items={items}
          value={snap ? `s:${snap.id}` : project ? `p:${project.id}` : ""}
          onValueChange={pick}
          disabled={items.length === 0}
          className="max-w-72"
        />
        {result && result.schemas.length > 1 && (
          <Select
            aria-label={`Schema in ${thereName}`}
            items={result.schemas.map((s) => ({ value: s.name, label: s.name }))}
            value={result.schema}
            onValueChange={(s) => onChange({ ...NONE, with: result.there.id, withSchema: s })}
            className="max-w-48"
          />
        )}
        {target?.kind === "project" && (
          <Segmented
            label="Compare by"
            className="ml-1"
            value={byRows ? "rows" : "schema"}
            onChange={(v) => onRows(v === "rows")}
            segments={[
              { value: "schema", label: "Schema" },
              { value: "rows", label: "Rows" },
            ]}
          />
        )}
        <span className="ml-auto flex flex-wrap items-center gap-1">
          {askingDelete && snap ? (
            <ConfirmDelete
              busy={del.isPending}
              onKeep={() => {
                setAskingDelete(false);
                refocus("delete-snapshot");
              }}
              onDelete={() => del.mutate(snap.id)}
            />
          ) : (
            <>
              {target && (
                <Button variant="ghost" size="sm" disabled={shown.isFetching} onClick={() => shown.refetch()}>
                  <RefreshCw aria-hidden className={cx(shown.isFetching && "motion-safe:animate-spin")} />
                  Compare again
                </Button>
              )}
              {snap && (
                <Button id="delete-snapshot" variant="ghost-danger" size="sm" onClick={() => setAskingDelete(true)}>
                  Delete snapshot
                </Button>
              )}
            </>
          )}
          <span ref={takeRef} className={cx((!hereId || (askingDelete && snap)) && "hidden")}>
            {take}
          </span>
        </span>
      </div>
      {taking && hereId && <TakeSnapshot anchor={taking === "header" ? takeRef : taking} projectId={hereId} here={here} onClose={() => onTaking(null)} />}

      {nothing && (
        <Middle title="Nothing to compare with yet">
          <p>Take a snapshot of {here} now, then change the schema and compare with it. Or save another project, such as staging, from Projects.</p>
          <p className="mt-4 flex flex-wrap justify-center gap-2">
            <Button variant="primary" onClick={(e) => onTaking(e.currentTarget)}>
              <Camera aria-hidden />
              Take snapshot
            </Button>
            <Link href="/projects" className={buttonClass()}>
              Open Projects
            </Link>
          </p>
        </Middle>
      )}
      {loaded && !nothing && !target && (
        <>
          <p className="mt-6 max-w-xl text-body text-pretty text-fg-muted">
            {snapshots.length === 0
              ? `Pick a saved project to compare this schema with, or take a snapshot of ${here} to compare with after changing it. NexusQL opens the other project only to read its schema, then closes it.`
              : others.length === 0
                ? `Pick a snapshot of ${here} to see what changed since. To compare with another database, such as staging, save it from Projects.`
                : `Pick a snapshot of ${here} to see what changed since, or another saved project such as staging. NexusQL only reads the other side.`}
          </p>
          {hereId && snapshots.length > 0 && <SnapshotList projectId={hereId} here={here} snapshots={snapshots} onCompare={(id) => onChange({ ...NONE, snapshot: id })} />}
        </>
      )}
      {byRows && project && (
        <RowsView
          query={rowsCmp}
          id={project.id}
          schema={withSchema}
          here={here}
          there={thereName}
          sql={sql}
          onSql={onSql}
          kindsDiffer={hereProvider && hereProvider !== project.provider ? `${thereName} is a ${label(project.provider)} database and ${here} ${label(hereProvider)}.` : null}
        />
      )}
      {!byRows && target && cmp.isPending && (
        <p role="status" className="mt-6 flex items-center gap-2 text-body text-fg-muted">
          <Loader2 aria-hidden className="size-4 motion-safe:animate-spin" />
          Reading {thereName}&apos;s schema…
        </p>
      )}
      {!byRows && target && cmp.isError && (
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

      {!byRows && target && result && parts.length === 0 && (
        <Middle title={snap ? `No changes since ${thereName}` : "Same schema"} icon>
          <p>
            {snap ? `${here} has the tables, columns, keys, views and enums it had then.` : `${here} and ${thereName} have the same tables, columns, keys, views and enums.`} Column order, comments and the names of keys aren&apos;t compared.
          </p>
        </Middle>
      )}
      {!byRows && target && result && parts.length > 0 && (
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
              { value: "sql", label: w.sqlTab },
            ]}
          />
          {sql ? (
            <MatchPanel
              key={`${targetKey(target)}:${result.schema}`}
              target={target}
              here={here}
              there={thereName}
              takenAt={snap && takenAt(snap.takenAt)}
              provider={label(result.there.provider)}
              kindsDiffer={hereProvider && hereProvider !== result.there.provider ? `${thereName} is a ${label(result.there.provider)} database and ${here} ${label(hereProvider)}.` : null}
              onRan={onRan}
            />
          ) : (
            <div className="mt-3">
              {result.diff.tables.map((t) => (
                <TableGroup key={t.name} table={t} w={w} snapshot={!!snap} />
              ))}
              <Named title="Views" items={result.diff.views} w={w} snapshot={!!snap} code />
              <Named title="Enums" items={result.diff.enums} w={w} snapshot={!!snap} />
            </div>
          )}
        </>
      )}
    </div>
  );
}

const label = (id: string) => PROVIDERS.find((x) => x.id === id)?.label ?? id;

const ThereMark = ({ snapshot }: { snapshot: boolean }) => (snapshot ? <SnapshotIcon /> : <ThereDot />);

const onlyIn = (side: Side, w: Words) => (side === "here" ? w.onlyHere : side === "there" ? w.onlyThere : "differs");

function Badge({ side, w }: { side: Side; w: Words }) {
  return (
    <span translate="no" className={cx("rounded-md border px-1.5 py-px text-caption font-medium", side === "here" ? "border-transparent bg-accent-tint text-accent" : "border-line text-fg-muted")}>
      {onlyIn(side, w)}
    </span>
  );
}

// label, here, there; on phones the two sides stack under the label
const ROW = "grid grid-cols-[minmax(0,10rem)_minmax(0,1fr)_minmax(0,1fr)] border-t border-line text-label max-sm:grid-cols-1";
const CELL = "min-w-0 px-3.5 py-1.75 [overflow-wrap:anywhere] max-sm:py-0.5";

function SidesHead({ label, w, snapshot }: { label: string; w: Words; snapshot: boolean }) {
  return (
    <div className={cx(ROW, "bg-sunk font-medium text-fg-muted")}>
      <span className={cx(CELL, "max-sm:py-1.5")}>{label}</span>
      <span translate="no" className={cx(CELL, "flex items-center gap-1.5 max-sm:hidden")}>
        <HereDot /> {w.here}
      </span>
      <span translate="no" className={cx(CELL, "flex items-center gap-1.5 max-sm:hidden")}>
        <ThereMark snapshot={snapshot} /> {w.there}
      </span>
    </div>
  );
}

const Missing = ({ where }: { where: string }) => <span className="font-sans text-fg-subtle italic">{where}</span>;

function Value({ side, children, missing, snapshot }: { side: "here" | "there"; children: ReactNode; missing: string; snapshot: boolean }) {
  return (
    <span className={cx(CELL, "flex items-baseline gap-1.5 font-mono text-fg-muted max-sm:pb-1.5")}>
      <span className="sm:hidden">{side === "here" ? <HereDot /> : <ThereMark snapshot={snapshot} />}</span>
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


function TableGroup({ table, w, snapshot }: { table: TableDiff; w: Words; snapshot: boolean }) {
  const columns = table.columns ?? [];
  const keys = table.keys ?? [];
  const what = [columns.length && `${columns.length} ${columns.length === 1 ? "column" : "columns"}`, keys.length && `${keys.length} ${keys.length === 1 ? "key" : "keys"}`].filter(Boolean).join(" · ");
  if (table.side !== "both") {
    return (
      <section aria-label={table.name} className="mb-3 flex items-center gap-2.5 rounded-panel border border-line bg-panel px-3.5 py-2.5">
        <h3 translate="no" className="font-mono text-body font-semibold">
          {table.name}
        </h3>
        <Badge side={table.side} w={w} />
      </section>
    );
  }
  return (
    <details open className="group mb-3 overflow-hidden rounded-panel border border-line bg-panel">
      <summary className="flex cursor-pointer list-none items-center gap-2.5 px-3.5 py-2.5 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent [&::-webkit-details-marker]:hidden">
        <h3 translate="no" className="font-mono text-body font-semibold">
          {table.name}
        </h3>
        <Badge side="both" w={w} />
        <span className="text-label text-fg-subtle">{what}</span>
        <ChevronDown aria-hidden className="ml-auto size-4 text-fg-subtle transition-transform duration-150 group-open:rotate-180" />
      </summary>
      <section aria-label={table.name}>
        {columns.length > 0 && <SidesHead label="Column" w={w} snapshot={snapshot} />}
        {columns.map((c) => (
          <div key={c.name} className={ROW}>
            <span translate="no" className={cx(CELL, "font-mono font-medium text-fg max-sm:pt-2")}>
              {c.name}
            </span>
            <Value side="here" missing={w.missingHere} snapshot={snapshot}>
              {c.here && <Facts col={c} side="here" />}
            </Value>
            <Value side="there" missing={w.missingThere} snapshot={snapshot}>
              {c.there && <Facts col={c} side="there" />}
            </Value>
          </div>
        ))}
        {keys.length > 0 && <SidesHead label="Key" w={w} snapshot={snapshot} />}
        {keys.map((k) => (
          <div key={`${k.kind}${k.here ?? ""}${k.there ?? ""}`} className={ROW}>
            <span className={cx(CELL, "text-fg max-sm:pt-2")}>{k.kind}</span>
            <Value side="here" missing={w.missingHere} snapshot={snapshot}>
              {k.here && (k.side === "both" ? <Mark>{k.here}</Mark> : k.here)}
            </Value>
            <Value side="there" missing={w.missingThere} snapshot={snapshot}>
              {k.there && (k.side === "both" ? <Mark>{k.there}</Mark> : k.there)}
            </Value>
          </div>
        ))}
      </section>
    </details>
  );
}

function Named({ title, items, w, snapshot, code }: { title: string; items: NamedDiff[]; w: Words; snapshot: boolean; code?: boolean }) {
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
            <Badge side={n.side} w={w} />
          </div>
          {n.side === "both" && (
            <div className="grid grid-cols-2 border-t border-line text-label max-sm:grid-cols-1">
              {(["here", "there"] as const).map((side) => (
                <div key={side} className="min-w-0 border-line px-3.5 py-2 not-last:border-r max-sm:not-last:border-r-0 max-sm:not-last:border-b">
                  <span translate="no" className="mb-1 flex items-center gap-1.5 font-medium text-fg-muted">
                    {side === "here" ? <HereDot /> : <ThereMark snapshot={snapshot} />} {side === "here" ? w.here : w.there}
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
