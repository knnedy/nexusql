"use client";

import { useMutation } from "@tanstack/react-query";
import { AlertTriangle, Loader2, Plus, Trash2, X } from "lucide-react";
import { useRef, useState } from "react";
import { api } from "@/shared/api/client";
import { cx } from "@/shared/lib/cx";
import type { TableSpec } from "@/shared/types/editing";
import { PROVIDERS, type DatabaseProvider } from "@/shared/types/provider";
import type { Table, View } from "@/shared/types/schema";
import { Button, IconButton } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Input } from "@/shared/ui/input";
import { SqlCode } from "@/shared/ui/sql-code";
import { useDdlPreview, useEditing } from "../hooks/use-editing";
import { blankColumn, idColumn, keyTargets, summary, toSpec, type ColumnDraft } from "../lib/columns";
import { DefaultControl, KeyMenu, TypeSelect } from "./column-controls";

// name, type, required, default, key, remove; one card per column on phones
const ROW = "grid grid-cols-[minmax(0,1.15fr)_minmax(0,1.3fr)_5.5rem_minmax(0,0.9fr)_minmax(0,1.65fr)_1.75rem] items-center gap-2 max-sm:grid-cols-[minmax(0,1fr)_1.75rem] max-sm:gap-1.5";

interface NewTableDialogProps {
  open: boolean;
  onClose: () => void;
  onCreated: (table: string) => void;
  tables: Table[];
  views?: View[];
  provider: DatabaseProvider | null;
}

/** Names a table and its columns, shows the CREATE TABLE it makes, and runs it. */
export function NewTableDialog(props: NewTableDialogProps) {
  return (
    <Dialog.Root open={props.open} disablePointerDismissal onOpenChange={(o) => !o && props.onClose()}>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-50 bg-black/40 transition-opacity duration-200 ease-out-strong data-ending-style:opacity-0 data-starting-style:opacity-0" />
        <Dialog.Popup className="fixed top-1/2 left-1/2 z-50 grid max-h-[90vh] w-[min(62rem,calc(100vw-2rem))] -translate-x-1/2 -translate-y-1/2 grid-rows-[auto_minmax(0,1fr)_auto] overflow-hidden rounded-panel border border-line-strong bg-raised text-body text-fg shadow-float outline-none transition-[transform,opacity] duration-200 ease-out-strong data-ending-style:scale-97 data-ending-style:opacity-0 data-starting-style:scale-97 data-starting-style:opacity-0 max-sm:inset-2 max-sm:max-h-none max-sm:w-auto max-sm:translate-x-0 max-sm:translate-y-0">
          {props.open && <Form {...props} />}
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

function Form({ onClose, onCreated, tables, views = [], provider }: NewTableDialogProps) {
  const info = useEditing();
  const [name, setName] = useState("");
  const [cols, setCols] = useState<ColumnDraft[]>(() => [idColumn()]);
  const [failure, setFailure] = useState<string | null>(null);
  const list = useRef<HTMLDivElement>(null);
  const targets = keyTargets(tables);
  const schema = tables[0]?.schema;
  const dialect = PROVIDERS.find((p) => p.id === provider)?.label;

  const trimmed = name.trim();
  const taken = [...tables, ...views].find((t) => t.name.toLowerCase() === trimmed.toLowerCase());
  const spec: TableSpec = { name: trimmed, columns: cols.map(toSpec) };
  const complete = !!trimmed && !taken && cols.every((c) => c.name.trim());
  const preview = useDdlPreview(spec, (s) => api.createTable(s, true), complete);
  const create = useMutation({
    mutationFn: () => api.createTable(spec),
    onSuccess: () => onCreated(trimmed),
    onError: (e) => setFailure(e instanceof Error ? e.message : String(e)),
  });

  const edit = (id: number, next: ColumnDraft) => {
    setFailure(null);
    setCols((cs) => cs.map((c) => (c.id === id ? next : c)));
  };
  const addColumn = () => {
    setCols((cs) => [...cs, blankColumn()]);
    requestAnimationFrame(() => list.current?.querySelector<HTMLInputElement>("[data-row]:last-of-type input")?.focus());
  };

  return (
    <>
      <div className="flex items-start gap-3 border-b border-line px-5 py-3.5">
        <div className="min-w-0 flex-1">
          <Dialog.Title className="text-subheading font-semibold">New table</Dialog.Title>
          <Dialog.Description className="mt-0.5 text-body text-fg-muted">
            {schema ? (
              <>
                In the <span translate="no" className="font-mono">{schema}</span> {provider === "mysql" ? "database" : "schema"}
              </>
            ) : (
              "In this database"
            )}
            {dialect && ` (${dialect})`}.
          </Dialog.Description>
        </div>
        <Dialog.Close aria-label="Close" className="-mr-1.5 grid size-7 cursor-pointer place-items-center rounded-control text-fg-subtle hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent">
          <X size={16} aria-hidden />
        </Dialog.Close>
      </div>

      <div className="min-h-0 overflow-y-auto overscroll-contain px-5 py-4">
        <label htmlFor="new-table-name" className="mb-1.5 block text-label font-medium text-fg-muted">
          Table name
        </label>
        <Input
          id="new-table-name"
          autoFocus
          autoComplete="off"
          spellCheck={false}
          value={name}
          onChange={(e) => {
            setName(e.target.value);
            setFailure(null);
          }}
          aria-invalid={!!taken || undefined}
          aria-describedby={taken ? "new-table-name-taken" : undefined}
          className="font-mono"
          wrapperClassName="w-80 max-sm:w-full"
        />
        <div aria-live="polite">
          {taken && (
            <p id="new-table-name-taken" className="mt-1.5 text-label text-danger">
              A {views.some((v) => v === taken) ? "view" : "table"} named <span translate="no">{taken.name}</span> already exists.
            </p>
          )}
        </div>

        {info ? (
          <div ref={list} role="group" aria-label="Columns" className="mt-4 rounded-panel border border-line">
            <div className={cx(ROW, "h-8 border-b border-line px-3 text-label font-medium text-fg-muted max-sm:hidden")} aria-hidden>
              <span>Column</span>
              <span>Type</span>
              <span>Null</span>
              <span>Default</span>
              <span>Key</span>
              <span />
            </div>
            {cols.map((c, i) => (
              <div key={c.id} data-row className={cx(ROW, "border-b border-line px-3 py-2 max-sm:m-2 max-sm:rounded-panel max-sm:border max-sm:p-2.5")}>
                <Input
                  aria-label={`Name of column ${i + 1}`}
                  autoComplete="off"
                  spellCheck={false}
                  value={c.name}
                  placeholder="column_name"
                  onChange={(e) => edit(c.id, { ...c, name: e.target.value })}
                  className="font-mono"
                  wrapperClassName="w-full"
                />
                <div className="max-sm:col-span-2 max-sm:row-start-2">
                  <TypeSelect col={c} info={info} onChange={(n) => edit(c.id, n)} />
                </div>
                <label className="flex cursor-pointer items-center gap-1.5 text-label text-fg-muted max-sm:row-start-4">
                  <input
                    type="checkbox"
                    checked={c.required}
                    disabled={c.key === "primary"}
                    onChange={(e) => edit(c.id, { ...c, required: e.target.checked })}
                    className="size-3.75 cursor-pointer accent-accent-fill disabled:cursor-default pointer-coarse:size-5"
                  />
                  Required
                </label>
                <div className="max-sm:col-span-2 max-sm:row-start-3">
                  <DefaultControl col={c} onChange={(n) => edit(c.id, n)} />
                </div>
                <div className="max-sm:col-span-2 max-sm:row-start-5">
                  <KeyMenu col={c} targets={targets} onChange={(n) => edit(c.id, n)} />
                </div>
                <IconButton
                  label={`Remove column ${c.name.trim() || i + 1}`}
                  size="sm"
                  disabled={cols.length === 1}
                  onClick={() => setCols((cs) => cs.filter((x) => x.id !== c.id))}
                  className="max-sm:col-start-2 max-sm:row-start-1">
                  <Trash2 aria-hidden />
                </IconButton>
              </div>
            ))}
            <Button variant="ghost" size="sm" onClick={addColumn} className="m-1.5">
              <Plus aria-hidden />
              Add column
            </Button>
          </div>
        ) : (
          <p className="mt-4 text-body text-fg-subtle">Loading the types this database has…</p>
        )}

        <SqlPreview sql={preview.sql} dialect={dialect} waiting={!complete} problem={preview.problem} />
        {failure && (
          <p role="alert" className="mt-3 flex items-start gap-2 rounded-control bg-danger-tint px-3 py-2 text-label text-danger">
            <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
            {failure}
          </p>
        )}
      </div>

      <div className="flex items-center justify-end gap-2 border-t border-line px-5 py-3">
        <span className="mr-auto text-label text-fg-subtle tabular-nums max-sm:hidden">{summary(cols)}</span>
        <Button size="sm" variant="ghost" onClick={onClose}>
          Cancel
        </Button>
        <Button size="sm" variant="primary" disabled={!preview.ready || create.isPending} onClick={() => create.mutate()}>
          {create.isPending && <Loader2 aria-hidden className="motion-safe:animate-spin" />}
          {create.isPending ? "Creating…" : "Create table"}
        </Button>
      </div>
    </>
  );
}

/** The SQL that will run, or why there is none yet. */
export function SqlPreview({ sql, dialect, waiting, problem, hint = "Name the table and each column to see the SQL." }: { sql: string; dialect?: string; waiting: boolean; problem: string | null; hint?: string }) {
  return (
    <section aria-label="SQL that will run" className="mt-4 overflow-hidden rounded-panel border border-line bg-sunk">
      <div className="flex items-center border-b border-line px-3 py-1.5 text-label font-medium text-fg-muted">
        SQL that will run
        {dialect && <span className="ml-auto font-normal text-fg-subtle">{dialect}</span>}
      </div>
      {waiting ? (
        <p className="px-3 py-2.5 text-label text-fg-subtle">{hint}</p>
      ) : problem ? (
        <p role="status" className="flex items-start gap-2 bg-warn-tint px-3 py-2.5 text-label text-fg">
          <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0 text-warn" />
          <span translate="no">{problem}</span>
        </p>
      ) : (
        <SqlCode sql={sql || " "} />
      )}
    </section>
  );
}
