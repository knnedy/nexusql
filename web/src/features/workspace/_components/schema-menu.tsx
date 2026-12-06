"use client";

import { ChevronDown } from "lucide-react";
import { useSchemas } from "@/shared/hooks/use-schemas";
import { Menu, MenuContent, MenuGroup, MenuRadioItem } from "@/shared/ui/menu";

function describe(tables: number) {
  return tables === 0 ? "empty" : tables === 1 ? "1 table" : `${tables} tables`;
}

/** Which schema (MySQL: database) the studio shows, beside the project; absent when there is one. */
export function SchemaMenu({ onSwitched, noun = "schema" }: { onSwitched?: () => void; noun?: "schema" | "database" }) {
  const { schemas, active, setActive, isPending } = useSchemas({ onSwitched });
  if (schemas.length < 2) return null;
  const Noun = noun === "schema" ? "Schema" : "Database";

  return (
    <>
      <span aria-hidden className="-mx-1.5 text-title text-line-strong">
        /
      </span>
      <Menu.Root>
        <Menu.Trigger
          aria-label={`${Noun}: ${active}`}
          disabled={isPending}
          className="flex h-8.5 min-w-0 cursor-pointer items-center gap-2 rounded-control px-2.5 hover:bg-hover focus-visible:outline-2 focus-visible:outline-accent disabled:cursor-progress data-popup-open:bg-hover">
          <span translate="no" className="truncate font-mono text-body font-medium">
            {active}
          </span>
          <ChevronDown aria-hidden className="size-3.75 shrink-0 text-fg-subtle" />
        </Menu.Trigger>
        <MenuContent>
          <MenuGroup label={`${Noun}s`}>
            <Menu.RadioGroup value={active} onValueChange={(name: string) => name !== active && setActive(name)}>
              {schemas.map((s) => (
                <MenuRadioItem key={s.name} value={s.name}>
                  <span translate="no" className="truncate font-mono">
                    {s.name}
                  </span>
                  <span className="ml-auto pl-4 text-label text-fg-subtle tabular-nums">{describe(s.tables)}</span>
                </MenuRadioItem>
              ))}
            </Menu.RadioGroup>
          </MenuGroup>
        </MenuContent>
      </Menu.Root>
    </>
  );
}
