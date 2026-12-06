"use client";

import { useState, type KeyboardEvent } from "react";
import { ChevronDown, Database, Layers, Search } from "lucide-react";
import { cx } from "@/shared/lib/cx";
import { useSchemas } from "@/shared/hooks/use-schemas";
import { Menu, MenuContent, MenuGroup, MenuRadioItem } from "@/shared/ui/menu";
import { CHEVRON, HALF } from "./project-menu";

// Above this many, the menu offers a filter.
const FILTER_FROM = 9;

function describe(tables: number) {
  return tables === 0 ? "empty" : tables === 1 ? "1 table" : `${tables} tables`;
}

/** Which schema (MySQL: database) the studio shows: the second half of the context control,
 * absent when there is one. */
export function SchemaMenu({ onSwitched, noun = "schema" }: { onSwitched?: () => void; noun?: "schema" | "database" }) {
  const { schemas, active, setActive, isPending } = useSchemas({ onSwitched });
  const [filter, setFilter] = useState("");
  if (schemas.length < 2) return null;
  const Noun = noun === "schema" ? "Schema" : "Database";
  const Icon = noun === "schema" ? Layers : Database;
  const shown = schemas.filter((s) => s.name.toLowerCase().includes(filter.trim().toLowerCase()));

  // Typing goes to the filter, not the menu's type-ahead; arrows and Escape still reach the menu.
  function onFilterKey(e: KeyboardEvent<HTMLInputElement>) {
    if (!["ArrowDown", "ArrowUp", "Escape", "Tab"].includes(e.key)) e.stopPropagation();
  }

  return (
    <>
      <span aria-hidden className="h-4.5 w-px shrink-0 bg-line" />
      <Menu.Root onOpenChange={(open) => !open && setFilter("")}>
        <Menu.Trigger aria-label={`${Noun}: ${active}`} title={active} disabled={isPending} className={cx(HALF, "disabled:cursor-progress")}>
          <Icon aria-hidden className="size-3.75 shrink-0 text-fg-subtle" />
          <span translate="no" className="max-w-40 truncate font-mono text-label font-medium">
            {active}
          </span>
          <ChevronDown aria-hidden className={CHEVRON} />
        </Menu.Trigger>
        <MenuContent className="w-65">
          {schemas.length >= FILTER_FROM && (
            <label className="m-0.5 mb-1 flex h-8 items-center gap-2 rounded-control border border-line-strong bg-panel px-2.25 text-fg-subtle focus-within:border-accent">
              <Search aria-hidden className="size-3.5 shrink-0" />
              <input
                aria-label={`Filter ${noun}s`}
                placeholder={`Filter ${noun}s…`}
                autoComplete="off"
                spellCheck={false}
                value={filter}
                onChange={(e) => setFilter(e.target.value)}
                onKeyDown={onFilterKey}
                className="min-w-0 flex-1 bg-transparent text-body text-fg outline-none placeholder:text-fg-subtle"
              />
            </label>
          )}
          <MenuGroup label={`${Noun}s`}>
            <Menu.RadioGroup value={active} onValueChange={(name: string) => name !== active && setActive(name)}>
              {shown.map((s) => (
                <MenuRadioItem key={s.name} value={s.name}>
                  <span translate="no" className={cx("truncate font-mono", s.name === active && "font-semibold", s.tables === 0 && "text-fg-subtle")}>
                    {s.name}
                  </span>
                  <span className="ml-auto pl-4 text-label text-fg-subtle tabular-nums">{describe(s.tables)}</span>
                </MenuRadioItem>
              ))}
            </Menu.RadioGroup>
          </MenuGroup>
          {shown.length === 0 && <p className="px-2.5 py-2 text-label text-fg-subtle">No {noun} matches.</p>}
          <p className="mt-1 border-t border-line px-2.5 pt-2 pb-1 text-label text-fg-subtle">
            Data, diagram, export and the SQL console follow the {noun}.
          </p>
        </MenuContent>
      </Menu.Root>
    </>
  );
}
