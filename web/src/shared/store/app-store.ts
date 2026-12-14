import { create } from "zustand";

/** What NexusQL itself is doing; everything but "running" and "updating" replaces the page. */
export type AppPhase = "running" | "updating" | "restarting" | "stopped" | "lost";

interface AppState {
  phase: AppPhase;
  error: string | null;
  /** Cell edits not saved yet, which quitting or updating would lose. */
  unsaved: number;
  set: (s: Partial<Pick<AppState, "phase" | "error" | "unsaved">>) => void;
}

export const useAppStore = create<AppState>((set) => ({ phase: "running", error: null, unsaved: 0, set: (s) => set(s) }));
