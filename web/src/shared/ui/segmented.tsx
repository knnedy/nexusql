"use client";

import type { ReactNode } from "react";
import { cx } from "@/shared/lib/cx";

export interface Segment<T extends string> {
  value: T;
  label: ReactNode;
  icon?: ReactNode;
  /** Shown on hover; for segments whose label can hide. */
  title?: string;
}

/** A row of mutually exclusive choices; the chosen one is raised off a sunk track. */
export function Segmented<T extends string>({
  label,
  segments,
  value,
  onChange,
  disabled,
  className,
}: {
  label: string;
  segments: Segment<T>[];
  value: T;
  onChange: (value: T) => void;
  disabled?: boolean;
  className?: string;
}) {
  return (
    <div role="group" aria-label={label} className={cx("inline-flex h-7.5 gap-0.5 rounded-control border border-line bg-sunk p-0.5", className)}>
      {segments.map((s) => {
        const on = s.value === value;
        return (
          <button
            key={s.value}
            type="button"
            aria-pressed={on}
            title={s.title}
            disabled={disabled}
            onClick={() => !on && onChange(s.value)}
            className={cx(
              "inline-flex h-full cursor-pointer items-center gap-1.5 rounded-segment px-2.5 text-label whitespace-nowrap transition-colors duration-150 disabled:cursor-default [&_svg]:size-3.5",
              "focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent",
              on ? "bg-selected font-medium text-fg shadow-xs ring-1 ring-line-strong" : "text-fg-muted hover:bg-hover hover:text-fg",
            )}>
            {s.icon}
            {s.label}
          </button>
        );
      })}
    </div>
  );
}
