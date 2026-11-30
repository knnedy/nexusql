import { expect, it } from "vitest";
import { passwordNote } from "./password-note";

it("says where saved passwords are kept, and nothing until the server says", () => {
  expect(passwordNote("keychain")).toBe("Passwords are kept in your system keychain, not in that file.");
  expect(passwordNote("file")).toBe("Passwords are in that file too: no system keychain answered on this machine.");
  expect(passwordNote(undefined)).toBeNull();
});
