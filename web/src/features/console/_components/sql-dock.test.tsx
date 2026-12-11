import { QueryClient } from "@tanstack/react-query";
import { getDefaultNormalizer, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import { openProject, withClient } from "@/test/connection-cache";
import type { PlanResult } from "@/shared/types/plan";
import type { QueryResponse } from "@/shared/types/query";
import type { SavedQuery } from "@/shared/types/queries";
import { ToastProvider } from "@/shared/ui/toast";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { SqlDock } from "./sql-dock";

const base: QueryResponse = {
  columns: [], columnTypes: [], rows: [], rowsAffected: 0, isWrite: false,
  truncated: false, statements: 1, requiresConfirmation: false, more: [],
};
const pets: QueryResponse = { ...base, columns: ["name"], rows: [["Rex"], ["Tom"]] };

function Harness({ startOpen = true }: { startOpen?: boolean }) {
  const [open, setOpen] = useState(startOpen);
  return <SqlDock open={open} onOpenChange={setOpen} tables={["pets", "owners"]} />;
}

function renderDock(startOpen = true) {
  const Wrapper = withClient(new QueryClient());
  return render(
    <Wrapper>
      <ToastProvider>
        <TooltipProvider>
          <Harness startOpen={startOpen} />
        </TooltipProvider>
      </ToastProvider>
    </Wrapper>,
  );
}

const editor = () => screen.getByPlaceholderText("SELECT * FROM users LIMIT 10;");

async function run(sql: string) {
  await userEvent.click(editor());
  await userEvent.paste(sql);
  await userEvent.keyboard("{Control>}{Enter}{/Control}");
}

beforeEach(() => {
  vi.restoreAllMocks();
  localStorage.clear();
  openProject("shop");
  vi.spyOn(api, "savedQueries").mockResolvedValue({ queries: [] });
});

it("runs on Ctrl+Enter and shows the rows with their count", async () => {
  const query = vi.spyOn(api, "query").mockResolvedValue(pets);
  renderDock();
  await run("SELECT name FROM pets");
  expect(query).toHaveBeenCalledWith({ sql: "SELECT name FROM pets", confirmed: false });
  expect(await screen.findByRole("cell", { name: "Rex" })).toBeInTheDocument();
  expect(screen.getByRole("status")).toHaveTextContent(/2 rows/);
  // Scrollable by keyboard: the results can take focus.
  expect(screen.getByRole("region", { name: "Query results" })).toHaveAttribute("tabindex", "0");
});

const report: QueryResponse = {
  ...base, isWrite: true, columns: ["total"], columnTypes: ["bigint"], rows: [[3]],
  more: [{ columns: ["n"], columnTypes: ["int"], rows: [[1], [2]], truncated: false }],
};

it("shows each result set of a CALL in its own tab, copying the open one", async () => {
  vi.spyOn(api, "query").mockResolvedValue(report);
  const write = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", { value: { writeText: write }, configurable: true });
  renderDock();
  await run("CALL report()");
  const first = await screen.findByRole("tab", { name: /Result 1\s*1 row/ });
  expect(first).toHaveAttribute("aria-selected", "true");
  expect(screen.getByRole("cell", { name: "3" })).toBeInTheDocument();
  expect(screen.getByRole("status")).toHaveTextContent("2 result sets");

  await userEvent.click(screen.getByRole("tab", { name: /Result 2\s*2 rows/ }));
  expect(screen.getByRole("cell", { name: "2" })).toBeInTheDocument();
  expect(screen.queryByRole("cell", { name: "3" })).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Copy CSV" }));
  expect(write).toHaveBeenCalledWith("n\n1\n2");

  await userEvent.click(editor()); // a new run opens on the first set
  await userEvent.keyboard("{Control>}{Enter}{/Control}");
  await waitFor(() => expect(screen.getByRole("tab", { name: /Result 1/ })).toHaveAttribute("aria-selected", "true"));
});

it("shows no tabs for a single result set", async () => {
  vi.spyOn(api, "query").mockResolvedValue(pets);
  renderDock();
  await run("SELECT name FROM pets");
  await screen.findByRole("cell", { name: "Rex" });
  expect(screen.queryByRole("tablist")).toBeNull();
});

it("asks before a write and sends the confirmation when told to run it", async () => {
  const query = vi
    .spyOn(api, "query")
    .mockResolvedValueOnce({ ...base, isWrite: true, requiresConfirmation: true })
    .mockResolvedValueOnce({ ...base, isWrite: true, rowsAffected: 3 });
  renderDock();
  await run("DELETE FROM pets");
  await userEvent.click(await screen.findByRole("button", { name: "Confirm & Run" }));
  expect(query).toHaveBeenLastCalledWith({ sql: "DELETE FROM pets", confirmed: true });
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("3 rows affected"));
});

it("keeps the SQL when collapsed and sums up the last run in the bar", async () => {
  vi.spyOn(api, "query").mockResolvedValue(pets);
  renderDock();
  await run("SELECT name FROM pets");
  await screen.findByRole("cell", { name: "Rex" });
  await userEvent.click(screen.getByRole("button", { name: "Collapse SQL" }));
  expect(screen.queryByPlaceholderText("SELECT * FROM users LIMIT 10;")).toBeNull();
  expect(screen.getByRole("region", { name: "SQL" })).toHaveTextContent(/2 rows/);
  await userEvent.click(screen.getByRole("button", { name: "Expand SQL" }));
  expect(editor()).toHaveValue("SELECT name FROM pets");
});

it("puts a query from History back in the editor", async () => {
  vi.spyOn(api, "query").mockResolvedValue(pets);
  renderDock();
  await run("SELECT name FROM pets");
  await screen.findByRole("cell", { name: "Rex" });
  await userEvent.clear(editor());
  await userEvent.click(screen.getByRole("button", { name: /History/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: /SELECT name FROM pets/ }));
  await waitFor(() => expect(editor()).toHaveValue("SELECT name FROM pets"));
});

it("runs only the selected statement and says which lines it was", async () => {
  const query = vi.spyOn(api, "query").mockResolvedValue(pets);
  renderDock();
  await userEvent.click(editor());
  await userEvent.paste("SELECT 1;\nSELECT name FROM pets;");
  const box = editor() as HTMLTextAreaElement;
  box.setSelectionRange(10, box.value.length);
  box.dispatchEvent(new Event("select", { bubbles: true }));
  expect(await screen.findByRole("button", { name: /Run selection/ })).toBeInTheDocument();
  await userEvent.keyboard("{Control>}{Enter}{/Control}");
  expect(query).toHaveBeenCalledWith({ sql: "SELECT name FROM pets;", confirmed: false });
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("selection, line 2"));
});

it("names each result column's type", async () => {
  vi.spyOn(api, "query").mockResolvedValue({ ...pets, columns: ["name", "age"], columnTypes: ["text", "int4"], rows: [["Rex", 3]] });
  renderDock();
  await run("SELECT name, age FROM pets");
  expect(await screen.findByRole("columnheader", { name: /age\s*int4/ })).toBeInTheDocument();
});

it("offers the table a misspelt name meant, and fixes the SQL", async () => {
  vi.spyOn(api, "query").mockRejectedValue(new Error("no such table: pet"));
  renderDock();
  await run("SELECT name\nFROM pet");
  expect(await screen.findByText(/Line 2/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "pets" }));
  expect(editor()).toHaveValue("SELECT name\nFROM pets");
});

it("remembers the project's history after the dock is rebuilt", async () => {
  vi.spyOn(api, "query").mockResolvedValue(pets);
  const first = renderDock();
  await run("SELECT name FROM pets");
  await screen.findByRole("cell", { name: "Rex" });
  first.unmount();
  renderDock();
  await userEvent.click(screen.getByRole("button", { name: /History/ }));
  expect(await screen.findByRole("menuitem", { name: /SELECT name FROM pets/ })).toBeInTheDocument();
});

it("resizes from the keyboard on its top edge", async () => {
  renderDock();
  const edge = screen.getByRole("separator", { name: "Resize SQL" });
  const before = Number(edge.getAttribute("aria-valuenow"));
  edge.focus();
  await userEvent.keyboard("{ArrowUp}");
  expect(Number(edge.getAttribute("aria-valuenow"))).toBeGreaterThan(before);
});

it("names the editor and announces why a query failed", async () => {
  vi.spyOn(api, "query").mockRejectedValue(new Error("no such table: petz"));
  renderDock();
  expect(screen.getByRole("textbox", { name: "SQL query" })).toHaveAccessibleDescription(/Escape/);
  await run("SELECT * FROM petz");
  expect(await screen.findByRole("alert")).toHaveTextContent("no such table: petz");
});

it("says so when the browser blocks copying", async () => {
  vi.spyOn(api, "query").mockResolvedValue(pets);
  renderDock();
  await run("SELECT * FROM pets");
  const user = userEvent.setup();
  vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new Error("denied"));
  await user.click(await screen.findByRole("button", { name: "Copy CSV" }));
  expect((await screen.findAllByText("Could not copy")).length).toBeGreaterThan(0);
});

it("shows and copies both columns when two share a name", async () => {
  vi.spyOn(api, "query").mockResolvedValue({ ...base, columns: ["id", "id", "id_2"], columnTypes: ["int4", "int4", "text"], rows: [[1, 7, "x"]] });
  renderDock();
  await run("SELECT u.id, p.id, p.id_2 FROM users u, pets p");
  expect(await screen.findByRole("cell", { name: "1" })).toBeInTheDocument();
  expect(screen.getByRole("cell", { name: "7" })).toBeInTheDocument();
  const user = userEvent.setup();
  await user.click(screen.getByRole("button", { name: "Copy CSV" }));
  expect(await navigator.clipboard.readText()).toBe("id,id,id_2\n1,7,x");
  await user.click(screen.getByRole("button", { name: "Copy JSON" }));
  // JSON keys must differ, so the repeat is numbered past any name already taken.
  await waitFor(async () => expect(JSON.parse(await navigator.clipboard.readText())).toEqual([{ id: 1, id_3: 7, id_2: "x" }]));
});

it("puts cleared SQL back on Undo", async () => {
  renderDock();
  await userEvent.click(editor());
  await userEvent.paste("SELECT name FROM pets");
  await userEvent.click(screen.getByRole("button", { name: "Clear" }));
  expect(editor()).toHaveValue("");
  await userEvent.click(await screen.findByRole("button", { name: "Undo" }));
  expect(editor()).toHaveValue("SELECT name FROM pets");
  expect(editor()).toHaveFocus();
  await waitFor(() => expect(screen.queryByText("Cleared the editor")).not.toBeInTheDocument());
});

const saved = (id: string, name: string, sql: string): SavedQuery => ({
  id, projectId: "p", name, sql, createdAt: "2026-12-07T00:00:00Z", updatedAt: "2026-12-07T00:00:00Z",
});

it("saves the editor under a name, then writes changes back to it", async () => {
  const save = vi
    .spyOn(api, "saveQuery")
    .mockImplementation((_p, body, id) => Promise.resolve(saved(id ?? "q1", body.name, body.sql)));
  renderDock();
  await userEvent.click(editor());
  await userEvent.paste("SELECT 1");
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await userEvent.type(await screen.findByLabelText("Name"), "  Orders{Enter}");
  expect(save).toHaveBeenLastCalledWith(expect.any(String), { name: "Orders", sql: "SELECT 1" }, undefined);
  expect(await screen.findByRole("button", { name: "Saved query Orders" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Save" })).toBeDisabled();

  await userEvent.click(editor());
  await userEvent.keyboard("{End} + 1");
  expect(screen.getByRole("button", { name: "Saved query Orders, edited" })).toBeInTheDocument();
  await userEvent.keyboard("{Control>}s{/Control}");
  expect(save).toHaveBeenLastCalledWith(expect.any(String), { name: "Orders", sql: "SELECT 1 + 1" }, "q1");
  expect(await screen.findByRole("button", { name: "Saved query Orders" })).toBeInTheDocument();
});

it("keeps the name popover open on a refusal and says why", async () => {
  vi.spyOn(api, "saveQuery").mockRejectedValue(new Error("a saved query with that name already exists"));
  renderDock();
  await userEvent.click(editor());
  await userEvent.paste("SELECT 1");
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await userEvent.type(await screen.findByLabelText("Name"), "Orders{Enter}");
  expect(await screen.findByRole("alert")).toHaveTextContent("already exists");
  expect(screen.getByLabelText("Name")).toHaveAttribute("aria-invalid", "true");
});

it("opens a saved query from the Saved menu, and Undo brings the old text back", async () => {
  vi.spyOn(api, "savedQueries").mockResolvedValue({ queries: [saved("q1", "Orders", "SELECT * FROM orders")] });
  renderDock();
  await userEvent.click(editor());
  await userEvent.paste("SELECT draft");
  await userEvent.click(await screen.findByRole("button", { name: "Saved queries, 1 saved" }));
  await userEvent.click(await screen.findByRole("menuitem", { name: /Orders/ }));
  expect(editor()).toHaveValue("SELECT * FROM orders");
  expect(screen.getByRole("button", { name: "Saved query Orders" })).toBeInTheDocument();
  await userEvent.click(await screen.findByRole("button", { name: "Undo" }));
  expect(editor()).toHaveValue("SELECT draft");
  expect(screen.queryByRole("button", { name: /Saved query/ })).not.toBeInTheDocument();
});

it("renames, and deletes after asking, keeping the editor's text", async () => {
  vi.spyOn(api, "savedQueries").mockResolvedValue({ queries: [saved("q1", "Orders", "SELECT 1")] });
  const save = vi.spyOn(api, "saveQuery").mockImplementation((_p, body, id) => Promise.resolve(saved(id ?? "q2", body.name, body.sql)));
  const del = vi.spyOn(api, "deleteQuery").mockResolvedValue();
  renderDock();
  await userEvent.click(await screen.findByRole("button", { name: "Saved queries, 1 saved" }));
  await userEvent.click(await screen.findByRole("menuitem", { name: /Orders/ }));
  await userEvent.click(editor());
  await userEvent.keyboard("{End} + 1");

  await userEvent.click(screen.getByRole("button", { name: /Saved query Orders/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: "Rename…" }));
  const name = await screen.findByLabelText("Name");
  expect(name).toHaveValue("Orders");
  await userEvent.clear(name);
  await userEvent.type(name, "All orders{Enter}");
  // A rename keeps what was saved, not the edit in progress.
  expect(save).toHaveBeenLastCalledWith(expect.any(String), { name: "All orders", sql: "SELECT 1" }, "q1");

  await userEvent.click(await screen.findByRole("button", { name: /Saved query All orders/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: "Delete…" }));
  await userEvent.click(await screen.findByRole("button", { name: "Delete" }));
  expect(del).toHaveBeenCalledWith(expect.any(String), "q1");
  await waitFor(() => expect(screen.queryByRole("button", { name: /Saved query/ })).not.toBeInTheDocument());
  expect(editor()).toHaveValue("SELECT 1 + 1");
});

it("opens a saved query asked for from elsewhere", async () => {
  const Wrapper = withClient(new QueryClient());
  render(
    <Wrapper>
      <ToastProvider>
        <TooltipProvider>
          <SqlDock open onOpenChange={() => {}} openRequest={{ query: saved("q9", "Refunds", "SELECT 9"), seq: 1 }} />
        </TooltipProvider>
      </ToastProvider>
    </Wrapper>,
  );
  expect(editor()).toHaveValue("SELECT 9");
  expect(screen.getByRole("button", { name: "Saved query Refunds" })).toBeInTheDocument();
});

describe("Explain", () => {
  const plan: PlanResult = {
    steps: [{ op: "Nested loop", rows: 12400, cost: 1850, children: [
      { op: "Seq scan", table: "customers", alias: "c", filter: "(country = 'Kenya')", fullScan: true, rows: 1900, cost: 1436 },
      { op: "Index scan", table: "orders", alias: "o", index: "orders_customer_idx", rows: 6.5, cost: 258 },
    ] }],
    raw: "Nested Loop  (cost=0.00..1850.00 rows=12400 width=8)",
    costs: true,
    measured: false,
    canMeasure: true,
    advice: { kind: "index", step: [0, 0], table: "customers", column: "country", sql: "CREATE INDEX customers_country_idx ON customers (country)", share: 0.78, tableRows: 120000, rows: 1900 },
  };
  const sql = "SELECT * FROM customers c JOIN orders o ON o.customer_id = c.id WHERE c.country = 'Kenya'";

  async function explain() {
    await userEvent.click(editor());
    await userEvent.paste(sql);
    await userEvent.keyboard("{Control>}{Shift>}{Enter}{/Shift}{/Control}");
  }

  it("explains on Ctrl+Shift+Enter: the verdict, then the steps with the advice's step chosen", async () => {
    const explainSpy = vi.spyOn(api, "explain").mockResolvedValue(plan);
    const query = vi.spyOn(api, "query");
    renderDock();
    await explain();
    expect(explainSpy).toHaveBeenCalledWith({ sql, measure: false });
    expect(await screen.findByText(/would let it go straight to them/)).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent("Plan · 3 steps");
    const steps = screen.getByRole("listbox", { name: "Steps" });
    expect(screen.getByRole("option", { selected: true })).toHaveTextContent(/Seq scan\s*customers/);
    await userEvent.click(steps);
    await userEvent.keyboard("{ArrowDown}");
    expect(screen.getByRole("option", { selected: true })).toHaveTextContent(/Index scan\s*orders/);
    // The statement lights the chosen step's table.
    expect(document.querySelector("mark")).toHaveTextContent("orders o");
    expect(query).not.toHaveBeenCalled();
  });

  it("writes the fix into the editor, selected to run, and never runs it", async () => {
    vi.spyOn(api, "explain").mockResolvedValue(plan);
    const query = vi.spyOn(api, "query");
    renderDock();
    await explain();
    await userEvent.click(await screen.findByRole("button", { name: "Write the index into the editor" }));
    expect(editor()).toHaveValue(`${sql}\n\nCREATE INDEX customers_country_idx ON customers (country);`);
    const area = editor() as HTMLTextAreaElement;
    await waitFor(() => expect(area.value.slice(area.selectionStart, area.selectionEnd)).toBe("CREATE INDEX customers_country_idx ON customers (country);"));
    expect(area).toHaveFocus();
    expect(screen.getByRole("button", { name: /Run selection/ })).toBeInTheDocument();
    expect(query).not.toHaveBeenCalled();
  });

  it("measures on request, then says what changed since the last Explain", async () => {
    const explainSpy = vi.spyOn(api, "explain").mockResolvedValueOnce(plan).mockResolvedValueOnce({
      ...plan, measured: true, time: 6.2, advice: undefined,
      steps: [{ op: "Index scan", table: "customers", cost: 96, rows: 12, actual: 1904, time: 6.2 }],
    });
    renderDock();
    await explain();
    await userEvent.click(await screen.findByRole("button", { name: "Run and measure" }));
    expect(explainSpy).toHaveBeenLastCalledWith({ sql, measure: true });
    expect(await screen.findByText("Cost 1,850 → 96 since the last Explain (−95%)")).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent("Plan · 1 step · 6.2 ms");
    expect(screen.getByRole("button", { name: "Estimate only" })).toBeInTheDocument();
  });

  it("offers no measuring where the database cannot, and shows the raw plan", async () => {
    vi.spyOn(api, "explain").mockResolvedValue({ ...plan, canMeasure: false });
    renderDock();
    await explain();
    await screen.findByText(/would let it go straight to them/);
    expect(screen.queryByRole("button", { name: "Run and measure" })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Raw" }));
    expect(screen.getByText(plan.raw, { normalizer: getDefaultNormalizer({ collapseWhitespace: false }) })).toBeInTheDocument();
  });

  it("shows why a statement cannot be explained, and Run brings the rows back", async () => {
    vi.spyOn(api, "explain").mockRejectedValue(new Error("explain one statement at a time: select it first"));
    vi.spyOn(api, "query").mockResolvedValue(pets);
    renderDock();
    await explain();
    expect(await screen.findByRole("alert")).toHaveTextContent("explain one statement at a time");
    await userEvent.keyboard("{Control>}{Enter}{/Control}");
    expect(await screen.findByRole("cell", { name: "Rex" })).toBeInTheDocument();
  });
});
