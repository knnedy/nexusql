import { queryOptions, useQuery } from "@tanstack/react-query";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import type { SavedQuery } from "@/shared/types/queries";

const NONE: SavedQuery[] = [];

const savedQueriesQuery = (projectId: string | null) =>
  queryOptions({
    queryKey: queryKeys.savedQueries(projectId),
    queryFn: () => api.savedQueries(projectId!).then((r) => r.queries),
    enabled: !!projectId,
  });

/** The project's saved queries, by name; none without a project. */
export function useSavedQueries(projectId: string | null): SavedQuery[] {
  return useQuery(savedQueriesQuery(projectId)).data ?? NONE;
}
