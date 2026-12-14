"use client";

import Image from "next/image";
import { Loader2 } from "lucide-react";
import type { ReactNode } from "react";
import icon from "@/app/icon.png";
import { useAppStore } from "@/shared/store/app-store";

const SAYS = {
  restarting: ["Restarting NexusQL…", "The update is in place. This page comes back in a moment."],
  stopped: ["NexusQL has stopped", "You can close this tab. To use it again, start NexusQL the way you opened it."],
  lost: ["NexusQL didn’t come back", "The update is in place, but NexusQL did not start again by itself. Start it the way you opened it, then reload this page."],
} as const;

/** Replaces the page once the server behind it is gone, so nothing is left to fail. */
export function AppGate({ children }: { children: ReactNode }) {
  const phase = useAppStore((s) => s.phase);
  if (phase === "running" || phase === "updating") return children;
  const [title, text] = SAYS[phase];
  return (
    <main className="grid min-h-dvh place-content-center justify-items-center px-6 text-center">
      <Image src={icon} alt="" width={64} height={64} />
      <h1 className="mt-2 text-subheading font-semibold text-balance">{title}</h1>
      <p role="status" className="mt-1.5 flex max-w-md items-center gap-2 text-body text-pretty text-fg-muted">
        {phase === "restarting" && <Loader2 aria-hidden className="size-4 shrink-0 motion-safe:animate-spin" />}
        {text}
      </p>
    </main>
  );
}
