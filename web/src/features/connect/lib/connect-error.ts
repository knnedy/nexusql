import { asConnectionString, connectionTarget } from "@/shared/lib/connection-target";

const REASONS: Record<string, { title: string; hint: string }> = {
  refused: { title: "Nothing answered at that address", hint: "Check that the database is running, and the host and port in the URI." },
  host: { title: "That host could not be found", hint: "Check the host name in the URI." },
  timeout: { title: "The database did not answer in time", hint: "Check the host and port, and any firewall or VPN in between." },
  auth: { title: "The database turned down this login", hint: "Check the user name and password in the URI." },
  database: { title: "The server has no database by that name", hint: "Check the database name at the end of the URI." },
  file: { title: "There's no SQLite file at that path", hint: "Check the file name, or tick “Create a new database file” to start one there." },
  folder: { title: "That folder doesn't exist", hint: "Check the folders in the path." },
};

/** What a failed connection means and what to check; null when the server gave no reason. */
export function explainConnectError(reason: string | undefined): { title: string; hint: string } | null {
  return (reason && REASONS[reason]) || null;
}

/** The message with each line once; drivers repeat a line for every address they try. */
export function uniqueLines(message: string): string {
  return [...new Set(message.split("\n").map((l) => l.trim()).filter(Boolean))].join("\n");
}

/** The path of file `name` in the same folder as the SQLite file in `input`; null when it names none. */
export function pathBeside(input: string, name: string): string | null {
  const path = connectionTarget(asConnectionString(input))?.path;
  return path ? path.replace(/[^/]*$/, name) : null;
}
