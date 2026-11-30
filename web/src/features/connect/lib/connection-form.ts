import { connectionTarget } from "@/shared/lib/connection-target";
import { PROVIDERS } from "@/shared/types/provider";

export interface ConnectionErrors {
  name?: string;
  uri?: string;
}

/** What is wrong with the form, per field; empty when it can be sent. */
export function validateConnection(form: { name: string; uri: string }): ConnectionErrors {
  const errors: ConnectionErrors = {};
  if (!form.name.trim()) errors.name = "Give the project a name.";
  const uri = form.uri.trim();
  const known = PROVIDERS.find((p) => p.uriPrefixes.some((prefix) => uri.startsWith(prefix)));
  if (!uri) errors.uri = "Paste a connection string.";
  else if (!known) errors.uri = "Start with postgres://, mysql:// or sqlite:///.";
  else if (!connectionTarget(uri)) {
    errors.uri = `This ${known.label} connection string has no ${known.id === "sqlite" ? "file path" : "host or database"}.`;
  }
  return errors;
}
