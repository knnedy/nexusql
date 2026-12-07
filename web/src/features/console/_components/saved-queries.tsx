"use client";

import { Popover } from "@base-ui/react/popover";
import { Bookmark, ChevronDown } from "lucide-react";
import { useState, type RefObject } from "react";
import { cx } from "@/shared/lib/cx";
import type { SavedQuery } from "@/shared/types/queries";
import { Button } from "@/shared/ui/button";
import { Dialog, DialogContent } from "@/shared/ui/dialog";
import { Input } from "@/shared/ui/input";
import { Menu, MenuContent, MenuItem, MenuSeparator } from "@/shared/ui/menu";
import { POPUP } from "@/shared/ui/popup";

const firstLine = (sql: string) => sql.trim().split("\n")[0];

/** The project's saved queries; choosing one opens it in the editor. */
export function SavedMenu({ queries, onOpen }: { queries: SavedQuery[]; onOpen: (q: SavedQuery) => void }) {
  return (
    <Menu.Root>
      <Menu.Trigger
        disabled={queries.length === 0}
        aria-label={queries.length ? `Saved queries, ${queries.length} saved` : "Saved queries, none yet"}
        className="inline-flex h-7 cursor-pointer items-center gap-1.5 rounded-control px-2.5 text-body text-fg-muted hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent disabled:pointer-events-none disabled:opacity-50 data-popup-open:bg-hover">
        <Bookmark aria-hidden className="size-3.5" />
        <span className="max-sm:sr-only">Saved</span>
        {queries.length > 0 && <span className="text-caption text-fg-subtle tabular-nums">{queries.length}</span>}
      </Menu.Trigger>
      <MenuContent align="end" className="max-h-72 w-[min(26rem,calc(100vw-1rem))] overflow-y-auto">
        <p className="flex px-2 pt-1 pb-1.5 text-label text-fg-subtle">
          Saved in this project<span className="ml-auto">kept by NexusQL</span>
        </p>
        {queries.map((q) => (
          <MenuItem key={q.id} onClick={() => onOpen(q)}>
            <span className="flex min-w-0 items-center gap-3">
              <span translate="no" className="shrink-0 font-mono text-label font-medium">
                {q.name}
              </span>
              <span translate="no" className="ml-auto min-w-0 truncate font-mono text-label text-fg-subtle">
                {firstLine(q.sql)}
              </span>
            </span>
          </MenuItem>
        ))}
      </MenuContent>
    </Menu.Root>
  );
}

/** The open query's name in the dock header; a dot marks changes not yet saved. */
export function OpenQueryChip({
  query,
  edited,
  chipRef,
  onRename,
  onSaveAsNew,
  onClose,
  onDelete,
}: {
  query: SavedQuery;
  edited: boolean;
  chipRef: RefObject<HTMLButtonElement | null>;
  onRename: () => void;
  onSaveAsNew: () => void;
  onClose: () => void;
  onDelete: () => void;
}) {
  return (
    <Menu.Root>
      <Menu.Trigger
        ref={chipRef}
        aria-label={`Saved query ${query.name}${edited ? ", edited" : ""}`}
        className="inline-flex h-6 max-w-48 min-w-24 shrink cursor-pointer items-center gap-1.5 rounded-md border border-line bg-sunk pr-1.5 pl-2 font-mono text-label font-medium text-fg hover:border-line-strong focus-visible:outline-2 focus-visible:outline-accent data-popup-open:border-line-strong">
        <span translate="no" className="truncate">
          {query.name}
        </span>
        {edited && <span aria-hidden title="Edited since saved" className="size-1.5 shrink-0 rounded-full bg-accent-fill" />}
        <ChevronDown aria-hidden className="size-3 shrink-0 text-fg-subtle" />
      </Menu.Trigger>
      <MenuContent>
        <MenuItem onClick={onRename}>Rename…</MenuItem>
        <MenuItem onClick={onSaveAsNew}>Save as new…</MenuItem>
        <MenuItem onClick={onClose}>Close</MenuItem>
        <MenuSeparator />
        <MenuItem danger onClick={onDelete}>
          Delete…
        </MenuItem>
      </MenuContent>
    </Menu.Root>
  );
}

/** Asks for a name beside anchor; a refusal (a taken name) shows under the field. */
export function NamePopover({
  anchor,
  initial,
  submitLabel,
  onSubmit,
  onClose,
}: {
  anchor: RefObject<HTMLElement | null>;
  initial: string;
  submitLabel: string;
  onSubmit: (name: string) => Promise<unknown>;
  onClose: () => void;
}) {
  const [name, setName] = useState(initial);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  async function submit() {
    if (!name.trim()) return;
    setBusy(true);
    try {
      await onSubmit(name.trim());
      onClose();
    } catch (e) {
      const text = e instanceof Error ? e.message : String(e);
      setError(text.charAt(0).toUpperCase() + text.slice(1) + (/[.!?]$/.test(text) ? "" : "."));
    } finally {
      setBusy(false);
    }
  }
  return (
    <Popover.Root open onOpenChange={(open) => !open && onClose()}>
      <Popover.Portal>
        <Popover.Positioner anchor={anchor} sideOffset={6} align="end" className="z-50 outline-none">
          <Popover.Popup className={cx(POPUP, "w-[min(19rem,calc(100vw-1rem))] p-3")}>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                void submit();
              }}>
              <label htmlFor="saved-query-name" className="mb-1.5 block text-label font-medium text-fg-muted">
                Name
              </label>
              <Input
                id="saved-query-name"
                autoFocus
                autoComplete="off"
                spellCheck={false}
                value={name}
                onChange={(e) => {
                  setName(e.target.value);
                  setError(null);
                }}
                aria-invalid={!!error || undefined}
                aria-describedby={error ? "saved-query-name-error" : undefined}
                className="font-mono"
              />
              {error && (
                <p id="saved-query-name-error" role="alert" className="mt-1.5 text-label text-danger">
                  {error}
                </p>
              )}
              <div className="mt-2.5 flex justify-end gap-2">
                <Button type="button" size="sm" variant="ghost" onClick={onClose}>
                  Cancel
                </Button>
                <Button type="submit" size="sm" variant="primary" disabled={!name.trim() || busy}>
                  {busy ? "Saving…" : submitLabel}
                </Button>
              </div>
            </form>
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  );
}

/** Asks before deleting a saved query; the editor keeps its text. */
export function DeleteQueryDialog({ query, onClose, onDelete }: { query: SavedQuery | null; onClose: () => void; onDelete: () => Promise<unknown> }) {
  const [error, setError] = useState<string | null>(null);
  return (
    <Dialog.Root
      open={!!query}
      onOpenChange={(open) => {
        if (open) return;
        setError(null);
        onClose();
      }}>
      <DialogContent
        title={`Delete the saved query ${query?.name ?? ""}?`}
        footer={
          <>
            <Dialog.Close render={<Button size="sm" variant="ghost" />}>Cancel</Dialog.Close>
            <Button
              size="sm"
              variant="danger"
              onClick={() =>
                onDelete().then(onClose, (e: unknown) => setError(e instanceof Error ? e.message : String(e)))
              }>
              Delete
            </Button>
          </>
        }>
        <p className="text-body text-fg-muted">The editor keeps its SQL; only the saved copy goes.</p>
        {error && (
          <p role="alert" className="mt-2.5 text-label text-danger">
            {error}
          </p>
        )}
      </DialogContent>
    </Dialog.Root>
  );
}
