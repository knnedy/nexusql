import { expect, it } from "vitest";
import { passwordNote } from "./password-note";

it("says where saved passwords are kept, and nothing until the server says", () => {
  expect(passwordNote("keychain")).toBe("their passwords in your system keychain.");
  expect(passwordNote("file")).toBe("passwords included, since no system keychain answered.");
  expect(passwordNote(undefined)).toBeNull();
});
