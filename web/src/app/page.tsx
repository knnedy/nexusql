"use client";

import { Suspense } from "react";
import { ConnectView } from "@/features/connect";

export default function HomePage() {
  // The view reads ?open= from the URL, which needs a Suspense boundary in a static export.
  return (
    <Suspense fallback={null}>
      <ConnectView />
    </Suspense>
  );
}
