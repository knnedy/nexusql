import { expect, test } from "@playwright/test";
import { connectSqlite } from "./helpers";

test("creates a table from an empty database, then adds a column to it", async ({ page }) => {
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

  await page.getByRole("button", { name: "Add column" }).click();
  const add = page.getByRole("dialog", { name: /Add a column to pets/ });
  await add.getByLabel("Name").fill("born");
  await add.getByRole("combobox", { name: "Type of born" }).click();
  await page.getByRole("option", { name: /^Date\b/ }).first().click();
  await expect(add.getByText(/ADD COLUMN "born" DATE/)).toBeVisible();
  await add.getByRole("button", { name: "Add column" }).click();
  await expect(add).toBeHidden();
  await expect(page.getByText("Added born to pets")).toBeVisible();
  await expect(columns.getByRole("rowheader")).toHaveText(["id", "name", "born"]);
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
});
