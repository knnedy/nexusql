import { keepPreviousData, queryOptions, useQuery } from "@tanstack/react-query";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value";

const editingQuery = () => queryOptions({ queryKey: queryKeys.editing(), queryFn: () => api.editing(), staleTime: Infinity });

/** The connection's types and add-column limits. */
export function useEditing() {
  return useQuery(editingQuery()).data;
}

/**
 * The SQL the server would run for spec, asked again shortly after it stops changing.
 * The error is the server's refusal, said before anyone presses the button.
 */
export function useDdlPreview<T>(spec: T, ask: (spec: T) => Promise<{ sql: string }>, enabled: boolean) {
  // compared as text: callers build a new spec object every render; enabled settles with it
  const key = JSON.stringify([enabled, spec]);
  const settled = useDebouncedValue(key, 250);
  const settledEnabled = (JSON.parse(settled) as [boolean, T])[0];
  const q = useQuery(
    queryOptions({
      queryKey: queryKeys.ddlPreview(settled),
      queryFn: () => ask((JSON.parse(settled) as [boolean, T])[1]),
      enabled: settledEnabled,
      retry: false,
      placeholderData: keepPreviousData,
    }),
  );
  const stale = settled !== key || q.isFetching;
  return {
    sql: q.data?.sql ?? "",
    problem: q.error instanceof Error && !stale ? q.error.message : null,
    // the button waits until the preview matches what is on screen
    ready: enabled && !stale && !q.isError && !!q.data,
  };
}
