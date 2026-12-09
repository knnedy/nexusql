"use client";

import { queryOptions, useMutation, useQuery } from "@tanstack/react-query";
import { AlertTriangle, Info, Loader2, Plus, Trash2, X } from "lucide-react";
import { useRef, useState } from "react";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import { cx } from "@/shared/lib/cx";
import type { EditingInfo } from "@/shared/types/editing";
import { PROVIDERS, type DatabaseProvider } from "@/shared/types/provider";
import type { Relation, Table } from "@/shared/types/schema";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { useDdlPreview, useEditing } from "../hooks/use-editing";
import {
  addColumnNote, blankColumn, changeCount, changeSpec, dropNote, existingRows, indexRows, keyTargets, refusalNote, type ColumnDraft, type ExistingRow, type IndexDraft,
} from "../lib/columns";
import { COLUMN_ROW, NewColumnRow } from "./column-controls";
import { DropTableDialog } from "./drop-table-dialog";
import { EditableColumn, FactsColumn } from "./existing-column";
import { IndexList, renamed } from "./index-list";
import { SqlPreview } from "./new-table-dialog";

interface EditTableDialogProps {
  /** The table to change; null closes the dialog. */
  table: Table | null;
  tables: Table[];
  relations: Relation[];
  rows?: number;
  provider: DatabaseProvider | null;
  onClose: () => void;
  onApplied: (table: string, changes: number) => void;
  onDropped: (table: string) => void;
  onOpenTable: (table: string) => void;
}

const POPUP =
  "fixed top-1/2 left-1/2 z-50 grid max-h-[90vh] w-[min(62rem,calc(100vw-2rem))] -translate-x-1/2 -translate-y-1/2 grid-rows-[auto_minmax(0,1fr)_auto] overflow-hidden rounded-panel border border-line-strong bg-raised text-body text-fg shadow-float outline-none transition-[transform,opacity] duration-200 ease-out-strong data-ending-style:scale-97 data-ending-style:opacity-0 data-starting-style:scale-97 data-starting-style:opacity-0 max-sm:inset-2 max-sm:max-h-none max-sm:w-auto max-sm:translate-x-0 max-sm:translate-y-0";

export const tableEditingQueryOptions = (table: string) =>
  queryOptions({ queryKey: queryKeys.tableEditing(table), queryFn: () => api.tableEditing(table), staleTime: 0 });

/** Changes a table's columns and indexes in one run, shown as SQL first; deletes the table too. */
export function EditTableDialog(props: EditTableDialogProps) {
  const { table } = props;
  return (
    <Dialog.Root open={!!table} disablePointerDismissal onOpenChange={(o) => !o && props.onClose()}>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-50 bg-black/40 transition-opacity duration-200 ease-out-strong data-ending-style:opacity-0 data-starting-style:opacity-0" />
        <Dialog.Popup className={POPUP}>{table && <Form key={table.name} {...props} table={table} />}</Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

function Form({ table, tables, relations, rows = 0, provider, onClose, onApplied, onDropped, onOpenTable }: EditTableDialogProps & { table: Table }) {
  const info = useEditing();
  const editing = useQuery(tableEditingQueryOptions(table.name)).data;
  const [existing, setExisting] = useState<ExistingRow[]>(() => existingRows(table, relations));
  const [adds, setAdds] = useState<ColumnDraft[]>([]);
  const [indexes, setIndexes] = useState<IndexDraft[]>(() => indexRows(table));
  const [failure, setFailure] = useState<string | null>(null);
  const [dropOpen, setDropOpen] = useState(false);
  const list = useRef<HTMLDivElement>(null);
  const dialect = PROVIDERS.find((p) => p.id === provider)?.label;

  const spec = changeSpec(table.name, existing, adds, indexes);
  const count = changeCount(spec);
  const named = existing.every((r) => r.draft.trim()) && adds.every((a) => a.name.trim());
  const complete = named && indexes.every((i) => i.existing || (i.name.trim() && i.columns.length));
  const columns = [...existing.filter((r) => !r.deleted).map((r) => r.draft.trim()), ...adds.map((a) => a.name.trim())].filter(Boolean);
  const targets = keyTargets(tables);
  const preview = useDdlPreview(spec, (s) => api.alterTable(table.name, s, true), count > 0 && complete);
  const apply = useMutation({
    mutationFn: () => api.alterTable(table.name, spec),
    onSuccess: () => onApplied(table.name, count),
    onError: (e) => setFailure(e instanceof Error ? e.message : String(e)),
  });

  // a new index names columns as they will be: a rename carries into it, a delete leaves it
  const follow = (from: string, to: string | null) => {
    setIndexes((is) => is.map((i) => (i.existing || !i.columns.includes(from) ? i : renamed(table.name, i, { columns: to === null ? i.columns.filter((c) => c !== from) : i.columns.map((c) => (c === from ? to : c)) }))));
  };
  const setRow = (r: ExistingRow, next: Partial<ExistingRow>) => {
    setFailure(null);
    follow(r.draft.trim(), next.deleted ? null : (next.draft ?? r.draft).trim());
    setExisting((rs) => rs.map((x) => (x.name === r.name ? { ...x, ...next } : x)));
  };
  const setAdd = (a: ColumnDraft, next: ColumnDraft | null) => {
    setFailure(null);
    follow(a.name.trim(), next ? next.name.trim() : null);
    setAdds((as) => (next ? as.map((x) => (x.id === a.id ? next : x)) : as.filter((x) => x.id !== a.id)));
  };
  const setIndexList = (next: IndexDraft[]) => {
    setFailure(null);
    setIndexes(next);
  };
  const addColumn = () => {
    setAdds((as) => [...as, blankColumn()]);
    requestAnimationFrame(() => list.current?.querySelector<HTMLInputElement>("[data-row]:last-of-type input")?.focus());
  };

  return (
    <>
      <div className="flex items-start gap-3 border-b border-line px-5 py-3.5">
        <div className="min-w-0 flex-1">
          <Dialog.Title className="truncate text-subheading font-semibold">
            Edit <span translate="no">{table.name}</span>
          </Dialog.Title>
          <Dialog.Description className="mt-0.5 text-body text-fg-muted tabular-nums">
            {rows.toLocaleString()} {rows === 1 ? "row" : "rows"}
            {dialect && ` · ${dialect}`}
          </Dialog.Description>
        </div>
        <Dialog.Close aria-label="Close" className="-mr-1.5 grid size-7 cursor-pointer place-items-center rounded-control text-fg-subtle hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent">
          <X size={16} aria-hidden />
        </Dialog.Close>
      </div>

      <div className="min-h-0 overflow-y-auto overscroll-contain px-5 py-4">
        {info ? (
          <div ref={list} role="group" aria-label="Columns" className="rounded-panel border border-line">
            <div className={cx(COLUMN_ROW, "h-8 border-b border-line px-3 text-label font-medium text-fg-muted max-sm:hidden")} aria-hidden>
              <span>Column</span>
              <span>Type</span>
              <span>Null</span>
              <span>Default</span>
              <span>Key</span>
              <span />
            </div>
            {existing.map((r) => {
              const f = table.fields.find((x) => x.name === r.name);
              if (!f) return null;
              const fixed = !info.change.columns || f.isPrimaryKey || f.autoGenerated || !!f.generated;
              return fixed ? (
                <FactsColumn key={r.name} row={r} field={f} table={table} relations={relations} editing={editing} onChange={(next) => setRow(r, next)} />
              ) : (
                <EditableColumn key={r.name} row={r} field={f} info={info} targets={targets.filter((t) => !(t.table === table.name && t.column === r.name))} editing={editing} onChange={(next) => setRow(r, next)} />
              );
            })}
            {adds.map((a, i) => (
              <NewColumnRow
                key={a.id}
                col={a}
                label={`new column ${i + 1}`}
                info={info}
                targets={targets}
                onChange={(n) => setAdd(a, n)}
                onRemove={() => setAdd(a, null)}
                forExisting
                className="bg-relation-tint/40"
              />
            ))}
            <Button variant="ghost" size="sm" onClick={addColumn} className="m-1.5">
              <Plus aria-hidden />
              Add column
            </Button>
          </div>
        ) : (
          <p className="text-body text-fg-subtle">Loading the types this database has…</p>
        )}

        {info && <IndexList table={table.name} indexes={indexes} columns={columns} locked={editing?.lockedIndexes} ready={!!editing} onChange={setIndexList} />}

        <Notes info={info} existing={existing} adds={adds} drops={spec.drops} changing={spec.changes.length > 0} count={count} table={table.name} rows={rows} dialect={dialect} />
        <SqlPreview
          sql={preview.sql}
          dialect={dialect}
          waiting={count === 0 || !complete}
          problem={preview.problem}
          hint={count === 0 ? "Change a name, delete a column, or change or add a column or index to see the SQL." : named ? "Give each new index a name and a column to see the SQL." : "Name each column to see the SQL."}
        />
        {failure && (
          <p role="alert" className="mt-3 flex items-start gap-2 rounded-control bg-danger-tint px-3 py-2 text-label text-danger">
            <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
            {failure}
          </p>
        )}
      </div>

      <div className="flex flex-wrap items-center justify-end gap-2 border-t border-line px-5 py-3">
        <Button size="sm" variant="ghost" className="mr-auto text-danger! hover:bg-danger-tint!" onClick={() => setDropOpen(true)}>
          <Trash2 aria-hidden />
          Delete table…
        </Button>
        <Button size="sm" variant="ghost" onClick={onClose} className="max-sm:hidden">
          Cancel
        </Button>
        <Button size="sm" variant="primary" disabled={!preview.ready || apply.isPending} onClick={() => apply.mutate()}>
          {apply.isPending && <Loader2 aria-hidden className="motion-safe:animate-spin" />}
          {apply.isPending ? "Applying…" : count > 0 ? `Apply ${count} ${count === 1 ? "change" : "changes"}` : "Apply"}
        </Button>
      </div>

      <DropTableDialog
        open={dropOpen}
        table={table.name}
        rows={rows}
        pointedToBy={editing?.pointedToBy}
        dialect={dialect}
        onClose={() => setDropOpen(false)}
        onDropped={() => onDropped(table.name)}
        onOpenTable={onOpenTable}
      />
    </>
  );
}

/** What the run will cost or can't do, said before Apply. */
function Notes({ info, existing, adds, drops, changing, count, table, rows, dialect }: { info?: EditingInfo; existing: ExistingRow[]; adds: ColumnDraft[]; drops: string[]; changing: boolean; count: number; table: string; rows: number; dialect?: string }) {
  if (!info) return null;
  const notes: { text: string; tone: "warn" | "info" | "about" }[] = [];
  if (info.rebuild && changing) {
    notes.push({ text: `${dialect ?? "This database"} changes a column by copying ${table} into its new shape. Its rows, indexes, triggers and the views over it come along, and the copy checks every reference before it commits.`, tone: "about" });
  }
  if (!info.change.columns) {
    notes.push({
      text: `${dialect ?? "This database"} can't change a column's type, Required, default or reference in place; that needs the table rebuilt, which NexusQL doesn't do yet. Renaming, adding and deleting columns and indexes work.`,
      tone: "about",
    });
  }
  const refusal = refusalNote(existing, rows, info.atomic, dialect);
  if (refusal) notes.push({ text: refusal, tone: "warn" });
  if (drops.length && rows > 0) {
    const names = drops.length > 1 ? `${drops.slice(0, -1).join(", ")} and ${drops.at(-1)}` : drops[0];
    notes.push({ text: `The values of ${names} in ${rows === 1 ? "its one row" : `all ${rows.toLocaleString()} rows`} are deleted with ${drops.length > 1 ? "them" : "it"}. This can't be undone.`, tone: "warn" });
  }
  const limits = dropNote(info.drop, dialect);
  if (limits) notes.push({ text: `${limits} Those columns have the delete button off.`, tone: "info" });
  for (const a of adds) {
    const n = addColumnNote(a, info.add, table, rows, dialect);
    if (n && !notes.some((x) => x.text === n)) notes.push({ text: n, tone: "info" });
  }
  if (!info.atomic && count > 1) notes.push({ text: `${dialect ?? "This database"} commits each schema change on its own: these run in order and stop at the first refusal.`, tone: "info" });
  return (
    <>
      {notes.map((n) => (
        <p key={n.text} className={cx("mt-3 flex items-start gap-2 rounded-control px-3 py-2 text-label", n.tone === "warn" ? "bg-warn-tint text-fg" : "bg-sunk text-fg-muted")}>
          {n.tone === "about" ? <Info aria-hidden className="mt-0.5 size-3.5 shrink-0 text-fg-subtle" /> : <AlertTriangle aria-hidden className={cx("mt-0.5 size-3.5 shrink-0", n.tone === "warn" ? "text-warn" : "text-fg-subtle")} />}
          {n.text}
        </p>
      ))}
    </>
  );
}
