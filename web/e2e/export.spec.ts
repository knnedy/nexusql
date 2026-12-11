import { readFileSync } from "node:fs";
import { expect, test } from "@playwright/test";
import { connectSqlite } from "./helpers";

test("lists the server's export formats and renders the chosen one", async ({ page }) => {
  await connectSqlite(page, "CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT NOT NULL)");
  await page.getByRole("tab", { name: "Export" }).click();
  await expect(page.getByRole("button", { name: /Prisma schema/ })).toBeVisible();
  await page.getByRole("button", { name: /Drizzle schema/ }).click();
  await expect(page.getByText(/sqliteTable\('pets'/)).toBeVisible();

  const download = page.waitForEvent("download");
  await page.getByRole("button", { name: "Download schema.ts" }).click();
  expect((await download).suggestedFilename()).toBe("schema.ts");
});

test("exports just the chosen table, or it and its linked tables", async ({ page }) => {
  await connectSqlite(
    page,
    "CREATE TABLE owners (id INTEGER PRIMARY KEY); CREATE TABLE vets (id INTEGER PRIMARY KEY); CREATE TABLE pets (id INTEGER PRIMARY KEY, owner_id INTEGER REFERENCES owners (id)); CREATE TABLE visits (id INTEGER PRIMARY KEY, pet_id INTEGER REFERENCES pets (id), vet_id INTEGER REFERENCES vets (id))",
  );
  await page.goto("/studio/?view=export&format=sql&table=pets");
  const code = page.getByRole("region", { name: "SQL DDL" });
  await expect(code.getByText(/CREATE TABLE "vets"/)).toBeVisible();

  const include = page.getByRole("group", { name: "Include" });
  await include.getByRole("button", { name: "pets and its 2 linked tables" }).click();
  await expect(code.getByText(/CREATE TABLE "visits"/)).toBeVisible();
  await expect(code.getByText(/CREATE TABLE "vets"/)).toHaveCount(0);
  await expect(code.getByText(/REFERENCES "vets"/)).toHaveCount(0);
  await expect(code.getByText("3 tables", { exact: false })).toBeVisible();

  await include.getByRole("button", { name: "pets only" }).click();
  await expect(code.getByText(/CREATE TABLE "owners"/)).toHaveCount(0);
  await page.reload();
  await expect(include.getByRole("button", { name: "pets only" })).toHaveAttribute("aria-pressed", "true");
});

test("previews the rows as INSERT statements and downloads every one", async ({ page }) => {
  await connectSqlite(
    page,
    "CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT NOT NULL); WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 25) INSERT INTO pets (name) SELECT 'pet ' || i FROM n",
  );
  await page.goto("/studio/?view=export&format=data");
  const data = page.getByRole("region", { name: "SQL data" });
  await expect(data.getByText("'pet 20'")).toBeVisible();
  await expect(data.getByText("'pet 21'")).toHaveCount(0);
  await expect(data.getByText("-- 5 more rows in the download")).toBeVisible();

  await page.getByRole("button", { name: "Schema and data" }).click();
  await expect(data.getByText(/CREATE TABLE "pets"/)).toBeVisible();

  // A download is the browser's own request: it carries the cookie a person has, not the test's header.
  await page.context().addCookies([{ name: "nexusql_token", value: "e2e0".repeat(16), url: new URL(page.url()).origin }]);
  const download = page.waitForEvent("download");
  await page.getByRole("button", { name: "Download data.sql" }).click();
  const file = await download;
  expect(file.suggestedFilename()).toBe("data.sql");
  const text = readFileSync((await file.path())!, "utf8");
  expect(text).toContain('CREATE TABLE "pets"');
  expect(text).toContain("(25, 'pet 25')");
});

test("draws the diagram as a PNG named after the project", async ({ page }) => {
  await connectSqlite(page, "CREATE TABLE owners (id INTEGER PRIMARY KEY); CREATE TABLE pets (id INTEGER PRIMARY KEY, owner_id INTEGER REFERENCES owners (id))");
  await page.goto("/studio/?view=export&table=pets");
  await page.getByRole("button", { name: /Diagram image/ }).click();
  const preview = page.getByRole("img", { name: "Diagram of 2 tables" });
  await expect(preview).toBeVisible({ timeout: 20_000 });
  expect(await preview.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(400);
  await expect(page.getByText(/2 tables · [\d,]+ × [\d,]+ px/)).toBeVisible();

  const download = page.waitForEvent("download");
  await page.getByRole("button", { name: /^Download .*-diagram\.png$/ }).click();
  expect((await download).suggestedFilename()).toMatch(/^e2e-[\w-]+-diagram\.png$/);

  await page.getByRole("group", { name: "Include" }).getByRole("button", { name: "pets only" }).click();
  await expect(page.getByRole("img", { name: "Diagram of 1 table" })).toBeVisible({ timeout: 20_000 });
  await expect(page.getByRole("heading", { name: /-pets\.png$/ })).toBeVisible();
});

test("the details card shows the CREATE statement for the selected table", async ({ page }) => {
  await connectSqlite(page, "CREATE TABLE pets (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL)");
  await page.reload();
  await page.getByText("pets", { exact: true }).first().click();
  const toggle = page.getByRole("button", { name: "CREATE statement", exact: true });
  await expect(toggle).toHaveAttribute("aria-expanded", "false");
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-expanded", "true");
  await expect(page.getByText(/"id" INTEGER PRIMARY KEY AUTOINCREMENT/)).toBeVisible();
});

test("the details card lists the keys, indexes and checks the database has", async ({ page }) => {
  await connectSqlite(page, `CREATE TABLE owners (id INTEGER PRIMARY KEY);
    CREATE TABLE pets (id INTEGER PRIMARY KEY, owner_id INTEGER REFERENCES owners (id) ON DELETE CASCADE,
      tag TEXT UNIQUE, age INTEGER CONSTRAINT age_ok CHECK (age >= 0));
    CREATE INDEX pets_age_idx ON pets (age)`);
  await page.reload();
  await page.getByText("pets", { exact: true }).first().click();
  await expect(page.getByText("(owner_id) → owners (id) · ON DELETE CASCADE")).toBeVisible();
  await expect(page.getByText("(tag)", { exact: true })).toBeVisible();
  await expect(page.getByText("pets_age_idx")).toBeVisible();
  await expect(page.getByText("age_ok")).toBeVisible();
  await expect(page.getByText("fk_pets_owner_id")).toHaveCount(0); // the old client-made name
});
