"use client";

import {
  columnResizingFeature,
  columnSizingFeature,
  columnVisibilityFeature,
  flexRender,
  tableFeatures,
  useTable,
  type ColumnDef,
  type Row,
} from "@tanstack/react-table";
import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type KeyboardEvent } from "react";
import { AlertCircle, ArrowDown, ArrowUp, ArrowUpRight, ChevronsUpDown, Lock, TableProperties, TriangleAlert } from "lucide-react";

import { useStudioStore } from "@/shared/store/studio-store";
import type { EnumType, Field, Relation } from "@/shared/types/schema";
import { cx } from "@/shared/lib/cx";
import { EmptyState } from "@/shared/ui/empty-state";
import { Skeleton } from "@/shared/ui/surface";
import { normalizeFieldType } from "@/shared/lib/utils";
import { editKey as cellKey, keyId, rowKey, type RowKey } from "../lib/row-key";
import { cellText, isUnchanged } from "../lib/cell";
import { columnWidths } from "../lib/column-width";

export interface PendingEdit {
  key: RowKey;
  column: string;
  newValue: string | null; // null writes SQL NULL
  originalValue: unknown;
  error?: string; // why the last save of this edit failed
}

export type CellEditPayload = PendingEdit;

interface DataGridProps {
  tableName: string;
  columns: string[];
  fields: Field[];
  enums: EnumType[];
  relations: Relation[];
  rows: Record<string, unknown>[];
  isLoading: boolean;
  isError: boolean;
  /** Why the rows failed to load, when the server said. */
  errorMessage?: string;
  /** Search or filters are narrowing the rows. */
  isFiltered?: boolean;
  sortCol: string;
  sortDir: "asc" | "desc";
  onSort: (col: string) => void;
  pendingEdits: Map<string, PendingEdit>;
  onCellEdit: (edit: CellEditPayload) => void;
  onNavigateFk: (
    targetTable: string,
    targetField: string,
    value: string,
  ) => void;
  columnVisibility: Record<string, boolean>;
  onColumnVisibilityChange: (visibility: Record<string, boolean>) => void;
  /** Why rows cannot be edited (e.g. a read-only connection); null when they can. */
  readOnlyReason: string | null;
  /** Rows picked for deleting, by keyId; absent where rows cannot be deleted. */
  selection?: { ids: Set<string>; onChange: (ids: Set<string>, keys: RowKey[]) => void };
  /** Rows just added, by keyId, shown highlighted. */
  added?: Set<string>;
}

const SELECT_WIDTH = 40;

// sizing must be registered before resizing, which builds on it
const MIN_WIDTH = 80; // px; narrower and the header loses its name

const features = tableFeatures({
  columnVisibilityFeature,
  columnSizingFeature,
  columnResizingFeature,
});
type GridRow = Record<string, unknown>;
type GridColumn = ColumnDef<typeof features, GridRow>;

const NULL_OPTION = "\u0000null"; // a value no enum or boolean option can have
const BOOLEAN_OPTIONS = ["true", "false"];
const NUMERIC_TYPES = new Set([
  "integer", "bigint", "smallint", "serial", "bigserial",
  "numeric", "real", "double precision",
]);

// Values read better in mono when their shape matters: times, ids, JSON, bytes.
const MONO_TYPES = new Set(["uuid", "date", "time", "timestamp", "timestamptz", "interval", "json", "jsonb", "bytea"]);

function formatCellValue(value: unknown): string {
  return cellText(value) ?? "null";
}

function Marker({ children, pending }: { children: string; pending: boolean }) {
  return <span className={cx("text-label italic", pending ? "font-medium text-accent" : "text-fg-subtle")}>{children}</span>;
}

const EDITOR = "h-7 rounded-control border border-accent bg-panel px-1.5 text-body text-fg outline-none ring-3 ring-accent-tint";

interface EditableCellProps {
  value: unknown;
  field: Field;
  options: string[] | null; // a picker instead of free text (enums, booleans)
  numeric: boolean;
  mono: boolean;
  isEnum: boolean;
  canEdit: boolean;
  isEditing: boolean;
  pending: PendingEdit | undefined;
  onStartEdit: () => void;
  onCommit: (next: string | null) => void;
  onCancel: () => void;
  onNavigate: (() => void) | null;
  rowIndex: number;
  column: string;
}

// The grid's current cell, by context: in the column defs it would remount every cell on each move.
const ActiveCell = createContext<{ row: number; column: string | undefined }>({ row: -1, column: undefined });

function EditableCell({
  value,
  field,
  options,
  numeric,
  mono,
  isEnum,
  canEdit,
  isEditing,
  pending,
  onStartEdit,
  onCommit,
  onCancel,
  onNavigate,
  rowIndex,
  column,
}: EditableCellProps) {
  const here = useContext(ActiveCell);
  const active = here.row === rowIndex && here.column === column;
  const current = pending ? pending.newValue : cellText(value);
  const [localValue, setLocalValue] = useState(current ?? "");
  const suppressBlurRef = useRef(false);

  if (isEditing) {
    if (options) {
      return (
        <select
          autoFocus
          defaultValue={current ?? NULL_OPTION}
          onChange={(e) =>
            onCommit(e.target.value === NULL_OPTION ? null : e.target.value)
          }
          onBlur={onCancel}
          className={cx(EDITOR, "w-full")}>
          {field.nullable && <option value={NULL_OPTION}>NULL</option>}
          {options.map((v) => (
            <option key={v} value={v}>
              {v}
            </option>
          ))}
        </select>
      );
    }

    return (
      <div className="flex items-center gap-1">
        <input
          aria-label={`Edit ${field.name}`}
          autoFocus
          value={localValue}
          onChange={(e) => setLocalValue(e.target.value)}
          onFocus={(e) => e.currentTarget.select()}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              suppressBlurRef.current = true;
              onCommit(localValue);
            } else if (e.key === "Escape") {
              suppressBlurRef.current = true;
              onCancel();
            }
          }}
          onBlur={() => {
            if (suppressBlurRef.current) {
              suppressBlurRef.current = false;
              return;
            }
            onCommit(localValue);
          }}
          className={cx(EDITOR, "min-w-0 flex-1", mono && "font-mono text-label", numeric && "text-right tabular-nums")}
        />
        {field.nullable && (
          <button
            type="button"
            aria-label="Set NULL"
            title="Set NULL"
            // keep focus in the input so its blur does not commit the text first
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => {
              suppressBlurRef.current = true;
              onCommit(null);
            }}
            className="h-7 shrink-0 cursor-pointer rounded-control border border-line-strong bg-panel px-1.5 font-mono text-caption font-semibold text-fg-muted hover:border-fg-subtle hover:text-fg focus-visible:outline-2 focus-visible:outline-accent">
            NULL
          </button>
        )}
      </div>
    );
  }

  const error = pending?.error;
  const title =
    typeof value === "object" && value !== null && !pending
      ? JSON.stringify(value, null, 2)
      : (current ?? undefined);

  return (
    <div
      onDoubleClick={canEdit ? onStartEdit : undefined}
      className={cx("group/cell flex min-w-0 items-center gap-1.5", numeric && "justify-end", canEdit && "cursor-text")}>
      {error ? (
        <AlertCircle size={13} className="shrink-0 text-danger" aria-label={`Save failed: ${error}`} role="img">
          <title>{`Save failed: ${error}`}</title>
        </AlertCircle>
      ) : (
        pending && <span className="size-1.5 shrink-0 rounded-full bg-accent-fill" title="Unsaved change" aria-hidden />
      )}
      {current === null ? (
        <Marker pending={!!pending}>null</Marker>
      ) : current === "" ? (
        <Marker pending={!!pending}>empty</Marker>
      ) : isEnum && !pending ? (
        <span title={title} className="inline-flex min-w-0 items-center gap-1.5 text-label text-fg-muted">
          <span aria-hidden className="size-1.75 shrink-0 rounded-xs bg-relation-line" />
          <span className="truncate">{current}</span>
        </span>
      ) : (
        <span
          title={title}
          className={cx(
            "block truncate",
            mono && "font-mono text-label",
            numeric && "tabular-nums",
            pending ? "font-medium text-accent" : field.isForeignKey ? "text-relation" : "text-fg",
          )}>
          {current}
        </span>
      )}
      {field.isForeignKey && onNavigate && (
        <button
          type="button"
          onClick={(e) => {
            e.stopPropagation();
            onNavigate();
          }}
          aria-label="Go to related row"
          title="Go to related row"
          tabIndex={active ? 0 : -1}
          className="grid size-5 shrink-0 cursor-pointer place-items-center rounded-sm text-relation opacity-0 group-hover/cell:opacity-100 hover:bg-relation-tint focus-visible:opacity-100 focus-visible:outline-2 focus-visible:outline-accent">
          <ArrowUpRight size={13} aria-hidden />
        </button>
      )}
    </div>
  );
}

function SortIcon({ active, dir }: { active: boolean; dir: "asc" | "desc" }) {
  if (!active) return <ChevronsUpDown size={12} aria-hidden className="shrink-0 text-fg-subtle opacity-0 group-hover/th:opacity-100" />;
  return dir === "asc" ? <ArrowUp size={12} aria-hidden className="shrink-0 text-accent" /> : <ArrowDown size={12} aria-hidden className="shrink-0 text-accent" />;
}

/** Name over a mono line: type, then PK or where the key points. */
function ColumnHeader({ field, target, numeric, sortCol, sortDir, onSort }: { field: Field; target: string | undefined; numeric: boolean; sortCol: string; sortDir: "asc" | "desc"; onSort: (col: string) => void }) {
  const active = sortCol === field.name;
  return (
    <button
      type="button"
      onClick={() => onSort(field.name)}
      aria-label={`Sort by ${field.name}`}
      className={cx("group/th flex w-full min-w-0 cursor-pointer flex-col py-1.5 text-left focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent", numeric && "items-end text-right")}>
      <span className={cx("flex max-w-full items-center gap-1", numeric && "flex-row-reverse")}>
        <span className={cx("truncate text-body font-medium", active ? "text-fg" : "text-fg-muted")}>{field.name}</span>
        <SortIcon active={active} dir={sortDir} />
      </span>
      <span className="mt-0.5 max-w-full truncate font-mono text-caption font-normal text-fg-subtle">
        {field.type}
        {field.isPrimaryKey && " · PK"}
        {field.generated && " · generated"}
        {target && <span className="text-relation"> · → {target}</span>}
      </span>
    </button>
  );
}

/** A cell can be edited unless it keys the row or the database computes it. */
const editable = (f: Field) => !f.isPrimaryKey && !f.generated;

export default function DataGrid({
  tableName,
  columns,
  fields,
  enums,
  relations,
  rows,
  isLoading,
  isError,
  errorMessage,
  isFiltered = false,
  sortCol,
  sortDir,
  onSort,
  pendingEdits,
  onCellEdit,
  onNavigateFk,
  columnVisibility,
  onColumnVisibilityChange,
  readOnlyReason,
  selection,
  added,
}: DataGridProps) {
  "use no memo";

  const provider = useStudioStore((s) => s.provider);
  const [editingCell, setEditingCell] = useState<{
    rowId: string;
    columnId: string;
  } | null>(null);
  // The one cell in the Tab order (ARIA grid pattern); arrows move it.
  const [activeCell, setActiveCell] = useState({ row: 0, col: 0 });
  const visibleColumns = columns.filter((c) => columnVisibility[c] !== false);
  const at = { row: Math.max(0, Math.min(activeCell.row, rows.length - 1)), col: Math.max(0, Math.min(activeCell.col, visibleColumns.length - 1)) };
  const activeColumn = visibleColumns[at.col];
  const gridRef = useRef<HTMLTableElement>(null);
  const focusPending = useRef(false);
  useEffect(() => {
    if (!focusPending.current) return;
    focusPending.current = false;
    // An editor closing leaves focus on the body; focus that went elsewhere stays there.
    const now = document.activeElement;
    if (now && now !== document.body && !gridRef.current?.contains(now)) return;
    gridRef.current?.querySelector<HTMLElement>(`[data-cell="${at.row}:${at.col}"]`)?.focus();
  });

  const fieldMap = useMemo(
    () => new Map(fields.map((f) => [f.name, f])),
    [fields],
  );

  const enumMap = useMemo(
    () => new Map(enums.map((e) => [e.name, e])),
    [enums],
  );

  const relationMap = useMemo(
    () =>
      new Map(
        relations
          // composite keys cannot be followed from one cell
          .filter((r) => r.sourceTable === tableName && r.sourceFields.length === 1)
          .map((r) => [r.sourceField, r]),
      ),
    [relations, tableName],
  );

  const hasPrimaryKey = useMemo(() => fields.some((f) => f.isPrimaryKey), [fields]);
  const lockedReason =
    readOnlyReason ??
    (hasPrimaryKey
      ? null
      : "This table has no primary key, so its rows cannot be edited.");

  const picking = selection && !lockedReason ? selection : null;
  const keyed = rows.map((row) => rowKey(fields, row));
  const pageIds = keyed.flatMap((k) => (k ? [keyId(k)] : []));
  const allPicked = !!picking && pageIds.length > 0 && pageIds.every((id) => picking.ids.has(id));
  const somePicked = !!picking && !allPicked && pageIds.some((id) => picking.ids.has(id));
  function pick(changes: [RowKey, boolean][]) {
    if (!picking) return;
    const ids = new Set(picking.ids);
    for (const [k, on] of changes) {
      if (on) ids.add(keyId(k));
      else ids.delete(keyId(k));
    }
    // Keys come from the rows shown; a selection never outlives its page.
    picking.onChange(ids, keyed.filter((k): k is RowKey => !!k && ids.has(keyId(k))));
  }

  const tableColumns = useMemo<GridColumn[]>(
    () =>
      columns.map((col): GridColumn => {
        const field = fieldMap.get(col);
        const enumType = field ? enumMap.get(field.type) : undefined;
        const canonical = field ? normalizeFieldType(field.type, provider) : null;
        const options = enumType
          ? enumType.values
          : canonical === "boolean"
            ? BOOLEAN_OPTIONS
            : null;
        const canEdit = !!field && !lockedReason && editable(field);
        const relation = relationMap.get(col);
        const numeric = !!canonical && NUMERIC_TYPES.has(canonical);
        return {
          accessorKey: col,
          header: () =>
            field ? (
              <ColumnHeader field={field} target={relation?.targetTable} numeric={numeric} sortCol={sortCol} sortDir={sortDir} onSort={onSort} />
            ) : (
              col
            ),
          minSize: MIN_WIDTH,
          cell: (info) => {
            if (!field) {
              return (
                <span className="font-mono text-label">{formatCellValue(info.getValue())}</span>
              );
            }

            const row: Row<typeof features, GridRow> = info.row;
            const isEditing =
              editingCell?.rowId === row.id && editingCell?.columnId === col;

            const key = rowKey(fields, row.original);
            const pending = key ? pendingEdits.get(cellKey(key, col)) : undefined;
            const cellValue = info.getValue();

            return (
              <EditableCell
                key={isEditing ? "editing" : "display"}
                value={cellValue}
                field={field}
                options={options}
                numeric={numeric}
                mono={!!canonical && MONO_TYPES.has(canonical)}
                isEnum={!!enumType}
                canEdit={canEdit}
                isEditing={isEditing}
                pending={pending}
                onStartEdit={() =>
                  setEditingCell({ rowId: row.id, columnId: col })
                }
                onCancel={() => {
                  focusPending.current = true;
                  setEditingCell(null);
                }}
                rowIndex={row.index}
                column={col}
                onCommit={(newValue) => {
                  focusPending.current = true;
                  setEditingCell(null);
                  const original = row.original[col];
                  if (!key || (!pending && isUnchanged(original, newValue))) {
                    return;
                  }
                  onCellEdit({ key, column: col, newValue, originalValue: original });
                }}
                onNavigate={
                  relation && cellText(cellValue) !== null
                    ? () =>
                        onNavigateFk(
                          relation.targetTable,
                          relation.targetField,
                          String(cellValue),
                        )
                    : null
                }
              />
            );
          },
        };
      }),
    [
      provider,
      columns,
      fieldMap,
      enumMap,
      relationMap,
      fields,
      lockedReason,
      sortCol,
      sortDir,
      onSort,
      editingCell,
      pendingEdits,
      onCellEdit,
      onNavigateFk,
    ],
  );

  // Widths start from each column's type and the view's width; a dragged width wins, per table.
  const [room, setRoom] = useState(0);
  const checkboxes = picking ? SELECT_WIDTH : 0; // their column comes out of the same room
  const scrollRef = useCallback((el: HTMLDivElement | null) => {
    if (!el) return;
    const observer = new ResizeObserver(() => setRoom(el.clientWidth));
    observer.observe(el);
    return () => observer.disconnect();
  }, []);
  const [dragged, setDragged] = useState<{ table: string; sizes: Record<string, number> }>({ table: tableName, sizes: {} });
  const userSizes = dragged.table === tableName ? dragged.sizes : {};
  const autoSizes = useMemo(
    () =>
      columnWidths(
        columns
          .filter((col) => columnVisibility[col] !== false)
          .map((col) => {
            const field = fieldMap.get(col);
            const target = relationMap.get(col)?.targetTable;
            const sub = field ? `${field.type}${field.isPrimaryKey ? " · PK" : ""}${field.generated ? " · generated" : ""}${target ? ` · → ${target}` : ""}` : "";
            return { name: col, type: field ? normalizeFieldType(field.type, provider) : null, sub };
          }),
        room - checkboxes,
      ),
    [columns, columnVisibility, fieldMap, relationMap, provider, room, checkboxes],
  );
  const columnSizing = { ...autoSizes, ...userSizes };

  const table = useTable({
    features,
    data: rows,
    columns: tableColumns,
    columnResizeMode: "onChange",
    enableColumnResizing: true,
    state: {
      columnVisibility,
      columnSizing,
    },
    onColumnSizingChange: (updater) => {
      const next = typeof updater === "function" ? updater(columnSizing) : updater;
      const changed = Object.fromEntries(Object.entries(next).filter(([col, w]) => w !== columnSizing[col]));
      setDragged({ table: tableName, sizes: { ...userSizes, ...changed } });
    },
    onColumnVisibilityChange: (updater) => {
      const next =
        typeof updater === "function" ? updater(columnVisibility) : updater;
      onColumnVisibilityChange(next);
    },
    defaultColumn: {
      minSize: MIN_WIDTH,
    },
  });

  function moveTo(row: number, col: number) {
    focusPending.current = true;
    setActiveCell({ row: Math.max(0, Math.min(row, rows.length - 1)), col: Math.max(0, Math.min(col, visibleColumns.length - 1)) });
  }
  function onGridKeyDown(e: KeyboardEvent<HTMLTableElement>) {
    if ((e.target as HTMLElement).getAttribute("role") !== "gridcell") return;
    const { row, col } = at;
    const lastRow = rows.length - 1, lastCol = visibleColumns.length - 1;
    const moves: Record<string, [number, number]> = {
      ArrowUp: [row - 1, col],
      ArrowDown: [row + 1, col],
      ArrowLeft: [row, col - 1],
      ArrowRight: [row, col + 1],
      Home: e.ctrlKey || e.metaKey ? [0, 0] : [row, 0],
      End: e.ctrlKey || e.metaKey ? [lastRow, lastCol] : [row, lastCol],
    };
    if (moves[e.key]) {
      e.preventDefault();
      moveTo(...moves[e.key]);
    } else if (e.key === " " && picking && keyed[row]) {
      // Space picks the row, so the checkboxes can stay out of the Tab order.
      e.preventDefault();
      const key = keyed[row];
      pick([[key, !picking.ids.has(keyId(key))]]);
    } else if (e.key === "Enter" || e.key === "F2") {
      const field = fieldMap.get(activeColumn);
      if (!field || lockedReason || !editable(field)) return;
      e.preventDefault();
      setEditingCell({ rowId: table.getRowModel().rows[row].id, columnId: activeColumn });
    }
  }

  if (isLoading) {
    return (
      <div aria-busy className="flex-1 overflow-hidden">
        <div className="h-12 border-b border-line-strong" />
        {Array.from({ length: 10 }, (_, i) => (
          <div key={i} className="flex h-8.5 items-center gap-6 border-b border-line px-3.5">
            <Skeleton className="h-3 w-10" />
            <Skeleton className="h-3 w-40" />
            <Skeleton className="h-3 w-24" />
            <Skeleton className="h-3 w-32" />
          </div>
        ))}
      </div>
    );
  }

  if (isError) {
    return (
      <div className="grid flex-1 place-items-center">
        <EmptyState icon={<TriangleAlert aria-hidden />} title="The rows did not load">
          {errorMessage ?? "The database did not answer."} Refresh to try again.
        </EmptyState>
      </div>
    );
  }

  if (rows.length === 0) {
    return (
      <div className="grid flex-1 place-items-center">
        <EmptyState icon={<TableProperties aria-hidden />} title={isFiltered ? "No rows match" : "This table is empty"}>
          {isFiltered ? "Loosen the search or remove a filter to see more rows." : "Rows appear here once the table has data."}
        </EmptyState>
      </div>
    );
  }

  return (
    <div ref={scrollRef} className="flex-1 overflow-auto overscroll-contain">
      {lockedReason && (
        <div role="status" className="sticky left-0 flex items-center gap-1.75 border-b border-line bg-sunk px-4 py-1.5 text-label text-fg-muted">
          <Lock size={12} aria-hidden />
          {lockedReason}
        </div>
      )}
      <ActiveCell value={{ row: at.row, column: activeColumn }}>
        <table
          ref={gridRef}
          role="grid"
          aria-label={`Rows of ${tableName}`}
          aria-readonly={lockedReason ? true : undefined}
          onKeyDown={onGridKeyDown}
          className="table-fixed border-separate border-spacing-0 text-body"
          style={{ width: table.getTotalSize() + (picking ? SELECT_WIDTH : 0) }}>
          <colgroup>
            {picking && <col style={{ width: SELECT_WIDTH }} />}
            {table.getVisibleLeafColumns().map((col) => (
              <col key={col.id} style={{ width: col.getSize() }} />
            ))}
          </colgroup>
          <thead className="sticky top-0 z-10 bg-panel">
            {table.getHeaderGroups().map((headerGroup) => (
              <tr key={headerGroup.id}>
                {picking && (
                  <th className="border-b border-line-strong p-0">
                    <label className="flex h-full min-h-8.5 cursor-pointer items-center pl-3.5">
                    <input
                      type="checkbox"
                      aria-label="Select every row on this page"
                      checked={allPicked}
                      ref={(el) => {
                        if (el) el.indeterminate = somePicked;
                      }}
                      onChange={(e) => pick(keyed.flatMap((k) => (k ? [[k, e.target.checked] as [RowKey, boolean]] : [])))}
                      className="size-3.75 cursor-pointer accent-accent-fill pointer-coarse:size-5"
                    />
                    </label>
                  </th>
                )}
                {headerGroup.headers.map((header) => (
                  <th
                    key={header.id}
                    aria-sort={sortCol === header.column.id ? (sortDir === "asc" ? "ascending" : "descending") : undefined}
                    className="relative overflow-hidden border-b border-line-strong px-3.5 text-left font-normal whitespace-nowrap">
                    {flexRender(header.column.columnDef.header, header.getContext())}
                    {header.column.getCanResize() && (
                      <div
                        role="separator"
                        aria-orientation="vertical"
                        aria-label={`Resize ${header.column.id}`}
                        aria-valuenow={header.column.getSize()}
                        aria-valuemin={MIN_WIDTH}
                        tabIndex={0}
                        onMouseDown={header.getResizeHandler()}
                        onTouchStart={header.getResizeHandler()}
                        onKeyDown={(e) => {
                          const step = (e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0) * (e.shiftKey ? 64 : 16);
                          if (!step) return;
                          e.preventDefault();
                          // getSize clamps to the column's minSize, so the next step starts from what is drawn.
                          table.setColumnSizing((old) => ({ ...old, [header.column.id]: header.column.getSize() + step }));
                        }}
                        className={cx(
                          "absolute top-0 right-0 h-full w-1 cursor-col-resize touch-none select-none focus-visible:bg-accent focus-visible:outline-none",
                          header.column.getIsResizing() ? "bg-accent" : "hover:bg-line-strong",
                        )}
                      />
                    )}
                  </th>
                ))}
              </tr>
            ))}
          </thead>
          <tbody>
            {table.getRowModel().rows.map((row, r) => {
              const key = keyed[r];
              const id = key ? keyId(key) : null;
              const picked = !!id && !!picking?.ids.has(id);
              return (
              <tr
                key={row.id}
                aria-selected={picking ? picked : undefined}
                className={cx(picked ? "bg-accent-tint" : id && added?.has(id) ? "bg-relation-tint" : "hover:bg-hover")}>
                {picking && (
                  <td className="h-8.5 border-b border-line p-0">
                    {key && (
                      <label className="flex h-full min-h-8.5 cursor-pointer items-center pl-3.5">
                      <input
                        type="checkbox"
                        aria-label={`Select row ${Object.entries(key).map(([c, v]) => `${c} ${v}`).join(", ")}`}
                        checked={picked}
                        tabIndex={-1}
                        onChange={(e) => pick([[key, e.target.checked]])}
                        className="size-3.75 cursor-pointer accent-accent-fill pointer-coarse:size-5"
                      />
                      </label>
                    )}
                  </td>
                )}
                {row.getVisibleCells().map((cell, c) => (
                  <td
                    key={cell.id}
                    role="gridcell"
                    data-cell={`${r}:${c}`}
                    tabIndex={r === at.row && c === at.col ? 0 : -1}
                    onFocus={() => (r !== at.row || c !== at.col) && setActiveCell({ row: r, col: c })}
                    className="h-8.5 overflow-hidden border-b border-line px-3.5 whitespace-nowrap focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent">
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </td>
                ))}
              </tr>
              );
            })}
          </tbody>
        </table>
      </ActiveCell>
    </div>
  );
}
