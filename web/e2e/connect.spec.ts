import { existsSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, test } from "@playwright/test";
import { connectSqlite } from "./helpers";

test("a SQLite file is only created when asked", async ({ page }) => {
  const file = join(mkdtempSync(join(tmpdir(), "nexusql-db-")), "typo.db");
  await page.goto("/");
  await page.getByLabel("Connection string").fill("postgres://u@localhost:5432/shop");
  await expect(page.getByLabel("Create a new database file")).toHaveCount(0);

  await page.getByLabel("Connection string").fill(`sqlite://${file}`);
  await page.getByLabel("Project name").fill(`new ${Date.now()}`);
  await page.getByRole("button", { name: "Connect" }).click();
  await expect(page.getByText("There's no SQLite file at that path")).toBeVisible();
  await expect(page).not.toHaveURL(/\/studio/);
  expect(existsSync(file)).toBe(false);

  await page.getByLabel("Create a new database file").check();
  await page.getByRole("button", { name: "Connect" }).click();
  await expect(page).toHaveURL(/\/studio/);
  expect(existsSync(file)).toBe(true);
});

test("a pasted string says what it points at and names the project", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByLabel("Project name")).toHaveCount(0);
  const uri = page.getByLabel("Connection string");
  await uri.fill("postgres://shop:s3cret@localhost:5432/bookshop");
  const form = page.getByRole("form", { name: "New connection" });
  await expect(form).toContainText("PostgreSQL · localhost:5432 · database bookshop · user shop");
  await expect(form).not.toContainText("s3cret");
  await expect(page.getByLabel("Project name")).toHaveValue("bookshop");

  await uri.fill("sqlite:///home/you/notes/notes.sqlite3");
  await expect(form).toContainText("SQLite · file notes.sqlite3 in ~/notes");
  await expect(page.getByLabel("Project name")).toHaveValue("notes");
  // A name the user typed stays when the string changes.
  await page.getByLabel("Project name").fill("my notes");
  await uri.fill("sqlite:///home/you/notes/other.db");
  await expect(page.getByLabel("Project name")).toHaveValue("my notes");

  // Examples show only while the field names no database.
  await expect(page.getByRole("button", { name: "MySQL" })).toHaveCount(0);
  await uri.fill("");
  await page.getByRole("button", { name: "MySQL" }).click();
  await expect(uri).toHaveValue("mysql://root:password@127.0.0.1:3306/app");
  await expect(uri).toBeFocused();
});

test("a failed connection says what happened and what to check", async ({ page }) => {
  await page.goto("/");
  await page.getByLabel("Connection string").fill("postgres://nobody@127.0.0.1:1/none?sslmode=disable");
  await page.getByLabel("Project name").fill("nowhere");
  await page.getByRole("button", { name: "Connect" }).click();
  const alert = page.locator("form").getByRole("alert");
  await expect(alert).toContainText("Nothing answered at that address");
  await expect(alert).toContainText("Check that the database is running");
  await alert.getByText("What the driver said").click();
  await expect(alert).toContainText("connection refused");
});

test("coming back leads with recent projects, each saying where it connects", async ({ page }) => {
  const file = await connectSqlite(page);
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Welcome back");
  const recent = page.getByRole("region", { name: "Recent projects" });
  const row = recent.getByRole("button").first();
  await expect(row).toContainText("File");
  await expect(row).toContainText(file.split("/").pop()!);
  await expect(page.getByRole("form", { name: "New connection" })).toBeVisible();
  // The e2e server runs with -keychain=false, so the note owns up to the file.
  await expect(page.getByText("Passwords are in that file too: no system keychain answered on this machine.")).toBeVisible();
  await row.click();
  await expect(page).toHaveURL(/\/studio/);
});

test("the sample bookshop opens from the first visit and again once there are projects", async ({ page }) => {
  await page.route("**/api/projects", (r) => (r.request().method() === "GET" ? r.fulfill({ json: { projects: [] } }) : r.continue()), { times: 1 });
  await page.goto("/");
  const card = page.getByRole("region", { name: "No database to hand?" });
  await expect(card).toContainText("12 tables");
  await card.getByRole("button", { name: "Explore the sample" }).click();
  await expect(page).toHaveURL(/\/studio/);
  await expect(page.getByText("book_genres", { exact: true }).first()).toBeVisible();

  await page.goto("/");
  await expect(page.getByRole("region", { name: "No database to hand?" })).toHaveCount(0);
  await page.getByRole("button", { name: "open the sample bookshop" }).click();
  await expect(page).toHaveURL(/\/studio/);
  const { projects } = await (await page.request.get("/api/projects")).json();
  expect(projects.filter((p: { name: string }) => p.name === "Sample bookshop")).toHaveLength(1);
});

test("a path copied from a file manager opens the file", async ({ page }) => {
  const file = await connectSqlite(page, "CREATE TABLE pasted_here (id INTEGER PRIMARY KEY)");
  await page.goto("/");
  await page.getByLabel("Connection string").fill(`'${file}'`); // some file managers quote what they copy
  await expect(page.getByText(file.replace(/^\/(home|Users)\/[^/]+/, "~"))).toBeVisible();
  await expect(page.getByLabel("Project name")).toHaveValue("e2e");
  await page.getByLabel("Project name").fill(`pasted ${Date.now()}`);
  await page.getByRole("button", { name: "Connect" }).click();
  await expect(page).toHaveURL(/\/studio/);
  await expect(page.getByText("pasted_here", { exact: true }).first()).toBeVisible();
});

test("a missing file lists the databases beside it, and one click opens the right one", async ({ page }) => {
  const file = await connectSqlite(page, "CREATE TABLE found_it (id INTEGER PRIMARY KEY)");
  await page.goto("/");
  await page.getByLabel("Connection string").fill(file.replace(/e2e\.db$/, "e2d.db"));
  await page.getByLabel("Project name").fill(`typo ${Date.now()}`);
  await page.getByRole("button", { name: "Connect" }).click();
  const alert = page.getByRole("alert").filter({ hasText: "There's no SQLite file at that path" });
  await alert.getByRole("list", { name: "Database files in that folder" }).getByRole("button", { name: "e2e.db" }).click();
  await expect(page).toHaveURL(/\/studio/);
  await expect(page.getByText("found_it", { exact: true }).first()).toBeVisible();
});

test("a link naming a saved project opens it, as `nexusql ./app.db` prints", async ({ page, browser }) => {
  await connectSqlite(page, "CREATE TABLE pets (id INTEGER PRIMARY KEY)");
  const { projects } = await (await page.request.get("/api/projects")).json();
  const newest = projects.sort((a: { createdAt: string }, b: { createdAt: string }) => b.createdAt.localeCompare(a.createdAt))[0];

  const fresh = await browser.newPage(); // its own tab: no session yet
  await fresh.goto(`/?open=${newest.id}`);
  await expect(fresh).toHaveURL(/\/studio/);
  await expect(fresh.getByRole("complementary", { name: "Tables" }).getByRole("button", { name: /^pets/ })).toBeVisible();
  await fresh.close();
});
