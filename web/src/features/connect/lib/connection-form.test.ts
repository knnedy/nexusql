import { describe, expect, it } from "vitest";
import { validateConnection } from "./connection-form";

describe("validateConnection", () => {
  it("needs a connection string and a name", () => {
    expect(validateConnection({ name: " ", uri: "" })).toEqual({
      name: "Give the project a name.",
      uri: "Paste a connection string.",
    });
  });

  it("names the schemes it knows when the string starts with another", () => {
    expect(validateConnection({ name: "shop", uri: "mongodb://u@h/app" })).toEqual({
      uri: "Start with postgres://, mysql:// or sqlite:///, or paste the path of a SQLite file.",
    });
  });

  it("asks for the whole path when given only a file's name", () => {
    for (const uri of ["notes.db", "data/shop.sqlite3", "./app.sqlite"]) {
      expect(validateConnection({ name: "shop", uri })).toEqual({
        uri: "Paste the file's full path, starting with / or ~ (C:\\ on Windows).",
      });
    }
  });

  it("says when a known database's string is incomplete", () => {
    expect(validateConnection({ name: "shop", uri: "postgres://" })).toEqual({
      uri: "This PostgreSQL connection string has no host or database.",
    });
    expect(validateConnection({ name: "shop", uri: "sqlite://" })).toEqual({
      uri: "This SQLite connection string has no file path.",
    });
  });

  it("accepts a complete string", () => {
    expect(validateConnection({ name: "shop", uri: "mysql://root@127.0.0.1:3306/app" })).toEqual({});
    expect(validateConnection({ name: "notes", uri: "sqlite:///home/you/notes.db" })).toEqual({});
    expect(validateConnection({ name: "notes", uri: "~/notes.db" })).toEqual({});
    expect(validateConnection({ name: "notes", uri: '"C:\\data\\notes.db"' })).toEqual({});
  });
});
