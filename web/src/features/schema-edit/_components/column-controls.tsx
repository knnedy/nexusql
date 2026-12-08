"use client";

import { Check, ChevronDown, Trash2 } from "lucide-react";
import type { ReactNode } from "react";
import { cx } from "@/shared/lib/cx";
import type { ColumnKind, EditingInfo } from "@/shared/types/editing";
import { IconButton } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { Menu, MenuContent, MenuGroup, MenuItem, MenuSeparator } from "@/shared/ui/menu";
import { Select } from "@/shared/ui/select";
import { KIND_LABELS, ON_DELETE, withKey, withKind, withReference, type ColumnDraft, type KeyTarget } from "../lib/columns";

const who = (c: ColumnDraft) => c.name.trim() || "the new column";
const FIELD = "w-full";
/** Outlines a control whose value differs from the column's. */
export const CHANGED = "border-accent! ring-2 ring-accent-tint";

/** The column's type: portable names, each with what it becomes here; a reference follows its key. */
export function TypeSelect({ col, info, onChange, noAuto }: { col: ColumnDraft; info: EditingInfo; onChange: (c: ColumnDraft) => void; noAuto?: boolean }) {
  if (col.references) {
    return (
      <div className="flex h-7.5 min-w-0 items-center gap-2 rounded-control border border-line bg-sunk px-2.5 text-body text-fg-muted" title="A reference takes the type of the key it points to">
        <span className="truncate">Same as key</span>
      </div>
    );
  }
  const items = info.types
    .filter((t) => !(noAuto && t.kind === "auto_number"))
    .map((t) => ({ value: t.kind, label: KIND_LABELS[t.kind], detail: t.type }));
  return <Select aria-label={`Type of ${who(col)}`} items={items} value={col.kind} onValueChange={(k) => onChange(withKind(col, k as ColumnKind))} className={FIELD} />;
}

/** The default: a typed value, true or false, the current time, or none. */
export function DefaultControl({ col, onChange, timeDefault = true, changed }: { col: ColumnDraft; onChange: (c: ColumnDraft) => void; timeDefault?: boolean; changed?: boolean }) {
  const label = `Default of ${who(col)}`;
  const field = cx(FIELD, changed && CHANGED);
  if (col.kind === "auto_number" && !col.references) {
    return <Input aria-label={label} value="numbered" readOnly disabled wrapperClassName={FIELD} />;
  }
  const choose = (items: { value: string; label: string }[], value: string, set: (v: string) => ColumnDraft) => (
    <Select aria-label={label} items={items} value={value} onValueChange={(v) => onChange(set(v))} className={field} />
  );
  if (col.kind === "boolean" && !col.references) {
    const value = col.default.kind === "value" ? col.default.value : "none";
    return choose(
      [
        { value: "none", label: "none" },
        { value: "true", label: "true" },
        { value: "false", label: "false" },
      ],
      value,
      (v) => ({ ...col, default: v === "none" ? { kind: "none", value: "" } : { kind: "value", value: v } }),
    );
  }
  if (col.kind === "datetime" && !col.references && timeDefault) {
    return choose(
      [
        { value: "none", label: "none" },
        { value: "now", label: "current time" },
      ],
      col.default.kind === "now" ? "now" : "none",
      (v) => ({ ...col, default: { kind: v === "now" ? "now" : "none", value: "" } }),
    );
  }
  return (
    <Input
      aria-label={label}
      placeholder="none"
      autoComplete="off"
      spellCheck={false}
      value={col.default.kind === "value" ? col.default.value : ""}
      onChange={(e) => onChange({ ...col, default: e.target.value ? { kind: "value", value: e.target.value } : { kind: "none", value: "" } })}
      className="font-mono"
      wrapperClassName={field}
    />
  );
}

function Tag({ tone, children }: { tone?: "key" | "ref"; children: ReactNode }) {
  return (
    <span
      className={cx(
        "inline-flex h-5.5 shrink-0 items-center rounded-md border px-1.5 font-mono text-caption whitespace-nowrap",
        tone === "key" && "border-accent/40 bg-accent-tint text-accent",
        tone === "ref" && "border-transparent bg-relation-tint text-relation",
        !tone && "border-line text-fg-muted",
      )}>
      {children}
    </span>
  );
}

const SHORT_DELETE: Record<string, string> = { CASCADE: "delete with it", "SET NULL": "set null" };

/** A column's key in words: → table.column (and what a delete there does), unique, or no key. */
export function keyLabel(unique: boolean, ref: ColumnDraft["references"]): string {
  if (ref) return `→ ${ref.table}.${ref.column}${SHORT_DELETE[ref.onDelete] ? ` · ${SHORT_DELETE[ref.onDelete]}` : ""}`;
  return unique ? "unique" : "no key";
}
const tick = (on: boolean) => <Check aria-hidden className={on ? "text-accent!" : "invisible"} />;

/** Primary key, unique, or a reference to another table's key and what a delete there does. */
export function KeyMenu({
  col,
  targets,
  onChange,
  primary = true,
  unique = true,
  changed,
}: {
  col: ColumnDraft;
  targets: KeyTarget[];
  onChange: (c: ColumnDraft) => void;
  /** Offered: Add column cannot add a primary key, and some databases no unique column. */
  primary?: boolean;
  unique?: boolean;
  changed?: boolean;
}) {
  const ref = col.references;
  const shown = ref ? (
    <>
      <Tag tone="ref">
        → {ref.table}.{ref.column}
      </Tag>
      {SHORT_DELETE[ref.onDelete] && <Tag>{SHORT_DELETE[ref.onDelete]}</Tag>}
    </>
  ) : col.key === "primary" ? (
    <Tag tone="key">primary key</Tag>
  ) : col.key === "unique" ? (
    <Tag>unique</Tag>
  ) : (
    <span className="text-fg-muted">none</span>
  );
  const label = ref ? `references ${ref.table}.${ref.column}` : col.key ? `${col.key === "primary" ? "primary key" : "unique"}` : "none";
  return (
    <Menu.Root>
      <Menu.Trigger
        aria-label={`Key of ${who(col)}: ${label}`}
        className={cx(
          "flex h-7.5 w-full min-w-0 cursor-pointer items-center gap-1.5 overflow-hidden rounded-control border border-line-strong bg-panel pr-1.5 pl-2 text-body hover:border-fg-subtle focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent data-popup-open:border-fg-subtle",
          changed && CHANGED,
        )}>
        <span translate="no" className="flex min-w-0 items-center gap-1.5 overflow-hidden">
          {shown}
        </span>
        <ChevronDown aria-hidden className="ml-auto size-3.5 shrink-0 text-fg-subtle" />
      </Menu.Trigger>
      <MenuContent className="max-h-80 w-72 overflow-y-auto">
        <MenuGroup label="Key">
          <MenuItem icon={tick(!ref && !col.key)} onClick={() => onChange(withReference(withKey(col, ""), null))}>
            none
          </MenuItem>
          {primary && (
            <MenuItem icon={tick(col.key === "primary")} onClick={() => onChange(withKey(col, "primary"))}>
              Primary key
            </MenuItem>
          )}
          <MenuItem icon={tick(col.key === "unique")} disabled={!unique} onClick={() => onChange(withKey(col, "unique"))}>
            Unique{!unique && <span className="ml-2 text-label text-fg-subtle">not on this database</span>}
          </MenuItem>
        </MenuGroup>
        {targets.length > 0 && (
          <>
            <MenuSeparator />
            <MenuGroup label="References">
              {targets.map((t) => (
                <MenuItem key={`${t.table}.${t.column}`} icon={tick(ref?.table === t.table && ref.column === t.column)} onClick={() => onChange(withReference(col, t, ref?.onDelete))}>
                  <span className="flex min-w-0 items-baseline gap-3">
                    <span translate="no" className="truncate font-mono text-label">
                      {t.table}
                    </span>
                    <span translate="no" className="ml-auto shrink-0 font-mono text-caption text-fg-subtle">
                      {t.column} · {t.type}
                    </span>
                  </span>
                </MenuItem>
              ))}
            </MenuGroup>
          </>
        )}
        {ref && (
          <>
            <MenuSeparator />
            <MenuGroup label="When the row it points to is deleted">
              {ON_DELETE.map((o) => (
                <MenuItem
                  key={o.value}
                  icon={tick(ref.onDelete === o.value)}
                  disabled={o.value === "SET NULL" && col.required}
                  onClick={() => onChange({ ...col, references: { ...ref, onDelete: o.value } })}>
                  {o.label}
                  {o.value === "SET NULL" && col.required && <span className="ml-2 text-label text-fg-subtle">needs a nullable column</span>}
                </MenuItem>
              ))}
            </MenuGroup>
          </>
        )}
      </MenuContent>
    </Menu.Root>
  );
}

// name, type, required, default, key, action; one card per column on phones
export const COLUMN_ROW = "grid grid-cols-[minmax(0,1.15fr)_minmax(0,1.3fr)_5.5rem_minmax(0,0.9fr)_minmax(0,1.65fr)_1.75rem] items-center gap-2 max-sm:grid-cols-[minmax(0,1fr)_1.75rem] max-sm:gap-1.5";
export const ROW_BOX = "border-b border-line px-3 py-2 max-sm:m-2 max-sm:rounded-panel max-sm:border max-sm:p-2.5";

/** A column to create: every control, and remove (off without onRemove). */
export function NewColumnRow({
  col,
  label,
  info,
  targets,
  onChange,
  onRemove,
  forExisting = false,
  className,
}: {
  col: ColumnDraft;
  /** Names the row in accessible labels: "column 2". */
  label: string;
  info: EditingInfo;
  targets: KeyTarget[];
  onChange: (c: ColumnDraft) => void;
  onRemove?: () => void;
  /** Added to a table that exists: no auto number or primary key, and the add limits apply. */
  forExisting?: boolean;
  className?: string;
}) {
  return (
    <div data-row className={cx(COLUMN_ROW, ROW_BOX, className)}>
      <Input
        aria-label={`Name of ${label}`}
        autoComplete="off"
        spellCheck={false}
        value={col.name}
        placeholder="column_name"
        onChange={(e) => onChange({ ...col, name: e.target.value })}
        className="font-mono"
        wrapperClassName="w-full"
      />
      <div className="max-sm:col-span-2 max-sm:row-start-2">
        <TypeSelect col={col} info={info} onChange={onChange} noAuto={forExisting} />
      </div>
      <label className="flex cursor-pointer items-center gap-1.5 text-label text-fg-muted max-sm:row-start-4">
        <input
          type="checkbox"
          checked={col.required}
          disabled={col.key === "primary"}
          onChange={(e) => onChange({ ...col, required: e.target.checked })}
          className="size-3.75 cursor-pointer accent-accent-fill disabled:cursor-default pointer-coarse:size-5"
        />
        Required
      </label>
      <div className="max-sm:col-span-2 max-sm:row-start-3">
        <DefaultControl col={col} onChange={onChange} timeDefault={!forExisting || info.add.timeDefault} />
      </div>
      <div className="max-sm:col-span-2 max-sm:row-start-5">
        <KeyMenu col={col} targets={targets} onChange={onChange} primary={!forExisting} unique={!forExisting || info.add.unique} />
      </div>
      <IconButton label={`Remove ${col.name.trim() ? `column ${col.name.trim()}` : label}`} size="sm" disabled={!onRemove} onClick={onRemove} className="max-sm:col-start-2 max-sm:row-start-1">
        <Trash2 aria-hidden />
      </IconButton>
    </div>
  );
}
