import { expect, test } from "@playwright/test";
import { connectSqlite } from "./helpers";

test("runs a query from the SQL console", async ({ page }) => {
  await connectSqlite(page, "CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT); INSERT INTO pets (name) VALUES ('Rex'), ('Tom')");
  await page.getByRole("button", { name: "Expand SQL" }).click();
  const editor = page.getByPlaceholder("SELECT * FROM users LIMIT 10;");
  await editor.fill("SELECT name FROM pets ORDER BY id");
  await editor.press("Control+Enter");
  await expect(page.getByRole("region", { name: "SQL" }).getByRole("status")).toContainText("2 rows");
  await expect(page.getByRole("cell", { name: "Rex" })).toBeVisible();
});

test("a table created in the console appears on the canvas", async ({ page }) => {
  await connectSqlite(page, "CREATE TABLE pets (id INTEGER PRIMARY KEY)");
  await page.keyboard.press("Control+j");
  const editor = page.getByPlaceholder("SELECT * FROM users LIMIT 10;");
  await editor.fill("CREATE TABLE owners (id INTEGER PRIMARY KEY, name TEXT)");
  await editor.press("Control+Enter");
  await page.getByRole("button", { name: "Confirm & Run" }).click();
  await expect(page.getByText(/rows affected/)).toBeVisible();
  await page.getByRole("button", { name: "Collapse SQL" }).click();
  await expect(page.getByText("owners", { exact: true }).first()).toBeVisible();
});

test("explains a statement, writes the index it needs, and explains it again", async ({ page }) => {
  await connectSqlite(
    page,
    "CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT); WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 12000) INSERT INTO pets (name) SELECT 'pet ' || i FROM n",
  );
  await page.keyboard.press("Control+j");
  const editor = page.getByPlaceholder("SELECT * FROM users LIMIT 10;");
  await editor.fill("SELECT * FROM pets p WHERE p.name = 'pet 7'");
  await editor.press("Control+Shift+Enter");
  await expect(page.getByText(/12,000 rows of pets are read/)).toBeVisible();
  await expect(page.getByRole("option", { selected: true })).toContainText("Scan pets p");

  await page.getByRole("button", { name: "Write the index into the editor" }).click();
  await expect(editor).toHaveValue(/CREATE INDEX "pets_name_idx" ON "pets" \("name"\);$/);
  await page.getByRole("button", { name: /^Run selection/ }).click();
  await page.getByRole("button", { name: "Confirm & Run" }).click();
  await expect(page.getByRole("region", { name: "SQL" }).getByRole("status")).toContainText("selection, line 3");

  await editor.fill("SELECT * FROM pets p WHERE p.name = 'pet 7'");
  await page.getByRole("button", { name: /^Explain/ }).click();
  await expect(page.getByRole("option", { selected: true })).toContainText(/using (covering )?index pets_name_idx/i);
  await expect(page.getByText(/Nothing here stands out/)).toBeVisible();
  await page.getByRole("button", { name: "Raw" }).click();
  await expect(page.getByText(/SEARCH p USING (COVERING )?INDEX pets_name_idx/)).toBeVisible();
});
