import { QueryClient } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import type { ChangeSpec, EditingInfo, TableEditing } from "@/shared/types/editing";
import type { Table } from "@/shared/types/schema";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { openProject, withClient } from "@/test/connection-cache";
import { EditTableDialog } from "./edit-table-dialog";

const info: EditingInfo = {
  types: [{ kind: "text", type: "text" }, { kind: "integer", type: "integer" }, { kind: "boolean", type: "boolean" }],
  add: { unique: true, referenceDefault: true, timeDefault: true, requiredNeedsDefault: false },
  drop: { unique: false, indexed: false, ownReference: false, checked: false },
  atomic: true,
  change: { columns: false },
  rebuild: false,
};
const changing: EditingInfo = { ...info, types: [...info.types, { kind: "decimal", type: "numeric" }], change: { columns: true } };
const books = {
  name: "books", schema: "public", primaryKey: ["id"],
  fields: [
    { name: "id", nativeType: "integer", isPrimaryKey: true },
    { name: "title", nativeType: "text" },
    { name: "pages", nativeType: "integer", nullable: true },
  ],
} as unknown as Table;
const free: TableEditing = { locked: { id: "id is the primary key." }, lockedIndexes: {}, pointedToBy: [] };
const none = { dropIndexes: [], changes: [], addIndexes: [] };
const pick = async (label: string, option: RegExp) => {
  await waitFor(() => expect(screen.queryByRole("listbox")).not.toBeInTheDocument());
  await userEvent.click(screen.getByRole("combobox", { name: label }));
  await userEvent.click(await within(await screen.findByRole("listbox")).findByRole("option", { name: option }));
};

function open(props: Partial<React.ComponentProps<typeof EditTableDialog>> = {}) {
  const Wrapper = withClient(new QueryClient());
  const handlers = { onClose: vi.fn(), onApplied: vi.fn(), onDropped: vi.fn(), onOpenTable: vi.fn() };
  render(
    <Wrapper>
      <TooltipProvider>
        <EditTableDialog table={books} tables={[books]} relations={[]} rows={40} provider="postgres" {...handlers} {...props} />
      </TooltipProvider>
    </Wrapper>,
  );
  return handlers;
}

beforeEach(() => {
  vi.restoreAllMocks();
  openProject("shop");
  vi.spyOn(api, "editing").mockResolvedValue(info);
  vi.spyOn(api, "tableEditing").mockResolvedValue(free);
});

it("renames, deletes and adds columns in one run, SQL first", async () => {
  const alter = vi.spyOn(api, "alterTable").mockResolvedValue({ sql: "BEGIN; … COMMIT;" });
  const { onApplied } = open();
  const dialog = await screen.findByRole("dialog", { name: "Edit books" });
  const title = await within(dialog).findByRole("textbox", { name: "Name of title" });
  expect(within(dialog).getByRole("button", { name: /^Apply$/ })).toBeDisabled();
  expect(within(dialog).getByText(/Change a name, delete a column/)).toBeInTheDocument();

  await userEvent.clear(title);
  await userEvent.type(title, "heading");
  expect(within(dialog).getAllByText("was title")).toHaveLength(2);
  await userEvent.click(await within(dialog).findByRole("button", { name: "Delete pages" }));
  expect(within(dialog).getAllByText("deleted")).toHaveLength(2);
  expect(within(dialog).getByText(/values of pages in all 40 rows are deleted with it/)).toBeInTheDocument();
  await userEvent.click(within(dialog).getByRole("button", { name: "Add column" }));
  await userEvent.type(within(dialog).getByRole("textbox", { name: "Name of new column 1" }), "in_print");

  const spec: ChangeSpec = {
    ...none,
    renames: [{ from: "title", to: "heading" }],
    drops: ["pages"],
    adds: [expect.objectContaining({ name: "in_print" }) as never],
  };
  expect(await within(dialog).findByText("BEGIN; … COMMIT;")).toBeInTheDocument();
  expect(alter).toHaveBeenLastCalledWith("books", spec, true);
  const apply = within(dialog).getByRole("button", { name: "Apply 3 changes" });
  await waitFor(() => expect(apply).toBeEnabled());
  await userEvent.click(apply);
  await waitFor(() => expect(onApplied).toHaveBeenCalledWith("books", 3));
  expect(alter).toHaveBeenLastCalledWith("books", spec);
}, 15_000); // a long walk through the form: slow when the full check loads the machine

it("undoes a delete, and says why a column can't be deleted", async () => {
  open();
  const dialog = await screen.findByRole("dialog", { name: "Edit books" });
  const title = await within(dialog).findByRole("textbox", { name: "Name of title" });
  await userEvent.type(title, "_x");
  await userEvent.click(await within(dialog).findByRole("button", { name: "Delete title" }));
  await userEvent.click(within(dialog).getByRole("button", { name: "Keep title" }));
  expect(title).toHaveValue("title");
  expect(within(dialog).queryByText("deleted")).not.toBeInTheDocument();
  expect(within(dialog).getByRole("button", { name: /^Apply$/ })).toBeDisabled();

  expect(within(dialog).queryByText("id is the primary key.", { selector: "p" })).not.toBeInTheDocument();
  const locked = within(dialog).getByRole("button", { name: "Can't delete id: id is the primary key." });
  expect(locked).toHaveAttribute("aria-disabled", "true");
  await userEvent.click(locked);
  expect(within(dialog).getByText("id is the primary key.", { selector: "p" })).toBeInTheDocument();
  expect(within(dialog).getByRole("textbox", { name: "Name of id" })).toBeEnabled();
});

it("says up front what this database won't delete and that each change commits", async () => {
  vi.spyOn(api, "editing").mockResolvedValue({ ...info, atomic: false, drop: { ...info.drop, ownReference: true, checked: true } });
  vi.spyOn(api, "alterTable").mockResolvedValue({ sql: "…" });
  open({ provider: "mysql" });
  const dialog = await screen.findByRole("dialog", { name: "Edit books" });
  expect(await within(dialog).findByText(/MySQL can't delete a column that references another table or is used by a CHECK constraint/)).toBeInTheDocument();
  expect(within(dialog).queryByText(/commits each schema change/)).not.toBeInTheDocument();
  await userEvent.click(await within(dialog).findByRole("button", { name: "Delete pages" }));
  expect(within(dialog).queryByText(/commits each schema change/)).not.toBeInTheDocument();
  await userEvent.type(within(dialog).getByRole("textbox", { name: "Name of title" }), "_x");
  expect(within(dialog).getByText(/MySQL commits each schema change on its own/)).toBeInTheDocument();
});

it("keeps the form open and says what ran when a change is refused", async () => {
  vi.spyOn(api, "alterTable").mockImplementation((_t, _s, p) => (p ? Promise.resolve({ sql: "…" }) : Promise.reject(new Error("1 of 2 changes ran, then: no"))));
  const { onApplied } = open();
  const dialog = await screen.findByRole("dialog", { name: "Edit books" });
  await userEvent.click(await within(dialog).findByRole("button", { name: "Delete pages" }));
  await userEvent.type(within(dialog).getByRole("textbox", { name: "Name of title" }), "_x");
  const apply = within(dialog).getByRole("button", { name: "Apply 2 changes" });
  await waitFor(() => expect(apply).toBeEnabled());
  await userEvent.click(apply);
  expect(await within(dialog).findByRole("alert")).toHaveTextContent("1 of 2 changes ran, then: no");
  expect(onApplied).not.toHaveBeenCalled();
});

it("waits for every name before showing SQL, and renaming back is no change", async () => {
  const alter = vi.spyOn(api, "alterTable").mockResolvedValue({ sql: "…" });
  open();
  const dialog = await screen.findByRole("dialog", { name: "Edit books" });
  const title = await within(dialog).findByRole("textbox", { name: "Name of title" });
  await userEvent.clear(title);
  expect(within(dialog).getByText("Name each column to see the SQL.")).toBeInTheDocument();
  await userEvent.type(title, "title");
  expect(within(dialog).queryByText("was title")).not.toBeInTheDocument();
  expect(within(dialog).getByRole("button", { name: /^Apply$/ })).toBeDisabled();
  expect(alter).not.toHaveBeenCalled();
});

it("deletes a table with rows only once its name is typed", async () => {
  const drop = vi.spyOn(api, "dropTable").mockResolvedValue({ sql: 'DROP TABLE "public"."books";' });
  const { onDropped } = open({ rows: 1 });
  await userEvent.click(await screen.findByRole("button", { name: "Delete table…" }));
  const confirm = await screen.findByRole("dialog", { name: "Delete table books?" });
  expect(await within(confirm).findByText('DROP TABLE "public"."books";')).toBeInTheDocument();
  expect(within(confirm).getByText(/All 1 row of/)).toBeInTheDocument();
  const button = within(confirm).getByRole("button", { name: "Delete table" });
  await userEvent.type(within(confirm).getByLabelText(/to confirm/), "Books");
  expect(button).toBeDisabled();
  await userEvent.clear(within(confirm).getByLabelText(/to confirm/));
  await userEvent.type(within(confirm).getByLabelText(/to confirm/), "books");
  await waitFor(() => expect(button).toBeEnabled());
  await userEvent.click(button);
  await waitFor(() => expect(onDropped).toHaveBeenCalledWith("books"));
  expect(drop).toHaveBeenLastCalledWith("books");
});

it("deletes an empty table with one confirmation, and its columns without a warning", async () => {
  vi.spyOn(api, "dropTable").mockResolvedValue({ sql: "DROP TABLE …" });
  const { onDropped } = open({ rows: 0 });
  await userEvent.click(await screen.findByRole("button", { name: "Delete pages" }));
  expect(screen.queryByText(/are deleted with/)).not.toBeInTheDocument();
  await userEvent.click(await screen.findByRole("button", { name: "Delete table…" }));
  const confirm = await screen.findByRole("dialog", { name: "Delete table books?" });
  expect(within(confirm).queryByLabelText(/to confirm/)).not.toBeInTheDocument();
  const button = within(confirm).getByRole("button", { name: "Delete table" });
  await waitFor(() => expect(button).toBeEnabled());
  await userEvent.click(button);
  await waitFor(() => expect(onDropped).toHaveBeenCalledWith("books"));
});

it("won't delete a table other tables point to, and lists them", async () => {
  const drop = vi.spyOn(api, "dropTable").mockResolvedValue({ sql: "…" });
  vi.spyOn(api, "tableEditing").mockResolvedValue({ ...free, pointedToBy: [{ table: "loans", columns: ["book_id"], to: ["id"] }, { table: "loans", columns: ["copy_of"], to: ["id"] }] });
  const { onOpenTable } = open();
  await userEvent.click(await screen.findByRole("button", { name: "Delete table…" }));
  const confirm = await screen.findByRole("dialog", { name: "Delete table books?" });
  expect(await within(confirm).findByText(/1 table points to/)).toBeInTheDocument();
  expect(within(confirm).getByText("book_id → id")).toBeInTheDocument();
  expect(within(confirm).getByRole("button", { name: "Delete table" })).toBeDisabled();
  expect(drop).not.toHaveBeenCalled();
  await userEvent.click(within(confirm).getAllByRole("button", { name: "loans" })[0]);
  expect(onOpenTable).toHaveBeenCalledWith("loans");
});

const shelf = {
  ...books,
  fields: [
    { name: "id", type: "integer", nativeType: "integer", isPrimaryKey: true, defaultValue: null },
    { name: "title", type: "text", nativeType: "text", defaultValue: null },
    { name: "pages", type: "integer", nativeType: "integer", nullable: true, defaultValue: null },
    { name: "author_id", type: "integer", nativeType: "integer", nullable: true, defaultValue: null },
    { name: "slug", type: "text", nativeType: "text", nullable: true, defaultValue: null, generated: { expr: "lower(title)" } },
  ],
  indexes: [{ name: "books_title_idx", columns: ["title"], parts: [{ column: "title" }] }],
} as unknown as Table;
const authors = { name: "authors", schema: "public", primaryKey: ["id"], fields: [{ name: "id", type: "integer", nativeType: "integer", isPrimaryKey: true }] } as unknown as Table;

it("changes an existing column's type, Required, default and key, each saying what it was", async () => {
  vi.spyOn(api, "editing").mockResolvedValue(changing);
  const alter = vi.spyOn(api, "alterTable").mockResolvedValue({ sql: "…" });
  open({ table: shelf, tables: [shelf, authors] });
  const dialog = await screen.findByRole("dialog", { name: "Edit books" });
  expect(await within(dialog).findByRole("combobox", { name: "Type of pages" })).toHaveTextContent("keep integer");
  expect(within(dialog).queryByRole("combobox", { name: "Type of id" })).not.toBeInTheDocument(); // the key stays
  expect(within(dialog).queryByRole("combobox", { name: "Type of slug" })).not.toBeInTheDocument(); // computed

  await pick("Type of pages", /^Decimal/);
  await userEvent.click(within(dialog).getByRole("checkbox", { name: "pages is required" }));
  await userEvent.type(within(dialog).getByRole("textbox", { name: "Default of pages" }), "0");
  await pick("Type of author_id", /^Decimal/);
  expect(screen.getByRole("combobox", { name: "Type of author_id" })).toHaveTextContent("Decimal");
  await userEvent.click(within(dialog).getByRole("button", { name: /^Key of author_id/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: /authors/ }));
  expect(within(dialog).getByRole("combobox", { name: "Type of author_id" })).toHaveAttribute("data-disabled");
  await userEvent.click(within(dialog).getByRole("button", { name: /^Key of title/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: /Unique/ }));
  for (const was of ["was integer", "was nullable", "was none", "was no key"]) expect(within(dialog).getAllByText(was).length).toBeGreaterThan(0);
  expect(within(dialog).getByText(/Some of the 40 rows may not fit: title must not repeat a value, pages must have a value in every row, pages must convert to Decimal, and each author_id must match a row in authors/)).toBeInTheDocument();

  await waitFor(() =>
    expect(alter).toHaveBeenLastCalledWith(
      "books",
      {
        ...none,
        renames: [],
        drops: [],
        adds: [],
        changes: [
          { column: "pages", kind: "decimal", required: true, default: { kind: "value", value: "0" } },
          { column: "author_id", reference: { table: "authors", column: "id", onDelete: "NO ACTION" } },
        ],
        addIndexes: [{ name: "books_title_key", columns: ["title"], unique: true }],
      },
      true,
    ),
  );
  expect(within(dialog).getByRole("button", { name: "Apply 3 changes" })).toBeInTheDocument();

  await pick("Type of pages", /^keep/);
  expect(within(dialog).queryByText("was integer")).not.toBeInTheDocument();
}, 15_000); // a long walk through the form: slow when the full check loads the machine

it("drops and adds indexes, naming a new one after its columns until a name is typed", async () => {
  vi.spyOn(api, "editing").mockResolvedValue(changing);
  const alter = vi.spyOn(api, "alterTable").mockResolvedValue({ sql: "…" });
  open({ table: shelf, tables: [shelf] });
  const dialog = await screen.findByRole("dialog", { name: "Edit books" });
  await userEvent.click(await within(dialog).findByRole("button", { name: "Delete index books_title_idx" }));
  expect(within(dialog).getByRole("button", { name: "Keep index books_title_idx" })).toBeInTheDocument();

  await userEvent.click(within(dialog).getByRole("button", { name: "Add index" }));
  const name = within(dialog).getByRole("textbox", { name: "Name of new index 1" });
  expect(within(dialog).getByText("Give each new index a name and a column to see the SQL.")).toBeInTheDocument();
  await pick("Add a column to new index 1", /^pages$/);
  await pick("Add a column to new index 1", /^title$/);
  expect(name).toHaveValue("books_pages_title_idx");
  await userEvent.click(within(dialog).getByRole("checkbox", { name: "New index 1 is unique" }));
  expect(name).toHaveValue("books_pages_title_key");
  await userEvent.click(within(dialog).getByRole("button", { name: "Remove pages from new index 1" }));
  expect(name).toHaveValue("books_title_key");
  await userEvent.clear(name);
  await userEvent.type(name, "one_title");
  await pick("Add a column to new index 1", /^pages$/);
  expect(name).toHaveValue("one_title");

  await userEvent.clear(within(dialog).getByRole("textbox", { name: "Name of pages" }));
  await userEvent.type(within(dialog).getByRole("textbox", { name: "Name of pages" }), "page_count");
  await waitFor(() =>
    expect(alter).toHaveBeenLastCalledWith(
      "books",
      expect.objectContaining({ dropIndexes: ["books_title_idx"], addIndexes: [{ name: "one_title", columns: ["title", "page_count"], unique: true }] }),
      true,
    ),
  );
  await userEvent.click(within(dialog).getByRole("button", { name: "Delete pages" }));
  await waitFor(() => expect(alter).toHaveBeenLastCalledWith("books", expect.objectContaining({ addIndexes: [{ name: "one_title", columns: ["title"], unique: true }] }), true));
  await userEvent.click(within(dialog).getByRole("button", { name: "Remove new index 1" }));
  expect(within(dialog).queryByRole("textbox", { name: "Name of new index 1" })).not.toBeInTheDocument();
}, 15_000); // a long walk through the form: slow when the full check loads the machine

it("says why an index can't be dropped", async () => {
  vi.spyOn(api, "editing").mockResolvedValue(changing);
  vi.spyOn(api, "tableEditing").mockResolvedValue({ ...free, lockedIndexes: { books_title_idx: "loans points to it." } });
  open({ table: shelf, tables: [shelf] });
  const dialog = await screen.findByRole("dialog", { name: "Edit books" });
  const locked = await within(dialog).findByRole("button", { name: "Can't drop books_title_idx: loans points to it." });
  await userEvent.click(locked);
  expect(within(dialog).getByText("loans points to it.", { selector: "p" })).toBeInTheDocument();
  expect(within(dialog).queryByRole("button", { name: "Keep index books_title_idx" })).not.toBeInTheDocument();
});

it("on a database that can't change columns in place, shows them as text and says why", async () => {
  open({ table: shelf, tables: [shelf], provider: "sqlite" });
  const dialog = await screen.findByRole("dialog", { name: "Edit books" });
  expect(await within(dialog).findByText(/SQLite can't change a column's type, Required, default or reference in place/)).toBeInTheDocument();
  expect(within(dialog).queryByRole("combobox", { name: "Type of pages" })).not.toBeInTheDocument();
  expect(within(dialog).getByRole("button", { name: "Add index" })).toBeInTheDocument();
});

it("on a database that rebuilds tables, changes columns and says how", async () => {
  vi.spyOn(api, "editing").mockResolvedValue({ ...changing, rebuild: true });
  open({ table: shelf, tables: [shelf], provider: "sqlite" });
  const dialog = await screen.findByRole("dialog", { name: "Edit books" });
  await userEvent.click(await within(dialog).findByRole("checkbox", { name: "pages is required" }));
  expect(await within(dialog).findByText(/SQLite changes a column by copying books into its new shape/)).toBeInTheDocument();
  expect(within(dialog).queryByText(/can't change a column's type/)).not.toBeInTheDocument();
});
