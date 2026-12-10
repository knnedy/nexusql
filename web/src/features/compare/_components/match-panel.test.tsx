import { QueryClient } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import type { Matching } from "@/shared/types/compare";
import { ToastProvider } from "@/shared/ui/toast";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { openProject, withClient } from "@/test/connection-cache";
import { MatchPanel } from "./match-panel";

const matching: Matching = {
  sql: 'BEGIN;\nDROP TABLE "loans";\nALTER TABLE "books" DROP COLUMN "legacy";\nCOMMIT;',
  statements: 2,
  skipped: ["schema_migrations: a migration tool's own table, left as it is"],
  deletes: ["books.legacy", "loans"],
};

function open(props: Partial<Parameters<typeof MatchPanel>[0]> = {}) {
  const onRan = vi.fn();
  const Wrapper = withClient(new QueryClient({ defaultOptions: { queries: { retry: false } } }));
  render(
    <Wrapper>
      <ToastProvider>
        <TooltipProvider>
          <MatchPanel target={{ kind: "project", id: "stg", schema: null }} here="shop" there="staging" kindsDiffer={null} onRan={onRan} {...props} />
        </TooltipProvider>
      </ToastProvider>
    </Wrapper>,
  );
  return onRan;
}

beforeEach(() => {
  vi.restoreAllMocks();
  openProject("shop");
  vi.spyOn(api.readOnly, "get").mockResolvedValue({ readOnly: false });
  vi.spyOn(api, "rowCounts").mockResolvedValue({ counts: { loans: { rows: 412, kind: "exact" } } });
});

it("lists what it deletes and runs the SQL shown once they are confirmed", async () => {
  vi.spyOn(api, "match").mockResolvedValue(matching);
  const run = vi.spyOn(api, "runMatch").mockResolvedValue(matching);
  const onRan = open();
  expect(await screen.findByText("Deletes 1 table and 1 column, with their data")).toBeInTheDocument();
  expect(await screen.findByText("412 rows")).toBeInTheDocument();
  expect(screen.getByText("schema_migrations: a migration tool's own table, left as it is")).toBeInTheDocument();
  expect(screen.getByText("SQL · 2 statements")).toBeInTheDocument();
  const button = screen.getByRole("button", { name: "Run on shop" });
  expect(button).toBeDisabled();
  await userEvent.click(screen.getByRole("checkbox", { name: "Delete them when this runs" }));
  await userEvent.click(button);
  expect(run).toHaveBeenCalledWith("stg", undefined, matching.sql);
  expect(await screen.findByRole("heading", { name: "Ran 2 statements on shop" })).toBeInTheDocument();
  expect(screen.getByText("1 difference this database can't change in place still shows under Differences.")).toBeInTheDocument();
  expect(onRan).toHaveBeenCalled();
});

it("says the projects match once nothing is left", async () => {
  const all = { ...matching, skipped: [], deletes: [] };
  vi.spyOn(api, "match").mockResolvedValue(all);
  vi.spyOn(api, "runMatch").mockResolvedValue(all);
  open();
  await userEvent.click(await screen.findByRole("button", { name: "Run on shop" }));
  expect(await screen.findByRole("heading", { name: "shop matches staging" })).toBeInTheDocument();
  expect(screen.getByText("Ran 2 statements.")).toBeInTheDocument();
});

it("runs nothing on a read-only connection", async () => {
  vi.spyOn(api.readOnly, "get").mockResolvedValue({ readOnly: true });
  vi.spyOn(api, "match").mockResolvedValue({ ...matching, deletes: [] });
  open();
  expect(await screen.findByText(/Read-only: switch to Read-write to run it/)).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Run on shop" })).toBeDisabled();
  expect(screen.getByRole("button", { name: "Copy" })).toBeEnabled();
});

it("shows the SQL anew when a schema changed since it was written", async () => {
  const fresh = { ...matching, sql: "BEGIN;\nDROP TABLE \"loans\";\nCOMMIT;", statements: 1, deletes: ["loans"] };
  vi.spyOn(api, "match").mockResolvedValueOnce(matching).mockResolvedValue(fresh);
  const run = vi.spyOn(api, "runMatch").mockRejectedValue(new Error("a schema changed since this SQL was written; review it again"));
  open();
  await userEvent.click(await screen.findByRole("checkbox", { name: "Delete them when this runs" }));
  await userEvent.click(screen.getByRole("button", { name: "Run on shop" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("A schema changed since this SQL was written, so it didn't run");
  expect(await screen.findByText("SQL · 1 statement")).toBeInTheDocument();
  expect(screen.getByRole("checkbox", { name: "Delete them when this runs" })).not.toBeChecked();
  expect(run).toHaveBeenCalledTimes(1);
});

it("says why a refusal stopped it", async () => {
  vi.spyOn(api, "match").mockResolvedValue({ ...matching, deletes: [] });
  vi.spyOn(api, "runMatch").mockRejectedValue(new Error("column \"title\" contains null values"));
  open();
  await userEvent.click(await screen.findByRole("button", { name: "Run on shop" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("Didn't run: column \"title\" contains null values");
});

it("writes no SQL across kinds of database", async () => {
  const match = vi.spyOn(api, "match");
  open({ kindsDiffer: "staging is a MySQL database and shop PostgreSQL." });
  expect(await screen.findByRole("heading", { name: "No SQL across kinds" })).toBeInTheDocument();
  expect(match).not.toHaveBeenCalled();
});

it("says when nothing can run here", async () => {
  vi.spyOn(api, "match").mockResolvedValue({ sql: "", statements: 0, skipped: ["notes.shout: what it computes can't change in place"], deletes: [] });
  open();
  expect(await screen.findByRole("heading", { name: "Nothing to run here" })).toBeInTheDocument();
  expect(screen.getByText("notes.shout: what it computes can't change in place")).toBeInTheDocument();
  await waitFor(() => expect(screen.queryByRole("button", { name: "Run on shop" })).not.toBeInTheDocument());
});

it("words the SQL to go back to a snapshot, and runs it there", async () => {
  vi.spyOn(api.snapshots, "match").mockResolvedValue({ ...matching, deletes: [] });
  const run = vi.spyOn(api.snapshots, "runMatch").mockResolvedValue({ ...matching, skipped: [] });
  const onRan = open({ target: { kind: "snapshot", project: "shop", id: "s2" }, there: "before reviews", takenAt: "Dec 9, 14:02" });
  expect(await screen.findByText(/to put its schema back as it was in/)).toHaveTextContent(
    "Runs on shop to put its schema back as it was in before reviews (Dec 9, 14:02). A snapshot holds no rows: anything it brings back comes back empty.",
  );
  await userEvent.click(screen.getByRole("button", { name: "Go back on shop" }));
  expect(run).toHaveBeenCalledWith("shop", "s2", matching.sql);
  expect(await screen.findByRole("heading", { name: "shop is back as it was in before reviews" })).toBeInTheDocument();
  expect(onRan).toHaveBeenCalled();
});
