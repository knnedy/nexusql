import { expect, test } from "@playwright/test";
import { connectSqlite } from "./helpers";

test("creates a table, renames, adds and deletes its columns, then deletes it", async ({ page }) => {
  await connectSqlite(page);
  await page.getByRole("button", { name: "New table" }).click();
  const dialog = page.getByRole("dialog", { name: "New table" });
  await dialog.getByLabel("Table name").fill("pets");
  await dialog.getByRole("button", { name: "Add column" }).click();
  await dialog.getByRole("textbox", { name: "Name of column 2" }).fill("name");
  await dialog.getByRole("checkbox").nth(1).check();
  await expect(dialog.getByText(/"name" TEXT NOT NULL/)).toBeVisible();
  await dialog.getByRole("button", { name: "Create table" }).click();

  await expect(dialog).toBeHidden();
  await expect(page.getByText("Created table pets")).toBeVisible();
  await expect(page.getByRole("heading", { name: "pets", exact: true })).toBeVisible();
  const columns = page.getByRole("region", { name: /^Columns/ }).getByRole("table");
  await expect(columns.getByRole("rowheader")).toHaveText(["id", "name"]);

  await page.getByRole("button", { name: "Edit table" }).click();
  const edit = page.getByRole("dialog", { name: "Edit pets" });
  await edit.getByRole("textbox", { name: "Name of name" }).fill("nickname");
  await edit.getByRole("button", { name: "Add column" }).click();
  await edit.getByRole("textbox", { name: "Name of new column 1" }).fill("born");
  await edit.getByRole("combobox", { name: "Type of born" }).click();
  await page.getByRole("option", { name: /^Date\b/ }).first().click();
  await expect(edit.getByText(/RENAME COLUMN "name" TO "nickname"/)).toBeVisible();
  await expect(edit.getByText(/ADD COLUMN "born" DATE/)).toBeVisible();
  await edit.getByRole("button", { name: "Apply 2 changes" }).click();
  await expect(edit).toBeHidden();
  await expect(page.getByText("Applied 2 changes to pets")).toBeVisible();
  await expect(columns.getByRole("rowheader")).toHaveText(["id", "nickname", "born"]);

  await page.getByRole("button", { name: "Edit table" }).click();
  await edit.getByRole("button", { name: "Delete born" }).click();
  await edit.getByRole("button", { name: "Apply 1 change" }).click();
  await expect(columns.getByRole("rowheader")).toHaveText(["id", "nickname"]);

  await page.getByRole("button", { name: "Edit table" }).click();
  await edit.getByRole("button", { name: "Delete table…" }).click();
  const confirm = page.getByRole("dialog", { name: "Delete table pets?" });
  await expect(confirm.getByText('DROP TABLE "pets";')).toBeVisible();
  await confirm.getByRole("button", { name: "Delete table" }).click();
  await expect(page.getByText("Deleted table pets")).toBeVisible();
  await expect(page.getByRole("button", { name: "New table" })).toBeVisible();
});

test("SQLite changes a column by rebuilding the table, then adds an index and drops it", async ({ page }) => {
  await connectSqlite(page, "CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT, kind TEXT); INSERT INTO pets (name) VALUES ('Rex')");
  await page.getByRole("tab", { name: "Structure" }).click();
  await page.getByRole("region", { name: "All tables" }).getByRole("button", { name: /^pets/ }).click();
  await page.getByRole("button", { name: "Edit table" }).click();
  const edit = page.getByRole("dialog", { name: "Edit pets" });
  await edit.getByRole("checkbox", { name: "name is required" }).click();
  await expect(edit.getByText(/SQLite changes a column by copying pets into its new shape/)).toBeVisible();
  await expect(edit.getByText(/"name" TEXT NOT NULL/)).toBeVisible();
  await edit.getByRole("button", { name: "Apply 1 change" }).click();
  await expect(page.getByText("Applied 1 change to pets")).toBeVisible();

  await page.getByRole("button", { name: "Edit table" }).click();

  await edit.getByRole("button", { name: "Add index" }).click();
  for (const col of ["name", "kind"]) {
    await edit.getByRole("combobox", { name: "Add a column to new index 1" }).click();
    await page.getByRole("option", { name: col, exact: true }).click();
  }
  await expect(edit.getByRole("textbox", { name: "Name of new index 1" })).toHaveValue("pets_name_kind_idx");
  await expect(edit.getByText('CREATE INDEX "pets_name_kind_idx" ON "pets" ("name", "kind");')).toBeVisible();
  await edit.getByRole("button", { name: "Apply 1 change" }).click();
  await expect(page.getByText("Applied 1 change to pets")).toBeVisible();
  const keys = page.getByRole("region", { name: /^Keys, indexes and checks/ });
  await expect(keys.getByRole("listitem").filter({ hasText: "pets_name_kind_idx" })).toContainText("name, kind");

  await page.getByRole("button", { name: "Edit table" }).click();
  await edit.getByRole("button", { name: "Delete index pets_name_kind_idx" }).click();
  await expect(edit.getByText('DROP INDEX "pets_name_kind_idx";')).toBeVisible();
  await edit.getByRole("button", { name: "Apply 1 change" }).click();
  await expect(edit).toBeHidden();
  await expect(keys).not.toContainText("pets_name_kind_idx");
});

test("the database's refusal stays in the dialog", async ({ page }) => {
  await connectSqlite(page, "CREATE TABLE pets (id INTEGER PRIMARY KEY)");
  await page.keyboard.press("Control+k");
  await page.getByRole("combobox").fill("new table");
  await page.getByRole("option", { name: /New table/ }).click();
  const dialog = page.getByRole("dialog", { name: "New table" });
  await dialog.getByLabel("Table name").fill("PETS");
  await expect(dialog.getByText("A table named pets already exists.")).toBeVisible();
  // SQLite keeps sqlite_ names for itself: the form allows it, the database doesn't.
  await dialog.getByLabel("Table name").fill("sqlite_mine");
  const create = dialog.getByRole("button", { name: "Create table" });
  await expect(create).toBeEnabled();
  await create.click();
  await expect(dialog.getByRole("alert")).toContainText(/reserved/);
  await expect(dialog).toBeVisible();
});

test("a read-only connection keeps the schema buttons off and says why", async ({ page }) => {
  await connectSqlite(page, "CREATE TABLE pets (id INTEGER PRIMARY KEY)");
  await page.getByRole("button", { name: "Read-only" }).click();
  await page.getByRole("tab", { name: "Structure" }).click();
  const newTable = page.getByRole("button", { name: "New table" });
  await expect(newTable).toHaveAttribute("aria-disabled", "true");
  await newTable.click({ force: true }); // aria-disabled, so Playwright would wait for it
  await expect(page.getByRole("dialog", { name: "New table" })).toBeHidden();
  await expect(page.getByText(/The connection is read-only/)).toBeVisible();
  await page.keyboard.press("Control+k");
  await page.getByRole("combobox").fill("new table");
  await expect(page.getByRole("option", { name: /New table/ })).toHaveCount(0);
  await page.keyboard.press("Escape");
  await page.getByRole("link", { name: "pets", exact: true }).first().click();
  const edit = page.getByRole("button", { name: "Edit table" });
  await expect(edit).toHaveAttribute("aria-disabled", "true");
  await edit.click({ force: true });
  await expect(page.getByRole("dialog", { name: "Edit pets" })).toBeHidden();
});
