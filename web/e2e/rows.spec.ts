import { expect, test, type Page } from "@playwright/test";
import { connectSqlite } from "./helpers";

const SETUP = `CREATE TABLE owners (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT NOT NULL, owner_id INTEGER REFERENCES owners (id), age INTEGER CHECK (age >= 0));
CREATE TABLE vets (id INTEGER PRIMARY KEY, owner_id INTEGER NOT NULL REFERENCES owners (id) ON DELETE CASCADE);
INSERT INTO owners (name) VALUES ('Ann'), ('Bo'), ('Cy');
INSERT INTO pets (name, owner_id, age) VALUES ('Rex', 1, 3), ('Tom', NULL, 5), ('Kit', 2, 1)`;

async function open(page: Page, table: string) {
  await page.goto(`/studio/?view=data&table=${table}`);
  await expect(page.getByRole("grid", { name: `Rows of ${table}` })).toBeVisible();
}

async function names(page: Page) {
  const res = await page.request.post("/api/query", { data: { sql: "SELECT name FROM pets ORDER BY id" } });
  return ((await res.json()) as { rows: string[][] }).rows.map((r) => r[0]);
}

test("adds a row from the form and shows it highlighted with its key", async ({ page }) => {
  await connectSqlite(page, SETUP);
  await open(page, "pets");
  await page.getByRole("button", { name: "Add row" }).click();
  const form = page.getByRole("complementary", { name: "New row in pets" });
  await expect(form.getByLabel(/^id/)).toHaveAttribute("placeholder", "Automatic");
  await expect(form.getByText("0 or more")).toBeVisible();
  await form.getByLabel(/^name/).fill("Bun");
  await form.getByLabel(/^owner_id/).fill("3");
  await form.getByRole("button", { name: "Add row" }).click();

  await expect(form).toBeHidden();
  await expect(page.getByText("Added a row to pets · id 4")).toBeVisible();
  // Pinned on top, though by id it sorts last.
  const first = page.getByRole("grid", { name: "Rows of pets" }).getByRole("row").nth(1);
  await expect(first).toContainText("Bun");
  await expect(first).toHaveClass(/bg-relation-tint/);
  await expect(page.getByText("4 rows", { exact: true })).toBeVisible();
  expect(await names(page)).toEqual(["Rex", "Tom", "Kit", "Bun"]);
});

test("a refused row keeps the form open and marks the field", async ({ page }) => {
  await connectSqlite(page, SETUP);
  await open(page, "pets");
  await page.getByRole("button", { name: "Add row" }).click();
  const form = page.getByRole("complementary", { name: "New row in pets" });
  await form.getByLabel(/^name/).fill("Ghost");
  await form.getByLabel(/^age/).fill("-1");
  await form.getByRole("button", { name: "Add row" }).click();
  await expect(form.getByRole("alert")).toContainText("CHECK constraint failed");
  await expect(form.getByLabel(/^age/)).toHaveAttribute("aria-invalid", "true");
  expect(await names(page)).toEqual(["Rex", "Tom", "Kit"]);
});

test("deletes picked rows after saying what goes with them", async ({ page }) => {
  await connectSqlite(page, SETUP + `; INSERT INTO vets (owner_id) VALUES (3)`);
  await open(page, "owners");
  await page.getByRole("checkbox", { name: "Select row id 3" }).check();
  await expect(page.getByText("1 selected")).toBeVisible();
  await page.getByRole("button", { name: "Delete 1 row" }).click();
  const dialog = page.getByRole("dialog", { name: "Delete 1 row from owners?" });
  await expect(dialog.getByRole("list", { name: "Tables that point here" }).getByRole("listitem")).toHaveText([
    /vets.*owner_id.*deleted with them/,
    /pets.*owner_id.*stops the delete/,
  ]);
  await dialog.getByRole("button", { name: "Delete 1 row" }).click();
  await expect(dialog).toBeHidden();
  await expect(page.getByText("Deleted 1 row from owners")).toBeVisible();
  await expect(page.getByRole("gridcell", { name: "Cy" })).toBeHidden();
  await expect(page.getByText("1 selected")).toBeHidden();
});

test("a delete a key stops deletes nothing and says why", async ({ page }) => {
  await connectSqlite(page, SETUP);
  await open(page, "owners");
  await page.getByRole("checkbox", { name: "Select every row on this page" }).check();
  await page.getByRole("button", { name: "Delete 3 rows" }).click();
  const dialog = page.getByRole("dialog", { name: "Delete 3 rows from owners?" });
  await dialog.getByRole("button", { name: "Delete 3 rows" }).click();
  await expect(dialog.getByRole("alert")).toContainText("FOREIGN KEY constraint failed");
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(page.getByRole("gridcell", { name: "Ann" })).toBeVisible();
  await expect(page.getByText("3 selected")).toBeVisible(); // kept, to untick the row that blocks
  const res = await page.request.post("/api/query", { data: { sql: "SELECT COUNT(*) FROM owners" } });
  expect(((await res.json()) as { rows: number[][] }).rows[0][0]).toBe(3);
});

test("a read-only connection offers neither adding nor picking", async ({ page }) => {
  await connectSqlite(page, SETUP);
  await open(page, "pets");
  await page.getByRole("button", { name: "Read-only" }).click();
  await expect(page.getByRole("button", { name: "Add row" })).toBeHidden();
  await expect(page.getByRole("checkbox")).toHaveCount(0);
});

test("a selection belongs to the rows on screen: searching drops it", async ({ page }) => {
  await connectSqlite(page, SETUP);
  await open(page, "owners");
  await page.getByRole("checkbox", { name: "Select row id 1" }).check();
  await expect(page.getByText("1 selected")).toBeVisible();
  await page.getByLabel("Search rows").fill("Bo");
  await expect(page.getByRole("gridcell", { name: "Ann" })).toBeHidden();
  await expect(page.getByText("1 selected")).toBeHidden();
  await expect(page.getByRole("checkbox", { name: "Select row id 2" })).not.toBeChecked();
});
