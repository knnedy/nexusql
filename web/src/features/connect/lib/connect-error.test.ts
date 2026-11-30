import { expect, it } from "vitest";
import { explainConnectError, pathBeside, uniqueLines } from "./connect-error";

it("turns each reason into what happened and what to check", () => {
  expect(explainConnectError("refused")).toEqual({
    title: "Nothing answered at that address",
    hint: "Check that the database is running, and the host and port in the URI.",
  });
  expect(explainConnectError("auth")?.hint).toMatch(/user name and password/);
  expect(explainConnectError("database")?.hint).toMatch(/database name/);
  expect(explainConnectError("host")?.hint).toMatch(/host name/);
  expect(explainConnectError("timeout")?.hint).toMatch(/firewall|VPN/);
  expect(explainConnectError(undefined)).toBeNull();
  expect(explainConnectError("tls")).toBeNull();
});

it("drops the lines a driver repeats for each address it tried", () => {
  expect(uniqueLines("failed:\n\t127.0.0.1:1: refused\n\t127.0.0.1:1: refused")).toBe("failed:\n127.0.0.1:1: refused");
});

it("says when a SQLite file or its folder is missing", () => {
  expect(explainConnectError("file")?.title).toBe("There's no SQLite file at that path");
  expect(explainConnectError("folder")?.title).toBe("That folder doesn't exist");
});

it("points at another file in the folder of whatever was pasted", () => {
  expect(pathBeside("/home/you/shpo.db", "shop.db")).toBe("/home/you/shop.db");
  expect(pathBeside("sqlite:///srv/data/x.db", "shop.db")).toBe("/srv/data/shop.db");
  expect(pathBeside("~/data/x.db", "shop.db")).toBe("~/data/shop.db");
  expect(pathBeside('"C:\\data\\x.db"', "shop.db")).toBe("C:/data/shop.db");
  expect(pathBeside("postgres://u@h/db", "shop.db")).toBeNull();
});
