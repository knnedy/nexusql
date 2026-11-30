import { expect, it } from "vitest";
import { copyPathHint } from "./copy-path-hint";

it("says how to copy a file's path on each OS", () => {
  expect(copyPathHint("MacIntel")).toBe("SQLite file? Select it in Finder, press ⌥⌘C and paste here.");
  expect(copyPathHint("macOS")).toContain("⌥⌘C");
  expect(copyPathHint("Win32")).toBe("SQLite file? Shift + right-click it, “Copy as path”, paste here.");
  expect(copyPathHint("Windows")).toContain("Copy as path");
  expect(copyPathHint("Linux x86_64")).toBe("SQLite file? Copy it in your file manager and paste here.");
});

it("says nothing when the OS is unknown", () => {
  expect(copyPathHint("")).toBeNull();
  expect(copyPathHint("iPhone")).toBeNull();
  expect(copyPathHint(null)).toBeNull();
});
