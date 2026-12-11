import { useMutation } from "@tanstack/react-query";
import { api } from "@/shared/api/client";
import type { ExplainRequest } from "@/shared/types/plan";

/** Explains a statement; nothing changes, so nothing goes stale. */
export function useExplain() {
  return useMutation({ mutationFn: (req: ExplainRequest) => api.explain(req) });
}
