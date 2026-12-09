import { mkdtempSync } from "node:fs";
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
  await page.getByRole("combobox", { name: "Project to compare with" }).click();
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
  await expect(page.getByRole("region", { name: "Not done here" })).toContainText("books.title");
  const run = page.getByRole("button", { name: /^Run on / });
  await expect(run).toBeDisabled();
  await page.getByRole("checkbox", { name: "Delete them when this runs" }).check();
  await run.click();
  await expect(page.getByRole("heading", { name: /^Ran \d+ statements? on / })).toBeVisible();
  await page.getByRole("button", { name: "Differences" }).click();
  await expect(page.getByText("1 table differs")).toBeVisible(); // books.title, which SQLite can't change in place
  await expect(page.getByText("1 only in staging")).toBeHidden();
  await expect(page.getByRole("button", { name: "loans" })).toBeVisible(); // the sidebar read the new schema
});
