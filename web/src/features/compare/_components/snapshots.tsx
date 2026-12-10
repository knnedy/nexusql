"use client";

import { Popover } from "@base-ui/react/popover";
import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import { Camera, Clock } from "lucide-react";
import { useState, type RefObject } from "react";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import { useSchema } from "@/shared/hooks/use-schema";
import { cx } from "@/shared/lib/cx";
import type { Snapshot } from "@/shared/types/compare";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { POPUP } from "@/shared/ui/popup";
import { useToast } from "@/shared/ui/toast";
import { plural, takenAt } from "../lib/compare";

export const snapshotsQueryOptions = (projectId: string | null) =>
  queryOptions({ queryKey: queryKeys.snapshots(projectId), queryFn: () => api.snapshots.list(projectId ?? ""), enabled: !!projectId });

export const SnapshotIcon = ({ className }: { className?: string }) => <Clock aria-hidden className={cx("size-3.5 shrink-0 text-fg-subtle", className)} />;

/** Opens TakeSnapshot beside itself. */
export function TakeSnapshotButton({ onOpen, variant = "secondary" }: { onOpen: (anchor: HTMLElement) => void; variant?: "secondary" | "primary" }) {
  return (
    <Button size="sm" variant={variant} onClick={(e) => onOpen(e.currentTarget)}>
      <Camera aria-hidden />
      Take snapshot
    </Button>
  );
}

/** Names and saves a snapshot of the open project's schema; a refusal shows under the name. */
export function TakeSnapshot({ anchor, projectId, here, onClose }: { anchor: HTMLElement | RefObject<HTMLElement | null>; projectId: string; here: string; onClose: () => void }) {
  const schema = useSchema().data;
  const qc = useQueryClient();
  const toast = useToast();
  const [name, setName] = useState(() => takenAt(new Date().toISOString()));
  const take = useMutation({
    mutationFn: () => api.snapshots.take(projectId, name.trim()),
    onSuccess: async (s) => {
      await qc.invalidateQueries({ queryKey: queryKeys.snapshots(projectId) });
      toast({ title: `Saved snapshot “${s.name}”`, description: `Pick it under Compared with to see what changes since.` });
      onClose();
    },
  });
  const error = take.error instanceof Error ? take.error.message : take.error ? String(take.error) : null;
  const what = schema ? ` (${[plural(schema.tables.length, "table"), (schema.views?.length ?? 0) > 0 && plural(schema.views?.length ?? 0, "view")].filter(Boolean).join(", ")})` : "";
  return (
    <Popover.Root open onOpenChange={(open) => !open && onClose()}>
      <Popover.Portal>
        <Popover.Positioner anchor={anchor} sideOffset={6} align="end" className="z-50 outline-none">
          <Popover.Popup className={cx(POPUP, "w-[min(20rem,calc(100vw-1rem))] p-3")}>
            <Popover.Title className="text-body font-semibold">
              Take a snapshot of <span translate="no">{here}</span>
            </Popover.Title>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                if (name.trim() && !take.isPending) take.mutate();
              }}>
              <label htmlFor="snapshot-name" className="mt-2.5 mb-1.5 block text-label font-medium text-fg-muted">
                Name
              </label>
              <Input
                id="snapshot-name"
                name="snapshot-name"
                autoFocus
                autoComplete="off"
                spellCheck={false}
                value={name}
                onFocus={(e) => e.currentTarget.select()}
                onChange={(e) => {
                  setName(e.target.value);
                  take.reset();
                }}
                aria-invalid={!!error || undefined}
                aria-describedby={error ? "snapshot-name-error" : "snapshot-name-note"}
              />
              {error && (
                <p id="snapshot-name-error" role="alert" className="mt-1.5 text-label text-danger">
                  {error.charAt(0).toUpperCase() + error.slice(1)}
                </p>
              )}
              <Popover.Description id="snapshot-name-note" className="mt-2 text-label text-pretty text-fg-muted">
                Saves {here}&apos;s schema as it is now{what}, not its rows, so you can compare with it after changing things.
              </Popover.Description>
              <div className="mt-3 flex justify-end gap-2">
                <Button type="button" size="sm" variant="ghost" onClick={onClose}>
                  Cancel
                </Button>
                <Button type="submit" size="sm" variant="primary" disabled={!name.trim() || take.isPending}>
                  {take.isPending ? "Saving…" : "Save snapshot"}
                </Button>
              </div>
            </form>
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  );
}

/** Deletes a snapshot, then forgets the list; a failure shows as a toast. */
export function useDeleteSnapshot(projectId: string, onDeleted: (id: string) => void) {
  const qc = useQueryClient();
  const toast = useToast();
  return useMutation({
    mutationFn: (id: string) => api.snapshots.delete(projectId, id),
    onSuccess: async (_, id) => {
      onDeleted(id);
      await qc.invalidateQueries({ queryKey: queryKeys.snapshots(projectId) });
    },
    onError: (e) => toast({ title: "Couldn't delete the snapshot", description: e instanceof Error ? e.message : String(e), tone: "danger" }),
  });
}

/** Focuses the button that asked, once Keep has put it back. */
export const refocus = (id: string) => requestAnimationFrame(() => document.getElementById(id)?.focus());

/** Asks in place before deleting: the row or header it sits in reads as the question. */
export function ConfirmDelete({ busy, onKeep, onDelete }: { busy: boolean; onKeep: () => void; onDelete: () => void }) {
  return (
    <span role="group" aria-label="Delete this snapshot?" className="flex flex-wrap items-center justify-end gap-x-3 gap-y-1 sm:flex-nowrap sm:whitespace-nowrap">
      <span className="text-label text-danger">Delete this snapshot? It can&apos;t be undone.</span>
      <span className="flex gap-1">
        <Button size="sm" variant="ghost" autoFocus onClick={onKeep}>
          Keep
        </Button>
        <Button size="sm" variant="danger" disabled={busy} onClick={onDelete}>
          Delete
        </Button>
      </span>
    </span>
  );
}

/** The project's snapshots, newest first, each with Compare and Delete. */
export function SnapshotList({ projectId, here, snapshots, onCompare }: { projectId: string; here: string; snapshots: Snapshot[]; onCompare: (id: string) => void }) {
  const [asking, setAsking] = useState<string | null>(null);
  const del = useDeleteSnapshot(projectId, () => setAsking(null));
  return (
    <section aria-labelledby="snapshots-title" className="mt-6 max-w-3xl">
      <h2 id="snapshots-title" className="mb-2 text-body font-semibold">
        Snapshots of <span translate="no">{here}</span>
        <span className="ml-2 text-label font-normal text-fg-subtle">
          <span className="tabular-nums">{snapshots.length}</span> · the schema only, no rows
        </span>
      </h2>
      <table className="w-full overflow-hidden rounded-panel border border-line bg-panel text-label">
        <thead className="bg-sunk text-left text-fg-muted">
          <tr>
            <th scope="col" className="py-1.5 pr-2 pl-3.5 font-medium">
              Name
            </th>
            <th scope="col" className="w-32 px-2 py-1.5 font-medium max-sm:hidden">
              Taken
            </th>
            <th scope="col" className="w-16 px-2 py-1.5 text-right font-medium max-sm:hidden">
              Tables
            </th>
            <th scope="col" className="w-40 py-1.5 pr-3.5 pl-2">
              <span className="sr-only">Actions</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {snapshots.map((s) => (
            <tr key={s.id} className={cx("border-t border-line", asking === s.id && "bg-danger-tint")}>
              <td className="py-1.5 pr-2 pl-3.5">
                <span className="flex min-w-0 items-center gap-2 text-body font-medium text-fg">
                  <SnapshotIcon />
                  <span className="[overflow-wrap:anywhere]">{s.name}</span>
                </span>
              </td>
              {asking === s.id ? (
                <td colSpan={3} className="py-1 pr-2 pl-2">
                  <ConfirmDelete
                    busy={del.isPending}
                    onKeep={() => {
                      setAsking(null);
                      refocus(`delete-snapshot-${s.id}`);
                    }}
                    onDelete={() => del.mutate(s.id)}
                  />
                </td>
              ) : (
                <>
                  <td className="px-2 py-1.5 whitespace-nowrap text-fg-muted tabular-nums max-sm:hidden">
                    <time dateTime={s.takenAt}>{takenAt(s.takenAt)}</time>
                  </td>
                  <td className="px-2 py-1.5 text-right text-fg-muted tabular-nums max-sm:hidden">{s.tables}</td>
                  <td className="py-1 pr-2 pl-2">
                    <span className="flex justify-end gap-1">
                      <Button size="sm" variant="ghost" onClick={() => onCompare(s.id)} aria-label={`Compare with ${s.name}`}>
                        Compare
                      </Button>
                      <Button id={`delete-snapshot-${s.id}`} size="sm" variant="ghost-danger" onClick={() => setAsking(s.id)} aria-label={`Delete ${s.name}`}>
                        Delete
                      </Button>
                    </span>
                  </td>
                </>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}
