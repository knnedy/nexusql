"use client";

import { useEffect, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useTheme } from "next-themes";
import { codeToHtml } from "shiki";
import { AlertTriangle, Check, Copy, Download, Loader2, WrapText } from "lucide-react";
import { useDiagramImage, type ImageOptions } from "@/features/canvas";
import { imageName } from "@/shared/lib/image-name";
import type { ExportFormat } from "@/shared/types/health";
import { DUMP_PREVIEW_ROWS, dumpPreviewQueryOptions, exportFormatsQueryOptions, exportQueryOptions } from "@/shared/hooks/use-export";
import { rowCountsQueryOptions } from "@/shared/hooks/use-row-counts";
import { api } from "@/shared/api/client";
import { studioSession } from "@/shared/lib/session-storage";
import { cx } from "@/shared/lib/cx";
import { Button } from "@/shared/ui/button";
import { Segmented } from "@/shared/ui/segmented";
import { Select } from "@/shared/ui/select";
import { Skeleton } from "@/shared/ui/surface";
import { useToast } from "@/shared/ui/toast";
import type { SchemaResponse } from "@/shared/types/schema";
import { groupFormats } from "../lib/format-groups";
import { exportTables, linkedTables, pickTables, type Include } from "../lib/scope";
import { FormatIcon, formatTint } from "./format-icon";

// Mermaid's default maxTextSize and maxEdges: past either, renderers refuse the diagram.
const MERMAID_MAX_TEXT = 50_000;
const MERMAID_MAX_EDGES = 500;
const MERMAID_RELATION = /^\s*\S+ \S*(?:--|\.\.)\S* \S+ : /;

function mermaidTooLarge(text: string): boolean {
  if (text.length > MERMAID_MAX_TEXT) return true;
  let edges = 0;
  for (const line of text.split("\n")) {
    if (MERMAID_RELATION.test(line) && ++edges > MERMAID_MAX_EDGES) return true;
  }
  return false;
}

// Line numbers count shiki's line spans; wrapped lines keep one number.
const NUMBERED =
  "[&_code]:[counter-reset:line] [&_.line]:before:mr-4 [&_.line]:before:inline-block [&_.line]:before:w-8 [&_.line]:before:text-right [&_.line]:before:text-fg-subtle [&_.line]:before:content-[counter(line)] [&_.line]:before:[counter-increment:line] [&_.line]:before:select-none";

// The light code theme is drawn for white; on the sunk ground its greys fall under 4.5:1.
function Code({ code, lang, wrap }: { code: string; lang: string; wrap: boolean }) {
  const [html, setHtml] = useState("");
  const { resolvedTheme } = useTheme();
  useEffect(() => {
    const theme = resolvedTheme === "dark" ? "github-dark-default" : "github-light-default";
    // An unknown language keeps the plain text below.
    codeToHtml(code, { lang, theme }).then(setHtml, () => setHtml(""));
  }, [code, lang, resolvedTheme]);

  const frame = "min-h-0 flex-1 overflow-auto bg-panel dark:bg-sunk font-mono text-label leading-relaxed select-text";
  // Focusable, so the keyboard can scroll it.
  const region = { tabIndex: 0, role: "region", "aria-label": "Code", translate: "no" } as const;
  if (!html) return <pre {...region} className={cx(frame, "p-4 text-fg", wrap ? "whitespace-pre-wrap break-words" : "whitespace-pre")}>{code}</pre>;
  return (
    <div
      {...region}
      className={cx(frame, NUMBERED, "[&>pre]:min-h-full [&>pre]:p-4 [&>pre]:bg-transparent!", wrap && "[&>pre]:whitespace-pre-wrap [&>pre]:break-words")}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}

function download(text: string, filename: string) {
  const url = URL.createObjectURL(new Blob([text], { type: "text/plain" }));
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}

function save(url: string, filename: string) {
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
}

// The diagram as a picture sits with the text diagrams, drawn here rather than by the server.
const IMAGE: ExportFormat = { id: "png", label: "Diagram image", description: "PNG of the diagram", language: "", filename: "" };

// The rows as SQL, streamed by the server; listed after the DDL.
const DATA: ExportFormat = { id: "data", label: "SQL data", description: "The rows as INSERT statements", language: "sql", filename: "data.sql" };

const plural = (n: number, one: string) => `${n.toLocaleString("en")} ${one}${n === 1 ? "" : "s"}`;

interface ExportViewProps {
  format: string | null;
  onFormatChange: (id: string) => void;
  schema: SchemaResponse | undefined;
  /** The table chosen in the workspace; Include can narrow to it. */
  table: string | null;
  include: Include;
  onIncludeChange: (include: Include) => void;
}

/** The schema as code: pick a format on the left, read, copy or save it on the right. */
export function ExportView({ format, onFormatChange, schema, table, include, onIncludeChange }: ExportViewProps) {
  const toast = useToast();
  const provider = studioSession.provider() ?? "postgres";
  const { data: formats = [] } = useQuery(exportFormatsQueryOptions());
  const listed = useMemo(() => (formats.length ? [IMAGE, ...formats.flatMap((f) => (f.id === "sql" ? [f, DATA] : [f]))] : []), [formats]);
  const chosen = listed.find((f) => f.id === format) ?? formats[0];
  const isImage = chosen?.id === IMAGE.id;
  const isData = chosen?.id === DATA.id;
  const [withSchema, setWithSchema] = useState(false);
  const relations = useMemo(() => schema?.relations ?? [], [schema]);
  const known = !!table && !!schema?.tables.some((t) => t.name === table);
  const scope = known ? include : "all";
  const tables = useMemo(() => exportTables(scope, table, relations), [scope, table, relations]);
  const rendered = useQuery(exportQueryOptions(chosen?.id ?? null, !!chosen && !isImage && !isData, tables));
  const dumped = useQuery(dumpPreviewQueryOptions(tables, withSchema, isData));
  const { isLoading, isError, refetch } = isData ? dumped : rendered;
  const counts = useQuery({ ...rowCountsQueryOptions(), enabled: isData }).data?.counts;
  const [imageOptions, setImageOptions] = useState<ImageOptions>({ regions: true, transparent: false });
  const drawn = useMemo(() => schema && pickTables(schema, tables), [schema, tables]);
  const image = useDiagramImage(drawn, provider, imageOptions, isImage);
  const filename = isImage ? imageName(studioSession.projectName(), scope, table) : (chosen?.filename ?? "");
  const [copied, setCopied] = useState(false);
  const [wrap, setWrap] = useState(false);
  const text = (isData ? dumped.data : rendered.data?.schema) ?? "";
  const lines = text ? text.replace(/\n$/, "").split("\n").length : 0;
  const tableCount = tables.length || (schema?.tables.length ?? 0);
  const linked = table ? linkedTables(table, relations).length : 0;
  const rowTotal = isData && counts ? rowsIn(counts, tables.length ? tables : (schema?.tables.map((t) => t.name) ?? [])) : null;
  const options: [Include, string][] = [
    ["all", `All ${plural(schema?.tables.length ?? 0, "table")}`],
    ["table", `${table} only`],
    ["linked", `${table} and its ${plural(linked, "linked table")}`],
  ];

  async function copy() {
    try {
      if (isImage && image.png) {
        const blob = await (await fetch(image.png.url)).blob();
        await navigator.clipboard.write([new ClipboardItem({ "image/png": blob })]);
      } else {
        await navigator.clipboard.writeText(text);
      }
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
    } catch {
      toast({ title: "Could not copy", description: "This browser blocked the clipboard. Use Download instead.", tone: "danger" });
    }
  }

  const canSave = isImage ? !!image.png : !!text;

  return (
    <div className="grid h-full min-h-0 grid-cols-[15rem_minmax(0,1fr)] bg-ground max-sm:grid-cols-1">
      <nav aria-label="Export formats" className="min-h-0 overflow-y-auto border-r border-line bg-panel p-2 max-sm:hidden">
        {groupFormats(listed).map((g) => (
          <div key={g.label} role="group" aria-label={g.label} className="mb-3">
            <p className="px-2 pt-1 pb-1.5 text-caption font-medium text-fg-subtle">{g.label}</p>
            {g.formats.map((f) => (
              <button
                key={f.id}
                type="button"
                aria-current={f.id === chosen?.id || undefined}
                onClick={() => onFormatChange(f.id)}
                className={cx(
                  "flex w-full cursor-pointer items-center gap-2.5 rounded-control px-2 py-1.5 text-left transition-colors duration-150",
                  f.id === chosen?.id ? "bg-accent-tint text-fg" : "text-fg-muted hover:bg-hover hover:text-fg",
                )}>
                <span className={cx("flex size-6 shrink-0 items-center justify-center rounded-md", formatTint(f.id, provider))}>
                  <FormatIcon id={f.id} provider={provider} size={13} />
                </span>
                <span className="min-w-0">
                  <span className="block truncate text-body font-medium">{f.label}</span>
                  <span className="block truncate text-caption text-fg-subtle">{f.description}</span>
                </span>
              </button>
            ))}
          </div>
        ))}
      </nav>

      <section aria-label={chosen?.label ?? "Export"} className="flex min-h-0 flex-col">
        {/* A phone has no room for the list: the formats become one select. */}
        <div className="border-b border-line bg-panel px-3 py-2 sm:hidden">
          <Select
            aria-label="Export format"
            className="w-full"
            value={chosen?.id ?? null}
            onValueChange={onFormatChange}
            items={listed.map((f) => ({ value: f.id, label: f.label }))}
          />
        </div>
        {chosen && (
          <header className="flex items-center gap-3 border-b border-line px-4 py-2">
            <div className="mr-auto min-w-0">
              <h2 className="truncate font-mono text-body font-medium text-fg" translate="no" title={filename}>{filename}</h2>
              <p className="truncate text-caption text-fg-subtle tabular-nums">
                {plural(tableCount, "table")}
                {isImage
                  ? image.png && ` · ${image.png.width.toLocaleString("en")} × ${image.png.height.toLocaleString("en")} px`
                  : isData
                    ? rowTotal && ` · ${rowTotal.about ? "about " : ""}${plural(rowTotal.rows, "row")}`
                    : text && ` · ${plural(lines, "line")}`}
              </p>
            </div>
            {!isImage && (
              <Button size="sm" variant="ghost" aria-pressed={wrap} className="aria-pressed:bg-accent-tint aria-pressed:text-accent" onClick={() => setWrap((w) => !w)}>
                <WrapText aria-hidden />
                <span className="max-sm:sr-only">Wrap lines</span>
              </Button>
            )}
            <Button size="sm" variant="ghost" onClick={copy} disabled={!canSave} className={cx(copied && "text-relation hover:text-relation")}>
              {copied ? <Check aria-hidden /> : <Copy aria-hidden />}
              <span className="max-sm:sr-only">{copied ? "Copied" : isImage ? "Copy image" : isData ? "Copy preview" : "Copy"}</span>
            </Button>
            <span className="sr-only" aria-live="polite">
              {copied ? "Copied to the clipboard" : ""}
            </span>
            <Button
              size="sm"
              variant="primary"
              aria-label={`Download ${filename}`}
              disabled={!canSave}
              onClick={() => {
                if (isImage && image.png) save(image.png.url, filename);
                else if (isData) save(api.dump.url({ tables, schema: withSchema, download: true }), filename);
                else download(text, filename);
                // The rows stream in after the click; the browser shows when the file is whole.
                toast(isData ? { title: `Downloading ${filename}`, description: "Every row, read from the database now." } : { title: `Saved ${filename}`, tone: "success" });
              }}>
              <Download aria-hidden />
              <span className="max-sm:sr-only">Download</span>
            </Button>
          </header>
        )}

        {(known || isImage || isData) && (
          <div className="flex flex-wrap items-center gap-x-3 gap-y-2 border-b border-line px-4 py-2 text-label text-fg-muted">
            {isData && (
              <Segmented
                label="What the file holds"
                value={withSchema ? "schema" : "rows"}
                onChange={(v) => setWithSchema(v === "schema")}
                segments={[
                  { value: "rows", label: "Data only" },
                  { value: "schema", label: "Schema and data" },
                ]}
              />
            )}
            {known && <IncludeSwitch options={options} scope={scope} onChange={onIncludeChange} />}
            {isData ? (
              <span className="ml-auto text-caption text-fg-subtle">
                Preview: the first {DUMP_PREVIEW_ROWS} rows of each table. Download writes them all.
              </span>
            ) : (
              !isImage && scope !== "all" && <span className="ml-auto text-caption text-fg-subtle">Keys to tables left out become plain columns</span>
            )}
            {isImage && (
              <span className="ml-auto flex items-center gap-4">
                <Toggle checked={imageOptions.regions} onChange={(regions) => setImageOptions((o) => ({ ...o, regions }))}>
                  Group regions
                </Toggle>
                <Toggle checked={imageOptions.transparent} onChange={(transparent) => setImageOptions((o) => ({ ...o, transparent }))}>
                  Transparent background
                </Toggle>
              </span>
            )}
          </div>
        )}

        {chosen?.id === "mermaid" && mermaidTooLarge(text) && (
          <p role="note" className="mx-4 mt-3 flex items-start gap-2 rounded-control border border-warn/40 bg-warn-tint px-3 py-2 text-label text-fg">
            <AlertTriangle className="mt-px size-3.5 shrink-0 text-warn" aria-hidden />
            This diagram is too large for most Mermaid renderers (over {MERMAID_MAX_EDGES} relationships or{" "}
            {MERMAID_MAX_TEXT.toLocaleString("en")} characters). Use DBML, or the Diagram image, instead.
          </p>
        )}

        {isImage ? (
          <ImagePreview image={image} tables={tableCount} />
        ) : isLoading ? (
          <Skeleton className="m-4 flex-1" />
        ) : isError ? (
          <div role="alert" className="flex flex-wrap items-center gap-3 p-4 text-body text-danger">
            {isData ? "The rows could not be read." : "The server could not render this format."}
            <Button size="sm" onClick={() => refetch()}>
              Try again
            </Button>
          </div>
        ) : (
          chosen && <Code code={text} lang={chosen.language} wrap={wrap} />
        )}
        {image.stage}
      </section>
    </div>
  );
}

/** The rows in these tables; about when any count is an estimate. */
function rowsIn(counts: Record<string, { rows: number; kind: string }>, names: string[]): { rows: number; about: boolean } {
  let rows = 0;
  let about = false;
  for (const n of names) {
    const c = counts[n];
    if (!c) return { rows, about: true };
    rows += c.rows;
    about ||= c.kind !== "exact";
  }
  return { rows, about };
}

function IncludeSwitch({ options, scope, onChange }: { options: [Include, string][]; scope: Include; onChange: (include: Include) => void }) {
  return (
    <>
      <span aria-hidden>Include</span>
      <Segmented label="Include" value={scope} onChange={onChange} segments={options.map(([value, label]) => ({ value, label }))} />
    </>
  );
}

function Toggle({ checked, onChange, children }: { checked: boolean; onChange: (checked: boolean) => void; children: string }) {
  return (
    <label className="flex cursor-pointer items-center gap-1.5">
      <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} className="size-3.5 cursor-pointer accent-accent" />
      {children}
    </label>
  );
}

function ImagePreview({ image, tables }: { image: ReturnType<typeof useDiagramImage>; tables: number }) {
  if (image.empty) return <p className="p-4 text-body text-fg-muted">There are no tables to draw.</p>;
  if (image.failed) return <p className="p-4 text-body text-danger">The diagram could not be drawn. Try again, or save it from the Diagram view.</p>;
  if (!image.png) {
    return (
      <p role="status" className="flex flex-1 items-center justify-center gap-2.5 bg-sunk text-body text-fg-subtle">
        <Loader2 aria-hidden className="size-4 motion-safe:animate-spin" />
        Drawing the diagram…
      </p>
    );
  }
  return (
    <div className="grid min-h-0 flex-1 place-items-center overflow-auto bg-sunk p-6">
      {/* A data URL: next/image has nothing to optimise. */}
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={image.png.url}
        alt={`Diagram of ${plural(tables, "table")}`}
        width={image.png.width / 2}
        height={image.png.height / 2}
        className="h-auto max-h-full w-auto max-w-full rounded-card border border-line-strong object-contain shadow-card"
      />
    </div>
  );
}
