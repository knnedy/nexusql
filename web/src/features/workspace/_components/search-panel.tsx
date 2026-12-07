"use client";

import { useId, useMemo, useRef, useState, type ReactNode } from "react";
import { Dialog } from "@base-ui/react/dialog";
import { Bookmark, Columns3, CornerDownLeft, Search, Table2, Zap, LayoutPanelTop } from "lucide-react";
import { cx } from "@/shared/lib/cx";
import { Kbd } from "@/shared/ui/kbd";
import { rankItems, type SearchItem, type SearchKind } from "../lib/search";

const GROUPS: Record<SearchKind, { label: string; icon: ReactNode }> = {
  table: { label: "Tables", icon: <Table2 aria-hidden /> },
  column: { label: "Columns", icon: <Columns3 aria-hidden /> },
  view: { label: "Views", icon: <LayoutPanelTop aria-hidden /> },
  query: { label: "Saved queries", icon: <Bookmark aria-hidden /> },
  action: { label: "Actions", icon: <Zap aria-hidden /> },
};
const MAX_RESULTS = 60;

export type SearchView = "search" | "shortcuts";
const SHORTCUTS: { keys: string[]; does: string }[] = [
  { keys: ["Ctrl", "K"], does: "Search tables, columns and actions" },
  { keys: ["Ctrl", "J"], does: "Open or close the SQL console" },
  { keys: ["Ctrl", "B"], does: "Show or hide the tables sidebar" },
  { keys: ["/"], does: "Filter the tables sidebar" },
  { keys: ["Ctrl", "Enter"], does: "Run the SQL in the console" },
  { keys: ["Ctrl", "S"], does: "Save the console's SQL as a saved query" },
  { keys: ["?"], does: "Show these shortcuts" },
];

interface SearchPanelProps {
  open: boolean;
  /** What the panel shows when it opens. */
  initialView?: SearchView;
  onOpenChange: (open: boolean) => void;
  items: SearchItem[];
  onRun: (item: SearchItem) => void;
}

/** Go to a table, column, view or action by typing; opened with Ctrl+K. */
export function SearchPanel({ open, initialView = "search", onOpenChange, items, onRun }: SearchPanelProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        {/* Opened from the keyboard many times a day, so it appears without motion. */}
        <Dialog.Backdrop className="fixed inset-0 top-13 z-50 bg-black/20" />
        <Dialog.Popup
          initialFocus={inputRef}
          className="fixed top-11 left-1/2 z-50 flex max-h-[min(39rem,calc(100vh-4rem))] w-[min(37.5rem,calc(100vw-2rem))] -translate-x-1/2 flex-col overflow-hidden rounded-panel border border-line-strong bg-raised text-body text-fg shadow-float outline-none">
          <Dialog.Title className="sr-only">Search</Dialog.Title>
          <Results
            inputRef={inputRef}
            initialView={initialView}
            items={items}
            onRun={(item) => {
              onOpenChange(false);
              onRun(item);
            }}
          />
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

interface ResultsProps {
  inputRef: React.RefObject<HTMLInputElement | null>;
  initialView: SearchView;
  items: SearchItem[];
  onRun: (item: SearchItem) => void;
}

function Results({ inputRef, initialView, items, onRun: run }: ResultsProps) {
  const [view, setView] = useState(initialView);
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const listId = useId();
  const optionId = (i: number) => `${listId}-${i}`;

  // Grouped by kind, groups in the order of their best match; the flat list follows suit.
  const groups = useMemo(() => {
    const byKind = new Map<SearchKind, SearchItem[]>();
    for (const item of rankItems(query, items).slice(0, MAX_RESULTS)) {
      byKind.set(item.kind, [...(byKind.get(item.kind) ?? []), item]);
    }
    return [...byKind.entries()];
  }, [query, items]);
  const flat = groups.flatMap(([, list]) => list);
  const current = Math.min(active, flat.length - 1);
  const searching = view === "search";

  function onRun(item: SearchItem) {
    if (!item.opens) return run(item);
    setView(item.opens);
    setQuery("");
  }

  function onKeyDown(e: React.KeyboardEvent) {
    if (!searching || flat.length === 0) return;
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      const step = e.key === "ArrowDown" ? 1 : -1;
      const next = (current + step + flat.length) % flat.length;
      setActive(next);
      document.getElementById(optionId(next))?.scrollIntoView?.({ block: "nearest" });
    } else if (e.key === "Enter") {
      e.preventDefault();
      onRun(flat[current]);
    }
  }

  let index = -1;
  return (
    <>
      <div className="flex h-12 shrink-0 items-center gap-2.5 border-b border-line px-4">
        <Search aria-hidden className="size-4 shrink-0 text-fg-subtle" />
        <input
          ref={inputRef}
          autoFocus
          role="combobox"
          aria-label="Search"
          aria-expanded={searching}
          aria-controls={searching ? listId : undefined}
          aria-autocomplete="list"
          aria-activedescendant={searching && flat.length ? optionId(current) : undefined}
          placeholder="Go to a table, column or action"
          value={query}
          onChange={(e) => {
            setQuery(e.target.value);
            setActive(0);
            setView("search");
          }}
          onKeyDown={onKeyDown}
          className="h-full min-w-0 flex-1 bg-transparent text-title text-fg outline-none placeholder:text-fg-subtle"
        />
      </div>

      {!searching && <ShortcutList />}
      <div id={listId} role="listbox" aria-label="Results" hidden={!searching} className="min-h-0 flex-1 overflow-y-auto p-1.5">
        {flat.length === 0 && <p className="px-3 py-6 text-center text-body text-fg-subtle">Nothing matches “{query.trim()}”.</p>}
        {groups.map(([kind, list]) => (
          <div key={kind} role="group" aria-label={GROUPS[kind].label}>
            <p aria-hidden className="flex px-2.5 pt-2.5 pb-1 text-label font-medium text-fg-subtle">
              {GROUPS[kind].label}
              <span className="ml-auto font-normal tabular-nums">{list.length}</span>
            </p>
            {list.map((item) => {
              const i = ++index;
              const on = i === current;
              return (
                <div
                  key={item.id}
                  id={optionId(i)}
                  role="option"
                  aria-selected={on}
                  onMouseMove={() => setActive(i)}
                  onClick={() => onRun(item)}
                  className={cx(
                    "flex h-9 cursor-pointer items-center gap-2.5 rounded-control px-2.5 [&_svg]:size-3.75 [&_svg]:shrink-0",
                    on ? "bg-accent-tint [&>svg]:text-accent" : "[&>svg]:text-fg-subtle",
                  )}>
                  {GROUPS[kind].icon}
                  <span className={cx("truncate", kind === "column" && "font-mono text-label", kind === "query" && "shrink-0 font-mono text-label font-medium")}>{item.label}</span>
                  {item.detail && (
                    <span translate={kind === "query" ? "no" : undefined} className={cx("ml-auto text-label text-fg-subtle", kind === "query" ? "min-w-0 truncate font-mono" : "shrink-0")}>
                      {item.detail}
                    </span>
                  )}
                </div>
              );
            })}
          </div>
        ))}
      </div>

      <footer className="flex shrink-0 items-center gap-4 border-t border-line bg-sunk px-3.5 py-2 text-label whitespace-nowrap text-fg-subtle">
        {searching && (
          <>
          <span className="flex items-center gap-1.5">
            <Kbd>↑</Kbd>
            <Kbd>↓</Kbd>
            move
          </span>
          <span className="flex items-center gap-1.5">
            <Kbd>
              <CornerDownLeft aria-label="Enter" className="size-2.5" />
            </Kbd>
            open
          </span>
          </>
        )}
        <span className="flex items-center gap-1.5">
          <Kbd>Esc</Kbd>
          close
        </span>
      </footer>
    </>
  );
}

function ShortcutList() {
  return (
    <div className="min-h-0 flex-1 overflow-y-auto p-1.5">
      <p aria-hidden className="px-2.5 pt-2.5 pb-1 text-label font-medium text-fg-subtle">Keyboard shortcuts</p>
      <table aria-label="Keyboard shortcuts" className="w-full">
        <tbody>
          {SHORTCUTS.map(({ keys, does }) => (
            <tr key={does} className="h-9">
              <td className="w-28 px-2.5">
                <span className="flex items-center gap-1">
                  {keys.map((k) => (
                    <Kbd key={k}>{k}</Kbd>
                  ))}
                </span>
              </td>
              <td className="pr-2.5 text-fg">{does}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
