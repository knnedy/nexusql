"use client";

import { useMutation } from "@tanstack/react-query";
import { AlertTriangle, Loader2, X } from "lucide-react";
import { useState } from "react";
import { api } from "@/shared/api/client";
import { PROVIDERS, type DatabaseProvider } from "@/shared/types/provider";
import type { EditingInfo } from "@/shared/types/editing";
import type { Field, Table } from "@/shared/types/schema";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Input } from "@/shared/ui/input";
import { useDdlPreview, useEditing } from "../hooks/use-editing";
import { addColumnNote, blankColumn, keyTargets, toSpec, type ColumnDraft } from "../lib/columns";
import { DefaultControl, KeyMenu, TypeSelect } from "./column-controls";
import { SqlPreview } from "./new-table-dialog";

interface AddColumnDialogProps {
  /** The table to add to; null closes the dialog. */
  table: Table | null;
  tables: Table[];
  rows?: number;
  provider: DatabaseProvider | null;
  onClose: () => void;
  onAdded: (table: string, column: string) => void;
}

/** One column for a table that exists: the ALTER TABLE it makes, what this database can't add, then run. */
export function AddColumnDialog(props: AddColumnDialogProps) {
  const { table } = props;
  return (
    <Dialog.Root open={!!table} disablePointerDismissal onOpenChange={(o) => !o && props.onClose()}>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-50 bg-black/40 transition-opacity duration-200 ease-out-strong data-ending-style:opacity-0 data-starting-style:opacity-0" />
        <Dialog.Popup className="fixed top-1/2 left-1/2 z-50 grid max-h-[90vh] w-[min(38rem,calc(100vw-2rem))] -translate-x-1/2 -translate-y-1/2 grid-rows-[auto_minmax(0,1fr)_auto] overflow-hidden rounded-panel border border-line-strong bg-raised text-body text-fg shadow-float outline-none transition-[transform,opacity] duration-200 ease-out-strong data-ending-style:scale-97 data-ending-style:opacity-0 data-starting-style:scale-97 data-starting-style:opacity-0 max-sm:inset-2 max-sm:max-h-none max-sm:w-auto max-sm:translate-x-0 max-sm:translate-y-0">
          {table && <Form {...props} table={table} />}
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

const LABEL = "mb-1.5 block text-label font-medium text-fg-muted";

function Form({ table, tables, rows = 0, provider, onClose, onAdded }: AddColumnDialogProps & { table: Table }) {
  const info = useEditing();
  const [col, setCol] = useState<ColumnDraft>(blankColumn);
  const [failure, setFailure] = useState<string | null>(null);
  const dialect = PROVIDERS.find((p) => p.id === provider)?.label;
  const name = col.name.trim();
  const taken = table.fields.find((f) => f.name.toLowerCase() === name.toLowerCase());
  const spec = toSpec(col);
  const preview = useDdlPreview(spec, (s) => api.addColumn(table.name, s, true), !!name && !taken);
  const add = useMutation({
    mutationFn: () => api.addColumn(table.name, spec),
    onSuccess: () => onAdded(table.name, name),
    onError: (e) => setFailure(e instanceof Error ? e.message : String(e)),
  });
  const change = (next: ColumnDraft) => {
    setFailure(null);
    setCol(next);
  };
  const note = info ? addColumnNote(col, info.add, table.name, rows, dialect) : null;

  return (
    <>
      <div className="flex items-start gap-3 border-b border-line px-5 py-3.5">
        <div className="min-w-0 flex-1">
          <Dialog.Title className="truncate text-subheading font-semibold">
            Add a column to <span translate="no">{table.name}</span>
          </Dialog.Title>
          {rows > 0 && (
            <Dialog.Description className="mt-0.5 text-body text-fg-muted">
              <span translate="no">{table.name}</span> has {rows.toLocaleString()} {rows === 1 ? "row" : "rows"}; the new column fills in for each of them.
            </Dialog.Description>
          )}
        </div>
        <Dialog.Close aria-label="Close" className="-mr-1.5 grid size-7 cursor-pointer place-items-center rounded-control text-fg-subtle hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent">
          <X size={16} aria-hidden />
        </Dialog.Close>
      </div>
      <div className="min-h-0 overflow-y-auto overscroll-contain px-5 py-4">
        {info ? (
          <Fields table={table} tables={tables} col={col} info={info} taken={taken} change={change} />
        ) : (
          <p className="text-body text-fg-subtle">Loading the types this database has…</p>
        )}
        {note && (
          <p className="mt-3.5 flex items-start gap-2 rounded-control bg-warn-tint px-3 py-2 text-label text-fg">
            <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0 text-warn" />
            {note}
          </p>
        )}
        <SqlPreview sql={preview.sql} dialect={dialect} waiting={!name || !!taken} problem={preview.problem} hint="Name the column to see the SQL." />
        {failure && (
          <p role="alert" className="mt-3 flex items-start gap-2 rounded-control bg-danger-tint px-3 py-2 text-label text-danger">
            <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
            {failure}
          </p>
        )}
      </div>
      <div className="flex justify-end gap-2 border-t border-line px-5 py-3">
        <Button size="sm" variant="ghost" onClick={onClose}>
          Cancel
        </Button>
        <Button size="sm" variant="primary" disabled={!preview.ready || add.isPending} onClick={() => add.mutate()}>
          {add.isPending && <Loader2 aria-hidden className="motion-safe:animate-spin" />}
          {add.isPending ? "Adding…" : "Add column"}
        </Button>
      </div>
    </>
  );
}

function Fields({ table, tables, col, info, taken, change }: { table: Table; tables: Table[]; col: ColumnDraft; info: EditingInfo; taken?: Field; change: (c: ColumnDraft) => void }) {
  return (
    <div className="grid grid-cols-2 gap-x-4 gap-y-3.5 max-sm:grid-cols-1">
      <div>
        <label htmlFor="add-column-name" className={LABEL}>
          Name
        </label>
        <Input
          id="add-column-name"
          autoFocus
          autoComplete="off"
          spellCheck={false}
          value={col.name}
          onChange={(e) => change({ ...col, name: e.target.value })}
          aria-invalid={!!taken || undefined}
          aria-describedby={taken ? "add-column-taken" : undefined}
          className="font-mono"
          wrapperClassName="w-full"
        />
        <div aria-live="polite">
          {taken && (
            <p id="add-column-taken" className="mt-1.5 text-label text-danger">
              <span translate="no">{table.name}</span> already has a column named <span translate="no">{taken.name}</span>.
            </p>
          )}
        </div>
      </div>
      <div>
        <span className={LABEL}>Type</span>
        <TypeSelect col={col} info={info} onChange={change} noAuto />
      </div>
      <div>
        <span className={LABEL}>Default</span>
        <DefaultControl col={col} onChange={change} timeDefault={info.add.timeDefault} />
      </div>
      <div>
        <span className={LABEL}>Key</span>
        <KeyMenu col={col} targets={keyTargets(tables)} onChange={change} primary={false} unique={info.add.unique} />
      </div>
      <label className="flex cursor-pointer items-center gap-2 text-body text-fg-muted">
        <input
          type="checkbox"
          checked={col.required}
          onChange={(e) => change({ ...col, required: e.target.checked })}
          className="size-3.75 cursor-pointer accent-accent-fill pointer-coarse:size-5"
        />
        Required
      </label>
    </div>
  );
}
