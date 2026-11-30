import { File, Globe, Laptop, MemoryStick } from "lucide-react";
import { cx } from "@/shared/lib/cx";
import { placeLabel, type ConnectionTarget, type Place } from "@/shared/lib/connection-target";

const ICONS: Record<Place, typeof Laptop> = { "this-machine": Laptop, "other-machine": Globe, file: File, memory: MemoryStick };

/** Where a connection points; another machine stands out in the warning colour. */
export function PlaceTag({ target, className }: { target: ConnectionTarget; className?: string }) {
  const Icon = ICONS[target.place];
  const other = target.place === "other-machine";
  return (
    <span
      translate="no"
      className={cx(
        "inline-flex h-5 max-w-full min-w-0 shrink-0 items-center gap-1 rounded-full border px-1.75 text-caption font-medium",
        other ? "border-warn/35 bg-warn-tint text-warn" : "border-line text-fg-muted",
        className,
      )}>
      <Icon aria-hidden className="size-3 shrink-0" />
      {other && <span className="sr-only">Another machine: </span>}
      <span className="truncate">{placeLabel(target)}</span>
    </span>
  );
}
