import { expect, test } from "@playwright/test";
import { connectSqlite } from "./helpers";
import { generateSchema } from "../src/test/schema-gen";

test("draws a key that references a unique column", async ({ page }) => {
  await connectSqlite(page, `CREATE TABLE skus (id INTEGER PRIMARY KEY, code TEXT UNIQUE);
    CREATE TABLE lines (id INTEGER PRIMARY KEY, sku_code TEXT REFERENCES skus (code))`);
  await page.reload();
  await expect(page.locator(".react-flow__node-tableNode")).toHaveCount(2);
  await expect(page.locator(".react-flow__edge")).toHaveCount(1);
});

// Six tables and six keys, with a shared parent: enough for ELK to bend some routes.
const SHOP = `CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT);
  CREATE TABLE orders (id INTEGER PRIMARY KEY, user_id INTEGER REFERENCES users (id), total REAL);
  CREATE TABLE products (id INTEGER PRIMARY KEY, name TEXT, price REAL);
  CREATE TABLE items (id INTEGER PRIMARY KEY, order_id INTEGER REFERENCES orders (id),
    product_id INTEGER REFERENCES products (id), qty INTEGER);
  CREATE TABLE reviews (id INTEGER PRIMARY KEY, user_id INTEGER REFERENCES users (id),
    product_id INTEGER REFERENCES products (id), body TEXT);
  CREATE TABLE refunds (id INTEGER PRIMARY KEY, item_id INTEGER REFERENCES items (id))`;

test("edges follow the layout's routes, and a dragged table falls back until re-layout", async ({ page }) => {
  // Routes are drawn at full detail: a pane large enough to fit the schema at that zoom.
  await page.setViewportSize({ width: 2560, height: 1600 });
  await connectSqlite(page, SHOP);
  await page.reload();
  const edges = page.locator(".react-flow__edge");
  await expect(edges).toHaveCount(6);
  // Every route ends at its handles: the drawn tables match the sizes the layout used.
  await expect(page.locator('[data-routed="true"]')).toHaveCount(6);

  const refunds = page.locator(".react-flow__node-tableNode", { hasText: "refunds" });
  const box = (await refunds.boundingBox())!;
  await page.mouse.move(box.x + 40, box.y + 15);
  await page.mouse.down();
  await page.mouse.move(box.x + 40, box.y + 215, { steps: 8 });
  await page.mouse.up();
  await expect(page.locator('[data-routed="false"]')).toHaveCount(1);

  await page.getByRole("button", { name: "Auto-layout" }).click();
  await expect(page.locator('[data-routed="true"]')).toHaveCount(6);
});

test("choosing a table lights the tables it links to and fades the rest", async ({ page }) => {
  // Every table stays on screen around the chosen one at 100%.
  await page.setViewportSize({ width: 2560, height: 1600 });
  await connectSqlite(page, SHOP);
  await page.reload();
  const focus = (t: string) => page.locator(`.react-flow__node[data-id="${t}"] [data-focus]`);
  await expect(focus("items")).toHaveAttribute("data-focus", "none");

  await page.getByRole("complementary", { name: "Tables" }).getByRole("button", { name: /^items/ }).click();
  await expect(focus("items")).toHaveAttribute("data-focus", "selected");
  for (const t of ["orders", "products", "refunds"]) await expect(focus(t)).toHaveAttribute("data-focus", "linked");
  for (const t of ["users", "reviews"]) await expect(focus(t)).toHaveAttribute("data-focus", "faded");
});

test("zoomed out, a card keeps only its keys; zoomed in, every column", async ({ page }) => {
  await connectSqlite(page, SHOP);
  await page.reload();
  const orders = page.locator('.react-flow__node[data-id="orders"]');
  await expect(orders).toBeVisible();
  const wheel = async (dy: number) => {
    const b = (await orders.boundingBox())!;
    await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2);
    await page.mouse.wheel(0, dy);
  };

  await expect(async () => {
    await wheel(150);
    await expect(orders.getByText("+ 1 more")).toBeVisible({ timeout: 300 });
  }).toPass();
  await expect(orders.getByText("total")).toHaveCount(0);
  await expect(orders.getByText("user_id")).toBeVisible();
  // The region reads as a subject ("Orders"), unlike the lower-case table names on the cards.
  const region = page.locator(".react-flow").getByText(/^[A-Z][a-z]+$/).filter({ visible: true });
  await expect(region).toHaveCount(1);

  await expect(async () => {
    await wheel(-150);
    await expect(orders.getByText("total")).toBeVisible({ timeout: 300 });
  }).toPass();
  await expect(orders.getByText("+ 1 more")).toHaveCount(0);
  await expect(region).toHaveCount(1);
  await expect(region.locator("xpath=..")).toContainText("6 tables");
});

test("every line still ends on a key after the cards switch to keys and back", async ({ page }) => {
  // 44 columns, 35 of them keys: both cards are 1180px tall, so no resize reports the switch.
  const parents = Array.from({ length: 34 }, (_, i) => `CREATE TABLE t${i} (id INTEGER PRIMARY KEY, name TEXT)`);
  const keys = Array.from({ length: 34 }, (_, i) => `f${i}_id INTEGER REFERENCES t${i} (id)`);
  const plain = Array.from({ length: 9 }, (_, i) => `c${i} TEXT`);
  await page.setViewportSize({ width: 2560, height: 1600 });
  await connectSqlite(page, [...parents, `CREATE TABLE wide (id INTEGER PRIMARY KEY, ${[...keys, ...plain].join(", ")})`].join(";\n"));
  await page.reload();
  const wide = page.locator('.react-flow__node[data-id="wide"]');
  await expect(wide).toBeVisible();
  const zoomUntil = async (dy: number, shown: string) =>
    expect(async () => {
      const b = (await wide.boundingBox())!;
      await page.mouse.move(b.x + b.width / 2, b.y + Math.min(b.height / 2, 200));
      await page.mouse.wheel(0, dy);
      await expect(wide.getByText(shown, { exact: true })).toBeVisible({ timeout: 300 });
    }).toPass();
  // Each on-screen end of each drawn line, in screen pixels, against the nearest key handle.
  const misses = () =>
    page.evaluate(() => {
      const pane = document.querySelector(".react-flow")!.getBoundingClientRect();
      const handles = [...document.querySelectorAll(".react-flow__node .react-flow__handle")].map((h) => h.getBoundingClientRect());
      const paths = [...document.querySelectorAll<SVGPathElement>(".react-flow__edge path.react-flow__edge-path")];
      return paths.flatMap((p) => {
        const m = p.getScreenCTM()!;
        return [0, p.getTotalLength()].map((at) => p.getPointAtLength(at).matrixTransform(m));
      })
        .filter((q) => q.x >= pane.left && q.x <= pane.right && q.y >= pane.top && q.y <= pane.bottom)
        .map((q) => Math.min(...handles.map((r) => Math.hypot(Math.max(r.left - q.x, 0, q.x - r.right), Math.max(r.top - q.y, 0, q.y - r.bottom)))))
        .filter((d) => d > 2).length;
    });
  await zoomUntil(-150, "c8");
  await expect.poll(misses).toBe(0);
  await zoomUntil(150, "+ 9 more");
  await expect.poll(misses).toBe(0);
  await zoomUntil(-150, "c8");
  await expect.poll(misses).toBe(0);
});

// Forty tables that all reference users (a hub), and every odd one its neighbour.
const HUB = [
  "CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT)",
  ...Array.from({ length: 40 }, (_, i) =>
    `CREATE TABLE a${i} (id INTEGER PRIMARY KEY, user_id INTEGER REFERENCES users (id)` +
    (i % 2 ? `, prev_id INTEGER REFERENCES a${i - 1} (id))` : ")"),
  ),
].join(";\n");

test("lines into a hub table show as chips until either end is in focus", async ({ page }) => {
  // Chips need readable cards: a pane that fits the schema above blocks detail.
  await page.setViewportSize({ width: 2560, height: 1600 });
  await connectSqlite(page, HUB);
  await page.reload();
  const a1 = page.locator('.react-flow__node[data-id="a1"]');
  await expect(a1).toBeVisible();
  await expect(page.locator("[data-hub]")).toHaveCount(0);
  await expect(a1.getByRole("button", { name: "Go to users" })).toBeVisible();

  // Focus a1: its hub line appears, its own edges light up, the rest dim.
  await a1.hover();
  await expect(page.locator("[data-hub]")).toHaveCount(1);
  await expect(page.locator('[data-focus="on"]')).toHaveCount(2);
  await expect(page.locator('[data-focus="off"]').first()).toBeAttached();

  await page.mouse.move(5, 700);
  await expect(page.locator("[data-hub]")).toHaveCount(0);
  await expect(page.locator('[data-focus="on"]')).toHaveCount(0);

  // The chip jumps to users and keeps it in focus, so its lines show.
  await a1.getByRole("button", { name: "Go to users" }).click();
  await page.mouse.move(5, 700);
  const users = page.locator('.react-flow__node[data-id="users"]');
  await expect.poll(async () => {
    const b = await users.boundingBox();
    const v = (await page.locator(".react-flow").boundingBox())!; // the diagram, not the window
    const [cx, cy] = [v.x + v.width / 2, v.y + v.height / 2];
    return !!b && Math.abs(b.x + b.width / 2 - cx) < 40 && Math.abs(b.y + b.height / 2 - cy) < 40;
  }).toBe(true);
  await expect.poll(() => page.locator("[data-hub]").count()).toBeGreaterThan(0);
});

test("the first view fits every table of a large schema", async ({ page }) => {
  // The 400-table generated schema: modules, hubs and lone tables.
  const { tables, relations } = generateSchema(400);
  const sql = tables.map((t) => {
    const cols = t.fields.map((f) => {
      const r = relations.find((x) => x.sourceTable === t.name && x.sourceField === f.name);
      const ref = r ? ` REFERENCES ${r.targetTable} (${r.targetField})` : "";
      return `${f.name} ${f.isPrimaryKey ? "INTEGER PRIMARY KEY" : f.nativeType.toUpperCase()}${ref}`;
    });
    return `CREATE TABLE ${t.name} (${cols.join(", ")})`;
  });
  await connectSqlite(page, sql.join(";\n"));
  await page.reload();
  await expect(page.locator(".react-flow__node-tableNode").first()).toBeVisible({ timeout: 20_000 });
  const pane = (await page.locator(".react-flow").boundingBox())!;
  await expect.poll(async () => {
    const boxes = await page.locator(".react-flow__node-tableNode").evaluateAll((els) =>
      els.map((e) => e.getBoundingClientRect()).map((r) => [r.left, r.top, r.right, r.bottom]),
    );
    const inside = boxes.filter(([l, t, r, b]) => l >= pane.x - 1 && t >= pane.y - 1 && r <= pane.x + pane.width + 1 && b <= pane.y + pane.height + 1);
    return [boxes.length, inside.length];
  }).toEqual([400, 400]);
});

test("reopening with a table chosen keeps the whole schema in view", async ({ page }) => {
  // Small enough that the whole schema opens below full-card zoom.
  await page.setViewportSize({ width: 1000, height: 640 });
  await connectSqlite(page, SHOP);
  await page.getByRole("complementary", { name: "Tables" }).getByRole("button", { name: /^items/ }).click();
  await expect(page).toHaveURL(/table=items/);
  await page.reload();
  await expect(page.locator('.react-flow__node[data-id="items"] [data-focus]')).toHaveAttribute("data-focus", "selected");
  await page.waitForTimeout(800); // past the move a chosen table would make
  await expect(page.locator("span", { hasText: /^Zoom \d+%$/ })).toHaveText("Zoom 100%");
});

test("Enter or Space on a focused table selects it", async ({ page }) => {
  await connectSqlite(page, SHOP);
  await page.reload();
  const card = (name: string) => page.locator(".react-flow").getByRole("group", { name: `${name} table` });
  await card("orders").focus();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/table=orders/);
  await expect(page.locator(`.react-flow__node[data-id="orders"] [data-focus]`)).toHaveAttribute("data-focus", "selected");
  await card("users").focus();
  await page.keyboard.press("Space");
  await expect(page).toHaveURL(/table=users/);
});

test("each card shows how many rows its table holds", async ({ page }) => {
  await connectSqlite(page, `${SHOP};
    INSERT INTO users (email) VALUES ('a@x.io'), ('b@x.io'), ('c@x.io')`);
  const card = (t: string) => page.locator(`.react-flow__node[data-id="${t}"]`);
  await expect(card("users").getByTitle("3 rows")).toHaveText(/^3( rows)?$/); // keys card, or full card when zoomed in
  await expect(card("orders").getByTitle("No rows")).toHaveText("empty");
});
