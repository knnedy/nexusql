import { useSyncExternalStore } from "react";

/** Whether a media query matches now; false on the server. */
export function useMediaQuery(query: string): boolean {
  return useSyncExternalStore(
    (onChange) => {
      const list = window.matchMedia(query);
      list.addEventListener("change", onChange);
      return () => list.removeEventListener("change", onChange);
    },
    () => window.matchMedia(query).matches,
    () => false,
  );
}

/** Below Tailwind's lg breakpoint, where the tables sidebar becomes a drawer. */
export const NARROW = "(max-width: 1023.98px)";

/** Below Tailwind's sm breakpoint: a phone. */
export const PHONE = "(max-width: 639.98px)";
