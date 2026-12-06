"use client";

import Image from "next/image";
import { Lock, PencilLine, Search } from "lucide-react";
import icon from "@/app/icon.png";
import { cx } from "@/shared/lib/cx";
import { useMounted } from "@/shared/hooks/use-mounted";
import { useReadOnly } from "@/shared/hooks/use-read-only";
import { useSchema } from "@/shared/hooks/use-schema";
import { useStudioStore } from "@/shared/store/studio-store";
import { Kbd } from "@/shared/ui/kbd";
import { ThemeButton } from "@/shared/ui/theme-button";
import { Segmented } from "@/shared/ui/segmented";
import { ProjectMenu } from "./project-menu";
import { SchemaMenu } from "./schema-menu";

function ConnectionStatus() {
  const { isSuccess, isError } = useSchema();
  const [dot, label] = isError ? ["bg-danger", "Not connected"] : isSuccess ? ["bg-relation-line", "Connected"] : ["bg-warn", "Connecting…"];
  return (
    <span className="inline-flex items-center gap-1.75 text-label text-fg-muted" role="status">
      <i aria-hidden className={cx("size-1.75 rounded-full", dot)} />
      {label}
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
        { value: "ro", label: "Read-only", icon: <Lock aria-hidden /> },
        { value: "rw", label: "Read-write", icon: <PencilLine aria-hidden /> },
      ]}
    />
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
    <header className="col-span-2 flex h-13 items-center gap-3 border-b border-line bg-panel pr-3 pl-3.5">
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
      <Image src={icon} alt="NexusQL" width={40} height={40} className="-mx-1.5 shrink-0" priority />
      <div className="flex h-8.5 min-w-0 items-center gap-0.5 rounded-control border border-line bg-panel p-0.5 shadow-xs">
        <ProjectMenu />
        <SchemaMenu onSwitched={onSchemaSwitched} noun={provider === "mysql" ? "database" : "schema"} />
      </div>
      <div className="flex min-w-0 flex-1 justify-center px-4">
        <button
          type="button"
          aria-haspopup="dialog"
          onClick={onSearch}
          className="flex h-9 w-full max-w-140 cursor-pointer items-center gap-2.5 rounded-card border border-line-strong bg-ground pr-2 pl-3 text-left text-body text-fg-subtle transition-colors duration-150 hover:border-fg-subtle focus-visible:outline-2 focus-visible:outline-accent">
          <Search aria-hidden className="size-3.75 shrink-0" />
          <span className="flex-1 truncate">Go to a table, column or action</span>
          <span className="flex gap-0.5" aria-hidden>
            <Kbd>Ctrl</Kbd>
            <Kbd>K</Kbd>
          </span>
        </button>
      </div>
      <ConnectionStatus />
      <AccessSwitch />
      <ThemeButton />
    </header>
  );
}
