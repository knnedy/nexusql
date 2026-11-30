import { connectionTarget } from "@/shared/lib/connection-target";
import type { Project } from "@/shared/types/project";
import type { DatabaseProvider } from "@/shared/types/provider";

export type ProviderFilter = DatabaseProvider | "all";
/** Files and in-memory databases live on this machine too. */
export type PlaceFilter = "all" | "this-machine" | "other-machine";

function placeOf(p: Project): PlaceFilter | null {
  const place = connectionTarget(p.displayUri)?.place;
  if (!place) return null;
  return place === "other-machine" ? "other-machine" : "this-machine";
}

/** Projects for the list: by database and place, matching name or address, newest first. */
export function visibleProjects(projects: Project[], search: string, provider: ProviderFilter, place: PlaceFilter): Project[] {
  const q = search.trim().toLowerCase();
  return projects
    .filter((p) => provider === "all" || p.provider === provider)
    .filter((p) => place === "all" || placeOf(p) === place)
    .filter((p) => !q || p.name.toLowerCase().includes(q) || p.displayUri.toLowerCase().includes(q))
    .sort((a, b) => Date.parse(b.lastOpenedAt) - Date.parse(a.lastOpenedAt));
}

export function countByProvider(projects: Project[]): Record<ProviderFilter, number> {
  const counts: Record<ProviderFilter, number> = { all: projects.length, postgres: 0, mysql: 0, sqlite: 0 };
  for (const p of projects) counts[p.provider]++;
  return counts;
}

export function countByPlace(projects: Project[]): Record<PlaceFilter, number> {
  const counts: Record<PlaceFilter, number> = { all: projects.length, "this-machine": 0, "other-machine": 0 };
  for (const p of projects) {
    const place = placeOf(p);
    if (place) counts[place]++;
  }
  return counts;
}
