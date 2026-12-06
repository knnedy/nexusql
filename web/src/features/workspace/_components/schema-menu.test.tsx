import { QueryClient } from "@tanstack/react-query";
import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import { schemasQueryOptions } from "@/shared/hooks/use-schemas";
import { openProject, withClient } from "@/test/connection-cache";
import { SchemaMenu } from "./schema-menu";

function renderMenu(onSwitched = vi.fn(), client = new QueryClient(), noun?: "schema" | "database") {
  const Wrapper = withClient(client);
  render(
    <Wrapper>
      <SchemaMenu onSwitched={onSwitched} noun={noun} />
    </Wrapper>,
  );
  return onSwitched;
}

beforeEach(() => {
  vi.restoreAllMocks();
  openProject("shop");
});

it.each([
  ["MySQL or SQLite", { schemas: [], active: "" }],
  ["PostgreSQL with only public", { schemas: [{ name: "public", tables: 4 }], active: "public" }],
])("is not there when the connection has one schema (%s)", async (_, answer) => {
  vi.spyOn(api.schemas, "list").mockResolvedValue(answer);
  const client = new QueryClient();
  renderMenu(vi.fn(), client);
  // Settled and rendered: only then is the menu's absence an answer.
  await vi.waitFor(() => expect(client.getQueryState(schemasQueryOptions().queryKey)?.status).toBe("success"));
  await act(() => Promise.resolve());
  expect(screen.queryByRole("button", { name: /schema/i })).not.toBeInTheDocument();
});

it("shows the schema in view and switches to another, leaving the selected table", async () => {
  vi.spyOn(api.schemas, "list").mockResolvedValue({
    schemas: [{ name: "app", tables: 12 }, { name: "public", tables: 0 }],
    active: "app",
  });
  const set = vi.spyOn(api.schemas, "setActive").mockResolvedValue({
    schemas: [{ name: "app", tables: 12 }, { name: "public", tables: 0 }],
    active: "public",
  });
  const onSwitched = renderMenu();
  const trigger = await screen.findByRole("button", { name: "Schema: app" });
  await userEvent.click(trigger);
  expect(await screen.findByRole("menuitemradio", { name: /app.*12 tables/ })).toHaveAttribute("aria-checked", "true");
  expect(screen.getByRole("menuitemradio", { name: /public.*empty/ })).toHaveAttribute("aria-checked", "false");
  await userEvent.click(screen.getByRole("menuitemradio", { name: /public/ }));
  expect(set).toHaveBeenCalledWith("public");
  await vi.waitFor(() => expect(onSwitched).toHaveBeenCalled());
  expect(await screen.findByRole("button", { name: "Schema: public" })).toBeInTheDocument();
});

it("calls them databases on MySQL", async () => {
  vi.spyOn(api.schemas, "list").mockResolvedValue({
    schemas: [{ name: "billing", tables: 3 }, { name: "shop", tables: 9 }],
    active: "shop",
  });
  renderMenu(vi.fn(), new QueryClient(), "database");
  await userEvent.click(await screen.findByRole("button", { name: "Database: shop" }));
  expect(await screen.findByRole("group", { name: "Databases" })).toBeInTheDocument();
});

it("filters a long list of schemas", async () => {
  const names = ["auth", "billing", "extensions", "graphql", "public", "realtime", "storage", "vault", "archive"];
  vi.spyOn(api.schemas, "list").mockResolvedValue({ schemas: names.map((name) => ({ name, tables: 2 })), active: "public" });
  renderMenu();
  await userEvent.click(await screen.findByRole("button", { name: "Schema: public" }));
  await userEvent.type(await screen.findByRole("textbox", { name: "Filter schemas" }), "ra");
  expect(screen.getAllByRole("menuitemradio").map((i) => i.textContent?.replace(/\d+ tables?/, ""))).toEqual(["graphql", "storage"]);
});

it("needs no filter for a few schemas", async () => {
  vi.spyOn(api.schemas, "list").mockResolvedValue({ schemas: [{ name: "app", tables: 1 }, { name: "public", tables: 3 }], active: "public" });
  renderMenu();
  await userEvent.click(await screen.findByRole("button", { name: "Schema: public" }));
  await screen.findByRole("menuitemradio", { name: /app/ });
  expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
});
