import type { PasswordPlace } from "@/shared/types/project";

/** Where saved passwords are kept, said apart from the projects file; null until known. */
export function passwordNote(place: PasswordPlace | undefined): string | null {
  if (place === "keychain") return "Passwords are kept in your system keychain, not in that file.";
  if (place === "file") return "Passwords are in that file too: no system keychain answered on this machine.";
  return null;
}
