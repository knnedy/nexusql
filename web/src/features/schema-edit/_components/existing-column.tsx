"use client";

import { Trash2, Undo2 } from "lucide-react";
import { useState, type ReactNode } from "react";
import { cx } from "@/shared/lib/cx";
import type { EditingInfo, TableEditing } from "@/shared/types/editing";
import type { Field, Relation, Table } from "@/shared/types/schema";
import { IconButton } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Select } from "@/shared/ui/select";
import { defaultChanged, keyChanged, KIND_LABELS, type ColumnDraft, type ExistingRow, type KeyTarget } from "../lib/columns";
import { CHANGED, COLUMN_ROW, DefaultControl, KeyMenu, keyLabel, ROW_BOX } from "./column-controls";

interface RowProps {
  row: ExistingRow;
  field: Field;
  editing?: TableEditing;
  onChange: (next: Partial<ExistingRow>) => void;
}

/** An existing column whose type, Required, default and key change in place; each change says what it was. */
export function EditableColumn({ row, field, info, targets, editing, onChange }: RowProps & { info: EditingInfo; targets: KeyTarget[] }) {
  const [why, setWhy] = useState(false);
  const locked = editing?.locked[row.name];
  const renamed = row.draft.trim() !== row.name;
  const pointing = [...new Set(editing?.pointedToBy.filter((p) => p.to.includes(row.name)).map((p) => p.table))];
  const fixed = row.references ? "A reference takes the type of the key it points to." : pointing.length ? `${pointing.join(", ")} ${pointing.length > 1 ? "point" : "points"} to it, so its type stays theirs.` : undefined;
  const setNull = row.references?.onDelete === "SET NULL";
  const draft: ColumnDraft = { id: 0, name: row.name, kind: row.kind || row.was.kind, required: row.required, default: row.default, key: row.unique ? "unique" : "", references: row.references };
  const types = [{ value: "keep", label: "keep", detail: field.nativeType }, ...(fixed ? [] : info.types.filter((t) => t.kind !== "auto_number").map((t) => ({ value: t.kind, label: KIND_LABELS[t.kind], detail: t.type })))];
  const cell = (placement: string, children: ReactNode) => (
    <div inert={row.deleted} className={cx("min-w-0", placement, row.deleted && "opacity-45")}>
      {children}
    </div>
  );

  return (
    <div data-row className={cx(COLUMN_ROW, ROW_BOX, "items-start")}>
      <div className="min-w-0">
        <Input
          aria-label={`Name of ${row.name}`}
          autoComplete="off"
          spellCheck={false}
          value={row.draft}
          disabled={row.deleted}
          onChange={(e) => onChange({ draft: e.target.value })}
          className={cx("font-mono", row.deleted && "line-through")}
          wrapperClassName={cx("w-full", renamed && CHANGED, row.deleted && "opacity-45")}
        />
        {renamed && <WasLine>was {row.name}</WasLine>}
        {row.deleted && <Deleted className="mt-1 inline-block" />}
      </div>
      {cell(
        "max-sm:col-span-2 max-sm:row-start-2",
        <>
          <div title={fixed}>
            <Select aria-label={`Type of ${row.name}`} items={types} value={row.kind || "keep"} disabled={!!fixed} onValueChange={(v) => onChange({ kind: v === "keep" ? "" : (v as ExistingRow["kind"]) })} className={cx("w-full", row.kind && CHANGED)} />
          </div>
          {row.kind && <WasLine>was {field.nativeType}</WasLine>}
        </>,
      )}
      {cell(
        "max-sm:row-start-4",
        <>
          <label title={setNull && !row.required ? "A reference that sets null on delete needs a nullable column." : undefined} className="flex h-7.5 cursor-pointer items-center gap-1.5 text-label text-fg-muted has-disabled:cursor-default">
            <input
              type="checkbox"
              aria-label={`${row.name} is required`}
              checked={row.required}
              disabled={setNull && !row.required}
              onChange={(e) => onChange({ required: e.target.checked })}
              className={cx("size-3.75 cursor-pointer accent-accent-fill disabled:cursor-default pointer-coarse:size-5", row.required !== row.was.required && "rounded-xs ring-2 ring-accent-tint")}
            />
            Required
          </label>
          {row.required !== row.was.required && <WasLine>was {row.was.required ? "required" : "nullable"}</WasLine>}
        </>,
      )}
      {cell(
        "max-sm:col-span-2 max-sm:row-start-3",
        <>
          <DefaultControl col={draft} onChange={(d) => onChange({ default: d.default })} changed={defaultChanged(row)} />
          {defaultChanged(row) && <WasLine>was {field.defaultValue ?? "none"}</WasLine>}
        </>,
      )}
      {cell(
        "max-sm:col-span-2 max-sm:row-start-5",
        <>
          <KeyMenu
            col={draft}
            targets={targets}
            primary={false}
            changed={keyChanged(row)}
            onChange={(d) => onChange({ unique: d.key === "unique", references: d.references, required: d.required, kind: d.references ? "" : row.kind })}
          />
          {keyChanged(row) && <WasLine>was {keyLabel(!!row.was.unique, row.was.references)}</WasLine>}
        </>,
      )}
      <RowAction row={row} locked={locked} ready={!!editing} onChange={onChange} onWhy={() => setWhy(true)} />
      <div aria-live="polite" className="col-span-full empty:hidden">
        {why && locked && <p className="text-label text-fg-muted">{locked}</p>}
      </div>
    </div>
  );
}

/** An existing column as text: its name to change, and delete or keep. For keys, and databases that can't change columns in place. */
export function FactsColumn({ row, field, table, relations, editing, onChange }: RowProps & { table: Table; relations: Relation[] }) {
  const [why, setWhy] = useState(false);
  const locked = editing?.locked[row.name];
  const renamed = row.draft.trim() !== row.name;
  const ref = relations.find((r) => r.sourceTable === table.name && r.sourceFields.length === 1 && r.sourceField === field.name);
  const key = field.isPrimaryKey ? "primary key" : ref ? `→ ${ref.targetTable}.${ref.targetField}` : table.unique?.some((u) => u.length === 1 && u[0] === field.name) ? "unique" : "";
  const facts = [field.nativeType, field.nullable ? "nullable" : "required", field.defaultValue ?? "none"];
  const dim = row.deleted ? "opacity-45" : "";

  return (
    <div data-row className={cx(COLUMN_ROW, ROW_BOX)}>
      <div className="flex min-w-0 items-center gap-1.5">
        <Input
          aria-label={`Name of ${row.name}`}
          autoComplete="off"
          spellCheck={false}
          value={row.draft}
          disabled={row.deleted}
          onChange={(e) => onChange({ draft: e.target.value })}
          className={cx("font-mono", row.deleted && "line-through")}
          wrapperClassName={cx("w-full", renamed && "border-accent", dim)}
        />
      </div>
      <span translate="no" className={cx("truncate font-mono text-label text-fg-muted max-sm:hidden", dim)}>
        {field.nativeType}
      </span>
      <span className={cx("text-label text-fg-muted max-sm:hidden", dim)}>{facts[1]}</span>
      <span translate="no" className={cx("truncate font-mono text-label text-fg-muted max-sm:hidden", dim)}>
        {facts[2]}
      </span>
      <span className="flex min-w-0 items-center gap-1.5 max-sm:hidden">
        {key && (
          <span translate="no" className={cx("truncate rounded-control px-1.5 py-0.5 font-mono text-label", dim, key === "primary key" ? "bg-accent-tint text-accent" : key.startsWith("→") ? "bg-relation-tint text-relation" : "border border-line text-fg-muted")}>
            {key}
          </span>
        )}
        {renamed && <Was name={row.name} className="min-w-0" />}
        {row.deleted && <Deleted />}
      </span>
      <RowAction row={row} locked={locked} ready={!!editing} onChange={onChange} onWhy={() => setWhy(true)} />
      <p className="col-span-full flex min-w-0 items-center gap-1.5 text-label text-fg-subtle sm:hidden">
        <span translate="no" className={cx("truncate font-mono", dim)}>
          {[...facts, key].filter(Boolean).join(" · ")}
        </span>
        {renamed && <Was name={row.name} className="shrink-0" />}
        {row.deleted && <Deleted />}
      </p>
      <div aria-live="polite" className="col-span-full empty:hidden">
        {why && locked && <p className="text-label text-fg-muted">{locked}</p>}
      </div>
    </div>
  );
}

function RowAction({ row, locked, ready, onChange, onWhy }: { row: ExistingRow; locked?: string; ready: boolean; onChange: RowProps["onChange"]; onWhy: () => void }) {
  const place = "max-sm:col-start-2 max-sm:row-start-1";
  if (row.deleted) {
    return (
      <IconButton label={`Keep ${row.name}`} size="sm" onClick={() => onChange({ deleted: false })} className={place}>
        <Undo2 aria-hidden />
      </IconButton>
    );
  }
  if (locked) {
    return (
      <IconButton label={`Can't delete ${row.name}: ${locked}`} size="sm" aria-disabled onClick={onWhy} className={cx("cursor-not-allowed opacity-40", place)}>
        <Trash2 aria-hidden />
      </IconButton>
    );
  }
  return (
    <IconButton label={`Delete ${row.name}`} size="sm" disabled={!ready} onClick={() => onChange({ deleted: true, draft: row.name })} className={place}>
      <Trash2 aria-hidden />
    </IconButton>
  );
}

/** What a changed control held before, under it. */
export function WasLine({ children }: { children: ReactNode }) {
  return (
    <span translate="no" className="mt-0.5 block truncate text-caption font-medium text-accent">
      {children}
    </span>
  );
}

function Was({ name, className }: { name: string; className?: string }) {
  return (
    <span translate="no" className={cx("truncate rounded-sm bg-accent-tint px-1.5 font-sans text-label whitespace-nowrap text-accent", className)}>
      was {name}
    </span>
  );
}

function Deleted({ className }: { className?: string }) {
  return <span className={cx("shrink-0 rounded-sm bg-danger-tint px-1.5 text-label text-danger", className)}>deleted</span>;
}
