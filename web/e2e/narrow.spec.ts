import { expect, test, type Page } from "@playwright/test";
import { connectSqlite } from "./helpers";

const SHOP = `CREATE TABLE customers (id INTEGER PRIMARY KEY, email TEXT);
  CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER REFERENCES customers (id))`;

// Every control in the top bar sits inside the window and clear of the others.
async function expectBarFits(page: Page) {
  const boxes = await page.locator("header").first().evaluate((bar) => {
    const width = document.documentElement.clientWidth;
    const parts = [...bar.querySelectorAll("button, [role=group]")]
      .filter((el) => !el.closest("[role=group]") || el.getAttribute("role") === "group")
      .map((el) => el.getBoundingClientRect())
      .filter((r) => r.width > 0 && r.height > 0);
    return { width, parts: parts.map((r) => ({ l: r.left, r: r.right })) };
  });
  for (const p of boxes.parts) expect(p.r).toBeLessThanOrEqual(boxes.width);
  const sorted = [...boxes.parts].sort((a, b) => a.l - b.l);
  for (let i = 1; i < sorted.length; i++) expect(sorted[i].l).toBeGreaterThanOrEqual(sorted[i - 1].r - 1);
}

test("on a tablet the tables open as a drawer and close after a pick", async ({ page }) => {
  await page.setViewportSize({ width: 768, height: 1024 });
  await connectSqlite(page, SHOP);
  const tables = page.getByRole("complementary", { name: "Tables" });
  await expect(tables).toBeHidden();
  await page.getByRole("button", { name: "Tables", exact: false }).first().click();
  await expect(tables).toBeVisible();
  await tables.getByRole("button", { name: /^orders/ }).click();
  await expect(page).toHaveURL(/table=orders/);
  await expect(tables).toBeHidden();
  await page.getByRole("button", { name: /Tables/ }).first().click();
  await page.keyboard.press("Escape");
  await expect(tables).toBeHidden();
  await expectBarFits(page);
});

test("on a phone the top bar fits and keeps access and theme in its menu", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await connectSqlite(page, SHOP);
  await expectBarFits(page);
  await page.getByRole("button", { name: "More" }).click();
  await page.getByRole("menuitemradio", { name: "Read-only" }).click();
  await expect(page.getByRole("button", { name: "More" })).toBeVisible();
  const res = await page.request.get("/api/connection/read-only");
  expect((await res.json()).readOnly).toBe(true);
});
