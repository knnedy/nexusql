"use client";

import { memo } from "react";
import type { Node, NodeProps } from "@xyflow/react";
import type { GroupNodeData } from "@/features/canvas/types";
import { useDetail } from "@/features/canvas/lib/use-detail";
import { useRegionFaded } from "@/features/canvas/lib/focus-store";
import { cx } from "@/shared/lib/cx";
import { regionLabel } from "@/features/canvas/lib/region-label";

/** A group's region: tables that reference each other, labelled quieter than the cards inside. */
function GroupNode({ data, width, height }: NodeProps<Node<GroupNodeData>>) {
  // Zoomed out, the overlay draws the name at a readable size instead.
  const full = useDetail() === "full";
  const faded = useRegionFaded(data.tables);
  const label = regionLabel(data);
  return (
    <div
      style={{ width, height }}
      className={cx("rounded-region border border-line bg-panel/55 transition-opacity duration-150 motion-reduce:transition-none", faded && "opacity-50")}>
      <p hidden={!full} translate="no" className="flex items-baseline gap-1.5 px-4.5 pt-3.5 whitespace-nowrap">
        <span className="text-body font-medium text-fg-muted">{label.title}</span>
        <span className="text-label text-fg-subtle tabular-nums">· {label.count}</span>
      </p>
    </div>
  );
}

export default memo(GroupNode);
