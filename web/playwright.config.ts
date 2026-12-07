import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { defineConfig, devices } from "@playwright/test";

// The shipped binary serves the embedded UI; `make e2e` builds it first.
// A throwaway HOME keeps the saved-projects file out of the real one.
const port = 7499;
const home = mkdtempSync(join(tmpdir(), "nexusql-e2e-"));
// NexusQL keeps its local access token here; the tests send it on every request.
const token = "e2e0".repeat(16);
mkdirSync(join(home, ".nexusql"), { recursive: true, mode: 0o700 });
writeFileSync(join(home, ".nexusql", "token"), token + "\n", { mode: 0o600 });

export default defineConfig({
  testDir: "e2e",
  fullyParallel: false, // one server, one active connection
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? "github" : "list",
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    extraHTTPHeaders: { Authorization: `Bearer ${token}` },
    trace: "on-first-retry", // CI retries once, so a failure there still has a trace
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: `../bin/nexusql -keychain=false -browser=false -port ${port}`,
    url: `http://127.0.0.1:${port}/api/health`,
    env: { HOME: home },
    reuseExistingServer: false,
  },
});
