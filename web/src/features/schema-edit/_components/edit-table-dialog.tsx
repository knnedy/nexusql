"use client";

import { queryOptions, useMutation, useQuery } from "@tanstack/react-query";
import { AlertTriangle, Loader2, Plus, Trash2, Undo2, X } from "lucide-react";
import { useRef, useState } from "react";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import { cx } from "@/shared/lib/cx";
import type { EditingInfo, TableEditing } from "@/shared/types/editing";
import { PROVIDERS, type DatabaseProvider } from "@/shared/types/provider";
import type { Field, Relation, Table } from "@/shared/types/schema";
import { Button, IconButton } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Input } from "@/shared/ui/input";
import { useDdlPreview, useEditing } from "../hooks/use-editing";
import { addColumnNote, blankColumn, changeCount, changeSpec, dropNote, existingRows, keyTargets, type ColumnDraft, type ExistingRow } from "../lib/columns";
import { COLUMN_ROW, NewColumnRow, ROW_BOX } from "./column-controls";
import { DropTableDialog } from "./drop-table-dialog";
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

/** Renames, deletes and adds columns of a table in one run, shown as SQL first; deletes the table too. */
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
  const [existing, setExisting] = useState<ExistingRow[]>(() => existingRows(table));
  const [adds, setAdds] = useState<ColumnDraft[]>([]);
  const [failure, setFailure] = useState<string | null>(null);
  const [dropOpen, setDropOpen] = useState(false);
  const list = useRef<HTMLDivElement>(null);
  const dialect = PROVIDERS.find((p) => p.id === provider)?.label;

  const spec = changeSpec(existing, adds);
  const count = changeCount(spec);
  const complete = existing.every((r) => r.draft.trim()) && adds.every((a) => a.name.trim());
  const preview = useDdlPreview(spec, (s) => api.alterTable(table.name, s, true), count > 0 && complete);
  const apply = useMutation({
    mutationFn: () => api.alterTable(table.name, spec),
    onSuccess: () => onApplied(table.name, count),
    onError: (e) => setFailure(e instanceof Error ? e.message : String(e)),
  });

  const setRow = (name: string, next: Partial<ExistingRow>) => {
    setFailure(null);
    setExisting((rs) => rs.map((r) => (r.name === name ? { ...r, ...next } : r)));
  };
  const setAdd = (id: number, next: ColumnDraft | null) => {
    setFailure(null);
    setAdds((as) => (next ? as.map((a) => (a.id === id ? next : a)) : as.filter((a) => a.id !== id)));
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
              return f ? <ExistingColumn key={r.name} row={r} field={f} table={table} relations={relations} editing={editing} onChange={(next) => setRow(r.name, next)} /> : null;
            })}
            {adds.map((a, i) => (
              <NewColumnRow
                key={a.id}
                col={a}
                label={`new column ${i + 1}`}
                info={info}
                targets={keyTargets(tables)}
                onChange={(n) => setAdd(a.id, n)}
                onRemove={() => setAdd(a.id, null)}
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

        <Notes info={info} adds={adds} drops={spec.drops} count={count} table={table.name} rows={rows} dialect={dialect} />
        <SqlPreview sql={preview.sql} dialect={dialect} waiting={count === 0 || !complete} problem={preview.problem} hint={count === 0 ? "Change a name, delete a column or add one to see the SQL." : "Name each column to see the SQL."} />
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

/** An existing column: a name to change, its facts as text, and delete or keep. */
function ExistingColumn({ row, field, table, relations, editing, onChange }: { row: ExistingRow; field: Field; table: Table; relations: Relation[]; editing?: TableEditing; onChange: (next: Partial<ExistingRow>) => void }) {
  const [why, setWhy] = useState(false);
  const locked = editing?.locked[row.name];
  const renamed = row.draft.trim() !== row.name;
  const ref = relations.find((r) => r.sourceTable === table.name && r.sourceFields.length === 1 && r.sourceField === field.name);
  const key = field.isPrimaryKey ? "primary key" : ref ? `→ ${ref.targetTable}.${ref.targetField}` : table.unique?.some((u) => u.length === 1 && u[0] === field.name) ? "unique" : "";
  const facts = [field.nativeType, field.nullable ? "nullable" : "required", field.defaultValue ?? "none"];
  const dim = row.deleted ? "opacity-45" : "";

  return (
    <div data-row className={cx(COLUMN_ROW, ROW_BOX)}>
      <div className="flex min-w-0 items-center gap-1.5">
        <Input
          aria-label={`Name of ${row.name}`}
          autoComplete="off"
          spellCheck={false}
          value={row.draft}
          disabled={row.deleted}
          onChange={(e) => onChange({ draft: e.target.value })}
          className={cx("font-mono", row.deleted && "line-through")}
          wrapperClassName={cx("w-full", renamed && "border-accent", dim)}
        />
      </div>
      <span translate="no" className={cx("truncate font-mono text-label text-fg-muted max-sm:hidden", dim)}>
        {field.nativeType}
      </span>
      <span className={cx("text-label text-fg-muted max-sm:hidden", dim)}>{facts[1]}</span>
      <span translate="no" className={cx("truncate font-mono text-label text-fg-muted max-sm:hidden", dim)}>
        {facts[2]}
      </span>
      <span className="flex min-w-0 items-center gap-1.5 max-sm:hidden">
        {key && (
          <span translate="no" className={cx("truncate rounded-control px-1.5 py-0.5 font-mono text-label", dim, key === "primary key" ? "bg-accent-tint text-accent" : key.startsWith("→") ? "bg-relation-tint text-relation" : "border border-line text-fg-muted")}>
            {key}
          </span>
        )}
        {renamed && <Was name={row.name} className="min-w-0" />}
        {row.deleted && <Deleted />}
      </span>
      {row.deleted ? (
        <IconButton label={`Keep ${row.name}`} size="sm" onClick={() => onChange({ deleted: false })} className="max-sm:col-start-2 max-sm:row-start-1">
          <Undo2 aria-hidden />
        </IconButton>
      ) : locked ? (
        <IconButton label={`Can't delete ${row.name}: ${locked}`} size="sm" aria-disabled onClick={() => setWhy(true)} className="cursor-not-allowed opacity-40 max-sm:col-start-2 max-sm:row-start-1">
          <Trash2 aria-hidden />
        </IconButton>
      ) : (
        <IconButton label={`Delete ${row.name}`} size="sm" disabled={!editing} onClick={() => onChange({ deleted: true, draft: row.name })} className="max-sm:col-start-2 max-sm:row-start-1">
          <Trash2 aria-hidden />
        </IconButton>
      )}
      <p className="col-span-full flex min-w-0 items-center gap-1.5 text-label text-fg-subtle sm:hidden">
        <span translate="no" className={cx("truncate font-mono", dim)}>
          {[...facts, key].filter(Boolean).join(" · ")}
        </span>
        {renamed && <Was name={row.name} className="shrink-0" />}
        {row.deleted && <Deleted />}
      </p>
      <div aria-live="polite" className="col-span-full empty:hidden">
        {why && locked && <p className="text-label text-fg-muted">{locked}</p>}
      </div>
    </div>
  );
}

function Was({ name, className }: { name: string; className?: string }) {
  return (
    <span translate="no" className={cx("truncate rounded-sm bg-accent-tint px-1.5 font-sans text-label whitespace-nowrap text-accent", className)}>
      was {name}
    </span>
  );
}

function Deleted() {
  return <span className="shrink-0 rounded-sm bg-danger-tint px-1.5 text-label text-danger">deleted</span>;
}

/** What the run will cost or can't do, said before Apply. */
function Notes({ info, adds, drops, count, table, rows, dialect }: { info?: EditingInfo; adds: ColumnDraft[]; drops: string[]; count: number; table: string; rows: number; dialect?: string }) {
  if (!info) return null;
  const notes: { text: string; tone: "warn" | "info" }[] = [];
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
          <AlertTriangle aria-hidden className={cx("mt-0.5 size-3.5 shrink-0", n.tone === "warn" ? "text-warn" : "text-fg-subtle")} />
          {n.text}
        </p>
      ))}
    </>
  );
}
