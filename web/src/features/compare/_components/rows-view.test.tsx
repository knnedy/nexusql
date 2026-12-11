import { QueryClient } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { beforeEach, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import type { Comparison, RowComparison, RowMatching } from "@/shared/types/compare";
import type { Project } from "@/shared/types/project";
import { ToastProvider } from "@/shared/ui/toast";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { openProject, withClient } from "@/test/connection-cache";
import { CompareView, type CompareChoice, type TakeAnchor } from "./compare-view";

const project = (id: string, name: string) => ({ id, name, provider: "sqlite", displayUri: "", createdAt: "", lastOpenedAt: "" }) as Project;
const comparison: Comparison = { there: { id: "prod", name: "prod", provider: "sqlite" }, schema: "", schemas: [], diff: { tables: [], views: [], enums: [] } };
const base = { notCompared: [], counts: { changed: 0, onlyHere: 0, onlyThere: 0 }, changed: [], onlyHere: [], onlyThere: [] };
const rowsCmp: RowComparison = {
  there: comparison.there,
  schema: "",
  tables: [
    {
      ...base,
      name: "orders",
      key: ["id"],
      columns: ["id", "status"],
      hereRows: 3,
      thereRows: 3,
      counts: { changed: 3, onlyHere: 0, onlyThere: 0 },
      changed: [
        { here: [5, "refunded"], there: [5, "paid"], differs: ["status"] },
        { here: [6, "refunded"], there: [6, "paid"], differs: ["status"] },
        { here: [7, null], there: [7, ""], differs: ["status"] },
      ],
    },
    {
      ...base,
      name: "customers",
      key: ["id"],
      columns: ["id", "name", "country"],
      notCompared: ["vip"],
      hereRows: 1,
      thereRows: 1,
      counts: { changed: 0, onlyHere: 1, onlyThere: 1 },
      onlyHere: [[9, "New Person", "Kenya"]],
      onlyThere: [[8, "Ivan Novak", "Peru"]],
    },
    { ...base, name: "events", key: ["id"], columns: ["id"], hereRows: 20000, thereRows: 20000, counts: { changed: 12000, onlyHere: 0, onlyThere: 0 }, tooMany: true },
    { ...base, name: "same", key: ["id"], columns: ["id"], hereRows: 4, thereRows: 4 },
    { ...base, name: "audit_log", key: [], columns: [], hereRows: 0, thereRows: 0, leftOut: "no primary key to pair its rows by" },
  ],
};
const matching: RowMatching = {
  sql: `BEGIN;\nUPDATE "orders" SET "status" = 'paid' WHERE "id" IN (5, 6);\nDELETE FROM "customers" WHERE "id" = 9;\nCOMMIT;`,
  statements: 2,
  deletes: [{ table: "customers", rows: 1, keys: ["9"] }],
  skipped: ["events: 12000 differences, more than Compare lists; copy its rows with Export, SQL data, instead"],
};

function Harness() {
  const [choice, setChoice] = useState<CompareChoice>({ with: "prod", withSchema: null, snapshot: null });
  const [rows, setRows] = useState(false);
  const [sql, setSql] = useState(false);
  const [taking, setTaking] = useState<TakeAnchor | null>(null);
  return <CompareView {...choice} onChange={setChoice} rows={rows} onRows={setRows} sql={sql} onSql={setSql} onRan={() => {}} taking={taking} onTaking={setTaking} />;
}

function open() {
  const Wrapper = withClient(new QueryClient({ defaultOptions: { queries: { retry: false } } }));
  render(
    <Wrapper>
      <ToastProvider>
        <TooltipProvider>
          <Harness />
        </TooltipProvider>
      </ToastProvider>
    </Wrapper>,
  );
}

beforeEach(() => {
  vi.restoreAllMocks();
  openProject("shop");
  vi.spyOn(api.projects, "list").mockResolvedValue({ projects: [project("shop", "shop"), project("prod", "prod")], passwords: "keychain" });
  vi.spyOn(api.snapshots, "list").mockResolvedValue({ snapshots: [] });
  vi.spyOn(api.readOnly, "get").mockResolvedValue({ readOnly: false });
  vi.spyOn(api, "compare").mockResolvedValue(comparison);
});

it("compares rows only when asked, and shows what differs table by table", async () => {
  const compareRows = vi.spyOn(api, "compareRows").mockResolvedValue(rowsCmp);
  open();
  const by = await screen.findByRole("group", { name: "Compare by" });
  expect(compareRows).not.toHaveBeenCalled();
  await userEvent.click(within(by).getByRole("button", { name: "Rows" }));
  expect(compareRows).toHaveBeenCalledWith("prod", undefined);

  for (const part of ["3 tables differ", "12,003 rows changed", "1 only in shop", "1 only in prod", "1 table left out"]) {
    expect(await screen.findByText(part)).toBeInTheDocument();
  }
  const orders = screen.getByRole("region", { name: "orders" });
  expect(within(orders).getByText("2 rows")).toBeInTheDocument(); // changed alike: one line
  expect(within(orders).getByText("5, 6")).toBeInTheDocument();
  expect(within(orders).getByText("refunded").closest("mark")).not.toBeNull();
  expect(within(orders).getByText("NULL")).toBeInTheDocument();
  expect(within(orders).getByText("empty")).toBeInTheDocument();

  const customers = screen.getByRole("region", { name: "customers" });
  expect(screen.getByText(/1 row each · paired by id · vip not compared/)).toBeInTheDocument();
  expect(within(customers).getByText("not in shop")).toBeInTheDocument();
  expect(within(customers).getByText("not in prod")).toBeInTheDocument();
  expect(within(customers).getByText("Ivan Novak")).toBeInTheDocument();

  expect(within(screen.getByRole("region", { name: "events" })).getByText(/12,000 rows differ, too many to list/)).toBeInTheDocument();
  expect(screen.queryByRole("region", { name: "same" })).not.toBeInTheDocument();
  expect(screen.getByRole("region", { name: "audit_log" })).toHaveTextContent("left out: no primary key to pair its rows by");
});

it("compares rows again, and only with a project: a snapshot holds none", async () => {
  const compareRows = vi.spyOn(api, "compareRows").mockResolvedValue(rowsCmp);
  vi.spyOn(api.snapshots, "list").mockResolvedValue({ snapshots: [{ id: "s1", projectId: "shop", name: "before", schema: "", provider: "sqlite", tables: 1, views: 0, takenAt: "2026-12-09T14:02:00" }] });
  vi.spyOn(api.snapshots, "compare").mockResolvedValue(comparison);
  open();
  await userEvent.click(within(await screen.findByRole("group", { name: "Compare by" })).getByRole("button", { name: "Rows" }));
  await screen.findByText("3 tables differ");
  await userEvent.click(screen.getByRole("button", { name: "Compare again" }));
  await waitFor(() => expect(compareRows).toHaveBeenCalledTimes(2));

  await userEvent.click(screen.getByRole("combobox", { name: "Snapshot or project to compare with" }));
  await userEvent.click(await screen.findByRole("option", { name: /before/ }));
  expect(await screen.findByRole("heading", { name: "No changes since before" })).toBeInTheDocument();
  expect(screen.queryByRole("group", { name: "Compare by" })).not.toBeInTheDocument();
  expect(screen.queryByText("3 tables differ")).not.toBeInTheDocument();
});

it("says when the rows match, naming what was left out", async () => {
  vi.spyOn(api, "compareRows").mockResolvedValue({ ...rowsCmp, tables: rowsCmp.tables.slice(3) });
  open();
  await userEvent.click(within(await screen.findByRole("group", { name: "Compare by" })).getByRole("button", { name: "Rows" }));
  const middle = (await screen.findByRole("heading", { name: "Same rows" })).parentElement!;
  expect(middle).toHaveTextContent("shop and prod hold the same rows in the 1 table compared.");
  expect(middle).toHaveTextContent("audit_log left out: no primary key to pair its rows by");
});

it("runs the SQL to match rows once the deletes are ticked, then compares again", async () => {
  const compareRows = vi.spyOn(api, "compareRows").mockResolvedValue(rowsCmp);
  vi.spyOn(api, "matchRows").mockResolvedValue(matching);
  const run = vi.spyOn(api, "runMatchRows").mockResolvedValue(matching);
  open();
  await userEvent.click(within(await screen.findByRole("group", { name: "Compare by" })).getByRole("button", { name: "Rows" }));
  await userEvent.click(await screen.findByRole("button", { name: "SQL to match rows" }));

  const deletes = await screen.findByRole("region", { name: "Deletes" });
  expect(deletes).toHaveTextContent("Deletes 1 row");
  expect(deletes).toHaveTextContent("customers 1 row (9)");
  expect(screen.getByRole("region", { name: "Not done here" })).toHaveTextContent("events: 12000 differences");
  const go = screen.getByRole("button", { name: "Run on shop" });
  expect(go).toBeDisabled();
  await userEvent.click(within(deletes).getByRole("checkbox", { name: "Delete them when this runs" }));
  await userEvent.click(go);
  expect(run).toHaveBeenCalledWith("prod", undefined, matching.sql);
  await waitFor(() => expect(compareRows).toHaveBeenCalledTimes(2));
});

it("shows the SQL as it is now when the rows changed before it ran", async () => {
  const fresh = { ...matching, sql: matching.sql.replace("(5, 6)", "(5, 6, 7)") };
  vi.spyOn(api, "compareRows").mockResolvedValue(rowsCmp);
  vi.spyOn(api, "matchRows").mockResolvedValueOnce(matching).mockResolvedValue(fresh);
  vi.spyOn(api, "runMatchRows").mockRejectedValue(new Error("the rows changed since this SQL was written; review it again"));
  open();
  await userEvent.click(within(await screen.findByRole("group", { name: "Compare by" })).getByRole("button", { name: "Rows" }));
  await userEvent.click(await screen.findByRole("button", { name: "SQL to match rows" }));
  await userEvent.click(await screen.findByRole("checkbox", { name: "Delete them when this runs" }));
  await userEvent.click(screen.getByRole("button", { name: "Run on shop" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("The rows changed since this SQL was written");
  expect(screen.getByRole("checkbox", { name: "Delete them when this runs" })).not.toBeChecked();
  expect(screen.getByText(/\(5, 6, 7\)/)).toBeInTheDocument();
});
