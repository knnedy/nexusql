import { QueryClient } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import type { Relation } from "@/shared/types/schema";
import { withClient } from "@/test/connection-cache";
import { DeleteRowsDialog } from "./delete-rows-dialog";

const rel = (sourceTable: string, onDelete: Relation["onDelete"]): Relation => ({
  constraintName: sourceTable, sourceTable, sourceField: "book_id", targetTable: "books", targetField: "id",
  sourceFields: ["book_id"], targetFields: ["id"], onDelete, onUpdate: "NO ACTION",
});
const keys = [{ id: "2" }, { id: "4" }];

function renderDialog(onDeleted = vi.fn()) {
  const Wrapper = withClient(new QueryClient());
  render(
    <Wrapper>
      <DeleteRowsDialog table="books" keys={keys} relations={[rel("inventory", "NO ACTION"), rel("reviews", "CASCADE")]} onClose={vi.fn()} onDeleted={onDeleted} />
    </Wrapper>,
  );
  return onDeleted;
}

beforeEach(() => vi.restoreAllMocks());

it("names the rows and what happens to the rows pointing at them", () => {
  renderDialog();
  const dialog = screen.getByRole("dialog", { name: "Delete 2 rows from books?" });
  expect(within(dialog).getAllByRole("listitem").slice(0, 2).map((li) => li.textContent)).toEqual(["id 2", "id 4"]);
  const links = within(dialog).getByRole("list", { name: "Tables that point here" });
  expect(within(links).getAllByRole("listitem").map((li) => li.textContent)).toEqual(["reviewsbook_iddeleted with them", "inventorybook_idstops the delete"]);
  expect(dialog).toHaveTextContent("All 2 go, or none do.");
});

it("deletes the rows by key", async () => {
  const del = vi.spyOn(api, "deleteRows").mockResolvedValue({ deleted: 2 });
  const onDeleted = renderDialog();
  await userEvent.click(screen.getByRole("button", { name: "Delete 2 rows" }));
  expect(del).toHaveBeenCalledWith("books", keys);
  expect(onDeleted).toHaveBeenCalledWith(2);
});

it("says why the database refused, and deletes nothing more", async () => {
  vi.spyOn(api, "deleteRows").mockRejectedValue(new Error("FOREIGN KEY constraint failed"));
  const onDeleted = renderDialog();
  await userEvent.click(screen.getByRole("button", { name: "Delete 2 rows" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("FOREIGN KEY constraint failed");
  expect(onDeleted).not.toHaveBeenCalled();
});
