import { QueryClient } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import { studioSession } from "@/shared/lib/session-storage";
import { useAppStore } from "@/shared/store/app-store";
import { useStudioStore } from "@/shared/store/studio-store";
import type { Project } from "@/shared/types/project";
import { withClient } from "@/test/connection-cache";
import { ToastProvider } from "@/shared/ui/toast";
import { ProjectMenu } from "./project-menu";

const project = (id: string, provider: Project["provider"], displayUri: string, daysAgo: number): Project => ({
  id,
  name: id,
  provider,
  displayUri,
  createdAt: "2026-01-01T00:00:00Z",
  lastOpenedAt: new Date(Date.now() - daysAgo * 86_400_000).toISOString(),
});

const projects = [
  project("Bookshop", "postgres", "postgres://ana:****@localhost:5432/bookshop", 0),
  project("Old", "postgres", "postgres://localhost/old", 9),
  project("Shop orders", "mysql", "mysql://root@db.example.com/shop", 1),
  project("app", "sqlite", "sqlite:///home/ana/app.db", 2),
  project("Analytics", "postgres", "postgres://localhost/analytics", 3),
  project("Notes", "sqlite", "sqlite:///home/ana/notes.db", 4),
  project("Stats", "mysql", "mysql://localhost/stats", 5),
];

function renderMenu() {
  const Wrapper = withClient(new QueryClient());
  render(
    <Wrapper>
      <ToastProvider>
        <ProjectMenu />
      </ToastProvider>
    </Wrapper>,
  );
}

beforeEach(() => {
  vi.restoreAllMocks();
  studioSession.save({ provider: "postgres", projectId: "Bookshop", projectName: "Bookshop" });
  useStudioStore.getState().setSession("postgres", "Bookshop");
  vi.spyOn(api.projects, "list").mockResolvedValue({ projects, passwords: "keychain" });
});

it("shows where the open project points, then the five most recent others", async () => {
  renderMenu();
  await userEvent.click(screen.getByRole("button", { name: /Bookshop/ }));
  const menu = await screen.findByRole("menu");
  expect(await within(menu).findByText("localhost:5432/bookshop")).toBeInTheDocument();
  const recent = within(menu).getByRole("group", { name: "Recent projects" });
  expect(within(recent).getAllByRole("menuitem").map((i) => i.textContent?.split(/MySQL|SQLite|PostgreSQL/)[0])).toEqual([
    "Shop orders",
    "app",
    "Analytics",
    "Notes",
    "Stats",
  ]);
});

it("opens another project from the menu", async () => {
  const connect = vi.spyOn(api, "connect").mockResolvedValue({ provider: "mysql", projectId: "Shop orders" } as never);
  renderMenu();
  await userEvent.click(screen.getByRole("button", { name: /Bookshop/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: /Shop orders/ }));
  expect(connect).toHaveBeenCalledWith({ projectId: "Shop orders", name: "Shop orders" });
});

it("disconnects", async () => {
  const disconnect = vi.spyOn(api, "disconnect").mockResolvedValue();
  renderMenu();
  await userEvent.click(screen.getByRole("button", { name: /Bookshop/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: "Disconnect" }));
  expect(disconnect).toHaveBeenCalled();
});

it("says so when another project will not open", async () => {
  vi.spyOn(api, "connect").mockRejectedValue(new Error("password authentication failed"));
  renderMenu();
  await userEvent.click(screen.getByRole("button", { name: /Bookshop/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: /Shop orders/ }));
  expect(await screen.findByText("Could not open Shop orders")).toBeInTheDocument();
  expect(screen.getByText("password authentication failed")).toBeInTheDocument();
});

it("asks again before quitting would lose unsaved cell edits", async () => {
  vi.spyOn(api.app, "status").mockResolvedValue({ managed: true, version: "1.2.0", update: false, canInstall: true, check: true });
  const quit = vi.spyOn(api.app, "quit").mockResolvedValue({ stopped: true });
  useAppStore.setState({ phase: "running", error: null, unsaved: 2 });
  renderMenu();
  await userEvent.click(screen.getByRole("button", { name: /Bookshop/ }));
  await userEvent.click(await screen.findByRole("menuitem", { name: "Quit NexusQL" }));
  expect(quit).not.toHaveBeenCalled();
  await userEvent.click(await screen.findByRole("menuitem", { name: "Quit and lose 2 unsaved changes" }));
  expect(quit).toHaveBeenCalledOnce();
});
