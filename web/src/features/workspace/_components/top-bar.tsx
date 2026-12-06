"use client";

import Image from "next/image";
import { Ellipsis, FolderOpen, Lock, Moon, PencilLine, Search, Sun } from "lucide-react";
import { useRouter } from "next/navigation";
import { useTheme } from "next-themes";
import icon from "@/app/icon.png";
import { cx } from "@/shared/lib/cx";
import { useMounted } from "@/shared/hooks/use-mounted";
import { useReadOnly } from "@/shared/hooks/use-read-only";
import { useSchema } from "@/shared/hooks/use-schema";
import { useStudioStore } from "@/shared/store/studio-store";
import { Kbd } from "@/shared/ui/kbd";
import { ICON_BUTTON, IconButton } from "@/shared/ui/button";
import { Menu, MenuContent, MenuGroup, MenuItem, MenuRadioItem, MenuSeparator } from "@/shared/ui/menu";
import { ThemeButton } from "@/shared/ui/theme-button";
import { Segmented } from "@/shared/ui/segmented";
import { ProjectMenu } from "./project-menu";
import { SchemaMenu } from "./schema-menu";

function ConnectionStatus() {
  const { isSuccess, isError } = useSchema();
  const [dot, label] = isError ? ["bg-danger", "Not connected"] : isSuccess ? ["bg-relation-line", "Connected"] : ["bg-warn", "Connecting…"];
  return (
    <span className="inline-flex items-center gap-1.75 text-label text-fg-muted" role="status" title={label}>
      <i aria-hidden className={cx("size-1.75 rounded-full", dot)} />
      <span className="max-lg:sr-only">{label}</span>
    </span>
  );
}

function AccessSwitch() {
  const { readOnly, setReadOnly, isPending } = useReadOnly();
  return (
    <Segmented
      label="Access"
      value={readOnly ? "ro" : "rw"}
      onChange={(v) => setReadOnly(v === "ro")}
      disabled={isPending}
      segments={[
        { value: "ro", label: <span className="max-lg:sr-only">Read-only</span>, icon: <Lock aria-hidden />, title: "Read-only" },
        { value: "rw", label: <span className="max-lg:sr-only">Read-write</span>, icon: <PencilLine aria-hidden />, title: "Read-write" },
      ]}
    />
  );
}

/** On a phone the bar keeps the context and search; access, theme and projects move here. */
function MoreMenu() {
  const router = useRouter();
  const { readOnly, setReadOnly, isPending } = useReadOnly();
  const { resolvedTheme, setTheme } = useTheme();
  const dark = resolvedTheme === "dark";
  return (
    <Menu.Root>
      <Menu.Trigger aria-label="More" className={cx(ICON_BUTTON, "data-popup-open:bg-hover data-popup-open:text-fg")}>
        <Ellipsis aria-hidden />
      </Menu.Trigger>
      <MenuContent align="end" className="w-56">
        <MenuGroup label="Access">
          <Menu.RadioGroup value={readOnly ? "ro" : "rw"} onValueChange={(v: string) => !isPending && setReadOnly(v === "ro")}>
            <MenuRadioItem value="ro">Read-only</MenuRadioItem>
            <MenuRadioItem value="rw">Read-write</MenuRadioItem>
          </Menu.RadioGroup>
        </MenuGroup>
        <MenuSeparator />
        <MenuItem icon={dark ? <Sun aria-hidden /> : <Moon aria-hidden />} onClick={() => setTheme(dark ? "light" : "dark")}>
          {dark ? "Light theme" : "Dark theme"}
        </MenuItem>
        <MenuItem icon={<FolderOpen aria-hidden />} onClick={() => router.push("/projects")}>
          All projects
        </MenuItem>
      </MenuContent>
    </Menu.Root>
  );
}

/** The app bar: project menu, schema, connection, access and theme. */
export function TopBar({
  onSearch,
  skipTo,
  onSchemaSwitched,
}: {
  onSearch: () => void;
  /** Id of what the skip link focuses. */ skipTo: string;
  /** Another schema is shown: whatever was selected belongs to the old one. */ onSchemaSwitched?: () => void;
}) {
  // The session lives in sessionStorage, which the server never sees.
  const mounted = useMounted();
  const projectName = useStudioStore((s) => s.projectName);
  const provider = useStudioStore((s) => s.provider);

  return (
    <header className="col-span-full flex h-13 items-center gap-3 border-b border-line bg-panel pr-3 pl-3.5 max-sm:gap-2 max-sm:pr-2 max-sm:pl-2.5">
      <a
        href={`#${skipTo}`}
        onClick={(e) => {
          e.preventDefault();
          document.getElementById(skipTo)?.focus();
        }}
        className="sr-only rounded-control bg-panel px-3 py-1.5 text-body font-medium focus:not-sr-only focus:absolute focus:top-2.5 focus:left-2 focus:z-50 focus:outline-2 focus:outline-accent">
        Skip to the view
      </a>
      <h1 className="sr-only">{mounted ? projectName : "NexusQL"}</h1>
      {/* The icon file has 17% clear padding; the negative margin takes it back. */}
      <Image src={icon} alt="NexusQL" width={40} height={40} className="-mx-1.5 shrink-0 max-sm:hidden" priority />
      <div className="flex h-8.5 min-w-0 items-center gap-0.5 rounded-control border border-line bg-panel p-0.5 shadow-xs">
        <ProjectMenu />
        <SchemaMenu onSwitched={onSchemaSwitched} noun={provider === "mysql" ? "database" : "schema"} />
      </div>
      <div className="flex min-w-0 flex-1 justify-center px-4 max-lg:justify-end max-lg:px-0">
        <IconButton label="Search" aria-haspopup="dialog" onClick={onSearch} className="lg:hidden">
          <Search aria-hidden />
        </IconButton>
        <button
          type="button"
          aria-haspopup="dialog"
          onClick={onSearch}
          className="flex h-9 w-full max-lg:hidden max-w-140 cursor-pointer items-center gap-2.5 rounded-card border border-line-strong bg-ground pr-2 pl-3 text-left text-body text-fg-subtle transition-colors duration-150 hover:border-fg-subtle focus-visible:outline-2 focus-visible:outline-accent">
          <Search aria-hidden className="size-3.75 shrink-0" />
          <span className="flex-1 truncate">Go to a table, column or action</span>
          <span className="flex gap-0.5" aria-hidden>
            <Kbd>Ctrl</Kbd>
            <Kbd>K</Kbd>
          </span>
        </button>
      </div>
      <div className="contents max-sm:hidden">
        <ConnectionStatus />
        <AccessSwitch />
        <ThemeButton />
      </div>
      <div className="sm:hidden">
        <MoreMenu />
      </div>
    </header>
  );
}
