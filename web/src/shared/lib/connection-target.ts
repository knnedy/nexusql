import { PROVIDERS, type DatabaseProvider } from "@/shared/types/provider";

/** Where a connection points: a server here, one elsewhere, a SQLite file, or memory. */
export type Place = "this-machine" | "other-machine" | "file" | "memory";

export interface ConnectionTarget {
  provider: DatabaseProvider;
  place: Place;
  host?: string;
  port?: string;
  database?: string;
  user?: string;
  /** A SQLite file, with forward slashes. */
  path?: string;
}

const LOOPBACK = /^(localhost|.+\.localhost|127(\.\d{1,3}){3}|\[?::1\]?)$/i;

/** What a connection string points at, or null until it names a known database and parses. */
export function connectionTarget(uri: string): ConnectionTarget | null {
  const provider = PROVIDERS.find((p) => p.uriPrefixes.some((prefix) => uri.startsWith(prefix)))?.id;
  if (!provider) return null;
  if (provider === "sqlite") {
    const rest = uri.slice("sqlite://".length);
    if (rest === ":memory:") return { provider, place: "memory" };
    // sqlite:///C:/x.db names a Windows drive; the slash before it is the URI's.
    const path = rest.replace(/^\/([A-Za-z]:\/)/, "$1");
    return path.length > 1 ? { provider, place: "file", path } : null;
  }
  let url: URL;
  try {
    url = new URL(uri);
  } catch {
    return null;
  }
  const host = url.hostname;
  const database = decodeURIComponent(url.pathname.replace(/^\//, ""));
  if (!host && !database) return null;
  // No host means a local socket, as does a host parameter that is a path.
  const socket = !host || url.searchParams.get("host")?.startsWith("/");
  const target: ConnectionTarget = { provider, place: socket || LOOPBACK.test(host) ? "this-machine" : "other-machine" };
  if (host) target.host = host;
  if (url.port) target.port = url.port;
  if (database) target.database = database;
  if (url.username) target.user = decodeURIComponent(url.username);
  return target;
}

/** A pasted file path (plain, ~, C:\…, \\share, quoted, or file://) as a SQLite connection
 * string; anything else comes back trimmed. */
export function asConnectionString(input: string): string {
  const trimmed = input.trim();
  let path = trimmed.replace(/^(["'])(.*)\1$/, "$2").trim();
  if (/^file:\/\//i.test(path)) {
    try {
      path = decodeURIComponent(new URL(path).pathname); // file:///C:/x keeps its slash, as sqlite:/// wants
    } catch {
      return trimmed;
    }
  }
  if (/^[A-Za-z]:[\\/]/.test(path)) return "sqlite:///" + path.replace(/\\/g, "/");
  if (path.startsWith("\\\\")) return "sqlite://" + path.replace(/\\/g, "/");
  if (path.startsWith("/") || /^~(\/|$)/.test(path)) return "sqlite://" + path;
  return trimmed;
}

/** A project name to start from: the database's, or the file's without its extension. */
export function suggestedName(target: ConnectionTarget): string {
  if (target.path) return (target.path.split("/").pop() ?? "").replace(/\.[^.]+$/, "");
  return target.database ?? "";
}

/** A path with the user's home folder written as ~. */
export function shortPath(path: string): string {
  return path.replace(/^(\/home\/[^/]+|\/Users\/[^/]+|[A-Za-z]:\/Users\/[^/]+)(?=\/)/, "~");
}

/** Where a connection points, in words: other machines go by their host. */
export function placeLabel(target: ConnectionTarget): string {
  if (target.place === "other-machine") return target.host ?? "";
  return { "this-machine": "This machine", file: "File", memory: "In memory" }[target.place];
}

/** What it opens there: the database, or the file by a short path. */
export function targetDetail(target: ConnectionTarget): string {
  return target.path ? shortPath(target.path) : (target.database ?? "");
}

/** Where it is, in one short line: host:port/database, a file by its short path, or memory. */
export function targetAddress(target: ConnectionTarget): string {
  if (target.place === "memory") return "In memory";
  if (target.path) return shortPath(target.path);
  const host = target.host ? target.host + (target.port ? `:${target.port}` : "") : "";
  return [host, target.database].filter(Boolean).join("/");
}
