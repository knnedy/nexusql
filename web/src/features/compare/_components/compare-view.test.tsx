import { QueryClient } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { beforeEach, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import type { Comparison, Snapshot } from "@/shared/types/compare";
import type { Project } from "@/shared/types/project";
import { ToastProvider } from "@/shared/ui/toast";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { openProject, withClient } from "@/test/connection-cache";
import { CompareView, type CompareChoice, type TakeAnchor } from "./compare-view";

const project = (id: string, name: string) => ({ id, name, provider: "postgres", displayUri: "", createdAt: "", lastOpenedAt: "" }) as Project;
const comparison: Comparison = {
  there: { id: "stg", name: "staging", provider: "postgres" },
  schema: "public",
  schemas: [
    { name: "public", tables: 4 },
    { name: "archive", tables: 1 },
  ],
  diff: {
    tables: [
      {
        name: "books",
        side: "both",
        columns: [
          { name: "isbn", side: "there", there: { type: "text" } },
          { name: "title", side: "both", here: { type: "text", required: true }, there: { type: "varchar(200)", required: true }, differs: ["type"] },
        ],
        keys: [{ kind: "reference", side: "both", here: "(publisher_id) → publishers (id) on delete set null", there: "(publisher_id) → publishers (id)" }],
      },
      { name: "loans", side: "here" },
    ],
    views: [{ name: "cheap", side: "both", here: "SELECT 1", there: "SELECT 2" }],
    enums: [],
  },
};

const snapshot = (id: string, name: string, takenAt: string): Snapshot => ({ id, projectId: "shop", name, schema: "public", provider: "postgres", tables: 4, views: 1, takenAt });
const SNAPSHOTS = [snapshot("s2", "before reviews", "2026-12-09T14:02:00"), snapshot("s1", "v1.0 release", "2026-12-02T09:41:00")];

function Harness({ start }: { start: Partial<CompareChoice> }) {
  const [choice, setChoice] = useState<CompareChoice>({ with: null, withSchema: null, snapshot: null, ...start });
  const [sql, setSql] = useState(false);
  const [rows, setRows] = useState(false);
  const [taking, setTaking] = useState<TakeAnchor | null>(null);
  return (
    <>
      <CompareView {...choice} onChange={setChoice} rows={rows} onRows={setRows} sql={sql} onSql={setSql} onRan={() => {}} taking={taking} onTaking={setTaking} />
      <output aria-label="Address">{JSON.stringify(choice)}</output>
    </>
  );
}

function open(start: string | Partial<CompareChoice> | null = null) {
  const Wrapper = withClient(new QueryClient({ defaultOptions: { queries: { retry: false } } }));
  render(
    <Wrapper>
      <ToastProvider>
        <TooltipProvider>
          <Harness start={typeof start === "string" ? { with: start } : (start ?? {})} />
        </TooltipProvider>
      </ToastProvider>
    </Wrapper>,
  );
}

beforeEach(() => {
  vi.restoreAllMocks();
  openProject("shop");
  vi.spyOn(api.projects, "list").mockResolvedValue({ projects: [project("shop", "shop"), project("stg", "staging")], passwords: "keychain" });
  vi.spyOn(api.snapshots, "list").mockResolvedValue({ snapshots: [] });
  vi.spyOn(api, "schema").mockResolvedValue({ tables: [{ name: "books" }, { name: "loans" }], views: [{ name: "cheap" }] } as never);
});

it("waits for a project to be chosen, then shows what differs on each side", async () => {
  const compare = vi.spyOn(api, "compare").mockResolvedValue(comparison);
  open();
  await userEvent.click(await screen.findByRole("combobox", { name: "Snapshot or project to compare with" }));
  expect(compare).not.toHaveBeenCalled();
  await userEvent.click(await screen.findByRole("option", { name: /staging/ }));
  expect(compare).toHaveBeenCalledWith("stg", undefined);

  expect(await screen.findByText("1 table differs")).toBeInTheDocument();
  expect(screen.getByText("1 only in shop")).toBeInTheDocument();
  expect(screen.getByText("1 view differs")).toBeInTheDocument();
  const books = screen.getByRole("region", { name: "books" });
  expect(within(books).getByText("varchar(200)").tagName).toBe("MARK");
  expect(within(books).queryByText("required", { selector: "mark" })).not.toBeInTheDocument(); // the same on both sides
  expect(within(books).getByText("not here")).toBeInTheDocument();
  expect(within(books).getByText("(publisher_id) → publishers (id) on delete set null").tagName).toBe("MARK");
  expect(screen.getByText("only in shop")).toBeInTheDocument();
  expect(screen.getByText("SELECT 2").tagName).toBe("PRE"); // SQL side by side, not marked

  await userEvent.click(screen.getByRole("combobox", { name: "Schema in staging" }));
  await userEvent.click(await screen.findByRole("option", { name: /archive/ }));
  await waitFor(() => expect(compare).toHaveBeenLastCalledWith("stg", "archive"));
});

it("says when the schemas match", async () => {
  vi.spyOn(api, "compare").mockResolvedValue({ ...comparison, schemas: [], diff: { tables: [], views: [], enums: [] } });
  open("stg");
  expect(await screen.findByRole("heading", { name: "Same schema" })).toBeInTheDocument();
  expect(screen.queryByRole("combobox", { name: "Schema in staging" })).not.toBeInTheDocument();
});

it("says why the other project can't be read, and tries again", async () => {
  const compare = vi.spyOn(api, "compare").mockRejectedValueOnce(new Error("password authentication failed")).mockResolvedValue(comparison);
  open("stg");
  expect(await screen.findByRole("alert")).toHaveTextContent("Couldn't read staging: password authentication failed");
  await userEvent.click(screen.getByRole("button", { name: "Try again" }));
  expect(await screen.findByText("1 table differs")).toBeInTheDocument();
  expect(compare).toHaveBeenCalledTimes(2);
});

it("offers a snapshot or Projects when there is nothing to compare with yet", async () => {
  vi.spyOn(api.projects, "list").mockResolvedValue({ projects: [project("shop", "shop")], passwords: "keychain" });
  const take = vi.spyOn(api.snapshots, "take").mockResolvedValue(SNAPSHOTS[0]);
  open();
  const middle = (await screen.findByRole("heading", { name: "Nothing to compare with yet" })).parentElement!;
  expect(within(middle).getByRole("link", { name: "Open Projects" })).toHaveAttribute("href", "/projects");
  await userEvent.click(within(middle).getByRole("button", { name: "Take snapshot" }));
  const dialog = await screen.findByRole("dialog", { name: "Take a snapshot of shop" });
  expect(dialog).toHaveTextContent("Saves shop's schema as it is now (2 tables, 1 view), not its rows");
  const name = within(dialog).getByRole("textbox", { name: "Name" });
  expect((name as HTMLInputElement).value).not.toBe("");
  await userEvent.clear(name);
  await userEvent.type(name, "  before reviews ");
  await userEvent.click(within(dialog).getByRole("button", { name: "Save snapshot" }));
  expect(take).toHaveBeenCalledWith("shop", "before reviews");
  await waitFor(() => expect(screen.queryByRole("dialog", { name: "Take a snapshot of shop" })).not.toBeInTheDocument());
  expect(screen.getByText("Saved snapshot “before reviews”")).toBeInTheDocument();
});

it("keeps the popover open and says why when a name is taken", async () => {
  vi.spyOn(api.snapshots, "take").mockRejectedValue(new Error("a snapshot named before reviews already exists"));
  open();
  await userEvent.click(await screen.findByRole("button", { name: "Take snapshot" }));
  const dialog = await screen.findByRole("dialog", { name: "Take a snapshot of shop" });
  await userEvent.click(within(dialog).getByRole("button", { name: "Save snapshot" }));
  expect(await within(dialog).findByRole("alert")).toHaveTextContent("A snapshot named before reviews already exists");
  expect(within(dialog).getByRole("textbox", { name: "Name" })).toHaveAttribute("aria-invalid", "true");
});

it("lists snapshots first in the picker and compares the schema now with one", async () => {
  vi.spyOn(api.snapshots, "list").mockResolvedValue({ snapshots: SNAPSHOTS });
  const compare = vi.spyOn(api.snapshots, "compare").mockResolvedValue({ ...comparison, there: { id: "s2", name: "before reviews", provider: "postgres" }, schemas: [] });
  open();
  await userEvent.click(await screen.findByRole("combobox", { name: "Snapshot or project to compare with" }));
  const groups = await screen.findAllByRole("group");
  expect(groups.map((g) => within(g).getAllByRole("option").map((o) => o.textContent))).toEqual([
    ["before reviewsDec 9, 14:02", "v1.0 releaseDec 2, 09:41"],
    ["stagingPostgreSQL"],
  ]);
  await userEvent.click(screen.getByRole("option", { name: /before reviews/ }));
  expect(compare).toHaveBeenCalledWith("shop", "s2");

  expect(await screen.findByText("1 added since")).toBeInTheDocument();
  const books = screen.getByRole("region", { name: "books" });
  expect(within(books).getByText("gone since")).toBeInTheDocument();
  expect(within(books).getAllByText("now").length).toBeGreaterThan(0);
  expect(screen.getByRole("button", { name: "SQL to go back" })).toBeInTheDocument();
});

it("lists snapshots before anything is chosen, and asks in place before deleting one", async () => {
  vi.spyOn(api.snapshots, "list").mockResolvedValueOnce({ snapshots: SNAPSHOTS }).mockResolvedValue({ snapshots: SNAPSHOTS.slice(1) });
  const del = vi.spyOn(api.snapshots, "delete").mockResolvedValue();
  const compare = vi.spyOn(api.snapshots, "compare").mockResolvedValue(comparison);
  open();
  const list = await screen.findByRole("region", { name: /Snapshots of shop/ });
  expect(within(list).getAllByRole("row").slice(1).map((r) => within(r).getAllByRole("cell")[0].textContent)).toEqual(["before reviews", "v1.0 release"]);

  await userEvent.click(within(list).getByRole("button", { name: "Delete before reviews" }));
  expect(within(list).getByText("Delete this snapshot? It can't be undone.")).toBeInTheDocument();
  await userEvent.click(within(list).getByRole("button", { name: "Keep" }));
  expect(del).not.toHaveBeenCalled();
  await waitFor(() => expect(within(list).getByRole("button", { name: "Delete before reviews" })).toHaveFocus());
  await userEvent.click(within(list).getByRole("button", { name: "Delete before reviews" }));
  await userEvent.click(within(list).getByRole("button", { name: "Delete" }));
  expect(del).toHaveBeenCalledWith("shop", "s2");
  await waitFor(() => expect(within(list).queryByText("before reviews")).not.toBeInTheDocument());

  await userEvent.click(within(list).getByRole("button", { name: "Compare with v1.0 release" }));
  expect(compare).toHaveBeenCalledWith("shop", "s1");
});

it("deletes the snapshot compared with from the header and goes back to the list", async () => {
  vi.spyOn(api.snapshots, "list").mockResolvedValueOnce({ snapshots: SNAPSHOTS }).mockResolvedValue({ snapshots: SNAPSHOTS.slice(1) });
  vi.spyOn(api.snapshots, "compare").mockResolvedValue(comparison);
  const del = vi.spyOn(api.snapshots, "delete").mockResolvedValue();
  open({ snapshot: "s2" });
  await userEvent.click(await screen.findByRole("button", { name: "Delete snapshot" }));
  await userEvent.click(screen.getByRole("button", { name: "Delete" }));
  expect(del).toHaveBeenCalledWith("shop", "s2");
  expect(await screen.findByRole("region", { name: /Snapshots of shop/ })).toBeInTheDocument();
  expect(screen.getByRole("status", { name: "Address" })).toHaveTextContent('{"with":null,"withSchema":null,"snapshot":null}');
});

it("lists the snapshots, not the empty state, when there are no other projects", async () => {
  vi.spyOn(api.projects, "list").mockResolvedValue({ projects: [project("shop", "shop")], passwords: "keychain" });
  vi.spyOn(api.snapshots, "list").mockResolvedValue({ snapshots: SNAPSHOTS });
  open();
  expect(await screen.findByRole("region", { name: /Snapshots of shop/ })).toBeInTheDocument();
  expect(screen.getByText(/Pick a snapshot of shop to see what changed since\. To compare with another database/)).toBeInTheDocument();
  expect(screen.queryByRole("heading", { name: "Nothing to compare with yet" })).not.toBeInTheDocument();
});

it("switches to the SQL that makes this project match, and refuses it across kinds", async () => {
  vi.spyOn(api, "compare").mockResolvedValue({ ...comparison, there: { ...comparison.there, provider: "mysql" } });
  vi.spyOn(api.readOnly, "get").mockResolvedValue({ readOnly: false });
  open("stg");
  await userEvent.click(await screen.findByRole("button", { name: "SQL to match" }));
  expect(await screen.findByRole("heading", { name: "No SQL across kinds" })).toBeInTheDocument();
  expect(screen.getByText(/staging is a MySQL database and shop PostgreSQL\./)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Differences" }));
  expect(screen.getByRole("region", { name: "books" })).toBeInTheDocument();
});
