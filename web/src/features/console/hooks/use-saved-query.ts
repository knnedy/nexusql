import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import type { SavedQuery } from "@/shared/types/queries";

/** The saved query open in the editor, and the ways to save, rename or delete it. */
export function useSavedQuery(projectId: string | null, sql: string) {
  const qc = useQueryClient();
  const [current, setCurrent] = useState<SavedQuery | null>(null);
  const refresh = () => qc.invalidateQueries({ queryKey: queryKeys.savedQueries(projectId) });

  const write = useMutation({
    mutationFn: ({ name, text, id }: { name: string; text: string; id?: string }) => api.saveQuery(projectId!, { name, sql: text }, id),
    onSuccess: (q) => {
      setCurrent(q);
      return refresh();
    },
  });
  const remove = useMutation({
    mutationFn: (id: string) => api.deleteQuery(projectId!, id),
    onSuccess: () => {
      setCurrent(null);
      return refresh();
    },
  });

  return {
    current,
    /** The editor no longer matches what was saved. */
    edited: !!current && current.sql !== sql,
    open: setCurrent,
    close: () => setCurrent(null),
    /** Writes the editor back to the open query. */
    save: () => (current ? write.mutateAsync({ name: current.name, text: sql, id: current.id }) : Promise.reject(new Error("no saved query is open"))),
    /** Saves the editor as a new query, which becomes the open one. */
    saveAs: (name: string) => write.mutateAsync({ name, text: sql }),
    /** Renames the open query, keeping what it saved. */
    rename: (name: string) => (current ? write.mutateAsync({ name, text: current.sql, id: current.id }) : Promise.reject(new Error("no saved query is open"))),
    remove: () => (current ? remove.mutateAsync(current.id) : Promise.resolve()),
    saving: write.isPending,
  };
}
