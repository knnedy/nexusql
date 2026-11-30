import { expect, test } from "@playwright/test";
import { connectSqlite } from "./helpers";

const SHOP = `CREATE TABLE customers (id INTEGER PRIMARY KEY, email TEXT);
  CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER REFERENCES customers (id));
  CREATE TABLE order_items (id INTEGER PRIMARY KEY, order_id INTEGER REFERENCES orders (id));
  CREATE TABLE audit_log (id INTEGER PRIMARY KEY, note TEXT)`;

test("following links builds a trail that leads back", async ({ page }) => {
  await connectSqlite(page, SHOP);
  const tables = page.getByRole("complementary", { name: "Tables" });
  await tables.getByRole("button", { name: /^customers/ }).click();
  await tables.getByRole("region", { name: /Linked to customers/ }).getByRole("button", { name: /orders/ }).click();
  await tables.getByRole("region", { name: /Linked to orders/ }).getByRole("button", { name: /order_items/ }).click();

  const trail = page.getByRole("navigation", { name: "Relationship trail" });
  await expect(trail.getByRole("button")).toHaveText(["customers", "orders", "order_items"]);
  await expect(trail).toContainText("customer_id");

  await trail.getByRole("button", { name: "customers" }).click();
  await expect(page).toHaveURL(/table=customers/);
  await expect(trail.getByRole("button", { name: "customers" })).toHaveAttribute("aria-current", "location");

  await tables.getByRole("button", { name: /^audit_log/ }).click();
  await expect(trail).toHaveCount(0); // nothing links it to customers
});

test("Ctrl+K goes to a table or a column's table; / and Ctrl+B work the sidebar", async ({ page }) => {
  await connectSqlite(page, SHOP);
  await page.keyboard.press("Control+k");
  const box = page.getByRole("combobox", { name: "Search" });
  await box.fill("order_it");
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/table=order_items/);
  await expect(box).toHaveCount(0);

  await page.getByRole("button", { name: /Go to a table/ }).click();
  await box.fill("customer_id");
  await expect(page.getByRole("option", { selected: true })).toContainText("orders");
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/table=orders/);

  await page.keyboard.press("/");
  await expect(page.getByRole("textbox", { name: "Filter tables" })).toBeFocused();
  await page.keyboard.press("Escape");
  await page.locator("body").click({ position: { x: 700, y: 400 } });
  await page.keyboard.press("Control+b");
  await expect(page.getByRole("button", { name: "Show tables" })).toBeVisible();
});

test("? lists the keyboard shortcuts, and Ctrl+K reaches the same list", async ({ page }) => {
  await connectSqlite(page, SHOP);
  await page.locator("body").press("?");
  const list = page.getByRole("table", { name: "Keyboard shortcuts" });
  await expect(list).toContainText("Open or close the SQL console");
  await page.keyboard.press("Escape");
  await expect(list).toHaveCount(0);

  await page.keyboard.press("Control+k");
  await expect(list).toHaveCount(0);
  await page.getByRole("combobox", { name: "Search" }).fill("shortcuts");
  await page.keyboard.press("Enter");
  await expect(list).toBeVisible();
});

test("a skip link jumps past the bar and the tables to the open view", async ({ page }) => {
  await connectSqlite(page, SHOP);
  await page.goto("/studio/?view=data&table=orders");
  await expect(page.getByRole("main")).toHaveCount(1);
  await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
  await page.keyboard.press("Tab");
  const skip = page.getByRole("link", { name: "Skip to the view" });
  await expect(skip).toBeFocused();
  await expect(skip).toBeInViewport();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("tab", { name: "Data" })).toBeFocused();
});

test("an empty database says so in every view and offers the SQL console", async ({ page }) => {
  await connectSqlite(page, "");
  for (const view of ["diagram", "data", "structure"]) {
    await page.goto(`/studio/?view=${view}`);
    await expect(page.getByRole("main").getByText("This database has no tables yet")).toBeVisible();
  }
  await page.getByRole("button", { name: "Open the SQL console" }).click();
  await expect(page.getByRole("textbox", { name: "SQL query" })).toBeFocused();
});

test("a long table list scrolls inside the sidebar, not the page", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 720 });
  const tables = Array.from({ length: 40 }, (_, i) => `CREATE TABLE t${i} (id INTEGER PRIMARY KEY)`).join(";\n");
  await connectSqlite(page, tables);
  await expect(page.getByRole("navigation").getByRole("button", { name: /^t39/ })).toBeAttached();
  const size = await page.evaluate(() => [document.documentElement.scrollHeight, innerHeight]);
  expect(size[0]).toBe(size[1]);
});
