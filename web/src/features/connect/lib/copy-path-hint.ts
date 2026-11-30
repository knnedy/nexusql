/** How to copy a file's path on this OS (from navigator's platform); null when unknown. */
export function copyPathHint(platform: string | null): string | null {
  const p = (platform ?? "").toLowerCase();
  if (p.startsWith("mac")) return "SQLite file? Select it in Finder, press ⌥⌘C and paste here.";
  if (p.startsWith("win")) return "SQLite file? Shift + right-click it, “Copy as path”, paste here.";
  if (p.startsWith("linux")) return "SQLite file? Copy it in your file manager and paste here.";
  return null;
}
