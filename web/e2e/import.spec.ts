import { expect, test, type Page } from "@playwright/test";
import { connectSqlite } from "./helpers";

const SETUP = `CREATE TABLE owners (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT NOT NULL, owner_id INTEGER REFERENCES owners (id), nick TEXT);
INSERT INTO owners (name) VALUES ('Ann'), ('Bo');
INSERT INTO pets (name, owner_id) VALUES ('Rex', 1)`;

async function openImport(page: Page, csv: string) {
  await page.goto("/studio/?view=data&table=pets");
  await page.getByRole("button", { name: "Import CSV" }).click();
  const dialog = page.getByRole("dialog", { name: "Import CSV into pets" });
  await dialog.getByLabel(/Drop a CSV file here/).setInputFiles({ name: "pets.csv", mimeType: "text/csv", buffer: Buffer.from(csv) });
  await expect(dialog.getByRole("list", { name: "CSV columns" })).toBeVisible();
  return dialog;
}

async function pets(page: Page) {
  const res = await page.request.post("/api/query", { data: { sql: "SELECT name, owner_id, nick FROM pets ORDER BY id" } });
  return ((await res.json()) as { rows: unknown[][] }).rows;
}

test("imports a file: names match, empty cells are NULL, the grid reloads", async ({ page }) => {
  await connectSqlite(page, SETUP);
  const dialog = await openImport(page, "Name;Owner ID;Colour;nick\nTom;2;grey;\nKit;;black;'@kit\n");
  await expect(dialog.getByText("2 rows", { exact: true })).toBeVisible();
  await expect(dialog.getByRole("combobox", { name: "Separated by" })).toHaveText(/Semicolon/);
  await expect(dialog.getByRole("combobox", { name: "Column for Owner ID" })).toHaveText(/owner_id/);
  await expect(dialog.getByRole("combobox", { name: "Column for Colour" })).toHaveText(/Skip/);
  await dialog.getByRole("button", { name: "Import 2 rows" }).click();

  await expect(dialog).toBeHidden();
  await expect(page.getByText("Imported 2 rows into pets")).toBeVisible();
  await expect(page.getByRole("gridcell", { name: "Kit", exact: true })).toBeVisible();
  await expect(page.getByText("3 rows", { exact: true })).toBeVisible();
  expect(await pets(page)).toEqual([["Rex", 1, null], ["Tom", 2, null], ["Kit", null, "@kit"]]);
});

test("a refused row names its line, keeps the dialog open and imports nothing", async ({ page }) => {
  await connectSqlite(page, SETUP);
  const dialog = await openImport(page, "name,owner_id\nTom,2\nGhost,99\n");
  await dialog.getByRole("button", { name: "Import 2 rows" }).click();
  await expect(dialog.getByRole("alert")).toContainText("line 3");
  await expect(dialog.getByRole("alert")).toContainText("Nothing was imported.");
  expect(await pets(page)).toEqual([["Rex", 1, null]]);
});

test("a read-only connection offers no import", async ({ page }) => {
  await connectSqlite(page, SETUP);
  await page.goto("/studio/?view=data&table=pets");
  await page.getByRole("button", { name: "Read-only" }).click();
  await expect(page.getByRole("button", { name: "Import CSV" })).toBeHidden();
});
