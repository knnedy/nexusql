import { queryOptions, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";

export const schemasQueryOptions = () =>
  queryOptions({
    queryKey: queryKeys.schemas(),
    queryFn: () => api.schemas.list(),
    staleTime: Infinity,
  });

/** The schemas the connection can show and the one shown; switching reloads everything read from it. */
export function useSchemas({ onSwitched }: { onSwitched?: () => void } = {}) {
  const qc = useQueryClient();
  const list = useQuery(schemasQueryOptions());
  const choose = useMutation({
    mutationFn: (name: string) => api.schemas.setActive(name),
    onSuccess: async (data) => {
      qc.setQueryData(schemasQueryOptions().queryKey, data);
      onSwitched?.();
      await qc.invalidateQueries({ queryKey: queryKeys.connection(), predicate: (q) => q.queryKey[2] !== "schemas" });
    },
  });
  return {
    schemas: list.data?.schemas ?? [],
    active: list.data?.active ?? "",
    setActive: choose.mutate,
    isPending: choose.isPending,
  };
}
