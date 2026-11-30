import { Eye, HardDrive, KeyRound } from "lucide-react";
import { useProjects } from "@/shared/hooks/use-projects";
import { passwordNote } from "@/shared/lib/password-note";

/** Where projects live and how writes are kept in check; plain facts, no promises. */
export function LocalNotes() {
  const passwords = passwordNote(useProjects().data?.passwords);
  return (
    <ul className="mt-4 grid gap-2 px-1 text-label text-fg-subtle">
      <li className="flex gap-2">
        <HardDrive aria-hidden className="mt-0.5 size-3.5 shrink-0" />
        <span>
          Projects are saved in <code className="font-mono text-caption text-fg-muted">~/.nexusql/projects.json</code>.
        </span>
      </li>
      {passwords && (
        <li className="flex gap-2">
          <KeyRound aria-hidden className="mt-0.5 size-3.5 shrink-0" />
          <span>{passwords}</span>
        </li>
      )}
      <li className="flex gap-2">
        <Eye aria-hidden className="mt-0.5 size-3.5 shrink-0" />
        <span>Switch a connection to read-only from the workspace&apos;s top bar; the database itself then refuses writes.</span>
      </li>
    </ul>
  );
}
