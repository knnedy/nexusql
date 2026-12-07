"use client";

import { useMutation } from "@tanstack/react-query";
import { ArrowRight, FileText, Loader2, TriangleAlert, Upload, X } from "lucide-react";
import { useState, type DragEvent } from "react";
import { api } from "@/shared/api/client";
import { cx } from "@/shared/lib/cx";
import type { CsvPreview } from "@/shared/types/rows";
import type { Field } from "@/shared/types/schema";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Select } from "@/shared/ui/select";
import { DELIMITERS, importTargets, sampleOf, unfedRequired } from "../lib/csv-import";

const rows = (n: number) => (n === 1 ? "1 row" : `${n.toLocaleString()} rows`);

/** Adds a CSV file's rows to a table: choose the file, match its columns, import all or none. */
export function ImportCsvDialog({
  table,
  fields,
  onClose,
  onImported,
}: {
  table: string;
  fields: Field[];
  onClose: () => void;
  onImported: (count: number) => void;
}) {
  const [file, setFile] = useState<File | null>(null);
  const [preview, setPreview] = useState<CsvPreview | null>(null);
  const [columns, setColumns] = useState<string[]>([]);
  const [dragging, setDragging] = useState(false);
  const read = useMutation({
    mutationFn: ({ f, delimiter }: { f: File; delimiter: string }) => api.previewCsv(table, f, delimiter),
    onSuccess: (p) => {
      setPreview(p);
      setColumns(p.columns);
    },
  });
  const load = useMutation({
    mutationFn: () => api.importCsv(table, file!, { delimiter: preview!.delimiter, columns }),
    onSuccess: (res) => onImported(res.imported),
  });

  function choose(f: File | undefined) {
    if (!f) return;
    setFile(f);
    load.reset();
    read.mutate({ f, delimiter: "" });
  }
  function onDrop(e: DragEvent) {
    e.preventDefault();
    setDragging(false);
    choose(e.dataTransfer.files[0]);
  }
  // A column goes to one place: choosing it again moves it.
  function target(i: number, name: string) {
    load.reset();
    setColumns((cs) => cs.map((c, j) => (j === i ? name : name && c === name ? "" : c)));
  }

  const targets = importTargets(fields);
  const items = [{ value: "", label: "Skip" }, ...targets.map((f) => ({ value: f.name, label: f.name }))];
  const unfed = preview ? unfedRequired(fields, columns) : [];
  const chosen = columns.some(Boolean);
  const readError = read.error instanceof Error ? read.error.message : null;
  const loadError = load.error instanceof Error ? load.error.message : null;

  return (
    <Dialog.Root open onOpenChange={(open) => !open && onClose()}>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-50 bg-black/40 transition-opacity duration-200 ease-out-strong data-ending-style:opacity-0 data-starting-style:opacity-0" />
        <Dialog.Popup className="fixed top-1/2 left-1/2 z-50 grid max-h-[85vh] w-[min(45rem,calc(100vw-2rem))] -translate-x-1/2 -translate-y-1/2 grid-rows-[auto_auto_minmax(0,1fr)_auto] overflow-hidden rounded-panel border border-line-strong bg-raised text-body text-fg shadow-float outline-none transition-[transform,opacity] duration-200 ease-out-strong data-ending-style:scale-97 data-ending-style:opacity-0 data-starting-style:scale-97 data-starting-style:opacity-0 max-sm:inset-2 max-sm:max-h-none max-sm:w-auto max-sm:translate-x-0 max-sm:translate-y-0">
          <div className="flex items-center gap-3 border-b border-line px-5 py-3.5">
            <Dialog.Title className="min-w-0 flex-1 truncate text-subheading font-semibold">
              Import CSV into <span translate="no">{table}</span>
            </Dialog.Title>
            <Dialog.Close aria-label="Close" className="-mr-1.5 grid size-7 cursor-pointer place-items-center rounded-control text-fg-subtle hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent">
              <X size={16} aria-hidden />
            </Dialog.Close>
          </div>

          {preview && file ? (
            <div className="flex flex-wrap items-center gap-x-2.5 gap-y-2 border-b border-line px-5 py-2.5">
              <span translate="no" className="flex min-w-0 items-center gap-1.5 font-mono text-label font-medium">
                <FileText size={14} aria-hidden className="shrink-0 text-fg-subtle" />
                <span className="truncate">{file.name}</span>
              </span>
              <span className="text-label text-fg-subtle tabular-nums">{rows(preview.rows)}</span>
              <span className="flex-1" />
              <span className="text-label text-fg-subtle max-sm:basis-full max-sm:-mb-1">Separated by</span>
              <Select
                aria-label="Separated by"
                className="w-32 max-sm:flex-1"
                value={preview.delimiter}
                onValueChange={(d) => read.mutate({ f: file, delimiter: d })}
                items={DELIMITERS}
              />
              <label className="inline-flex h-7.5 cursor-pointer items-center rounded-control px-2.5 text-body font-medium text-fg-muted hover:bg-hover hover:text-fg has-focus-visible:outline-2 has-focus-visible:outline-accent">
                Choose another file
                <input type="file" accept=".csv,.tsv,.txt,text/csv" className="sr-only" onChange={(e) => {
                    choose(e.target.files?.[0]);
                    e.target.value = ""; // so choosing the same file again reads it again
                  }}
                />
              </label>
            </div>
          ) : (
            <p className="px-5 pt-3 text-body text-fg-muted">
              Rows from the file are added to <span translate="no" className="font-mono font-medium text-fg">{table}</span>; nothing already there changes.
            </p>
          )}

          <div className="min-h-0 overflow-y-auto overscroll-contain">
            {preview ? (
              <ul aria-label="CSV columns">
                <li aria-hidden className="sticky top-0 grid grid-cols-[minmax(0,1fr)_1.25rem_15rem] gap-3 bg-raised px-5 pt-2.5 pb-1.5 text-caption font-medium text-fg-subtle max-sm:hidden">
                  <span>CSV column</span>
                  <span />
                  <span>Goes to</span>
                </li>
                {preview.headers.map((h, i) => (
                  <li key={i} className="grid grid-cols-[minmax(0,1fr)_1.25rem_15rem] items-center gap-3 border-t border-line px-5 py-2 max-sm:grid-cols-1 max-sm:gap-1.5">
                    <div className="min-w-0">
                      <div translate="no" className="truncate font-mono text-label font-medium">
                        {h || `Column ${i + 1}`}
                      </div>
                      <div className="truncate text-caption text-fg-subtle">{sampleOf(preview.sample, i)}</div>
                    </div>
                    <ArrowRight size={14} aria-hidden className="text-fg-subtle max-sm:hidden" />
                    <Select
                      aria-label={`Column for ${h || `CSV column ${i + 1}`}`}
                      className={cx("w-full", columns[i] ? "font-mono" : "text-fg-subtle")}
                      value={columns[i] ?? ""}
                      onValueChange={(v) => target(i, v)}
                      items={items}
                    />
                  </li>
                ))}
              </ul>
            ) : (
              <label
                onDragOver={(e) => {
                  e.preventDefault();
                  setDragging(true);
                }}
                onDragLeave={() => setDragging(false)}
                onDrop={onDrop}
                className={cx(
                  "mx-5 my-3 grid cursor-pointer place-items-center gap-2 rounded-card border-[1.5px] border-dashed px-5 py-9 text-center has-focus-visible:outline-2 has-focus-visible:outline-accent",
                  dragging ? "border-accent bg-accent-tint" : "border-line-strong bg-sunk hover:border-fg-subtle",
                )}>
                {read.isPending ? <Loader2 size={24} aria-hidden className="text-fg-subtle motion-safe:animate-spin" /> : <Upload size={24} aria-hidden className="text-fg-subtle" />}
                <span className="text-title font-semibold">{read.isPending ? "Reading the file…" : "Drop a CSV file here"}</span>
                <span className="text-label text-fg-subtle">
                  or <span className="underline underline-offset-2">choose one</span> · up to 64 MiB · the first row names the columns
                </span>
                <input type="file" accept=".csv,.tsv,.txt,text/csv" className="sr-only" onChange={(e) => {
                    choose(e.target.files?.[0]);
                    e.target.value = ""; // so choosing the same file again reads it again
                  }}
                />
              </label>
            )}
          </div>

          <div className="border-t border-line">
            {(readError || loadError || unfed.length > 0) && (
              <p
                role={readError || loadError ? "alert" : undefined}
                className={cx(
                  "mx-5 mt-3 flex items-start gap-2 rounded-card px-2.5 py-2 text-label",
                  readError || loadError ? "bg-danger-tint text-danger" : "bg-warn-tint text-warn",
                )}>
                <TriangleAlert size={14} aria-hidden className="mt-0.5 shrink-0" />
                <span className="min-w-0 break-words">
                  {readError ??
                    (loadError ? (
                      `${loadError}. Nothing was imported.`
                    ) : (
                      <>
                        <span translate="no" className="font-mono font-medium">
                          {unfed.join(", ")}
                        </span>{" "}
                        {unfed.length === 1 ? "is" : "are"} required and no CSV column goes to {unfed.length === 1 ? "it" : "them"}, so the database will refuse every row.
                      </>
                    ))}
                </span>
              </p>
            )}
            <div className="flex flex-wrap items-center justify-end gap-2 px-5 py-3">
              {preview && <span className="mr-auto text-label text-fg-subtle max-sm:basis-full">Empty cells become NULL. All {rows(preview.rows)} go in, or none do.</span>}
              <Dialog.Close render={<Button size="sm" variant="ghost" />}>Cancel</Dialog.Close>
              {preview && (
                <Button size="sm" variant="primary" disabled={!chosen || load.isPending || read.isPending} onClick={() => load.mutate()}>
                  {load.isPending ? <Loader2 aria-hidden className="motion-safe:animate-spin" /> : <Upload aria-hidden />}
                  {load.isPending ? "Importing…" : `Import ${rows(preview.rows)}`}
                </Button>
              )}
            </div>
          </div>
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
