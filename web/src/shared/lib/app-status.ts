import type { AppStatus } from "@/shared/types/app";

/** When the last check was: "today at 09:12", "Dec 14 at 09:12". */
function when(iso: string, now: Date): string {
  const at = new Date(iso);
  const time = new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit", hourCycle: "h23" }).format(at);
  const day = at.toDateString() === now.toDateString() ? "today" : new Intl.DateTimeFormat(undefined, { month: "short", day: "numeric" }).format(at);
  return `${day} at ${time}`;
}

/** What to say under the version when no update is on offer. */
export function versionNote(app: AppStatus, now = new Date()): string {
  if (app.version === "dev") return "Built from source: update it with git pull and make build.";
  if (!app.check) return "NexusQL is not looking for new versions.";
  if (!app.checkedAt) return "Couldn’t reach GitHub to look for a new version. NexusQL tries again later.";
  return `Up to date. Checked ${when(app.checkedAt, now)}.`;
}

const mb = (bytes: number) => (bytes / 1_000_000).toFixed(bytes < 10_000_000 ? 1 : 0);

/** The last line of the project menu: "NexusQL 1.3.0 · Up to date". */
export function versionLine(s: AppStatus): string {
  const name = `NexusQL ${s.version}`;
  if (s.update && s.latest) return `${name} · ${s.latest} is out`;
  return s.check && s.checkedAt ? `${name} · Up to date` : name;
}

/** How far a download is: "Downloading, 6.2 of 11 MB…". */
export function progressText(p: AppStatus["progress"]): string {
  if (!p || p.done === 0) return "Starting the download…";
  if (p.total === 0) return `Downloading, ${mb(p.done)} MB…`;
  return p.done >= p.total ? "Checking and installing…" : `Downloading, ${mb(p.done)} of ${mb(p.total)} MB…`;
}

export const releaseUrl = (version: string) => `https://github.com/knnedy/nexusql/releases/tag/v${version}`;

/** "Quit and lose 3 unsaved changes". */
export const losing = (action: string, n: number) => `${action} and lose ${n} unsaved ${n === 1 ? "change" : "changes"}`;
