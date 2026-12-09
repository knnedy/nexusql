import { QueryClient } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { beforeEach, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import type { Comparison } from "@/shared/types/compare";
import type { Project } from "@/shared/types/project";
import { ToastProvider } from "@/shared/ui/toast";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { openProject, withClient } from "@/test/connection-cache";
import { CompareView } from "./compare-view";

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

function Harness({ start = null as string | null }) {
  const [withId, setWith] = useState(start);
  const [schema, setSchema] = useState<string | null>(null);
  const [sql, setSql] = useState(false);
  return (
    <CompareView
      withId={withId}
      withSchema={schema}
      onChange={(id, s) => {
        setWith(id);
        setSchema(s);
      }}
      sql={sql}
      onSql={setSql}
      onRan={() => {}}
    />
  );
}

function open(start: string | null = null) {
  const Wrapper = withClient(new QueryClient({ defaultOptions: { queries: { retry: false } } }));
  render(
    <Wrapper>
      <ToastProvider>
        <TooltipProvider>
          <Harness start={start} />
        </TooltipProvider>
      </ToastProvider>
    </Wrapper>,
  );
}

beforeEach(() => {
  vi.restoreAllMocks();
  openProject("shop");
  vi.spyOn(api.projects, "list").mockResolvedValue({ projects: [project("shop", "shop"), project("stg", "staging")], passwords: "keychain" });
});

it("waits for a project to be chosen, then shows what differs on each side", async () => {
  const compare = vi.spyOn(api, "compare").mockResolvedValue(comparison);
  open();
  await userEvent.click(await screen.findByRole("combobox", { name: "Project to compare with" }));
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

it("points to Projects when no other project is saved", async () => {
  vi.spyOn(api.projects, "list").mockResolvedValue({ projects: [project("shop", "shop")], passwords: "keychain" });
  open();
  expect(await screen.findByRole("heading", { name: "Nothing to compare with" })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Open Projects" })).toHaveAttribute("href", "/projects");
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
