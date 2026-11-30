"use client";

import { ArrowRight, Loader2 } from "lucide-react";
import { Button } from "@/shared/ui/button";
import { useConnect } from "../hooks/use-connect";

const NAME = "Sample bookshop";

// Five of the sample's tables and the keys between them, drawn like the diagram's cards.
const TABLES = [
  { name: "authors", x: 10, y: 14, rows: 2 },
  { name: "publishers", x: 10, y: 92, rows: 2 },
  { name: "books", x: 152, y: 41, rows: 4, chosen: true },
  { name: "reviews", x: 294, y: 14, rows: 2 },
  { name: "order_items", x: 294, y: 92, rows: 2 },
];
const LINKS = ["M106 36 H129 V63 H152", "M106 114 H129 V83 H152", "M294 36 H271 V63 H248", "M294 114 H271 V83 H248"];
const W = 96;
const HEADER = 18;
const ROW = 10;

function SchemaSketch() {
  return (
    <svg viewBox="0 0 400 150" aria-hidden className="h-full w-full">
      <g fill="none" stroke="var(--nx-relation-line)" strokeWidth="1.25" strokeLinejoin="round">
        {LINKS.map((d) => (
          <path key={d} d={d} />
        ))}
      </g>
      {TABLES.map((t) => {
        const h = HEADER + t.rows * ROW + 6;
        return (
          <g key={t.name}>
            <rect x={t.x} y={t.y} width={W} height={h} rx="5" fill="var(--nx-panel)" stroke={t.chosen ? "var(--nx-accent-line)" : "var(--nx-line-strong)"} />
            <rect x={t.x + 1} y={t.y + 1} width={W - 2} height={HEADER - 1} rx="4" fill="var(--nx-sunk)" />
            <line x1={t.x} x2={t.x + W} y1={t.y + HEADER} y2={t.y + HEADER} stroke="var(--nx-line)" />
            <text x={t.x + 7} y={t.y + 12.5} fontSize="10" fontFamily="var(--font-mono), monospace" fill={t.chosen ? "var(--nx-fg)" : "var(--nx-fg-muted)"}>
              {t.name}
            </text>
            {Array.from({ length: t.rows }, (_, i) => (
              <rect key={i} x={t.x + 7} y={t.y + HEADER + 7 + i * ROW} width={i % 2 ? 40 : 56} height="3" rx="1.5" fill="var(--nx-line-strong)" />
            ))}
          </g>
        );
      })}
    </svg>
  );
}

/** First visit: open a made-up bookshop to see NexusQL without a database of your own. */
export function SampleCard() {
  const sample = useConnect();
  return (
    <section aria-labelledby="sample-heading" className="min-w-0 overflow-hidden rounded-panel border border-line-strong bg-panel shadow-card">
      <div className="h-38 border-b border-line bg-sunk bg-[radial-gradient(var(--nx-grid-dot)_1px,transparent_1px)] bg-size-[14px_14px] px-4 py-3">
        <SchemaSketch />
      </div>
      <div className="grid gap-2.5 p-5">
        <h2 id="sample-heading" className="text-subheading font-semibold">
          No database to hand?
        </h2>
        <p className="text-body text-fg-muted">Explore a made-up bookshop: authors, books, stores, orders and reviews, with keys between them and rows to browse.</p>
        {/* The Go side seeds sample.RowsPerTable rows. */}
        <p className="text-label text-fg-subtle">12 tables · 12 keys · 40 rows each · a SQLite file on this machine</p>
        <div className="mt-1.5">
          <Button onClick={() => sample.mutate({ sample: true, name: NAME })} disabled={sample.isPending}>
            {sample.isPending ? <Loader2 aria-hidden className="animate-spin" /> : null}
            {sample.isPending ? "Building the sample…" : "Explore the sample"}
            {!sample.isPending && <ArrowRight aria-hidden />}
          </Button>
        </div>
        {sample.isError && (
          <p role="alert" className="text-label text-danger">
            {sample.error instanceof Error ? sample.error.message : "Could not open the sample."}
          </p>
        )}
      </div>
    </section>
  );
}

/** Once there are projects: the sample as one line under the form. */
export function SampleLink() {
  const sample = useConnect();
  return (
    <p className="mt-3 px-0.5 text-label text-fg-subtle">
      Or{" "}
      <button
        type="button"
        onClick={() => sample.mutate({ sample: true, name: NAME })}
        disabled={sample.isPending}
        className="cursor-pointer rounded-sm text-fg-muted underline decoration-line-strong underline-offset-3 hover:text-fg hover:decoration-fg-subtle focus-visible:outline-2 focus-visible:outline-accent disabled:cursor-wait">
        {sample.isPending ? "opening the sample bookshop…" : "open the sample bookshop"}
      </button>
      .
      {sample.isError && (
        <span role="alert" className="mt-1 block text-danger">
          {sample.error instanceof Error ? sample.error.message : "Could not open the sample."}
        </span>
      )}
    </p>
  );
}
