import { QueryClient } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import type { EditingInfo, TableSpec } from "@/shared/types/editing";
import type { Table } from "@/shared/types/schema";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { openProject, withClient } from "@/test/connection-cache";
import { NewTableDialog } from "./new-table-dialog";

const info: EditingInfo = {
  types: [
    { kind: "text", type: "text" }, { kind: "short_text", type: "varchar(255)" }, { kind: "integer", type: "integer" },
    { kind: "big_integer", type: "bigint" }, { kind: "auto_number", type: "bigint identity" }, { kind: "decimal", type: "numeric(12,2)" },
    { kind: "boolean", type: "boolean" }, { kind: "date", type: "date" }, { kind: "datetime", type: "timestamptz" },
    { kind: "json", type: "jsonb" }, { kind: "uuid", type: "uuid" },
  ],
  add: { unique: true, referenceDefault: true, timeDefault: true, requiredNeedsDefault: false },
  drop: { unique: false, indexed: false, ownReference: false, checked: false },
  atomic: true,
  change: { columns: true },
  rebuild: false,
};
const books = {
  name: "books", schema: "public", primaryKey: ["id"],
  fields: [{ name: "id", nativeType: "integer", isPrimaryKey: true }, { name: "title", nativeType: "text" }],
} as Table;

function wrap(ui: React.ReactNode) {
  const Wrapper = withClient(new QueryClient());
  return render(
    <Wrapper>
      <TooltipProvider>{ui}</TooltipProvider>
    </Wrapper>,
  );
}

beforeEach(() => {
  vi.restoreAllMocks();
  openProject("shop");
  vi.spyOn(api, "editing").mockResolvedValue(info);
});

const preview = (sql = "CREATE TABLE ...") => vi.spyOn(api, "createTable").mockImplementation((_s, p) => (p ? Promise.resolve({ sql }) : Promise.resolve({ sql })));

it("creates a table from its name and columns, showing the SQL first", async () => {
  const create = preview('CREATE TABLE "public"."loans" (…)');
  const created = vi.fn();
  wrap(<NewTableDialog open onClose={() => {}} onCreated={created} tables={[books]} provider="postgres" />);
  const dialog = await screen.findByRole("dialog", { name: "New table" });
  expect(within(dialog).getByText(/public/)).toBeInTheDocument();
  await userEvent.type(within(dialog).getByLabelText("Table name"), "loans");
  await userEvent.click(within(dialog).getByRole("button", { name: "Add column" }));
  await userEvent.type(within(dialog).getByRole("textbox", { name: "Name of column 2" }), "book_id");
  await userEvent.click(within(dialog).getByRole("button", { name: /^Key of book_id/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: /books/ }));
  expect(within(dialog).getByText("Same as key")).toBeInTheDocument();

  expect(await within(dialog).findByText('CREATE TABLE "public"."loans" (…)')).toBeInTheDocument();
  const button = within(dialog).getByRole("button", { name: "Create table" });
  await waitFor(() => expect(button).toBeEnabled());
  await userEvent.click(button);
  const spec: TableSpec = {
    name: "loans",
    columns: [
      { name: "id", kind: "auto_number", required: true, default: { kind: "none", value: "" }, key: "primary" },
      { name: "book_id", kind: "", required: false, default: { kind: "none", value: "" }, key: "", references: { table: "books", column: "id", onDelete: "NO ACTION" } },
    ],
  };
  expect(create).toHaveBeenLastCalledWith(spec);
  await waitFor(() => expect(created).toHaveBeenCalledWith("loans"));
});

it("says a taken name at once and asks the server nothing", async () => {
  const create = preview();
  wrap(<NewTableDialog open onClose={() => {}} onCreated={() => {}} tables={[books]} provider="postgres" />);
  const dialog = await screen.findByRole("dialog", { name: "New table" });
  await userEvent.type(within(dialog).getByLabelText("Table name"), "Books");
  expect(within(dialog).getByText(/A table named/)).toHaveTextContent("A table named books already exists.");
  expect(within(dialog).getByLabelText("Table name")).toHaveAttribute("aria-invalid", "true");
  expect(within(dialog).getByRole("button", { name: "Create table" })).toBeDisabled();
  await new Promise((r) => setTimeout(r, 400));
  expect(create).not.toHaveBeenCalled();
});

it("shows what the server refuses in the preview, and keeps Create off", async () => {
  vi.spyOn(api, "createTable").mockRejectedValue(new Error("note: the default is not valid JSON"));
  wrap(<NewTableDialog open onClose={() => {}} onCreated={() => {}} tables={[]} provider="sqlite" />);
  const dialog = await screen.findByRole("dialog", { name: "New table" });
  await userEvent.type(within(dialog).getByLabelText("Table name"), "t");
  expect(await within(dialog).findByText("note: the default is not valid JSON")).toBeInTheDocument();
  expect(within(dialog).getByRole("button", { name: "Create table" })).toBeDisabled();
});

it("keeps the dialog open with the database's refusal", async () => {
  vi.spyOn(api, "createTable").mockImplementation((_s, p) => (p ? Promise.resolve({ sql: "CREATE TABLE t" }) : Promise.reject(new Error("permission denied for schema public"))));
  const created = vi.fn();
  wrap(<NewTableDialog open onClose={() => {}} onCreated={created} tables={[]} provider="postgres" />);
  const dialog = await screen.findByRole("dialog", { name: "New table" });
  await userEvent.type(within(dialog).getByLabelText("Table name"), "t");
  const button = within(dialog).getByRole("button", { name: "Create table" });
  await waitFor(() => expect(button).toBeEnabled());
  await userEvent.click(button);
  expect(await within(dialog).findByRole("alert")).toHaveTextContent("permission denied for schema public");
  expect(created).not.toHaveBeenCalled();
});

it("an auto number is the key and takes no typed default; changing its key makes it an integer", async () => {
  preview();
  wrap(<NewTableDialog open onClose={() => {}} onCreated={() => {}} tables={[]} provider="postgres" />);
  const dialog = await screen.findByRole("dialog", { name: "New table" });
  expect(await within(dialog).findByRole("textbox", { name: "Default of id" })).toBeDisabled();
  expect(within(dialog).getByRole("checkbox", { name: "Required" })).toBeDisabled();
  await userEvent.click(within(dialog).getByRole("button", { name: /^Key of id/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: "none" }));
  expect(within(dialog).getByRole("combobox", { name: "Type of id" })).toHaveTextContent("Integer");
  expect(within(dialog).getByRole("button", { name: "Remove column id" })).toBeDisabled();
});
