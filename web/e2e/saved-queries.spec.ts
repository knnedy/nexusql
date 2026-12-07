import { expect, test } from "@playwright/test";
import { connectSqlite } from "./helpers";

test("saves a query to the project; it survives a reload and opens from Ctrl+K", async ({ page }) => {
  await connectSqlite(page, "CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT); INSERT INTO pets (name) VALUES ('Rex')");
  await page.keyboard.press("Control+j");
  const dock = page.getByRole("region", { name: "SQL" });
  const editor = page.getByPlaceholder("SELECT * FROM users LIMIT 10;");
  await editor.fill("SELECT name FROM pets");
  await editor.press("Control+s");
  await page.getByLabel("Name").fill("Pet names");
  await page.getByLabel("Name").press("Enter");
  await expect(dock.getByRole("button", { name: "Saved query Pet names" })).toBeVisible();

  await editor.press("End");
  await editor.pressSequentially(" ORDER BY name");
  await expect(dock.getByRole("button", { name: "Saved query Pet names, edited" })).toBeVisible();
  await dock.getByRole("button", { name: "Save", exact: true }).click();
  await expect(dock.getByRole("button", { name: "Saved query Pet names" })).toBeVisible();

  // Kept by the server: a fresh page finds it, edit included.
  await page.reload();
  await page.keyboard.press("Control+k");
  await page.getByRole("combobox").fill("pet names");
  await page.getByRole("option", { name: /Pet names/ }).click();
  await expect(editor).toHaveValue("SELECT name FROM pets ORDER BY name");
  await expect(dock.getByRole("button", { name: "Saved query Pet names" })).toBeVisible();

  await dock.getByRole("button", { name: "Saved query Pet names" }).click();
  await page.getByRole("menuitem", { name: "Delete…" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Delete" }).click();
  await expect(dock.getByRole("button", { name: "Saved queries, none yet" })).toBeDisabled();
  await expect(editor).toHaveValue("SELECT name FROM pets ORDER BY name");
});
