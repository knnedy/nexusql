"use client";

import { Popover } from "@base-ui/react/popover";
import { Radio } from "@base-ui/react/radio";
import { RadioGroup } from "@base-ui/react/radio-group";
import { queryOptions, useQuery } from "@tanstack/react-query";
import { AlertTriangle, Download, FileText, Loader2 } from "lucide-react";
import { useState } from "react";
import { queryKeys } from "@/shared/api/query-keys";
import { cx } from "@/shared/lib/cx";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { POPUP } from "@/shared/ui/popup";
import { migrationTarget, plural, targetKey, type Target } from "../lib/compare";
import { fileSlug, MIGRATION_TOOLS, migrationFiles, migrationName, type MigrationTool } from "../lib/migration";

const TOOL_KEY = "nexusql.migration-tool";

const migrationQueryOptions = (target: Target) =>
  queryOptions({ queryKey: queryKeys.migration(targetKey(target), target.kind === "project" ? target.schema : null), queryFn: () => migrationTarget(target), staleTime: Infinity, retry: false });

function savedTool(): MigrationTool {
  const t = typeof localStorage === "undefined" ? null : localStorage.getItem(TOOL_KEY);
  return MIGRATION_TOOLS.some((x) => x.id === t) ? (t as MigrationTool) : "goose";
}

function download(name: string, text: string) {
  const url = URL.createObjectURL(new Blob([text], { type: "application/sql;charset=utf-8" }));
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}

interface MigrationPopoverProps {
  anchor: HTMLElement;
  target: Target;
  here: string;
  there: string;
  /** The kind of database, as people call it, for the files' first line. */
  provider: string;
  onClose: () => void;
}

/** Downloads the SQL shown as a migration for a tool: up as shown, down undoing it. */
export function MigrationPopover({ anchor, target, here, there, provider, onClose }: MigrationPopoverProps) {
  const snapshot = target.kind === "snapshot";
  const mig = useQuery(migrationQueryOptions(target));
  const [tool, setTool] = useState(savedTool);
  const [name, setName] = useState(() => migrationName(there, snapshot));
  const [at] = useState(() => new Date());
  const slug = fileSlug(name) || "migration";
  const files = mig.data ? migrationFiles(tool, slug, { here, there, provider, snapshot, at }, mig.data) : [];

  function save() {
    localStorage.setItem(TOOL_KEY, tool);
    for (const f of files) download(f.name, f.text);
    onClose();
  }

  return (
    <Popover.Root open onOpenChange={(open) => !open && onClose()}>
      <Popover.Portal>
        <Popover.Positioner anchor={anchor} sideOffset={6} align="end" collisionPadding={8} className="z-50 outline-none">
          <Popover.Popup className={cx(POPUP, "max-h-(--available-height) w-[min(24rem,calc(100vw-1rem))] overflow-y-auto overscroll-contain p-3")}>
            <Popover.Title className="text-body font-semibold">Download as a migration</Popover.Title>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                if (files.length) save();
              }}>
              <span id="migration-tool" className="mt-2.5 mb-1 block text-label font-medium text-fg-muted">
                Tool
              </span>
              <RadioGroup aria-labelledby="migration-tool" value={tool} onValueChange={(v) => setTool(v as MigrationTool)} className="grid gap-0.5">
                {MIGRATION_TOOLS.map((t) => (
                  <label key={t.id} className="grid cursor-pointer grid-cols-[1rem_1fr] items-start gap-2 rounded-control px-2 py-1.5 hover:bg-hover has-data-checked:bg-hover">
                    <Radio.Root
                      value={t.id}
                      className="mt-0.5 grid size-3.5 place-items-center rounded-full border-[1.5px] border-line-strong focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent data-checked:border-accent-fill">
                      <Radio.Indicator className="size-1.5 rounded-full bg-accent-fill" />
                    </Radio.Root>
                    <span>
                      <span className="block text-body font-medium text-fg">{t.label}</span>
                      <span className="block text-label text-fg-subtle">{t.shape}</span>
                    </span>
                  </label>
                ))}
              </RadioGroup>
              <label htmlFor="migration-name" className="mt-2.5 mb-1.5 block text-label font-medium text-fg-muted">
                Name
              </label>
              <Input id="migration-name" name="migration-name" autoComplete="off" spellCheck={false} value={name} onChange={(e) => setName(e.target.value)} className="font-mono" />
              {mig.isPending && (
                <p role="status" className="mt-2 flex items-center gap-2 text-label text-fg-muted">
                  <Loader2 aria-hidden className="size-3.5 motion-safe:animate-spin" />
                  Writing the down SQL…
                </p>
              )}
              {mig.isError && (
                <p role="alert" className="mt-2 flex items-start gap-2 text-label text-danger">
                  <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
                  Couldn&apos;t write the down SQL: {mig.error instanceof Error ? mig.error.message : String(mig.error)}
                </p>
              )}
              {mig.data && (
                <>
                  <ul aria-label="Files" className="mt-2 grid gap-0.5">
                    {files.map((f) => (
                      <li key={f.name} translate="no" className="flex min-w-0 items-center gap-1.5 font-mono text-label text-fg">
                        <FileText aria-hidden className="size-3.5 shrink-0 text-fg-subtle" />
                        <span className="[overflow-wrap:anywhere]">{f.name}</span>
                      </li>
                    ))}
                  </ul>
                  <Popover.Description className="mt-2 text-label text-pretty text-fg-muted">
                    Up is the SQL shown. Down undoes it: <span className="tabular-nums">{plural(mig.data.down.statements, "statement")}</span>.
                    {mig.data.up.deletes.length > 0 && " What up deletes comes back empty."}
                  </Popover.Description>
                  {mig.data.down.skipped.length > 0 && (
                    <p className="mt-2 flex items-start gap-2 rounded-control bg-warn-tint px-2.5 py-1.5 text-label text-warn">
                      <AlertTriangle aria-hidden className="mt-0.5 size-3.5 shrink-0" />
                      Down can&apos;t change {plural(mig.data.down.skipped.length, "thing")} in place; {mig.data.down.skipped.length === 1 ? "it's" : "they're"} noted at the top of the down
                      {files.length > 1 ? " file" : " section"}.
                    </p>
                  )}
                </>
              )}
              <div className="mt-3 flex justify-end gap-2">
                <Button type="button" size="sm" variant="ghost" onClick={onClose}>
                  Cancel
                </Button>
                <Button type="submit" size="sm" variant="primary" disabled={!files.length}>
                  <Download aria-hidden />
                  Download
                </Button>
              </div>
            </form>
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  );
}
