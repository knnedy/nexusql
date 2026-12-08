"use client";

import { Plus, Trash2, Undo2, X } from "lucide-react";
import { useState } from "react";
import { cx } from "@/shared/lib/cx";
import { Button, IconButton } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Select } from "@/shared/ui/select";
import { indexName, newIndex, type IndexDraft } from "../lib/columns";

// name, columns, unique, action; a card per index on phones
const INDEX_ROW = "grid grid-cols-[minmax(0,1.3fr)_minmax(0,2fr)_5.5rem_1.75rem] items-center gap-2 max-sm:grid-cols-[minmax(0,1fr)_1.75rem] max-sm:gap-1.5";
const ROW = "border-b border-line px-3 py-2 max-sm:m-2 max-sm:rounded-panel max-sm:border max-sm:p-2.5";

/** A new index's name follows its columns until one is typed. */
export function renamed(table: string, i: IndexDraft, next: Partial<IndexDraft>): IndexDraft {
  const out = { ...i, ...next };
  return out.named ? out : { ...out, name: out.columns.length ? indexName(table, out.columns, out.unique) : "" };
}

/** The table's indexes and unique keys over several columns: drop one, or add one on columns in order. */
export function IndexList({ table, indexes, columns, locked, ready, onChange }: { table: string; indexes: IndexDraft[]; columns: string[]; locked?: Record<string, string>; ready: boolean; onChange: (next: IndexDraft[]) => void }) {
  const set = (id: number, next: Partial<IndexDraft> | null) => onChange(next ? indexes.map((i) => (i.id === id ? renamed(table, i, next) : i)) : indexes.filter((i) => i.id !== id));
  let n = 0;
  return (
    <section aria-labelledby="indexes-heading" className="mt-5">
      <h3 id="indexes-heading" className="mb-2 flex items-baseline gap-2 text-body font-semibold">
        Indexes <span className="text-label font-normal text-fg-subtle tabular-nums">{indexes.length}</span>
      </h3>
      <div className="rounded-panel border border-line">
        {indexes.length > 0 && (
          <div className={cx(INDEX_ROW, "h-8 border-b border-line px-3 text-label font-medium text-fg-muted max-sm:hidden")} aria-hidden>
            <span>Name</span>
            <span>Columns</span>
            <span>Unique</span>
            <span />
          </div>
        )}
        {indexes.map((i) =>
          i.existing ? (
            <ExistingIndex key={i.id} index={i} locked={locked?.[i.existing]} ready={ready} onChange={(next) => set(i.id, next)} />
          ) : (
            <NewIndex key={i.id} index={i} label={`new index ${++n}`} columns={columns} onChange={(next) => set(i.id, next)} />
          ),
        )}
        <Button variant="ghost" size="sm" onClick={() => onChange([...indexes, newIndex()])} className="m-1.5">
          <Plus aria-hidden />
          Add index
        </Button>
      </div>
    </section>
  );
}

function ExistingIndex({ index, locked, ready, onChange }: { index: IndexDraft; locked?: string; ready: boolean; onChange: (next: Partial<IndexDraft>) => void }) {
  const [why, setWhy] = useState(false);
  const name = index.existing as string;
  const dim = index.deleted && "opacity-45 line-through";
  return (
    <div className={cx(INDEX_ROW, ROW)}>
      <span translate="no" className={cx("truncate font-mono text-label", dim)}>
        {name}
      </span>
      <span translate="no" className={cx("flex min-w-0 flex-wrap gap-1 max-sm:col-span-2 max-sm:row-start-2", dim)}>
        {index.chips.map((c) => (
          <Chip key={c}>{c}</Chip>
        ))}
      </span>
      <span className={cx("text-label text-fg-muted max-sm:row-start-3", dim)}>{index.unique ? "unique" : ""}</span>
      {index.deleted ? (
        <IconButton label={`Keep index ${name}`} size="sm" onClick={() => onChange({ deleted: false })} className="max-sm:col-start-2 max-sm:row-start-1">
          <Undo2 aria-hidden />
        </IconButton>
      ) : locked ? (
        <IconButton label={`Can't drop ${name}: ${locked}`} size="sm" aria-disabled onClick={() => setWhy(true)} className="cursor-not-allowed opacity-40 max-sm:col-start-2 max-sm:row-start-1">
          <Trash2 aria-hidden />
        </IconButton>
      ) : (
        <IconButton label={`Delete index ${name}`} size="sm" disabled={!ready} onClick={() => onChange({ deleted: true })} className="max-sm:col-start-2 max-sm:row-start-1">
          <Trash2 aria-hidden />
        </IconButton>
      )}
      <div aria-live="polite" className="col-span-full empty:hidden">
        {why && locked && <p className="text-label text-fg-muted">{locked}</p>}
      </div>
    </div>
  );
}

function NewIndex({ index, label, columns, onChange }: { index: IndexDraft; label: string; columns: string[]; onChange: (next: Partial<IndexDraft> | null) => void }) {
  const left = columns.filter((c) => !index.columns.includes(c));
  return (
    <div className={cx(INDEX_ROW, ROW, "bg-relation-tint/40")}>
      <Input
        aria-label={`Name of ${label}`}
        autoComplete="off"
        spellCheck={false}
        value={index.name}
        placeholder="index_name"
        onChange={(e) => onChange({ name: e.target.value, named: true })}
        className="font-mono"
        wrapperClassName="w-full"
      />
      <div className="flex min-w-0 flex-wrap items-center gap-1 max-sm:col-span-2 max-sm:row-start-2">
        {index.columns.map((c) => (
          <Chip key={c}>
            {c}
            <button
              type="button"
              aria-label={`Remove ${c} from ${label}`}
              onClick={() => onChange({ columns: index.columns.filter((x) => x !== c) })}
              className="-mr-0.5 grid size-4.5 cursor-pointer place-items-center rounded-sm text-fg-subtle hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent pointer-coarse:size-6">
              <X aria-hidden className="size-3" />
            </button>
          </Chip>
        ))}
        {left.length > 0 && (
          <Select
            aria-label={`Add a column to ${label}`}
            items={left.map((c) => ({ value: c, label: c }))}
            value=""
            placeholder="+ column"
            onValueChange={(c) => onChange({ columns: [...index.columns, c] })}
            className="h-6 min-w-0 border-dashed font-mono text-caption"
          />
        )}
      </div>
      <label className="flex cursor-pointer items-center gap-1.5 text-label text-fg-muted max-sm:row-start-3">
        <input
          type="checkbox"
          aria-label={`${label[0].toUpperCase()}${label.slice(1)} is unique`}
          checked={index.unique}
          onChange={(e) => onChange({ unique: e.target.checked })}
          className="size-3.75 cursor-pointer accent-accent-fill pointer-coarse:size-5"
        />
        Unique
      </label>
      <IconButton label={`Remove ${label}`} size="sm" onClick={() => onChange(null)} className="max-sm:col-start-2 max-sm:row-start-1">
        <X aria-hidden />
      </IconButton>
    </div>
  );
}

function Chip({ children }: { children: React.ReactNode }) {
  return <span className="inline-flex h-6 max-w-full items-center gap-1 truncate rounded-md border border-line bg-panel px-1.5 font-mono text-caption">{children}</span>;
}
