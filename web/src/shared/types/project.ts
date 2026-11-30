import type { DatabaseProvider } from "@/shared/types/provider";

export interface Project {
  id: string;
  name: string;
  /** Connection URI with secrets masked by the server; the real one never leaves it. */
  displayUri: string;
  provider: DatabaseProvider;
  createdAt: string;
  lastOpenedAt: string;
}

/** Where the server keeps saved passwords: the OS keychain, or projects.json when none answers. */
export type PasswordPlace = "keychain" | "file";

export interface ProjectsResponse {
  projects: Project[];
  passwords: PasswordPlace;
}

export interface CreateProjectRequest {
  name: string;
  uri: string;
  provider: DatabaseProvider;
}

export interface CreateProjectResponse {
  project: Project;
}
