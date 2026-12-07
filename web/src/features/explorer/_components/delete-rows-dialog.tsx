"use client";

import { useMutation } from "@tanstack/react-query";
import { Loader2, Trash2 } from "lucide-react";
import { api } from "@/shared/api/client";
import { cx } from "@/shared/lib/cx";
import type { Relation } from "@/shared/types/schema";
import { Button } from "@/shared/ui/button";
import { Dialog, DialogContent } from "@/shared/ui/dialog";
import { deleteConsequences, type DeleteEffect } from "../lib/new-row";
import type { RowKey } from "../lib/row-key";

const SHOWN_KEYS = 12;

const EFFECT: Record<DeleteEffect, { words: string; tone: string }> = {
  deleted: { words: "deleted with them", tone: "bg-danger-tint text-danger" },
  cleared: { words: "set to NULL", tone: "bg-sunk text-fg-muted" },
  defaulted: { words: "set to their default", tone: "bg-sunk text-fg-muted" },
  stops: { words: "stops the delete", tone: "bg-warn-tint text-warn" },
};

const rows = (n: number) => (n === 1 ? "1 row" : `${n} rows`);
const keyText = (k: RowKey) => Object.entries(k).map(([col, v]) => `${col} ${v}`).join(" · ");

/** Asks before deleting rows: which, and what happens to the rows that point at them. */
export function DeleteRowsDialog({
  table,
  keys,
  relations,
  onClose,
  onDeleted,
}: {
  table: string;
  /** Empty while closed. */
  keys: RowKey[];
  relations: Relation[];
  onClose: () => void;
  onDeleted: (count: number) => void;
}) {
  const remove = useMutation({ mutationFn: () => api.deleteRows(table, keys) });
  const links = deleteConsequences(table, relations);
  const n = keys.length;

  return (
    <Dialog.Root
      open={n > 0}
      onOpenChange={(open) => {
        if (open) return;
        remove.reset();
        onClose();
      }}>
      <DialogContent
        title={`Delete ${rows(n)} from ${table}?`}
        footer={
          <>
            <Dialog.Close render={<Button size="sm" variant="ghost" />}>Cancel</Dialog.Close>
            <Button
              size="sm"
              variant="danger"
              disabled={remove.isPending}
              onClick={() => remove.mutate(undefined, { onSuccess: (res) => onDeleted(res.deleted) })}>
              {remove.isPending ? <Loader2 aria-hidden className="motion-safe:animate-spin" /> : <Trash2 aria-hidden />}
              {remove.isPending ? "Deleting…" : `Delete ${rows(n)}`}
            </Button>
          </>
        }>
        <ul aria-label="Rows to delete" className="mb-3 flex flex-wrap gap-1.5">
          {keys.slice(0, SHOWN_KEYS).map((k) => (
            <li key={keyText(k)} translate="no" className="rounded-md border border-line bg-sunk px-1.75 py-0.5 font-mono text-label text-fg">
              {keyText(k)}
            </li>
          ))}
          {n > SHOWN_KEYS && <li className="px-1 py-0.5 text-label text-fg-subtle">and {n - SHOWN_KEYS} more</li>}
        </ul>
        {links.length > 0 && (
          <>
            <p className="text-body text-fg-muted">
              Other tables point at <span translate="no">{table}</span>. If any of their rows point at these, each key&apos;s delete rule decides:
            </p>
            <ul aria-label="Tables that point here" className="my-2.5 overflow-hidden rounded-card border border-line">
              {links.map((l) => (
                <li key={`${l.table}:${l.columns}`} className="flex items-center gap-2.5 border-t border-line px-2.5 py-1.75 text-label first:border-t-0">
                  <span translate="no" className="font-mono font-medium text-fg">
                    {l.table}
                  </span>
                  <span translate="no" className="min-w-0 truncate font-mono text-fg-subtle">
                    {l.columns}
                  </span>
                  <span className={cx("ml-auto shrink-0 rounded-full px-1.75 py-px text-caption font-medium", EFFECT[l.effect].tone)}>{EFFECT[l.effect].words}</span>
                </li>
              ))}
            </ul>
          </>
        )}
        <p className="text-body text-fg-muted">
          {n === 1 ? "There is no undo." : `All ${n} go, or none do. There is no undo.`}
        </p>
        {remove.error instanceof Error && (
          <p role="alert" className="mt-2.5 text-label text-danger">
            {remove.error.message}
          </p>
        )}
      </DialogContent>
    </Dialog.Root>
  );
}
