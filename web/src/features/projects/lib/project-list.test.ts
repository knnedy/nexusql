import { describe, expect, it } from "vitest";
import type { Project } from "@/shared/types/project";
import { countByPlace, countByProvider, visibleProjects } from "./project-list";

const p = (name: string, provider: Project["provider"], lastOpenedAt: string, displayUri = `${provider}://x/${name}`): Project => ({
  id: name, name, provider, displayUri, createdAt: lastOpenedAt, lastOpenedAt,
});
const ALL = [
  p("chinook", "sqlite", "2026-11-01T00:00:00Z", "sqlite:///data/chinook.db"),
  p("shop_dev", "postgres", "2026-11-26T10:00:00Z"),
  p("wordpress", "mysql", "2026-11-20T00:00:00Z", "mysql://root:***@127.0.0.1/wp"),
  p("billing", "postgres", "2026-11-25T00:00:00Z"),
];

describe("visibleProjects", () => {
  it("lists the most recently opened first", () => {
    expect(visibleProjects(ALL, "", "all", "all").map((x) => x.name)).toEqual(["shop_dev", "billing", "wordpress", "chinook"]);
  });

  it("narrows by database and by name or address, ignoring case", () => {
    expect(visibleProjects(ALL, "", "postgres", "all").map((x) => x.name)).toEqual(["shop_dev", "billing"]);
    expect(visibleProjects(ALL, "127.0", "all", "all").map((x) => x.name)).toEqual(["wordpress"]);
    expect(visibleProjects(ALL, " CHIN ", "all", "all").map((x) => x.name)).toEqual(["chinook"]);
    expect(visibleProjects(ALL, "chin", "mysql", "all")).toEqual([]);
  });
});

it("counts the projects of each database", () => {
  expect(countByProvider(ALL)).toEqual({ all: 4, postgres: 2, mysql: 1, sqlite: 1 });
});

describe("by place", () => {
  const SPREAD = [
    p("local", "postgres", "2026-11-26T00:00:00Z", "postgres://u:****@localhost:5432/shop"),
    p("file", "sqlite", "2026-11-25T00:00:00Z", "sqlite:///home/you/a.db"),
    p("staging", "postgres", "2026-11-24T00:00:00Z", "postgres://u:****@staging.internal:5432/shop"),
    p("odd", "mysql", "2026-11-23T00:00:00Z", "not a uri"),
  ];

  it("keeps files with this machine and filters the rest by host", () => {
    expect(visibleProjects(SPREAD, "", "all", "this-machine").map((x) => x.name)).toEqual(["local", "file"]);
    expect(visibleProjects(SPREAD, "", "all", "other-machine").map((x) => x.name)).toEqual(["staging"]);
    expect(visibleProjects(SPREAD, "", "postgres", "other-machine").map((x) => x.name)).toEqual(["staging"]);
  });

  it("counts each place; an address it cannot read counts only in all", () => {
    expect(countByPlace(SPREAD)).toEqual({ all: 4, "this-machine": 2, "other-machine": 1 });
  });
});
