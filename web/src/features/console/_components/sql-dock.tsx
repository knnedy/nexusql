"use client";

import { useEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from "react";
import Editor from "react-simple-code-editor";
import Prism from "prismjs";
import "prismjs/components/prism-sql";
import { AlertTriangle, Check, ChevronDown, ChevronUp, Clock, Copy, Eraser, ListTree, Loader2, Maximize2, Minimize2, Play, Save, SquareTerminal } from "lucide-react";
import { useExplain } from "../hooks/use-explain";
import { useRunQuery } from "../hooks/use-run-query";
import { useSavedQueries } from "../hooks/use-saved-queries";
import { useSavedQuery } from "../hooks/use-saved-query";
import { DeleteQueryDialog, NamePopover, OpenQueryChip, SavedMenu } from "./saved-queries";
import { PlanPane } from "./plan-pane";
import { change, flatten, num, stepRanges } from "../lib/plan";
import type { PlanResult } from "@/shared/types/plan";
import type { SavedQuery } from "@/shared/types/queries";
import { clampHeight, errorLine, isNumeric, loadHistory, MIN_DOCK, nearMiss, saveHistory, toRecords, toRun, type HistoryEntry } from "../lib/console";
import { toCsv } from "@/shared/lib/csv";
import { cx } from "@/shared/lib/cx";
import { studioSession } from "@/shared/lib/session-storage";
import type { QueryResponse, ResultSet } from "@/shared/types/query";
import { Button, IconButton } from "@/shared/ui/button";
import { Kbd } from "@/shared/ui/kbd";
import { Menu, MenuContent, MenuItem } from "@/shared/ui/menu";
import { TabPanel, Tabs } from "@/shared/ui/tabs";
import { useToast } from "@/shared/ui/toast";

const MAX_HISTORY = 20;
const DEFAULT_HEIGHT = 288;
const HEIGHT_KEY = "nexusql.dockHeight";
const STEP = 24;
// Room the top bar, view tabs and the dock's own bar keep when the dock is at its tallest.
const KEEP_CLEAR = 180;

function plural(n: number, word: string) {
  return `${n} ${word}${n === 1 ? "" : "s"}`;
}

const rowCount = (set: ResultSet) => (set.truncated ? `first ${plural(set.rows.length, "row")}, more not shown` : plural(set.rows.length, "row"));

/** One line on what the last run gave back. */
function summary(result: QueryResponse): string {
  const tail = result.statements > 1 ? ` · last of ${result.statements} statements` : "";
  if (result.more.length > 0) return `${result.more.length + 1} result sets` + tail;
  if (result.columns.length > 0) return rowCount(result) + tail;
  return (result.isWrite ? `${plural(result.rowsAffected, "row")} affected` : "Done") + tail;
}

const maxHeight = () => (typeof window === "undefined" ? 600 : Math.max(MIN_DOCK, window.innerHeight - KEEP_CLEAR));

function storedHeight(): number {
  try {
    const n = Number(localStorage.getItem(HEIGHT_KEY));
    return n > 0 ? n : DEFAULT_HEIGHT;
  } catch {
    return DEFAULT_HEIGHT;
  }
}

function currentProject(): string | null {
  try {
    return studioSession.projectId();
  } catch {
    return null;
  }
}

/** SQL highlighted, with ranges marked: where the chosen plan step comes from. */
function highlighted(code: string, marks: [number, number][]): string {
  const hl = (part: string) => Prism.highlight(part, Prism.languages.sql, "sql");
  let at = 0;
  let html = "";
  for (const [a, b] of marks) {
    if (a < at) continue;
    html += hl(code.slice(at, a)) + `<mark class="sql-here">${hl(code.slice(a, b))}</mark>`;
    at = b;
  }
  return html + hl(code.slice(at));
}

const linesLabel = ([a, b]: [number, number]) => (a === b ? `selection, line ${a}` : `selection, lines ${a}–${b}`);

/** The SQL console, docked under the stage; collapsing keeps the editor and the result. */
export function SqlDock({
  open,
  onOpenChange,
  tables = [],
  openRequest,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  tables?: string[];
  /** A saved query to open, chosen elsewhere (Ctrl+K); seq tells repeats apart. */
  openRequest?: { query: SavedQuery; seq: number } | null;
}) {
  const [sql, setSql] = useState("");
  const [ranSql, setRanSql] = useState("");
  const [ranLines, setRanLines] = useState<[number, number] | null>(null);
  const [pendingConfirm, setPendingConfirm] = useState(false);
  const [project] = useState(currentProject);
  const [history, setHistory] = useState<HistoryEntry[]>(() => loadHistory(project));
  const [elapsedMs, setElapsedMs] = useState<number | null>(null);
  const [copied, setCopied] = useState<"json" | "csv" | null>(null);
  const [hasSelection, setHasSelection] = useState(false);
  const [height, setHeight] = useState(storedHeight);
  const [maximized, setMaximized] = useState(false);
  const [setAt, setSetAt] = useState(0);
  const started = useRef(0);
  const editorRef = useRef<HTMLDivElement>(null);
  const drag = useRef<{ y: number; h: number } | null>(null);
  const runQuery = useRunQuery();
  const explainQuery = useExplain();
  // The pane shows the last thing asked for: rows from Run, or a plan from Explain.
  const [pane, setPane] = useState<"result" | "plan">("result");
  const [explained, setExplained] = useState<{ sql: string; measure: boolean } | null>(null);
  const [step, setStep] = useState("0");
  const [planChange, setPlanChange] = useState<string | null>(null);
  const lastPlans = useRef(new Map<string, PlanResult>());
  const toast = useToast();
  const savedQueries = useSavedQueries(project);
  const saved = useSavedQuery(project, sql);
  const [naming, setNaming] = useState<"save" | "saveAs" | "rename" | null>(null);
  const [deleting, setDeleting] = useState<SavedQuery | null>(null);
  const saveRef = useRef<HTMLButtonElement>(null);
  const chipRef = useRef<HTMLButtonElement>(null);

  const result = runQuery.data;
  const confirming = !!result?.requiresConfirmation && pendingConfirm;
  const done = result && !result.requiresConfirmation ? result : null;
  const sets: ResultSet[] = done ? [done, ...done.more] : [];
  const shownSet = sets[Math.min(setAt, sets.length - 1)];
  const errorText = runQuery.isError ? (runQuery.error instanceof Error ? runQuery.error.message : "Query failed") : "";
  const miss = errorText ? nearMiss(errorText, tables, ranSql) : null;
  const failedLine = miss ? errorLine(ranSql, miss.wrong) : null;
  const shown = maximized ? maxHeight() : clampHeight(height, maxHeight());
  const plan = pane === "plan" ? explainQuery.data : undefined;
  const planRows = plan ? flatten(plan.steps) : [];
  const chosen = planRows.find((r) => r.path.join(".") === step)?.step;
  const planAt = explained && plan ? sql.indexOf(explained.sql) : -1;
  const marks: [number, number][] = chosen && planAt >= 0 ? stepRanges(explained!.sql, chosen).map(([a, b]) => [a + planAt, b + planAt]) : [];
  const explainError = pane === "plan" && explainQuery.isError ? (explainQuery.error instanceof Error ? explainQuery.error.message : "Explain failed") : "";

  useEffect(() => {
    try {
      localStorage.setItem(HEIGHT_KEY, String(height));
    } catch {
      // Not remembered; the default comes back next time.
    }
  }, [height]);

  // The textarea's "select" event bubbles natively; keys and clicks catch collapsed selections.
  useEffect(() => {
    const box = editorRef.current;
    if (!open || !box) return;
    // The editor takes no describedby prop, and Tab indents rather than moving on.
    box.querySelector("textarea")?.setAttribute("aria-describedby", "sql-editor-hint");
    const update = () => {
      const area = box.querySelector("textarea");
      setHasSelection(!!area && area.selectionStart !== area.selectionEnd && !!toRun(area.value, area.selectionStart, area.selectionEnd).lines);
    };
    box.addEventListener("select", update);
    box.addEventListener("keyup", update);
    box.addEventListener("mouseup", update);
    return () => {
      box.removeEventListener("select", update);
      box.removeEventListener("keyup", update);
      box.removeEventListener("mouseup", update);
    };
  }, [open]);

  function reset() {
    setPendingConfirm(false);
    runQuery.reset();
  }

  // Opening replaces the editor's text; the toast can bring it back.
  function openSaved(q: SavedQuery) {
    const before = { sql, query: saved.current };
    setSql(q.sql);
    saved.open(q);
    reset();
    if (before.sql.trim() && before.sql !== q.sql) {
      toast({
        title: `Opened ${q.name}`,
        action: {
          label: "Undo",
          onClick: () => {
            setSql(before.sql);
            saved.open(before.query);
          },
        },
      });
    }
  }

  function save() {
    if (!sql.trim() || saved.saving) return;
    if (!saved.current) return setNaming("save");
    if (!saved.edited) return;
    saved.save().then(
      (q) => toast({ title: `Saved ${q.name}`, tone: "success" }),
      (e: unknown) => toast({ title: `Could not save: ${e instanceof Error ? e.message : String(e)}`, tone: "danger" }),
    );
  }

  const seenRequest = useRef(0);
  useEffect(() => {
    if (!openRequest || openRequest.seq === seenRequest.current) return;
    seenRequest.current = openRequest.seq;
    openSaved(openRequest.query);
    // only a new request opens; openSaved reads the latest editor through its closure
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [openRequest]);

  function explain(measure = false, again?: string) {
    if ((!again && !sql.trim()) || explainQuery.isPending) return;
    const area = editorRef.current?.querySelector("textarea");
    const target = again ?? toRun(sql, area?.selectionStart ?? 0, area?.selectionEnd ?? 0).sql;
    setPendingConfirm(false);
    setPane("plan");
    setExplained({ sql: target, measure });
    explainQuery.mutate(
      { sql: target, measure },
      {
        onSuccess: (data) => {
          const before = lastPlans.current.get(target);
          setPlanChange(before ? change(before, data) : null);
          lastPlans.current.set(target, data);
          setStep((data.advice?.step ?? [0]).join("."));
        },
      },
    );
  }

  // The fix goes under the statement, selected, so Run selection runs it and nothing else.
  function writeFix(fix: string) {
    const head = sql.trimEnd();
    const text = `${fix.replace(/;?\s*$/, "")};`;
    const next = head ? `${head}\n\n${text}` : text;
    setSql(next);
    requestAnimationFrame(() => {
      const area = editorRef.current?.querySelector("textarea");
      if (!area) return;
      area.focus();
      area.setSelectionRange(next.length - text.length, next.length); // fires "select"
    });
  }

  function run() {
    if (!sql.trim() || runQuery.isPending) return;
    setPane("result");
    const area = editorRef.current?.querySelector("textarea");
    // A confirmation re-runs what was asked about, not a new selection.
    const target = pendingConfirm ? { sql: ranSql, lines: ranLines } : toRun(sql, area?.selectionStart ?? 0, area?.selectionEnd ?? 0);
    started.current = performance.now();
    setRanSql(target.sql);
    setRanLines(target.lines);
    runQuery.mutate(
      { sql: target.sql, confirmed: pendingConfirm },
      {
        onSuccess: (data) => {
          setElapsedMs(performance.now() - started.current);
          if (data.requiresConfirmation) {
            setPendingConfirm(true);
            return;
          }
          setPendingConfirm(false);
          setSetAt(0);
          const next = [{ sql: target.sql, ranAt: Date.now() }, ...history.filter((e) => e.sql !== target.sql)].slice(0, MAX_HISTORY);
          setHistory(next);
          saveHistory(project, next);
        },
      },
    );
  }

  function fixName() {
    if (!miss) return;
    const word = new RegExp(`(^|[^\\w$])${miss.wrong.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}(?=[^\\w$]|$)`, "g");
    setSql((s) => s.replace(word, `$1${miss.meant}`));
    reset();
  }

  async function copy(format: "json" | "csv") {
    if (!shownSet || shownSet.columns.length === 0) return;
    try {
      await navigator.clipboard.writeText(format === "json" ? JSON.stringify(toRecords(shownSet.columns, shownSet.rows), null, 2) : toCsv(shownSet.columns, shownSet.rows));
      setCopied(format);
      setTimeout(() => setCopied(null), 1500);
    } catch {
      toast({ title: "Could not copy", description: "This browser blocked the clipboard. Select the rows and copy them instead.", tone: "danger" });
    }
  }

  function onGripDown(e: PointerEvent<HTMLDivElement>) {
    e.currentTarget.setPointerCapture(e.pointerId);
    drag.current = { y: e.clientY, h: shown };
    setMaximized(false);
  }
  function onGripMove(e: PointerEvent<HTMLDivElement>) {
    if (drag.current) setHeight(clampHeight(drag.current.h + drag.current.y - e.clientY, maxHeight()));
  }
  function onGripKey(e: KeyboardEvent<HTMLDivElement>) {
    const by = { ArrowUp: STEP, ArrowDown: -STEP }[e.key];
    const to = e.key === "Home" ? MIN_DOCK : e.key === "End" ? maxHeight() : by ? shown + by : null;
    if (to === null) return;
    e.preventDefault();
    setMaximized(false);
    setHeight(clampHeight(to, maxHeight()));
  }

  const status = pane === "plan" ? (
    explainQuery.isPending ? (
      <span className="text-fg-subtle">Explaining…</span>
    ) : explainError ? (
      <span className="text-danger">Could not explain</span>
    ) : plan ? (
      <span className="truncate">
        {!open && <span className="font-mono text-fg-subtle">{explained?.sql.replace(/\s+/g, " ").slice(0, 60)} · </span>}
        Plan · {plural(planRows.length, "step")}
        {plan.measured && <span className="tabular-nums"> · {num(plan.time ?? 0)} ms</span>}
      </span>
    ) : null
  ) : runQuery.isPending ? (
    <span className="text-fg-subtle">Running…</span>
  ) : confirming ? (
    <span className="text-warn">Waiting for confirmation</span>
  ) : runQuery.isError ? (
    <span className="text-danger">{failedLine ? `Failed on line ${failedLine}` : "Failed"}</span>
  ) : done ? (
    <span className="truncate">
      {!open && <span className="font-mono text-fg-subtle">{ranSql.replace(/\s+/g, " ").slice(0, 60)} · </span>}
      <span className="text-relation">
        {summary(done)}
        {elapsedMs !== null && <span className="text-fg-subtle tabular-nums"> · {elapsedMs.toFixed(0)} ms</span>}
      </span>
      {ranLines && <span className="text-fg-subtle"> · {linesLabel(ranLines)}</span>}
    </span>
  ) : null;

  const lineCount = sql.split("\n").length;

  return (
    <section aria-label="SQL" className="relative flex min-h-0 flex-col border-t border-line-strong bg-panel">
      {open && (
        <div
          role="separator"
          aria-orientation="horizontal"
          aria-label="Resize SQL"
          aria-valuenow={shown}
          aria-valuemin={MIN_DOCK}
          aria-valuemax={maxHeight()}
          tabIndex={0}
          title="Drag to resize; double-click for the default height"
          onPointerDown={onGripDown}
          onPointerMove={onGripMove}
          onPointerUp={() => (drag.current = null)}
          onDoubleClick={() => {
            setMaximized(false);
            setHeight(DEFAULT_HEIGHT);
          }}
          onKeyDown={onGripKey}
          className="group absolute inset-x-0 -top-1 z-10 h-2 cursor-row-resize touch-none focus-visible:outline-none">
          <span className="absolute top-0.5 left-1/2 h-1 w-9 -translate-x-1/2 rounded-full bg-line-strong group-hover:bg-accent group-focus-visible:bg-accent" />
        </div>
      )}
      <div className="flex h-9.5 shrink-0 items-center gap-2.5 pr-2 pl-4 text-label text-fg-muted max-sm:gap-1 max-sm:pl-3">
        <SquareTerminal aria-hidden className="size-3.75 text-fg-subtle max-sm:hidden" />
        {/* on phones an open query's name stands in for the title */}
        <span className={cx("text-body font-semibold text-fg max-sm:mr-1", saved.current && "max-sm:hidden")}>SQL</span>
        <span className="flex gap-0.5 max-sm:hidden" aria-hidden>
          <Kbd>Ctrl</Kbd>
          <Kbd>J</Kbd>
        </span>
        {saved.current && (
          <OpenQueryChip
            query={saved.current}
            edited={saved.edited}
            chipRef={chipRef}
            onRename={() => setNaming("rename")}
            onSaveAsNew={() => setNaming("saveAs")}
            onClose={saved.close}
            onDelete={() => setDeleting(saved.current)}
          />
        )}
        <span role="status" className="min-w-0 flex-1 truncate">
          {status}
        </span>
        {open && (
          <>
            <SavedMenu queries={savedQueries} onOpen={openSaved} />
            <Menu.Root>
              <Menu.Trigger
                disabled={history.length === 0}
                className="inline-flex h-7 cursor-pointer items-center gap-1.5 rounded-control px-2.5 text-body text-fg-muted hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent disabled:pointer-events-none disabled:opacity-50 data-popup-open:bg-hover">
                <Clock aria-hidden className="size-3.5" />
                <span className="max-sm:sr-only">History</span>
                {history.length > 0 && <span className="text-caption text-fg-subtle tabular-nums">{history.length}</span>}
              </Menu.Trigger>
              <MenuContent align="end" className="max-h-72 w-96 overflow-y-auto">
                <p className="flex px-2 pt-1 pb-1.5 text-label text-fg-subtle">
                  Ran on this project<span className="ml-auto">kept in this browser</span>
                </p>
                {history.map((e) => (
                  <MenuItem
                    key={e.ranAt}
                    hint={
                      new Date(e.ranAt).toDateString() === new Date().toDateString()
                        ? new Date(e.ranAt).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
                        : new Date(e.ranAt).toLocaleDateString([], { month: "short", day: "numeric" })
                    }
                    onClick={() => {
                      setSql(e.sql);
                      reset();
                    }}>
                    <span translate="no" className="block max-w-64 truncate font-mono text-label">
                      {e.sql}
                    </span>
                  </MenuItem>
                ))}
              </MenuContent>
            </Menu.Root>
            {project && (
              <Button
                ref={saveRef}
                size="sm"
                variant="ghost"
                disabled={!sql.trim() || saved.saving || (!!saved.current && !saved.edited)}
                onClick={save}>
                <Save aria-hidden />
                <span className="max-sm:sr-only">Save</span>
              </Button>
            )}
            <Button
              className="max-sm:hidden"
              size="sm"
              variant="ghost"
              disabled={!sql}
              onClick={() => {
                const cleared = sql;
                setSql("");
                reset();
                toast({
                  title: "Cleared the editor",
                  action: {
                    label: "Undo",
                    onClick: () => {
                      setSql(cleared);
                      editorRef.current?.querySelector("textarea")?.focus();
                    },
                  },
                });
              }}>
              <Eraser aria-hidden />
              <span className="max-sm:sr-only">Clear</span>
            </Button>
            <Button size="sm" disabled={!sql.trim() || explainQuery.isPending} onClick={() => explain()}>
              {explainQuery.isPending ? <Loader2 aria-hidden className="motion-safe:animate-spin" /> : <ListTree aria-hidden />}
              <span className="max-sm:sr-only">{hasSelection ? "Explain selection" : "Explain"}</span>
              <span aria-hidden className="ml-0.5 rounded-sm border border-current/25 px-1 text-caption leading-4 max-md:hidden">
                Ctrl ⇧ ↵
              </span>
            </Button>
            <Button size="sm" variant={confirming ? "danger" : "primary"} disabled={!sql.trim() || runQuery.isPending} onClick={run}>
              {runQuery.isPending ? <Loader2 aria-hidden className="motion-safe:animate-spin" /> : <Play aria-hidden />}
              {confirming ? "Confirm & Run" : hasSelection ? "Run selection" : "Run"}
              <span aria-hidden className="ml-0.5 rounded-sm border border-current/35 px-1 text-caption leading-4 max-sm:hidden">
                Ctrl ↵
              </span>
            </Button>
            <IconButton label={maximized ? "Restore SQL size" : "Maximize SQL"} size="sm" onClick={() => setMaximized((m) => !m)}>
              {maximized ? <Minimize2 aria-hidden /> : <Maximize2 aria-hidden />}
            </IconButton>
          </>
        )}
        <IconButton label={open ? "Collapse SQL" : "Expand SQL"} size="sm" onClick={() => onOpenChange(!open)}>
          {open ? <ChevronDown aria-hidden /> : <ChevronUp aria-hidden />}
        </IconButton>
      </div>

      {open && (
        <div style={{ height: shown }} className="grid min-h-0 grid-cols-[minmax(0,1fr)_minmax(0,1.3fr)] border-t border-line max-sm:grid-cols-1 max-sm:grid-rows-[minmax(0,2fr)_minmax(0,3fr)]">
          <div
            ref={editorRef}
            translate="no"
            className="sql-code flex min-h-0 items-start overflow-auto border-r border-line max-sm:border-r-0 max-sm:border-b bg-sunk focus-within:shadow-[inset_0_0_0_1px_var(--nx-accent-line)]"
            onKeyDown={(e) => {
              if ((e.metaKey || e.ctrlKey) && e.key === "Enter") {
                e.preventDefault();
                if (e.shiftKey) explain();
                else run();
              }
              if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "s" && project) {
                e.preventDefault(); // not the browser's Save Page
                save();
              }
            }}>
            <div aria-hidden className="sticky left-0 min-h-full shrink-0 border-r border-line bg-sunk py-3.5 pr-2 pl-3 text-right font-mono text-body leading-relaxed text-fg-subtle select-none">
              {Array.from({ length: lineCount }, (_, i) => (
                <span key={i} className={cx("block tabular-nums", failedLine === i + 1 && "font-semibold text-danger")}>
                  {i + 1}
                </span>
              ))}
            </div>
            <label htmlFor="sql-editor" className="sr-only">
              SQL query
            </label>
            <span id="sql-editor-hint" className="sr-only">
              Tab indents. Press Escape to leave the editor.
            </span>
            <Editor
              textareaId="sql-editor"
              value={sql}
              onValueChange={(v) => {
                setSql(v);
                if (pendingConfirm || runQuery.isError) reset();
              }}
              highlight={(code) => highlighted(code, marks)}
              padding={14}
              placeholder="SELECT * FROM users LIMIT 10;"
              textareaClassName="outline-none"
              className="min-h-full min-w-0 flex-1 font-mono text-body leading-relaxed"
            />
          </div>

          <div className="flex min-h-0 flex-col">
            {pane === "plan" && (
              <>
                {explainError && (
                  <p role="alert" className="m-3 rounded-control border border-danger/40 bg-danger-tint px-3 py-2 font-mono text-label break-words text-danger">
                    {explainError}
                  </p>
                )}
                {explainQuery.isPending && !plan && <p className="m-auto text-label text-fg-subtle">Asking the database how it would run this…</p>}
                {plan && (
                  <PlanPane
                    plan={plan}
                    change={planChange}
                    selected={step}
                    onSelect={setStep}
                    measuring={explainQuery.isPending}
                    onMeasure={(measure) => explained && explain(measure, explained.sql)}
                    onWrite={writeFix}
                  />
                )}
              </>
            )}
            {pane === "result" && confirming && (
              <p role="alert" className="m-3 flex items-start gap-2 rounded-control border border-warn/40 bg-warn-tint px-3 py-2 text-label text-fg">
                <AlertTriangle aria-hidden className="mt-px size-3.5 shrink-0 text-warn" />
                This may change data, schema or settings, and there is no undo. Run it anyway?
              </p>
            )}
            {pane === "result" && runQuery.isError && (
              <div role="alert" className="m-3 rounded-control border border-danger/40 bg-danger-tint px-3 py-2 text-label text-fg">
                <p translate="no" className="font-mono break-words text-danger">
                  {errorText}
                </p>
                {(failedLine || miss) && (
                  <p className="mt-1">
                    {failedLine && `Line ${failedLine}. `}
                    {miss && (
                      <>
                        Did you mean{" "}
                        <button type="button" onClick={fixName} translate="no" className="cursor-pointer font-mono text-relation underline underline-offset-2 hover:text-fg focus-visible:outline-2 focus-visible:outline-accent">
                          {miss.meant}
                        </button>
                        ?
                      </>
                    )}
                  </p>
                )}
              </div>
            )}
            {pane === "result" && !done && !confirming && !runQuery.isError && <p className="m-auto text-label text-fg-subtle">Results of the last query show here.</p>}
            {pane === "result" && shownSet && shownSet.columns.length > 0 && (
              <>
                <div className={cx("flex h-8 shrink-0 items-center gap-1 border-b border-line pr-2 text-label text-fg-subtle", sets.length > 1 ? "pl-1" : "pl-3")}>
                  {sets.length > 1 ? (
                    <Tabs
                      label="Result sets"
                      idPrefix="result-set"
                      value={String(setAt)}
                      onChange={(id) => setSetAt(Number(id))}
                      className="mr-auto min-w-0 overflow-x-auto"
                      items={sets.map((set, i) => ({
                        id: String(i),
                        label: (
                          <>
                            Result {i + 1}
                            <span className="text-caption font-normal whitespace-nowrap text-fg-subtle tabular-nums">{rowCount(set)}</span>
                          </>
                        ),
                      }))}
                    />
                  ) : (
                    <span className="mr-auto tabular-nums">
                      {summary(done!)}
                      {elapsedMs !== null && ` · ${elapsedMs.toFixed(0)} ms`}
                    </span>
                  )}
                  <Button size="sm" variant="ghost" onClick={() => copy("csv")}>
                    {copied === "csv" ? <Check aria-hidden /> : <Copy aria-hidden />}
                    Copy CSV
                  </Button>
                  <Button size="sm" variant="ghost" onClick={() => copy("json")}>
                    {copied === "json" ? <Check aria-hidden /> : <Copy aria-hidden />}
                    Copy JSON
                  </Button>
                  <span className="sr-only" aria-live="polite">
                    {copied ? `Copied as ${copied.toUpperCase()}` : ""}
                  </span>
                </div>
                {sets.length > 1 ? (
                  <TabPanel idPrefix="result-set" id={String(setAt)} className="flex min-h-0 flex-1 flex-col">
                    <ResultTable result={shownSet} />
                  </TabPanel>
                ) : (
                  <ResultTable result={shownSet} />
                )}
              </>
            )}
            {pane === "result" && done && done.columns.length === 0 && <p className="m-auto text-label text-fg-subtle">The statement returns no rows.</p>}
          </div>
        </div>
      )}
      {naming && (
        <NamePopover
          anchor={naming === "save" ? saveRef : chipRef}
          initial={naming === "rename" ? (saved.current?.name ?? "") : ""}
          submitLabel={naming === "rename" ? "Rename" : "Save"}
          onSubmit={(name) =>
            (naming === "rename" ? saved.rename(name) : saved.saveAs(name)).then((q) => toast({ title: `Saved ${q.name}`, tone: "success" }))
          }
          onClose={() => setNaming(null)}
        />
      )}
      <DeleteQueryDialog
        query={deleting}
        onClose={() => setDeleting(null)}
        onDelete={() => saved.remove().then(() => toast({ title: `Deleted ${deleting?.name ?? "the saved query"}` }))}
      />
    </section>
  );
}

function ResultTable({ result }: { result: ResultSet }) {
  if (result.rows.length === 0) return <p className="m-auto text-label text-fg-subtle">The query returned no rows.</p>;
  const numeric = result.columns.map((c, i) => isNumeric(result.columnTypes?.[i] ?? "", result.rows.find((r) => r[i] !== null)?.[i]));
  return (
    <div role="region" aria-label="Query results" tabIndex={0} className="min-h-0 flex-1 overflow-auto focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent">
      <table className="w-full border-collapse font-mono text-label">
        <thead className="sticky top-0 bg-panel">
          <tr>
            {result.columns.map((c, i) => (
              <th key={i} className={cx("border-b border-line px-3 py-1 align-bottom font-semibold whitespace-nowrap text-fg-muted", numeric[i] ? "text-right" : "text-left")}>
                <span translate="no">{c}</span>
                {result.columnTypes?.[i] && <span className="block font-sans text-caption font-normal text-fg-subtle">{result.columnTypes[i]}</span>}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {result.rows.map((row, r) => (
            <tr key={r} className="border-b border-line last:border-b-0 hover:bg-hover">
              {row.map((v, i) => (
                <td key={i} className={cx("h-7.5 px-3 whitespace-nowrap", numeric[i] && "text-right tabular-nums", v === null ? "text-fg-subtle italic" : "text-fg")}>
                  {v === null ? "null" : typeof v === "object" ? JSON.stringify(v) : String(v)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
