"use client";

import { Suspense, useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { useTheme } from "next-themes";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { FileCode2, GitCompareArrows, ListTree, Network, PanelLeft, PanelRight, Sprout, Table2 } from "lucide-react";
import { CanvasStudio } from "@/features/canvas";
import { SqlDock, useSavedQueries } from "@/features/console";
import { CompareView, type TakeAnchor } from "@/features/compare";
import { ExportView, parseInclude } from "@/features/export";
import { EditTableDialog, NewTableDialog } from "@/features/schema-edit";
import { SeedDialog } from "@/features/seed";
import { queryKeys } from "@/shared/api/query-keys";
import { useReadOnly } from "@/shared/hooks/use-read-only";
import { rowCountsQueryOptions } from "@/shared/hooks/use-row-counts";
import { NARROW, useMediaQuery } from "@/shared/hooks/use-media-query";
import { useSchema } from "@/shared/hooks/use-schema";
import { cx } from "@/shared/lib/cx";
import { studioSession } from "@/shared/lib/session-storage";
import type { SavedQuery } from "@/shared/types/queries";
import { Button } from "@/shared/ui/button";
import { Dialog } from "@/shared/ui/dialog";
import { Skeleton } from "@/shared/ui/surface";
import { TabPanel, Tabs, tabId } from "@/shared/ui/tabs";
import { ToastProvider, useToast } from "@/shared/ui/toast";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { DataView } from "./_components/data-view";
import { NoTables } from "./_components/no-tables";
import { RelationshipTrail } from "./_components/relationship-trail";
import { SearchPanel, type SearchView } from "./_components/search-panel";
import { StructureView } from "./_components/structure-view";
import { TablesSidebar } from "./_components/tables-sidebar";
import { TopBar } from "./_components/top-bar";
import type { SearchItem } from "./lib/search";
import { shortcutFor } from "./lib/shortcuts";
import { EMPTY_TRAIL, stepTrail } from "./lib/trail";
import { nextSearch, parseView, selectTableUpdates, type Updates } from "./lib/workspace-url";

const VIEW_TABS = [
  { id: "diagram", label: "Diagram", icon: <Network aria-hidden /> },
  { id: "data", label: "Data", icon: <Table2 aria-hidden /> },
  { id: "structure", label: "Structure", icon: <ListTree aria-hidden /> },
  { id: "compare", label: "Compare", icon: <GitCompareArrows aria-hidden /> },
  { id: "export", label: "Export", icon: <FileCode2 aria-hidden /> },
];
const TABS_ID = "workspace-view";

/** One workspace for a connected database; the view and table live in the URL. */
export default function Workspace() {
  return (
    <TooltipProvider>
      <ToastProvider>
        <Suspense fallback={null}>
          <WorkspaceInner />
        </Suspense>
      </ToastProvider>
    </TooltipProvider>
  );
}

function WorkspaceInner() {
  const router = useRouter();
  const params = useSearchParams();
  const view = parseView(params.get("view"));
  const table = params.get("table");
  const { data: schema, isPending: schemaLoading } = useSchema();
  const noTables = !!schema && schema.tables.length === 0;
  const counts = useQuery(rowCountsQueryOptions()).data?.counts;
  const [collapsed, setCollapsed] = useState(false);
  // Below lg the tables open as a drawer over the view instead of a column.
  const narrow = useMediaQuery(NARROW);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const toggleTables = useCallback(() => (narrow ? setDrawerOpen((o) => !o) : setCollapsed((c) => !c)), [narrow, setDrawerOpen]);
  const [dockOpen, setDockOpen] = useState(false);
  const [seedOpen, setSeedOpen] = useState(false);
  const [taking, setTaking] = useState<TakeAnchor | null>(null);
  const [newTableOpen, setNewTableOpen] = useState(false);
  const [editing, setEditing] = useState<string | null>(null);
  const { readOnly } = useReadOnly();
  const editLocked = readOnly ? "The connection is read-only. Turn off Read-only in the top bar to change the schema." : null;
  const qc = useQueryClient();
  const toast = useToast();
  // Open by default on a wide screen; on a narrow one it would cover the diagram.
  const [detailsChoice, setDetailsOpen] = useState<boolean | null>(null);
  const detailsOpen = detailsChoice ?? !narrow;
  const [searchOpen, setSearchOpen] = useState(false);
  const [project] = useState(() => studioSession.projectId());
  const savedQueries = useSavedQueries(project);
  const [openRequest, setOpenRequest] = useState<{ query: SavedQuery; seq: number } | null>(null);
  const [searchView, setSearchView] = useState<SearchView>("search");
  const filterRef = useRef<HTMLInputElement>(null);
  const { resolvedTheme, setTheme } = useTheme();
  const relations = schema?.relations ?? [];
  const tableNames = useMemo(() => (schema?.tables ?? []).map((t) => t.name), [schema]);
  // The trail follows the URL's table, however it was chosen.
  const [trail, setTrail] = useState(EMPTY_TRAIL);
  const [trailFor, setTrailFor] = useState<string | null>(null);
  if (table !== trailFor) {
    setTrailFor(table);
    setTrail(stepTrail(trail, table, relations));
  }

  const go = useCallback(
    (updates: Updates) => router.replace(`/studio/?${nextSearch(params, updates)}`, { scroll: false }),
    [router, params],
  );
  const focusFilter = useCallback(() => {
    setCollapsed(false);
    requestAnimationFrame(() => filterRef.current?.focus());
  }, [setCollapsed]);
  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      const shortcut = shortcutFor(e);
      if (!shortcut) return;
      e.preventDefault();
      if (shortcut === "search") {
        setSearchView("search");
        setSearchOpen((o) => !o);
      }
      if (shortcut === "help") {
        setSearchView("shortcuts");
        setSearchOpen(true);
      }
      if (shortcut === "sidebar") toggleTables();
      if (shortcut === "sql") setDockOpen((o) => !o);
      if (shortcut === "filter") focusFilter();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [focusFilter, toggleTables]);
  function openSql() {
    setDockOpen(true);
    requestAnimationFrame(() => document.getElementById("sql-editor")?.focus());
  }
  const selectTable = useCallback((name: string | null) => go(name ? selectTableUpdates(name) : { table: null }), [go]);

  const searchItems = useMemo<SearchItem[]>(() => {
    const tables = [...(schema?.tables ?? [])].sort((a, b) => a.name.localeCompare(b.name));
    return [
      ...tables.map((t): SearchItem => ({ id: `table:${t.name}`, kind: "table", label: t.name, detail: `${t.fields.length} columns` })),
      ...[...(schema?.views ?? [])]
        .sort((a, b) => a.name.localeCompare(b.name))
        .map((v): SearchItem => ({ id: `table:${v.name}`, kind: "table", label: v.name, detail: `view · ${v.fields.length} columns`, keywords: "view" })),
      ...VIEW_TABS.map((v): SearchItem => ({ id: `view:${v.id}`, kind: "view", label: v.label, keywords: "view tab" })),
      ...savedQueries.map((q): SearchItem => ({ id: `query:${q.id}`, kind: "query", label: q.name, detail: q.sql.trim().split("\n")[0], keywords: "saved query sql" })),
      { id: "action:sql", kind: "action", label: "Toggle SQL console", detail: "Ctrl J", keywords: "query run" },
      { id: "action:sidebar", kind: "action", label: "Toggle tables sidebar", detail: "Ctrl B", keywords: "hide show" },
      { id: "action:seed", kind: "action", label: "Seed data", keywords: "generate fake rows" },
      { id: "action:snapshot", kind: "action", label: "Take snapshot", keywords: "save schema compare version backup" },
      ...(readOnly ? [] : [{ id: "action:new-table", kind: "action", label: "New table", keywords: "create table schema" } satisfies SearchItem]),
      { id: "action:theme", kind: "action", label: "Switch theme", keywords: "dark light mode" },
      { id: "action:projects", kind: "action", label: "All projects", keywords: "switch project connection" },
      { id: "action:shortcuts", kind: "action", label: "Keyboard shortcuts", detail: "?", keywords: "keys help hotkeys", opens: "shortcuts" },
      ...tables.flatMap((t) =>
        t.fields.map((f): SearchItem => ({ id: `column:${t.name}.${f.name}`, kind: "column", label: f.name, detail: t.name })),
      ),
    ];
  }, [schema, savedQueries, readOnly]);

  function runSearch(item: SearchItem) {
    const [kind, rest] = [item.id.slice(0, item.id.indexOf(":")), item.id.slice(item.id.indexOf(":") + 1)];
    if (kind === "table") selectTable(rest);
    else if (kind === "column") selectTable(item.detail ?? null);
    else if (kind === "view") go({ view: rest });
    else if (kind === "query") {
      const query = savedQueries.find((q) => q.id === rest);
      if (!query) return;
      setOpenRequest((r) => ({ query, seq: (r?.seq ?? 0) + 1 }));
      openSql();
    }
    else if (rest === "sql") setDockOpen((o) => !o);
    else if (rest === "sidebar") toggleTables();
    else if (rest === "seed") setSeedOpen(true);
    else if (rest === "snapshot") {
      go({ view: "compare" });
      setTaking("header");
    }
    else if (rest === "new-table") setNewTableOpen(true);
    else if (rest === "theme") setTheme(resolvedTheme === "dark" ? "light" : "dark");
    else if (rest === "projects") router.push("/projects");
  }

  // The schema and the counts change with the table; the row counts sit under rows.
  async function schemaChanged() {
    await Promise.all([qc.invalidateQueries({ queryKey: queryKeys.schema() }), qc.invalidateQueries({ queryKey: queryKeys.rowCounts() })]);
  }

  const sidebar = (place: "column" | "drawer") => (
    <TablesSidebar
        counts={counts}
        loading={schemaLoading}
        tables={schema?.tables ?? []}
        views={schema?.views}
        relations={relations}
        selected={table}
        onSelect={(name) => {
          selectTable(name);
          setDrawerOpen(false);
        }}
        collapsed={place === "column" && collapsed}
        onToggle={toggleTables}
        filterRef={filterRef}
        footer={
          <Button variant="ghost" className="justify-start" onClick={() => {
              setDrawerOpen(false);
              setSeedOpen(true);
            }}>
            <Sprout aria-hidden />
            Seed data
          </Button>
        }
      />
  );

  return (
    <div
      className={cx(
        "grid h-screen grid-rows-[auto_3rem_minmax(0,1fr)_auto] bg-ground text-body text-fg",
        narrow ? "grid-cols-[minmax(0,1fr)]" : collapsed ? "grid-cols-[3.25rem_minmax(0,1fr)]" : "grid-cols-[16.5rem_minmax(0,1fr)]",
      )}>
      <TopBar
        onSearch={() => {
          setSearchView("search");
          setSearchOpen(true);
        }}
        skipTo={tabId(TABS_ID, view)}
        onSchemaSwitched={() => selectTable(null)}
      />
      {narrow ? (
        <Dialog.Root open={drawerOpen} onOpenChange={setDrawerOpen}>
          <Dialog.Portal>
            <Dialog.Backdrop className="fixed inset-0 z-40 bg-black/30 transition-opacity duration-200 ease-out-strong data-ending-style:opacity-0 data-starting-style:opacity-0" />
            <Dialog.Popup
              aria-label="Tables"
              className="fixed inset-y-0 left-0 z-40 flex w-[min(18rem,86vw)] flex-col shadow-float outline-none transition-transform duration-250 ease-drawer motion-reduce:transition-none data-ending-style:-translate-x-full data-starting-style:-translate-x-full">
              {sidebar("drawer")}
            </Dialog.Popup>
          </Dialog.Portal>
        </Dialog.Root>
      ) : (
        sidebar("column")
      )}
      {/* No box of its own: its two rows stay in the page grid. */}
      <main className="contents">
        <div className="flex min-w-0 items-stretch gap-3.5 overflow-x-auto overflow-y-hidden border-b border-line bg-panel px-4 max-sm:gap-2 max-sm:px-2">
          {narrow && (
            <Button size="sm" variant="ghost" className="shrink-0 self-center" aria-haspopup="dialog" onClick={() => setDrawerOpen(true)}>
              <PanelLeft aria-hidden />
              Tables
              {table && <span className="max-w-28 truncate font-mono text-fg-subtle max-sm:hidden">· {table}</span>}
            </Button>
          )}
          <RelationshipTrail trail={trail} relations={relations} onSelect={selectTable} />
          <Tabs label="View" idPrefix={TABS_ID} items={VIEW_TABS} value={view} onChange={(v) => go({ view: v })} />
          {view === "diagram" && !noTables && (
            <Button size="sm" variant="ghost" className="ml-auto self-center aria-pressed:bg-accent-tint aria-pressed:text-accent" aria-pressed={detailsOpen} onClick={() => setDetailsOpen(!detailsOpen)}>
              <PanelRight aria-hidden />
              <span className="max-sm:sr-only">Details</span>
            </Button>
          )}
        </div>
        <TabPanel idPrefix={TABS_ID} id={view} className="relative min-h-0 overflow-hidden">
          {noTables && view !== "export" && view !== "compare" ? (
            <NoTables onOpenSql={openSql} onNewTable={readOnly ? undefined : () => setNewTableOpen(true)} />
          ) : (
            <>
              {view === "diagram" && (
                <CanvasStudio
                  selectedTable={table}
                  onSelectTable={selectTable}
                  detailsOpen={detailsOpen}
                  onCloseDetails={() => setDetailsOpen(false)}
                  onOpenData={(name) => go({ ...selectTableUpdates(name), view: "data" })}
                />
              )}
              {view === "data" && <DataView table={table} />}
              {view === "structure" && !schema && <Skeleton className="m-6 h-64" />}
              {view === "structure" && schema && (
                <StructureView
                  counts={counts}
                  table={table}
                  tables={schema?.tables ?? []}
                  views={schema?.views}
                  relations={relations}
                  outside={schema?.outside}
                  onSelectTable={selectTable}
                  onOpenData={(name) => go({ ...selectTableUpdates(name), view: "data" })}
                  onNewTable={() => setNewTableOpen(true)}
                  onEditTable={setEditing}
                  editLocked={editLocked}
                  allHref={`/studio/?${nextSearch(params, { table: null })}`}
                  onShowAll={() => selectTable(null)}
                  hrefFor={(name) => `/studio/?${nextSearch(params, selectTableUpdates(name))}`}
                />
              )}
              {view === "compare" && (
                <CompareView
                  with={params.get("with")}
                  withSchema={params.get("withSchema")}
                  snapshot={params.get("snapshot")}
                  onChange={(c) => go({ with: c.with, withSchema: c.withSchema, snapshot: c.snapshot })}
                  taking={taking}
                  onTaking={setTaking}
                  rows={params.get("by") === "rows"}
                  onRows={(on) => go({ by: on ? "rows" : null })}
                  sql={params.get("match") === "sql"}
                  onSql={(on) => go({ match: on ? "sql" : null })}
                  onRan={() => void schemaChanged()}
                />
              )}
              {view === "export" && (
                <ExportView
                  format={params.get("format")}
                  onFormatChange={(f) => go({ format: f })}
                  schema={schema}
                  table={table}
                  include={parseInclude(params.get("include"))}
                  onIncludeChange={(i) => go({ include: i === "all" ? null : i })}
                />
              )}
            </>
          )}
        </TabPanel>
      </main>
      <SqlDock open={dockOpen} onOpenChange={setDockOpen} tables={tableNames} openRequest={openRequest} />
      <SeedDialog
        open={seedOpen}
        onClose={() => setSeedOpen(false)}
        schema={schema}
        table={table}
        onOpenData={(name) => go({ ...selectTableUpdates(name), view: "data" })}
      />
      <NewTableDialog
        open={newTableOpen}
        onClose={() => setNewTableOpen(false)}
        tables={schema?.tables ?? []}
        views={schema?.views}
        provider={studioSession.provider()}
        onCreated={async (name) => {
          setNewTableOpen(false);
          toast({ title: `Created table ${name}`, tone: "success" });
          await schemaChanged();
          go({ ...selectTableUpdates(name), view: "structure" });
        }}
      />
      <EditTableDialog
        table={schema?.tables.find((t) => t.name === editing) ?? null}
        tables={schema?.tables ?? []}
        relations={relations}
        rows={editing ? counts?.[editing]?.rows : undefined}
        provider={studioSession.provider()}
        onClose={() => setEditing(null)}
        onApplied={(t, n) => {
          setEditing(null);
          toast({ title: `Applied ${n} ${n === 1 ? "change" : "changes"} to ${t}`, tone: "success" });
          void schemaChanged();
        }}
        onDropped={async (t) => {
          setEditing(null);
          toast({ title: `Deleted table ${t}`, tone: "success" });
          await schemaChanged();
          go({ table: null, view: "structure" });
        }}
        onOpenTable={(t) => {
          setEditing(null);
          go({ ...selectTableUpdates(t), view: "structure" });
        }}
      />
      <SearchPanel open={searchOpen} initialView={searchView} onOpenChange={setSearchOpen} items={searchItems} onRun={runSearch} />
    </div>
  );
}
