import type { PasswordPlace } from "@/shared/types/project";

/** The end of "Projects are saved in …": where their passwords are; null until known. */
export function passwordNote(place: PasswordPlace | undefined): string | null {
  if (place === "keychain") return "their passwords in your system keychain.";
  if (place === "file") return "passwords included, since no system keychain answered.";
  return null;
}
