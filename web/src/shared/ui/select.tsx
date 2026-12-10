"use client";

import { Select as Base } from "@base-ui/react/select";
import { Check, ChevronsUpDown } from "lucide-react";
import { Fragment, type ReactNode } from "react";
import { cx } from "@/shared/lib/cx";
import { ITEM, POPUP } from "./popup";

export interface SelectItem {
  value: string;
  label: string;
  /** Shown after the label in mono, such as a database's own name for a type. */
  detail?: string;
  /** Shown after the label in sans, such as a date or a kind of database. */
  note?: string;
  icon?: ReactNode;
  /** Items sharing a group sit under its name, in the order they come. */
  group?: string;
}

const Detail = ({ it }: { it: SelectItem }) =>
  it.detail ? <span className="font-mono text-caption text-fg-subtle">{it.detail}</span> : it.note ? <span className="text-caption text-fg-subtle tabular-nums">{it.note}</span> : null;

const ICON = "grid size-4 shrink-0 place-items-center text-fg-subtle [&_svg]:size-3.5";

interface SelectProps {
  items: SelectItem[];
  value: string | null;
  onValueChange: (value: string) => void;
  placeholder?: string;
  "aria-label"?: string;
  disabled?: boolean;
  className?: string;
}

/** A single-choice select; give it an aria-label or a visible label. */
export function Select({ items, value, onValueChange, placeholder, disabled, className, ...aria }: SelectProps) {
  return (
    <Base.Root items={items} value={value} onValueChange={(v) => v !== null && onValueChange(v as string)} disabled={disabled}>
      <Base.Trigger
        aria-label={aria["aria-label"]}
        className={cx(
          "inline-flex h-7.5 min-w-18 cursor-pointer items-center justify-between gap-2 rounded-control border border-line-strong bg-panel pr-1.5 pl-2.5 text-body text-fg select-none",
          "hover:border-fg-subtle focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent data-disabled:opacity-50",
          className,
        )}>
        <Base.Value className="min-w-0 truncate data-placeholder:text-fg-subtle" placeholder={placeholder}>
          {(v: string | null) => {
            const it = items.find((i) => i.value === v);
            if (!it) return placeholder;
            return (
              <span className="flex min-w-0 items-center gap-1.5">
                {it.icon && <span className={ICON}>{it.icon}</span>}
                <span className="truncate">{it.label}</span> <Detail it={it} />
              </span>
            );
          }}
        </Base.Value>
        <Base.Icon className="text-fg-subtle">
          <ChevronsUpDown size={14} aria-hidden />
        </Base.Icon>
      </Base.Trigger>
      <Base.Portal>
        <Base.Positioner sideOffset={4} className="z-50 outline-none select-none">
          <Base.Popup className={cx(POPUP, "min-w-(--anchor-width) data-[side=none]:data-starting-style:scale-100 data-[side=none]:data-starting-style:opacity-100")}>
            <Base.List className="max-h-(--available-height) overflow-y-auto">
              {groups(items).map(([group, list], i) =>
                group === undefined ? (
                  <Fragment key="">{list.map(item)}</Fragment>
                ) : (
                  <Fragment key={group}>
                    {i > 0 && <Base.Separator className="mx-1 my-1 h-px bg-line" />}
                    <Base.Group>
                      <Base.GroupLabel className="px-2.5 pt-1.5 pb-1 text-caption font-medium text-fg-subtle">{group}</Base.GroupLabel>
                      {list.map(item)}
                    </Base.Group>
                  </Fragment>
                ),
              )}
            </Base.List>
          </Base.Popup>
        </Base.Positioner>
      </Base.Portal>
    </Base.Root>
  );
}

function item(it: SelectItem) {
  return (
    <Base.Item key={it.value} value={it.value} className={cx(ITEM, "grid grid-cols-[15px_1fr] pr-3.5")}>
      <Base.ItemIndicator className="col-start-1 text-accent">
        <Check aria-hidden />
      </Base.ItemIndicator>
      <Base.ItemText className="col-start-2 flex min-w-0 items-center gap-2">
        {it.icon && <span className={ICON}>{it.icon}</span>}
        <span className="truncate">{it.label}</span>
        <span className="ml-auto pl-4">
          <Detail it={it} />
        </span>
      </Base.ItemText>
    </Base.Item>
  );
}

// Consecutive items of one group together; ungrouped items as one run.
function groups(items: SelectItem[]): [string | undefined, SelectItem[]][] {
  const out: [string | undefined, SelectItem[]][] = [];
  for (const it of items) {
    const last = out.at(-1);
    if (last && last[0] === it.group) last[1].push(it);
    else out.push([it.group, [it]]);
  }
  return out;
}
