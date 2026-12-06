"use client";

import { useMemo, useState, type ReactNode, type Ref } from "react";
import { ArrowLeft, ArrowRight, Eye, PanelLeftClose, PanelLeftOpen, Search, Table2 } from "lucide-react";
import { cx } from "@/shared/lib/cx";
import { describeRows, formatRows, rowShare } from "@/shared/lib/row-count";
import type { Relation, RowCount, RowCounts, Table, View } from "@/shared/types/schema";
import { IconButton } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Skeleton } from "@/shared/ui/surface";
import { linkedTables } from "@/shared/lib/linked-tables";
import { viewReads } from "@/shared/lib/view-reads";

interface TablesSidebarProps {
  tables: Table[];
  /** Listed after the tables; they have no row counts, as counting runs their query. */
  views?: View[];
  relations: Relation[];
  /** The schema is still on its way: no count, no "no tables". */
  loading?: boolean;
  /** Arrives after the list; a table without one shows no count. */
  counts?: RowCounts;
  selected: string | null;
  onSelect: (table: string) => void;
  collapsed: boolean;
  onToggle: () => void;
  /** Tools pinned under the list. */
  footer?: ReactNode;
  /** The filter field, for the / shortcut. */
  filterRef?: Ref<HTMLInputElement>;
}

const ROW =
  "grid w-full cursor-pointer grid-cols-[1rem_minmax(0,1fr)_auto] items-center gap-x-2 rounded-control px-2 py-1.5 text-left text-body " +
  "hover:bg-hover focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent";

function Size({ count, max, on }: { count: RowCount | undefined; max: number; on?: boolean }) {
  if (!count) return <span />;
  return (
    <span title={describeRows(count)} className="flex items-center gap-1.5 text-label font-normal text-fg-subtle tabular-nums">
      <span aria-hidden>{formatRows(count)}</span>
      <span className="sr-only">, {describeRows(count)}</span>
      <span aria-hidden className="block h-1 w-7 overflow-hidden rounded-xs bg-line">
        <span className={cx("block h-full", on ? "bg-accent" : "bg-fg-subtle/55")} style={{ width: `${rowShare(count, max)}%` }} />
      </span>
    </span>
  );
}

/** Every table, led by those linked to the selected one; filter with the field at the top. */
export function TablesSidebar({ tables, views = [], relations, loading, counts, selected, onSelect, collapsed, onToggle, footer, filterRef }: TablesSidebarProps) {
  const [query, setQuery] = useState("");
  const q = query.trim().toLowerCase();
  const match = (name: string) => !q || name.toLowerCase().includes(q);

  const linked = useMemo(() => (selected ? linkedTables(selected, relations) : []), [selected, relations]);
  const sorted = useMemo(() => [...tables].sort((a, b) => a.name.localeCompare(b.name)), [tables]);
  const shownLinked = linked.filter((l) => match(l.table));
  const shownAll = sorted.filter((t) => match(t.name));
  const viewNames = useMemo(() => new Set(views.map((v) => v.name)), [views]);
  const shownViews = useMemo(() => [...views].sort((a, b) => a.name.localeCompare(b.name)), [views]).filter((v) => match(v.name));
  const selectedView = views.find((v) => v.name === selected);
  const reads = useMemo(
    () => (selectedView ? viewReads(selectedView.name, selectedView.definition, [...tables.map((t) => t.name), ...viewNames]) : []),
    [selectedView, tables, viewNames],
  );
  const shownReads = reads.filter(match);
  const largest = useMemo(() => Math.max(0, ...Object.values(counts ?? {}).map((c) => c.rows)), [counts]);

  if (collapsed) {
    return (
      <aside aria-label="Tables" className="row-span-3 flex flex-col items-center border-r border-line-strong bg-panel pt-2">
        <IconButton label="Show tables" onClick={onToggle}>
          <PanelLeftOpen aria-hidden />
        </IconButton>
      </aside>
    );
  }

  return (
    <aside aria-label="Tables" className="row-span-3 flex min-h-0 flex-1 flex-col border-r border-line-strong bg-panel">
      <div className="flex h-12 shrink-0 items-center gap-2 border-b border-line pr-2 pl-4">
        <span className="text-body font-semibold">Tables</span>
        {!loading && <span className="text-label text-fg-subtle tabular-nums">{tables.length}</span>}
        <IconButton label="Hide tables" onClick={onToggle} className="ml-auto">
          <PanelLeftClose aria-hidden />
        </IconButton>
      </div>
      <div className="shrink-0 px-2.5 pt-2.5 pb-1">
        <Input ref={filterRef} aria-label="Filter tables" placeholder="Filter tables" value={query} onChange={(e) => setQuery(e.target.value)} leading={<Search aria-hidden />} />
      </div>
      {loading ? (
        <div role="status" className="flex flex-1 flex-col gap-2.5 px-4 pt-4">
          <span className="sr-only">Loading tables…</span>
          {["w-7/10", "w-11/20", "w-4/5", "w-3/5", "w-9/20", "w-3/4"].map((w) => (
            <Skeleton key={w} className={cx("h-3.5", w)} />
          ))}
        </div>
      ) : (
        <nav className="relative min-h-0 flex-1 overflow-y-auto overscroll-contain px-2 pb-3">
          {shownLinked.length > 0 && (
            <section aria-label={`Linked to ${selected}`}>
              <h2 className="mx-2 mt-3 mb-1 flex text-label font-medium text-fg-subtle">
                <span className="min-w-0 truncate">Linked to {selected}</span>
                <span className="ml-auto pl-2 font-normal tabular-nums">{shownLinked.length}</span>
              </h2>
              {shownLinked.map((l) => (
                <button
                  key={l.key}
                  type="button"
                  onClick={() => onSelect(l.table)}
                  title={l.direction === "out" ? `${selected} points to ${l.table}` : `${l.table} points to ${selected}`}
                  className={ROW}>
                  {l.direction === "out" ? (
                    <ArrowRight aria-label="points to" className="size-3.5 text-relation" />
                  ) : (
                    <ArrowLeft aria-label="pointed to by" className="size-3.5 text-relation" />
                  )}
                  <span translate="no" className="truncate">{l.table}</span>
                  <Size count={counts?.[l.table]} max={largest} />
                  <span className="col-span-2 col-start-2 truncate font-mono text-caption text-fg-subtle">{l.via}</span>
                </button>
              ))}
            </section>
          )}
          {shownReads.length > 0 && (
            <section aria-label={`${selected} reads`}>
              <h2 className="mx-2 mt-3 mb-1 flex text-label font-medium text-fg-subtle">
                <span className="min-w-0 truncate">{selected} reads</span>
                <span className="ml-auto pl-2 font-normal tabular-nums">{shownReads.length}</span>
              </h2>
              {shownReads.map((name) => {
                const Icon = viewNames.has(name) ? Eye : Table2;
                return (
                  <button key={name} type="button" onClick={() => onSelect(name)} className={ROW}>
                    <Icon aria-hidden className="size-3.5 text-fg-subtle" />
                    <span translate="no" className="truncate">{name}</span>
                    <Size count={counts?.[name]} max={largest} />
                  </button>
                );
              })}
            </section>
          )}
          <section aria-label="All tables">
            <h2 className="mx-2 mt-3 mb-1 flex text-label font-medium text-fg-subtle">
              All tables
              <span className="ml-auto font-normal tabular-nums">{shownAll.length}</span>
            </h2>
            {shownAll.map((t) => {
              const on = t.name === selected;
              return (
                <button
                  key={t.name}
                  type="button"
                  aria-current={on ? "true" : undefined}
                  onClick={() => onSelect(t.name)}
                  className={cx(ROW, on && "bg-accent-tint font-semibold hover:bg-accent-tint")}>
                  <Table2 aria-hidden className={cx("size-3.5", on ? "text-accent" : "text-fg-subtle")} />
                  <span translate="no" className="truncate">{t.name}</span>
                  <Size count={counts?.[t.name]} max={largest} on={on} />
                </button>
              );
            })}
            {shownAll.length === 0 && (
              <p className="px-2 py-4 text-label text-fg-subtle">{q ? `No table matches “${query.trim()}”.` : "This database has no tables yet."}</p>
            )}
          </section>
          {shownViews.length > 0 && (
            <section aria-label="Views">
              <h2 className="mx-2 mt-3 mb-1 flex text-label font-medium text-fg-subtle">
                Views
                <span className="ml-auto font-normal tabular-nums">{shownViews.length}</span>
              </h2>
              {shownViews.map((v) => {
                const on = v.name === selected;
                return (
                  <button
                    key={v.name}
                    type="button"
                    aria-current={on ? "true" : undefined}
                    onClick={() => onSelect(v.name)}
                    className={cx(ROW, on && "bg-accent-tint font-semibold hover:bg-accent-tint")}>
                    <Eye aria-hidden className={cx("size-3.5", on ? "text-accent" : "text-fg-subtle")} />
                    <span translate="no" className="truncate">{v.name}</span>
                    <span />
                  </button>
                );
              })}
            </section>
          )}
        </nav>
      )}
      {footer && <div className="flex flex-col gap-0.5 border-t border-line p-2">{footer}</div>}
    </aside>
  );
}
