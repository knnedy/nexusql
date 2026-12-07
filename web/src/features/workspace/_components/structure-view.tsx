"use client";

import { useState, type ReactNode } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Check, ChevronDown, Copy, Eye, Pencil, Plus, Table2, WrapText } from "lucide-react";
import { FormatIcon } from "@/features/export";
import { tableKeys, type KeyEntry } from "@/features/canvas/lib/table-keys";
import { exportFormatsQueryOptions, exportQueryOptions, tableDdlQueryOptions } from "@/shared/hooks/use-export";
import { studioSession } from "@/shared/lib/session-storage";
import { Menu, MenuContent, MenuItem } from "@/shared/ui/menu";
import { useToast } from "@/shared/ui/toast";
import { cx } from "@/shared/lib/cx";
import { describeRows, formatRows } from "@/shared/lib/row-count";
import type { Trigger, Relation, RowCounts, Table, View } from "@/shared/types/schema";
import { viewReads } from "@/shared/lib/view-reads";
import { Button } from "@/shared/ui/button";
import { SqlCode } from "@/shared/ui/sql-code";
import { Tooltip } from "@/shared/ui/tooltip";
import { columnRules, deleteEffect, tableOverview, type Rule } from "../lib/structure";

interface StructureViewProps {
  table: string | null;
  tables: Table[];
  views?: View[];
  relations: Relation[];
  /** Keys into other schemas, listed with the table's own but not linked. */
  outside?: Relation[];
  counts?: RowCounts;
  onSelectTable: (table: string) => void;
  onOpenData: (table: string) => void;
  /** The address of a table's structure, so names open in a new tab too. */
  hrefFor: (table: string) => string;
  onNewTable?: () => void;
  onEditTable?: (table: string) => void;
  /** Why the schema can't be changed now (read-only); null when it can. */
  editLocked?: string | null;
  /** Back from one table or view to every table. */
  allHref?: string;
  onShowAll?: () => void;
}

/** A schema-changing button; while locked it stays visible but off, giving the reason on hover or press. */
function EditButton({ onClick, locked, children }: { onClick: () => void; locked?: string | null; children: ReactNode }) {
  const toast = useToast();
  if (!locked) {
    return (
      <Button size="sm" onClick={onClick}>
        {children}
      </Button>
    );
  }
  return (
    <Tooltip label={locked}>
      <Button size="sm" aria-disabled className="cursor-not-allowed opacity-50" onClick={() => toast({ title: locked })}>
        {children}
      </Button>
    </Tooltip>
  );
}

/** A link to a table that stays in the app on a plain click. */
function TableLink({ table, hrefFor, onSelectTable, className, children }: { table: string; hrefFor: (t: string) => string; onSelectTable: (t: string) => void; className?: string; children: ReactNode }) {
  return (
    <a
      href={hrefFor(table)}
      translate="no"
      className={className}
      onClick={(e) => {
        if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
        e.preventDefault();
        onSelectTable(table);
      }}>
      {children}
    </a>
  );
}

/** The chosen table's columns, keys and DDL; every table at a glance when none is chosen. */
export function StructureView({ table, tables, views = [], relations, outside = [], counts, onSelectTable, onOpenData, hrefFor, onNewTable, onEditTable, editLocked, allHref, onShowAll }: StructureViewProps) {
  const chosen = tables.find((t) => t.name === table);
  const chosenView = chosen ? undefined : views.find((v) => v.name === table);
  return (
    <div className="absolute inset-0 overflow-auto px-6 pt-5 pb-7">
      {(chosen || chosenView) && allHref && onShowAll && (
        <a
          href={allHref}
          className="-ml-1 mb-2 inline-flex h-6 items-center pointer-coarse:h-9 gap-1 rounded-control px-1 text-label text-fg-subtle hover:text-fg focus-visible:outline-2 focus-visible:outline-accent [&_svg]:size-3.5"
          onClick={(e) => {
            if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
            e.preventDefault();
            onShowAll();
          }}>
          <ArrowLeft aria-hidden />
          All tables
        </a>
      )}
      {chosen ? (
        <TableStructure key={chosen.name} table={chosen} relations={relations} outside={outside} onSelectTable={onSelectTable} onOpenData={onOpenData} hrefFor={hrefFor} onEditTable={onEditTable} editLocked={editLocked} />
      ) : chosenView ? (
        <ViewStructure key={chosenView.name} view={chosenView} tables={tables} views={views} onSelectTable={onSelectTable} onOpenData={onOpenData} hrefFor={hrefFor} />
      ) : (
        <Overview tables={tables} relations={relations} counts={counts} onSelectTable={onSelectTable} hrefFor={hrefFor} onNewTable={onNewTable} editLocked={editLocked} />
      )}
    </div>
  );
}

const TH = "bg-sunk px-3 py-2 text-left text-label font-medium whitespace-nowrap text-fg-subtle";
const TD = "border-t border-line px-3 py-2.5 align-top";

function Heading({ title, count, children }: { title: string; count?: number; children?: ReactNode }) {
  return (
    <h3 id={`structure-${title.toLowerCase().replace(/\W+/g, "-")}`} className="mb-2 flex items-baseline gap-2 text-body font-semibold text-fg">
      {title}
      {count !== undefined && <span className="text-label font-normal text-fg-subtle tabular-nums">{count}</span>}
      {children}
    </h3>
  );
}

/** A column's comment under its name: prose, so it wraps and may be translated. */
function Comment({ text }: { text?: string }) {
  if (!text) return null;
  return (
    <span translate="yes" className="mt-0.5 block max-w-72 font-sans text-label font-normal break-words whitespace-pre-line text-fg-subtle">
      {text}
    </span>
  );
}

/** A column's own collation, as its DDL writes it, under its type. */
function Collation({ name }: { name?: string }) {
  if (!name) return null;
  return <span className="block text-fg-subtle">COLLATE {name}</span>;
}

const Box = ({ className, ...rest }: React.ComponentProps<"div">) => (
  <div className={cx("overflow-hidden rounded-card border border-line-strong bg-panel", className)} {...rest} />
);

/** "1 table", "2 tables": English plurals for the overview's nouns, which all take an s. */
function counted(n: number, noun: string) {
  return `${n} ${noun}${n === 1 ? "" : "s"}`;
}

function Overview({ tables, relations, counts, onSelectTable, hrefFor, onNewTable, editLocked }: Pick<StructureViewProps, "tables" | "relations" | "counts" | "onSelectTable" | "hrefFor" | "onNewTable" | "editLocked">) {
  const rows = tableOverview(tables, relations);
  const columns = rows.reduce((n, r) => n + r.columns, 0);
  const keys = relations.filter((r) => r.sourceTable !== r.targetTable).length;
  return (
    <>
      <header className="flex flex-wrap items-end gap-2.5">
        <div className="mr-auto min-w-0">
          <h2 className="text-heading font-semibold tracking-tight text-fg">Structure</h2>
          <p className="mt-0.5 text-body text-fg-subtle tabular-nums">
            {counted(rows.length, "table")} · {counted(columns, "column")} · {counted(keys, "key")} between them
          </p>
        </div>
        {onNewTable && (
          <EditButton onClick={onNewTable} locked={editLocked}>
            <Plus aria-hidden />
            New table
          </EditButton>
        )}
      </header>
      <p className="mt-3 mb-4 text-body text-fg-subtle">Choose a table to see its columns, keys and indexes.</p>
      <Box>
        <table className="w-full border-collapse text-body">
          <caption className="sr-only">Every table</caption>
          <thead>
            <tr>
              <th scope="col" className={TH}>Table</th>
              <th scope="col" className={cx(TH, "text-right")}>Rows</th>
              <th scope="col" className={cx(TH, "text-right")}>Columns</th>
              <th scope="col" className={cx(TH, "text-right")}>Points to</th>
              <th scope="col" className={cx(TH, "text-right")}>Pointed to by</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.name} className="hover:bg-hover">
                <th scope="row" className="border-t border-line p-0 text-left font-normal">
                  <TableLink
                    table={r.name}
                    hrefFor={hrefFor}
                    onSelectTable={onSelectTable}
                    className="block w-full px-3 py-2.5 font-mono font-medium text-fg hover:text-accent focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent">
                    {r.name}
                  </TableLink>
                </th>
                <td title={counts?.[r.name] && describeRows(counts[r.name])} className="border-t border-line px-3 py-2.5 text-right align-middle text-label text-fg-muted tabular-nums">
                  {counts?.[r.name] ? formatRows(counts[r.name]) : "–"}
                </td>
                {[r.columns, r.pointsTo, r.pointedToBy].map((n, i) => (
                  <td key={i} className="border-t border-line px-3 py-2.5 text-right align-middle text-label text-fg-muted tabular-nums">
                    {n || "–"}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </Box>
    </>
  );
}

function CopyButton({ text, label, variant }: { text: string | undefined; label: string; variant?: "ghost" }) {
  const [copied, setCopied] = useState(false);
  return (
    <Button
      size="sm"
      variant={variant}
      disabled={!text}
      className={cx(copied && "text-relation hover:text-relation")}
      onClick={async () => {
        if (!text) return;
        await navigator.clipboard.writeText(text);
        setCopied(true);
        setTimeout(() => setCopied(false), 1500);
      }}>
      {copied ? <Check aria-hidden /> : <Copy aria-hidden />}
      {copied ? "Copied" : label}
      <span className="sr-only" aria-live="polite">
        {copied ? "Copied to the clipboard" : ""}
      </span>
    </Button>
  );
}

function RuleTag({ rule, onSelectTable, hrefFor }: { rule: Rule; onSelectTable: (t: string) => void; hrefFor: (t: string) => string }) {
  const tag = "inline-flex h-5.5 items-center gap-1.5 rounded-control border border-line-strong px-2 text-label whitespace-nowrap text-fg-muted";
  switch (rule.kind) {
    case "generated":
      return <span className={cx(tag, "border-dashed")}>generated by the database</span>;
    case "computed":
      return (
        <span className={cx(tag, "h-auto min-h-5.5 border-dashed py-0.5 whitespace-normal")}>
          computed as{" "}
          <code translate="no" className="font-mono break-words text-fg">
            {rule.expr}
          </code>
          {!rule.stored && " · virtual"}
        </span>
      );
    case "onUpdate":
      return (
        <span className={cx(tag, "h-auto min-h-5.5 border-dashed py-0.5 whitespace-normal")}>
          set to{" "}
          <code translate="no" className="font-mono break-words text-fg">
            {rule.expr}
          </code>{" "}
          on every update
        </span>
      );
    case "unique":
      return <span className={tag}>unique</span>;
    case "indexed":
      return <span className={tag}>indexed</span>;
    case "check":
      return (
        <span className={cx(tag, "h-auto min-h-5.5 py-0.5 whitespace-normal")}>
          check{" "}
          <code translate="no" className="font-mono break-words text-fg">
            {rule.expr}
          </code>
        </span>
      );
    case "oneOf":
      return (
        <span className="inline-flex flex-wrap items-center gap-1.5">
          <span className="text-label text-fg-subtle">one of</span>
          {rule.values.map((v) => (
            <span key={v} translate="no" className="inline-flex h-5 items-center rounded-sm bg-sunk px-1.5 font-mono text-label text-fg">
              {v}
            </span>
          ))}
        </span>
      );
    case "references": {
      const effect = deleteEffect(rule.onDelete, "out", rule.table);
      return (
        <span className="inline-flex flex-wrap items-center gap-1.5">
          <TableLink
            table={rule.table}
            hrefFor={hrefFor}
            onSelectTable={onSelectTable}
            className={cx(tag, "border-relation-faint bg-relation-tint font-mono text-relation hover:border-relation-line focus-visible:outline-2 focus-visible:outline-accent")}>
            <span aria-hidden>→</span>
            <span className="sr-only">references </span>
            {rule.table}.{rule.column}
          </TableLink>
          <span className={cx(tag, effect.warn && "border-warn/40 text-warn")}>{effect.text}</span>
        </span>
      );
    }
  }
}

function TableStructure({ table, relations, outside, onSelectTable, onOpenData, hrefFor, onEditTable, editLocked }: { table: Table; relations: Relation[]; outside: Relation[]; onSelectTable: (t: string) => void; onOpenData: (t: string) => void; hrefFor: (t: string) => string; onEditTable?: (t: string) => void; editLocked?: string | null }) {
  const rules = columnRules(table, relations);
  const keys = tableKeys(table, relations).filter((k) => k.kind !== "FOREIGN KEY");
  const out = [...relations, ...outside].filter((r) => r.sourceTable === table.name);
  const into = relations.filter((r) => r.targetTable === table.name && r.sourceTable !== table.name);

  return (
    <>
      <header className="mb-4 flex flex-wrap items-end gap-2.5">
        <div className="mr-auto min-w-0">
          <h2 translate="no" className="truncate text-heading font-semibold tracking-tight text-fg">
            {table.name}
          </h2>
          <p className="mt-0.5 text-body text-fg-subtle tabular-nums">
            {table.fields.length} {table.fields.length === 1 ? "column" : "columns"}
          </p>
        </div>
        {onEditTable && (
          <EditButton onClick={() => onEditTable(table.name)} locked={editLocked}>
            <Pencil aria-hidden />
            Edit table
          </EditButton>
        )}
        <CopyAs table={table.name} />
        <Button size="sm" onClick={() => onOpenData(table.name)}>
          <Table2 aria-hidden />
          Open data
        </Button>
      </header>

      <section aria-labelledby="structure-columns">
        <Heading title="Columns" count={table.fields.length} />
        <Box className="overflow-x-auto">
          <table className="w-full border-collapse text-body">
            <thead>
              <tr>
                <th scope="col" className={cx(TH, "w-9 pr-0")}>
                  <span className="sr-only">Key</span>
                </th>
                <th scope="col" className={TH}>Column</th>
                <th scope="col" className={TH}>Type</th>
                <th scope="col" className={TH}>Null</th>
                <th scope="col" className={TH}>Default</th>
                <th scope="col" className={TH}>Keys and rules</th>
              </tr>
            </thead>
            <tbody>
              {table.fields.map((f) => (
                <tr key={f.name} className="hover:bg-hover">
                  <td className={cx(TD, "pr-0 font-mono text-caption leading-5 font-semibold")}>
                    {f.isPrimaryKey ? (
                      <abbr title="primary key" className="text-accent no-underline">PK</abbr>
                    ) : f.isForeignKey ? (
                      <abbr title="foreign key" className="text-relation no-underline">FK</abbr>
                    ) : null}
                  </td>
                  <th scope="row" translate="no" className={cx(TD, "text-left font-mono leading-5 font-medium whitespace-nowrap text-fg")}>
                    {f.name}
                    <Comment text={f.comment} />
                  </th>
                  <td translate="no" className={cx(TD, "font-mono text-label leading-5 whitespace-nowrap text-fg-muted")}>
                    <span>{f.nativeType || f.type}</span>
                    <Collation name={f.collation} />
                  </td>
                  <td className={cx(TD, "text-label leading-5 whitespace-nowrap", f.nullable ? "text-fg-subtle" : "text-fg-muted")}>
                    {f.nullable ? "nullable" : "required"}
                  </td>
                  <td translate={f.defaultValue ? "no" : undefined} className={cx(TD, "text-label leading-5 whitespace-nowrap", f.defaultValue ? "font-mono text-fg-muted" : "text-fg-subtle")}>
                    {f.defaultValue ?? "none"}
                  </td>
                  <td className={TD}>
                    <div className="flex flex-wrap items-center gap-1.5">
                      {rules[f.name].map((r, i) => (
                        <RuleTag key={i} rule={r} onSelectTable={onSelectTable} hrefFor={hrefFor} />
                      ))}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </Box>
      </section>

      <section aria-labelledby="structure-relationships" className="mt-5">
        <Heading title="Relationships" count={out.length + into.length} />
        <Box>
          {out.length + into.length === 0 ? (
            <p className="px-3 py-2.5 text-label text-fg-subtle">No foreign keys either way.</p>
          ) : (
            <>
              <Links label="Points to" direction="out" relations={out} onSelectTable={onSelectTable} hrefFor={hrefFor} />
              <Links label="Pointed to by" direction="in" relations={into} onSelectTable={onSelectTable} hrefFor={hrefFor} />
            </>
          )}
        </Box>
      </section>

      <section aria-labelledby="structure-keys-indexes-and-checks" className="mt-5">
        <Heading title="Keys, indexes and checks" count={keys.length} />
        <KeyList keys={keys} empty="No keys, indexes or checks." />
      </section>

      <section aria-labelledby="structure-triggers" className="mt-5">
        <Heading title="Triggers" count={table.triggers?.length ?? 0} />
        <TriggerList triggers={table.triggers ?? []} />
      </section>

      <DdlBox table={table.name} title="CREATE statement" />
    </>
  );
}

/** Keys, indexes and checks, each with its kind, its SQL and its name. */
function KeyList({ keys, empty }: { keys: KeyEntry[]; empty: string }) {
  return (
    <Box>
      {keys.length === 0 ? (
        <p className="px-3 py-2.5 text-label text-fg-subtle">{empty}</p>
      ) : (
        <ul>
          {keys.map((k, i) => (
            <li key={i} className="grid grid-cols-[5.5rem_minmax(0,1fr)] items-baseline gap-2.5 border-t border-line px-3 py-2.5 first:border-t-0">
              <span className="font-mono text-caption font-semibold tracking-wide text-fg-subtle">{k.kind === "PRIMARY KEY" ? "PRIMARY" : k.kind}</span>
              <span translate="no" className="min-w-0 font-mono text-label break-words text-fg">
                {k.detail}
                {k.name && <span className="block font-sans text-fg-subtle">{k.name}</span>}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Box>
  );
}

/** The function a Postgres trigger runs, as its CREATE TRIGGER names it: log_it(), audit.note(). */
function functionName(sql: string): string {
  const m = /EXECUTE\s+(?:FUNCTION|PROCEDURE)\s+([^\s(]+)\s*\(/i.exec(sql);
  return m ? `${m[1]}()` : "a function";
}

/** Each trigger: its name, when it fires, its CREATE TRIGGER and, on Postgres, the function it runs. */
function TriggerList({ triggers }: { triggers: Trigger[] }) {
  return (
    <Box>
      {triggers.length === 0 ? (
        <p className="px-3 py-2.5 text-label text-fg-subtle">No triggers.</p>
      ) : (
        <ul>
          {triggers.map((t) => (
            <li key={t.name} className="border-t border-line px-3 py-2.5 first:border-t-0">
              <p className="flex flex-wrap items-baseline gap-x-2.5">
                <span translate="no" className="font-mono text-label font-medium text-fg">{t.name}</span>
                <span className="font-mono text-caption font-semibold tracking-wide text-fg-subtle">
                  {t.timing} {t.events.join(" OR ")}
                </span>
              </p>
              <div translate="no" className="mt-1.5">
                <SqlCode sql={t.sql} wrap className="rounded-control [&>pre]:px-3" />
              </div>
              {t.function && (
                <details className="mt-1.5 text-label text-fg-muted">
                  <summary className="cursor-pointer rounded-sm hover:text-fg focus-visible:outline-2 focus-visible:outline-accent">
                    Runs <span translate="no" className="font-mono">{functionName(t.sql)}</span>
                  </summary>
                  <div translate="no" className="mt-1.5">
                    <SqlCode sql={t.function} className="rounded-control [&>pre]:px-3" />
                  </div>
                </details>
              )}
            </li>
          ))}
        </ul>
      )}
    </Box>
  );
}

/** The table's or view's DDL, from the server, to read, wrap and copy. */
function DdlBox({ table, title }: { table: string; title: string }) {
  const ddl = useQuery(tableDdlQueryOptions(table, true));
  const [wrap, setWrap] = useState(false);
  return (
    <section aria-labelledby="structure-create-statement" className="mt-5">
      <Box>
        <div className="flex items-center gap-2 border-b border-line bg-sunk py-1.5 pr-2 pl-3">
          <h3 id="structure-create-statement" className="mr-auto text-label font-medium text-fg-subtle">{title}</h3>
          <Button size="sm" variant="ghost" aria-pressed={wrap} className="aria-pressed:bg-accent-tint aria-pressed:text-accent" onClick={() => setWrap((w) => !w)}>
            <WrapText aria-hidden />
            Wrap
          </Button>
          <CopyButton text={ddl.data} label="Copy" />
        </div>
        {ddl.data ? (
          <div translate="no">
            <SqlCode sql={ddl.data} wrap={wrap} className="[&>pre]:bg-panel! [&>pre]:px-3.5" />
          </div>
        ) : (
          <p className="px-3.5 py-3 font-mono text-label text-fg-subtle">{ddl.error ? ddl.error.message : "Loading…"}</p>
        )}
      </Box>
    </section>
  );
}

/** A view: its columns, what its query reads, and its CREATE VIEW; nothing to edit. */
function ViewStructure({ view, tables, views, onSelectTable, onOpenData, hrefFor }: { view: View; tables: Table[]; views: View[]; onSelectTable: (t: string) => void; onOpenData: (t: string) => void; hrefFor: (t: string) => string }) {
  const viewNames = new Set(views.map((v) => v.name));
  const reads = viewReads(view.name, view.definition, [...tables.map((t) => t.name), ...viewNames]);
  const n = view.fields.length;
  const kind = view.materialized ? "materialized view" : "view";
  const indexes = view.materialized ? tableKeys({ name: view.name, schema: view.schema, fields: view.fields, indexes: view.indexes }, []) : [];
  return (
    <>
      <header className="mb-4 flex flex-wrap items-end gap-2.5">
        <div className="mr-auto min-w-0">
          <h2 translate="no" className="flex min-w-0 items-center gap-2.5 text-heading font-semibold tracking-tight text-fg">
            <span className="truncate">{view.name}</span>
            <span translate="yes" className="inline-flex h-5.5 shrink-0 items-center rounded-control border border-dashed border-line-strong px-2 text-label font-normal tracking-normal text-fg-muted">
              {kind}
            </span>
          </h2>
          <p className="mt-0.5 text-body text-fg-subtle tabular-nums">
            {n} {n === 1 ? "column" : "columns"} ·{" "}
            {view.materialized ? "read-only: its rows are stored from the query below and change on REFRESH MATERIALIZED VIEW" : "read-only: its rows come from the query below"}
          </p>
        </div>
        <Button size="sm" onClick={() => onOpenData(view.name)}>
          <Table2 aria-hidden />
          Open data
        </Button>
      </header>

      <section aria-labelledby="structure-columns">
        <Heading title="Columns" count={n} />
        <Box className="overflow-x-auto">
          <table className="w-full border-collapse text-body">
            <caption className="sr-only">Columns of {view.name}</caption>
            <thead>
              <tr>
                <th scope="col" className={TH}>Column</th>
                <th scope="col" className={TH}>Type</th>
              </tr>
            </thead>
            <tbody>
              {view.fields.map((f) => (
                <tr key={f.name} className="hover:bg-hover">
                  <th scope="row" translate="no" className={cx(TD, "text-left font-mono leading-5 font-medium whitespace-nowrap text-fg")}>
                    {f.name}
                    <Comment text={f.comment} />
                  </th>
                  <td translate="no" className={cx(TD, "w-1/2 font-mono text-label leading-5 text-fg-muted")}>
                    <span>{f.nativeType || f.type}</span>
                    <Collation name={f.collation} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </Box>
      </section>

      <section aria-labelledby="structure-reads-from" className="mt-5">
        <Heading title="Reads from" count={reads.length} />
        <Box>
          {reads.length === 0 ? (
            <p className="px-3 py-2.5 text-body text-fg-subtle">Its query names no table or view of this schema.</p>
          ) : (
            reads.map((name) => (
              <div key={name} className="grid grid-cols-[1rem_minmax(0,1fr)] items-baseline gap-2 border-t border-line px-3 py-2.5 first:border-t-0">
                {viewNames.has(name) ? <Eye aria-hidden className="size-3.5 self-center text-relation" /> : <Table2 aria-hidden className="size-3.5 self-center text-relation" />}
                <span className="min-w-0">
                  <TableLink table={name} hrefFor={hrefFor} onSelectTable={onSelectTable} className="font-mono font-medium text-relation hover:underline focus-visible:outline-2 focus-visible:outline-accent">
                    {name}
                  </TableLink>
                  <span className="block text-label text-fg-subtle">{viewNames.has(name) ? "view" : "table"}</span>
                </span>
              </div>
            ))
          )}
        </Box>
      </section>

      {view.materialized && (
        <section aria-labelledby="structure-indexes" className="mt-5">
          <Heading title="Indexes" count={indexes.length} />
          <KeyList keys={indexes} empty="No indexes." />
        </section>
      )}

      {/* Most views take no triggers; the section shows only for those that do. */}
      {view.triggers && view.triggers.length > 0 && (
        <section aria-labelledby="structure-triggers" className="mt-5">
          <Heading title="Triggers" count={view.triggers.length} />
          <TriggerList triggers={view.triggers} />
        </section>
      )}

      <DdlBox table={view.name} title={`CREATE ${view.materialized ? "MATERIALIZED VIEW" : "VIEW"} statement`} />
    </>
  );
}

function Links({ label, direction, relations, onSelectTable, hrefFor }: { label: string; direction: "out" | "in"; relations: Relation[]; onSelectTable: (t: string) => void; hrefFor: (t: string) => string }) {
  if (relations.length === 0) return null;
  return (
    <div role="group" aria-label={label}>
      <p className="border-t border-line bg-sunk px-3 py-1.5 text-label font-medium text-fg-subtle first:border-t-0">{label}</p>
      {relations.map((r) => {
        const other = direction === "out" ? r.targetTable : r.sourceTable;
        const effect = deleteEffect(r.onDelete, direction, other);
        // In another schema: named with it, and not a link, since it is not in view.
        const away = direction === "out" && r.targetSchema;
        return (
          <div key={r.constraintName + direction} className="grid grid-cols-[1rem_minmax(0,1fr)_auto] items-baseline gap-2 border-t border-line px-3 py-2.5">
            <span aria-hidden className="font-mono text-label text-relation">{direction === "out" ? "→" : "←"}</span>
            <span className="min-w-0">
              {away ? (
                <span translate="no" title={`In schema ${r.targetSchema}; switch schema to open it`} className="font-mono font-medium text-fg-muted">
                  {r.targetSchema}.{other}
                </span>
              ) : (
                <TableLink
                  table={other}
                  hrefFor={hrefFor}
                  onSelectTable={onSelectTable}
                  className="font-mono font-medium text-relation hover:underline focus-visible:outline-2 focus-visible:outline-accent">
                  {other}
                </TableLink>
              )}
              <span translate="no" className="block truncate font-mono text-label text-fg-subtle">
                {r.sourceFields.join(", ")} → {r.targetFields.join(", ")}
              </span>
            </span>
            <span className={cx("text-label whitespace-nowrap", effect.warn ? "text-warn" : "text-fg-muted")}>{effect.text}</span>
          </div>
        );
      })}
    </div>
  );
}

/** One table as code in any export format, straight to the clipboard. */
function CopyAs({ table }: { table: string }) {
  const client = useQueryClient();
  const toast = useToast();
  const { data: formats = [] } = useQuery(exportFormatsQueryOptions());
  const provider = studioSession.provider() ?? "postgres";

  async function copy(id: string, label: string) {
    try {
      const { schema } = await client.fetchQuery(exportQueryOptions(id, true, [table]));
      await navigator.clipboard.writeText(schema);
      toast({ title: `Copied ${table} as ${label}`, tone: "success" });
    } catch (err) {
      toast({ title: `Could not copy ${table} as ${label}`, description: err instanceof Error ? err.message : undefined, tone: "danger" });
    }
  }

  return (
    <Menu.Root>
      <Menu.Trigger render={<Button size="sm" />} disabled={formats.length === 0}>
        <Copy aria-hidden />
        Copy as
        <ChevronDown aria-hidden />
      </Menu.Trigger>
      <MenuContent align="end" className="w-60">
        <p className="px-2 pt-1 pb-1.5 text-label text-fg-subtle">
          Copy <span translate="no">{table}</span> as
        </p>
        {formats.map((f) => (
          <MenuItem key={f.id} icon={<FormatIcon id={f.id} provider={provider} size={13} />} hint={f.filename.slice(f.filename.lastIndexOf("."))} onClick={() => void copy(f.id, f.label)}>
            {f.label}
          </MenuItem>
        ))}
      </MenuContent>
    </Menu.Root>
  );
}
