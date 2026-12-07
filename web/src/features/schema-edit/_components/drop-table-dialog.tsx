"use client";

import { queryOptions, useMutation, useQuery } from "@tanstack/react-query";
import { AlertTriangle, Loader2, X } from "lucide-react";
import { useState } from "react";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import type { TableEditing } from "@/shared/types/editing";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Input } from "@/shared/ui/input";
import { SqlPreview } from "./new-table-dialog";

interface DropTableDialogProps {
  open: boolean;
  table: string;
  rows: number;
  /** Other tables' keys into this one; undefined while loading. */
  pointedToBy?: TableEditing["pointedToBy"];
  dialect?: string;
  onClose: () => void;
  onDropped: () => void;
  onOpenTable: (table: string) => void;
}

/** DROP TABLE, never CASCADE: off while other tables point to it; a table with rows asks for its name. */
export function DropTableDialog(props: DropTableDialogProps) {
  return (
    <Dialog.Root open={props.open} onOpenChange={(o) => !o && props.onClose()}>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-50 bg-black/30 transition-opacity duration-200 ease-out-strong data-ending-style:opacity-0 data-starting-style:opacity-0" />
        <Dialog.Popup className="fixed top-1/2 left-1/2 z-50 w-[min(32rem,calc(100vw-2rem))] -translate-x-1/2 -translate-y-1/2 rounded-panel border border-line-strong bg-raised text-body text-fg shadow-float outline-none transition-[transform,opacity] duration-200 ease-out-strong data-ending-style:scale-97 data-ending-style:opacity-0 data-starting-style:scale-97 data-starting-style:opacity-0 max-sm:top-auto max-sm:bottom-2 max-sm:translate-y-0">
          {props.open && <Confirm {...props} />}
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

function Confirm({ table, rows, pointedToBy, dialect, onClose, onDropped, onOpenTable }: DropTableDialogProps) {
  const [typed, setTyped] = useState("");
  const [failure, setFailure] = useState<string | null>(null);
  const blocked = !!pointedToBy?.length;
  const sql = useQuery(
    queryOptions({ queryKey: [...queryKeys.tableEditing(table), "drop"], queryFn: () => api.dropTable(table, true), enabled: pointedToBy !== undefined && !blocked, retry: false }),
  );
  const drop = useMutation({
    mutationFn: () => api.dropTable(table),
    onSuccess: onDropped,
    onError: (e) => setFailure(e instanceof Error ? e.message : String(e)),
  });
  const needsName = rows > 0;
  const confirmed = !needsName || typed === table;
  const from = [...new Set(pointedToBy?.map((k) => k.table))];

  return (
    <>
      <div className="flex items-start gap-3 px-5 pt-4 pb-2">
        <Dialog.Title className="min-w-0 flex-1 truncate text-subheading font-semibold">
          Delete table <span translate="no">{table}</span>?
        </Dialog.Title>
        <Dialog.Close aria-label="Close" className="-mr-1.5 grid size-7 cursor-pointer place-items-center rounded-control text-fg-subtle hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent">
          <X size={16} aria-hidden />
        </Dialog.Close>
      </div>
      <div className="px-5 pb-4">
        {pointedToBy === undefined ? (
          <p className="text-body text-fg-subtle">Checking which tables point to it…</p>
        ) : blocked ? (
          <>
            <Dialog.Description className="flex items-start gap-2 rounded-control bg-warn-tint px-3 py-2 text-label text-fg">
              <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0 text-warn" />
              <span>
                {from.length} {from.length === 1 ? "table points" : "tables point"} to <b translate="no" className="font-mono font-semibold">{table}</b>. Delete their references to it, or those tables, first. Nothing else is deleted for you.
              </span>
            </Dialog.Description>
            <ul className="mt-2.5 overflow-hidden rounded-panel border border-line">
              {pointedToBy.map((k) => (
                <li key={`${k.table}.${k.columns.join()}`} className="flex items-center gap-2 border-b border-line px-3 py-1.5 last:border-b-0">
                  <button type="button" onClick={() => onOpenTable(k.table)} className="cursor-pointer rounded-control font-mono text-label text-relation hover:underline focus-visible:outline-2 focus-visible:outline-accent" translate="no">
                    {k.table}
                  </button>
                  <span translate="no" className="ml-auto truncate font-mono text-label text-fg-subtle">
                    {k.columns.join(", ")} → {k.to.join(", ")}
                  </span>
                </li>
              ))}
            </ul>
          </>
        ) : (
          <>
            <Dialog.Description className="text-body text-fg-muted">
              {needsName ? (
                <>
                  All {rows.toLocaleString()} {rows === 1 ? "row" : "rows"} of <b translate="no" className="font-mono font-semibold text-fg">{table}</b> go with it. This can&rsquo;t be undone.
                </>
              ) : (
                <>
                  <b translate="no" className="font-mono font-semibold text-fg">{table}</b> has no rows. This can&rsquo;t be undone.
                </>
              )}
            </Dialog.Description>
            {needsName && (
              <div className="mt-3">
                <label htmlFor="drop-table-name" className="mb-1.5 block text-label font-medium text-fg-muted">
                  Type <span translate="no" className="font-mono text-fg">{table}</span> to confirm
                </label>
                <Input id="drop-table-name" autoFocus autoComplete="off" spellCheck={false} value={typed} onChange={(e) => setTyped(e.target.value)} className="font-mono" wrapperClassName="w-full" />
              </div>
            )}
            <SqlPreview sql={sql.data?.sql ?? ""} dialect={dialect} waiting={!sql.data && !sql.error} problem={sql.error ? sql.error.message : null} hint="Writing the SQL…" />
          </>
        )}
        {failure && (
          <p role="alert" className="mt-3 flex items-start gap-2 rounded-control bg-danger-tint px-3 py-2 text-label text-danger">
            <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
            {failure}
          </p>
        )}
      </div>
      <div className="flex justify-end gap-2 border-t border-line px-5 py-3">
        <Button size="sm" variant="ghost" onClick={onClose}>
          {blocked ? "Close" : "Cancel"}
        </Button>
        <Button size="sm" variant="danger" disabled={!confirmed || !sql.data || drop.isPending} onClick={() => drop.mutate()}>
          {drop.isPending && <Loader2 aria-hidden className="motion-safe:animate-spin" />}
          {drop.isPending ? "Deleting…" : "Delete table"}
        </Button>
      </div>
    </>
  );
}
