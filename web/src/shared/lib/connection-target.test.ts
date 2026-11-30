import { describe, expect, it } from "vitest";
import { connectionTarget, placeLabel, shortPath, suggestedName, targetDetail } from "./connection-target";

describe("connectionTarget", () => {
  it("reads a server address: database, host, port and user, never the password", () => {
    expect(connectionTarget("postgres://shop:s3cret@localhost:5432/bookshop?sslmode=disable")).toEqual({
      provider: "postgres",
      place: "this-machine",
      host: "localhost",
      port: "5432",
      database: "bookshop",
      user: "shop",
    });
    expect(connectionTarget("mysql://billing:****@db.example.com/billing")).toEqual({
      provider: "mysql",
      place: "other-machine",
      host: "db.example.com",
      database: "billing",
      user: "billing",
    });
  });

  it("counts loopback addresses and sockets as this machine", () => {
    const place = (uri: string) => connectionTarget(uri)?.place;
    expect(place("postgresql://u@127.0.0.1/db")).toBe("this-machine");
    expect(place("postgres://u@127.1.2.3/db")).toBe("this-machine");
    expect(place("postgres://u@[::1]:5432/db")).toBe("this-machine");
    expect(place("postgres://u@app.localhost/db")).toBe("this-machine");
    expect(place("postgres:///db?host=/var/run/postgresql")).toBe("this-machine");
    expect(place("postgres:///db")).toBe("this-machine"); // libpq's default socket
    expect(place("postgres://u@10.0.4.12/db")).toBe("other-machine");
    expect(place("postgres://u@host.docker.internal/db")).toBe("other-machine");
  });

  it("reads a SQLite file, on any OS", () => {
    expect(connectionTarget("sqlite:///home/you/code/notes/data/notes.db")).toEqual({
      provider: "sqlite",
      place: "file",
      path: "/home/you/code/notes/data/notes.db",
    });
    expect(connectionTarget("sqlite:///C:/Users/you/shop.db")).toMatchObject({ place: "file", path: "C:/Users/you/shop.db" });
    expect(connectionTarget("sqlite://:memory:")).toEqual({ provider: "sqlite", place: "memory" });
  });

  it("names nothing until the scheme is known and the rest parses", () => {
    expect(connectionTarget("")).toBeNull();
    expect(connectionTarget("postg")).toBeNull();
    expect(connectionTarget("postgres://")).toBeNull();
    expect(connectionTarget("sqlite://")).toBeNull();
    expect(connectionTarget("mongodb://u@h/db")).toBeNull();
  });
});

describe("suggestedName", () => {
  it("is the database's name, or the file's without its extension", () => {
    expect(suggestedName(connectionTarget("postgres://u@h/bookshop")!)).toBe("bookshop");
    expect(suggestedName(connectionTarget("sqlite:///home/you/notes/notes.sqlite3")!)).toBe("notes");
    expect(suggestedName(connectionTarget("sqlite:///C:/data/game.saves.db")!)).toBe("game.saves");
    expect(suggestedName(connectionTarget("postgres://u@h:5432")!)).toBe("");
    expect(suggestedName(connectionTarget("sqlite://:memory:")!)).toBe("");
  });
});

describe("shortPath", () => {
  it("writes a home folder as ~", () => {
    expect(shortPath("/home/you/code/notes.db")).toBe("~/code/notes.db");
    expect(shortPath("/Users/you/notes.db")).toBe("~/notes.db");
    expect(shortPath("C:/Users/you/shop.db")).toBe("~/shop.db");
    expect(shortPath("/srv/data/app.db")).toBe("/srv/data/app.db");
  });
});

describe("placeLabel and targetDetail", () => {
  const t = (uri: string) => connectionTarget(uri)!;
  it("says where a connection points, naming other machines by host", () => {
    expect(placeLabel(t("postgres://u@localhost:5432/db"))).toBe("This machine");
    expect(placeLabel(t("postgres://u@staging.internal:5432/db"))).toBe("staging.internal");
    expect(placeLabel(t("sqlite:///home/you/a.db"))).toBe("File");
    expect(placeLabel(t("sqlite://:memory:"))).toBe("In memory");
  });

  it("names the database, or the file by a short path", () => {
    expect(targetDetail(t("postgres://u@localhost:5432/bookshop"))).toBe("bookshop");
    expect(targetDetail(t("postgres://u@localhost:5432"))).toBe("");
    expect(targetDetail(t("sqlite:///home/you/code/notes.db"))).toBe("~/code/notes.db");
    expect(targetDetail(t("sqlite://:memory:"))).toBe("");
  });
});
