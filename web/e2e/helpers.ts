import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, type Page } from "@playwright/test";

/** Creates a fresh SQLite file, runs setup SQL, and opens it; the connect form has its own spec. */
export async function connectSqlite(page: Page, setupSql = ""): Promise<string> {
  const file = join(mkdtempSync(join(tmpdir(), "nexusql-db-")), "e2e.db");
  const res = await page.request.post("/api/connect", {
    data: { uri: `sqlite://${file}`, provider: "sqlite", name: `e2e ${Date.now()}`, create: true },
  });
  expect(res.ok(), await res.text()).toBeTruthy();
  if (setupSql) {
    const run = await page.request.post("/api/query", { data: { sql: setupSql, confirmed: true } });
    expect(run.ok(), await run.text()).toBeTruthy();
  }
  const { projectId } = (await res.json()) as { projectId: string };
  await page.goto(`/?open=${projectId}`);
  await expect(page).toHaveURL(/\/studio/);
  return file;
}
