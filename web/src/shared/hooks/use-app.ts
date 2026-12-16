import { queryOptions, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";
import { studioSession } from "@/shared/lib/session-storage";
import { useAppStore } from "@/shared/store/app-store";

const HOUR = 3_600_000;
const BACK_WITHIN = 60_000;

export const appQueryOptions = queryOptions({ queryKey: queryKeys.app, queryFn: () => api.app.status(), staleTime: HOUR, retry: false });

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
const pause = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** Waits for the updated server; false when it did not come back in time. */
async function backAs(old: string): Promise<boolean> {
  for (const until = Date.now() + BACK_WITHIN; Date.now() < until; await pause(400)) {
    const up = await api.health().catch(() => null);
    if (up && up.version !== old) return true;
  }
  return false;
}

/** The running NexusQL, and updating or quitting it from the page. */
export function useApp() {
  const qc = useQueryClient();
  const { phase, error, unsaved, set } = useAppStore();
  // The server asks GitHub at most daily; a tab left open hears about it within the hour.
  const { data } = useQuery({ ...appQueryOptions, refetchInterval: (q) => (phase === "updating" ? 500 : phase !== "running" ? false : q.state.data?.checking ? 1000 : HOUR) });
  const checks = useMutation({ mutationFn: (on: boolean) => api.app.setCheck(on), onSuccess: (s) => qc.setQueryData(appQueryOptions.queryKey, s) });

  async function update() {
    if (!data || phase !== "running") return;
    set({ phase: "updating", error: null });
    try {
      await api.app.update();
    } catch (e) {
      set({ phase: "running", error: message(e) });
      return;
    }
    set({ phase: "restarting" });
    if (!(await backAs(data.version))) return set({ phase: "lost" });
    // The connection ended with the old process; the link opens the same project again.
    const id = window.location.pathname.startsWith("/studio") && studioSession.projectId();
    if (id) window.location.replace(`/?open=${encodeURIComponent(id)}`);
    else window.location.reload();
  }

  async function quit() {
    try {
      await api.app.quit();
      set({ phase: "stopped" });
    } catch (e) {
      set({ error: message(e) });
    }
  }

  // The version shows even where the page may not update or quit NexusQL.
  return { version: data?.version, status: data, app: data?.managed ? data : null, phase, error, unsaved, update, quit, setCheck: checks.mutate, isSettingCheck: checks.isPending };
}
