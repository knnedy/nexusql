import { mkdtempSync } from "node:fs";
import { readFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, test } from "@playwright/test";
import { connectSqlite } from "./helpers";

test("compares the open schema with another saved project", async ({ page }) => {
  const file = join(mkdtempSync(join(tmpdir(), "nexusql-db-")), "staging.db");
  const res = await page.request.post("/api/connect", { data: { uri: `sqlite://${file}`, provider: "sqlite", name: "staging", create: true } });
  expect(res.ok(), await res.text()).toBeTruthy();
  for (const sql of ["CREATE TABLE books (id INTEGER PRIMARY KEY, title VARCHAR(200))", "CREATE TABLE loans (id INTEGER PRIMARY KEY)"]) {
    expect((await page.request.post("/api/query", { data: { sql, confirmed: true } })).ok()).toBeTruthy();
  }
  await connectSqlite(page, "CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT NOT NULL); CREATE TABLE drafts (id INTEGER PRIMARY KEY)");

  await page.getByRole("tab", { name: "Compare" }).click();
  await page.getByRole("combobox", { name: "Snapshot or project to compare with" }).click();
  await page.getByRole("option", { name: /^staging/ }).click();
  await expect(page.getByText("1 table differs")).toBeVisible();
  await expect(page.getByText("1 only in staging")).toBeVisible();
  const books = page.getByRole("region", { name: "books" });
  await expect(books.locator("mark", { hasText: "VARCHAR(200)" })).toBeVisible();
  await expect(books.locator("mark", { hasText: "nullable" })).toBeVisible();
  await expect(page).toHaveURL(/view=compare/);
  await expect(page).toHaveURL(/with=/);

  await page.reload();
  await expect(page.getByText("1 only in staging")).toBeVisible();

  await page.getByRole("button", { name: "SQL to match" }).click();
  await expect(page.getByText("Deletes 1 table, with their data")).toBeVisible();
  await expect(page.getByRole("region", { name: "Not done here" })).toBeHidden(); // SQLite rebuilds books to change title
  await expect(page.getByText(/ALTER TABLE "nexusql_new_books" RENAME TO "books";/)).toBeVisible();
  const run = page.getByRole("button", { name: /^Run on / });
  await expect(run).toBeDisabled();
  await page.getByRole("checkbox", { name: "Delete them when this runs" }).check();
  await run.click();
  await expect(page.getByRole("heading", { name: "Same schema" })).toBeVisible(); // nothing left, so the panel compares again
  await expect(page.getByRole("button", { name: "loans" })).toBeVisible(); // the sidebar read the new schema
});

test("takes a snapshot, compares with it after a change, and goes back to it", async ({ page }) => {
  await connectSqlite(page, "CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT NOT NULL)");
  await page.getByRole("tab", { name: "Compare" }).click();
  await expect(page.getByRole("region", { name: /Snapshots of/ })).toBeHidden();

  await page.keyboard.press("Control+k");
  await page.getByRole("option", { name: /Take snapshot/ }).click();
  const take = page.getByRole("dialog", { name: /Take a snapshot of/ });
  await take.getByRole("textbox", { name: "Name" }).fill("before reviews");
  await take.getByRole("button", { name: "Save snapshot" }).click();
  await expect(take).toBeHidden();
  const list = page.getByRole("region", { name: /Snapshots of/ });
  await expect(list.getByRole("cell", { name: "before reviews", exact: true })).toBeVisible();

  expect((await page.request.post("/api/query", { data: { sql: "CREATE TABLE reviews (id INTEGER PRIMARY KEY, stars INTEGER)", confirmed: true } })).ok()).toBeTruthy();
  await list.getByRole("button", { name: "Compare with before reviews" }).click();
  await expect(page.getByText("1 added since")).toBeVisible();
  await expect(page).toHaveURL(/snapshot=/);

  await page.getByRole("button", { name: "SQL to go back" }).click();
  await expect(page.getByText(/A snapshot holds no rows/)).toBeVisible();

  await page.getByRole("button", { name: "Download migration" }).click();
  const pop = page.getByRole("dialog", { name: "Download as a migration" });
  await pop.getByRole("radio", { name: /dbmate/ }).click();
  const [file] = await Promise.all([page.waitForEvent("download"), pop.getByRole("button", { name: "Download" }).click()]);
  expect(file.suggestedFilename()).toMatch(/^\d{14}_back_to_before_reviews\.sql$/);
  const text = await readFile(await file.path(), "utf8");
  expect(text).toContain('-- migrate:up transaction:false\nDROP TABLE "reviews";');
  expect(text).toMatch(/-- migrate:down transaction:false\nCREATE TABLE "reviews"/);
  await expect(page.getByText("Deletes 1 table, with their data")).toBeVisible();
  await page.getByRole("checkbox", { name: "Delete them when this runs" }).check();
  await page.getByRole("button", { name: /^Go back on / }).click();
  await expect(page.getByRole("heading", { name: "No changes since before reviews" })).toBeVisible();
  await expect(page.getByRole("button", { name: "reviews" })).toBeHidden(); // the sidebar read the schema again

  await page.getByRole("button", { name: "Delete snapshot" }).click();
  await page.getByRole("button", { name: "Delete", exact: true }).click();
  await expect(page).not.toHaveURL(/snapshot=/);
  await expect(page.getByRole("region", { name: /Snapshots of/ })).toBeHidden();
});

test("compares rows with another saved project and gives this one its rows", async ({ page }) => {
  const file = join(mkdtempSync(join(tmpdir(), "nexusql-db-")), "prod.db");
  const res = await page.request.post("/api/connect", { data: { uri: `sqlite://${file}`, provider: "sqlite", name: "prod", create: true } });
  expect(res.ok(), await res.text()).toBeTruthy();
  for (const sql of ["CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT, kind TEXT)", "INSERT INTO pets VALUES (1, 'Rex', 'dog'), (2, 'Tom', 'cat'), (3, 'Kit', 'cat')"]) {
    expect((await page.request.post("/api/query", { data: { sql, confirmed: true } })).ok()).toBeTruthy();
  }
  await connectSqlite(page, "CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT, kind TEXT); INSERT INTO pets VALUES (1, 'Rex', 'wolf'), (2, 'Tom', 'cat'), (4, 'Ivy', 'fish');");

  await page.getByRole("tab", { name: "Compare" }).click();
  await page.getByRole("combobox", { name: "Snapshot or project to compare with" }).click();
  await page.getByRole("option", { name: /^prod/ }).click();
  await page.getByRole("group", { name: "Compare by" }).getByRole("button", { name: "Rows" }).click();
  await expect(page.getByText("1 row changed")).toBeVisible();
  const pets = page.getByRole("region", { name: "pets" });
  await expect(pets.locator("mark", { hasText: "wolf" })).toBeVisible();
  await expect(pets.getByText("not in prod")).toBeVisible();
  await expect(page).toHaveURL(/by=rows/);

  await page.getByRole("button", { name: "SQL to match rows" }).click();
  await expect(page.getByText("Deletes 1 row")).toBeVisible();
  const run = page.getByRole("button", { name: /^Run on / });
  await expect(run).toBeDisabled();
  await page.getByRole("checkbox", { name: "Delete them when this runs" }).check();
  await run.click();
  await expect(page.getByRole("heading", { name: "Same rows" })).toBeVisible();
});
