import { queryOptions } from "@tanstack/react-query";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import { studioSession } from "@/shared/lib/session-storage";

export function rowCountsQueryOptions() {
  return queryOptions({
    queryKey: queryKeys.rowCounts(),
    queryFn: () => api.rowCounts(),
    // Counting costs the database something; writes from here invalidate it.
    staleTime: Infinity,
    enabled: !!studioSession.projectId(),
  });
}
