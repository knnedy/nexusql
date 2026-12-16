import { QueryClient } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it, vi } from "vitest";
import { api } from "@/shared/api/client";
import { useAppStore } from "@/shared/store/app-store";
import type { AppStatus } from "@/shared/types/app";
import { withClient } from "@/test/connection-cache";
import { AppGate } from "./app-gate";
import { versionLine } from "@/shared/lib/app-status";
import { AppBar } from "./app-bar";
import { AppMenu } from "./app-menu";

const status: AppStatus = { managed: true, version: "1.2.0", latest: "1.3.0", update: true, canInstall: true, check: true, checkedAt: "2026-12-15T09:12:00Z" };

async function open(s: Partial<AppStatus> = {}) {
  vi.spyOn(api.app, "status").mockResolvedValue({ ...status, ...s });
  const Wrapper = withClient(new QueryClient());
  render(
    <Wrapper>
      <AppGate>
        <AppMenu host="127.0.0.1:7080" />
      </AppGate>
    </Wrapper>,
  );
  await userEvent.click(await screen.findByRole("button", { name: /running on 127/ }));
}

beforeEach(() => {
  vi.restoreAllMocks();
  useAppStore.setState({ phase: "running", error: null, unsaved: 0 });
});

it("offers nothing when the server may not be controlled from here", async () => {
  const asked = vi.spyOn(api.app, "status").mockResolvedValue({ ...status, managed: false });
  const Wrapper = withClient(new QueryClient());
  render(<AppMenu host="127.0.0.1:7080" />, { wrapper: Wrapper });
  await waitFor(() => expect(asked).toHaveBeenCalled());
  expect(screen.getByText("Running on 127.0.0.1:7080")).toBeInTheDocument();
  expect(screen.queryByRole("button")).not.toBeInTheDocument();
});

it("says when it is up to date", async () => {
  await open({ update: false, latest: "1.2.0" });
  expect(await screen.findByText(/^Up to date\. Checked/)).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: /Update and restart/ })).not.toBeInTheDocument();
});

it("shows the command where an administrator has to update", async () => {
  await open({ canInstall: false, command: "sudo nexusql update" });
  expect(await screen.findByText("sudo nexusql update")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: /Update and restart/ })).not.toBeInTheDocument();
});

it("keeps running and says why when an update fails", async () => {
  vi.spyOn(api.app, "update").mockRejectedValue(new Error("no network"));
  await open();
  await userEvent.click(await screen.findByRole("button", { name: /Update and restart/ }));
  expect(await screen.findByRole("alert")).toHaveTextContent("nothing was changed: no network");
  expect(screen.getByRole("button", { name: /Update and restart/ })).toBeEnabled();
});

it("replaces the page while the updated NexusQL restarts", async () => {
  vi.spyOn(api.app, "update").mockResolvedValue({ restarting: true });
  vi.spyOn(api, "health").mockResolvedValue({ status: "ok", version: "1.2.0" });
  await open();
  await userEvent.click(await screen.findByRole("button", { name: /Update and restart/ }));
  expect(await screen.findByRole("heading", { name: "Restarting NexusQL…" })).toBeInTheDocument();
});

it("turns the daily check off", async () => {
  const set = vi.spyOn(api.app, "setCheck").mockResolvedValue({ ...status, check: false, update: false });
  await open();
  await userEvent.click(await screen.findByRole("switch", { name: "Check for updates once a day" }));
  expect(set).toHaveBeenCalledWith(false);
  expect(await screen.findByText("NexusQL is not looking for new versions.")).toBeInTheDocument();
});

it("quits and says how to come back", async () => {
  vi.spyOn(api.app, "quit").mockResolvedValue({ stopped: true });
  await open();
  await userEvent.click(await screen.findByRole("button", { name: "Quit NexusQL" }));
  expect(await screen.findByRole("heading", { name: "NexusQL has stopped" })).toBeInTheDocument();
});

it("always shows which version this is", async () => {
  vi.spyOn(api.app, "status").mockResolvedValue({ ...status, managed: false });
  render(<AppBar />, { wrapper: withClient(new QueryClient()) });
  expect(await screen.findByText("1.2.0")).toBeInTheDocument();
});

it("words the version line", () => {
  expect(versionLine({ ...status, update: false })).toBe("NexusQL 1.2.0 · Up to date");
  expect(versionLine(status)).toBe("NexusQL 1.2.0 · 1.3.0 is out");
  expect(versionLine({ ...status, update: false, checkedAt: undefined })).toBe("NexusQL 1.2.0");
  expect(versionLine({ ...status, update: false, check: false })).toBe("NexusQL 1.2.0");
});

it("shows the update once the server has asked GitHub", async () => {
  vi.spyOn(api.app, "status").mockResolvedValueOnce({ ...status, update: false, latest: undefined, checkedAt: undefined, checking: true }).mockResolvedValue(status);
  render(<AppBar />, { wrapper: withClient(new QueryClient()) });
  expect(await screen.findByText("1.2.0")).toBeInTheDocument();
  expect(await screen.findByText("Update", {}, { timeout: 3000 })).toBeInTheDocument();
});
