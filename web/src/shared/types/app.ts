/** The running NexusQL: its version, the latest one, and whether this page may update and quit it. */
export interface AppStatus {
  /** False when exposed to other machines or in development: no update, no quit. */
  managed: boolean;
  version: string;
  latest?: string;
  /** A newer version is out. */
  update: boolean;
  /** False when the binary's folder needs an administrator; command then does it. */
  canInstall: boolean;
  command?: string;
  /** Whether it asks GitHub once a day. */
  check: boolean;
  checkedAt?: string;
  /** While an update downloads; total is 0 until known. */
  progress?: { done: number; total: number };
  /** GitHub is being asked; ask again shortly for its answer. */
  checking?: boolean;
}
