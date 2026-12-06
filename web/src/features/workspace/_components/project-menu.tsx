"use client";

import { useRouter } from "next/navigation";
import { ChevronDown, FolderOpen, Plus, Unplug } from "lucide-react";
import { useConnect } from "@/features/connect/hooks/use-connect";
import { useDisconnect } from "@/features/studio/hooks/use-disconnect";
import { useMounted } from "@/shared/hooks/use-mounted";
import { useProjects } from "@/shared/hooks/use-projects";
import { connectionTarget, targetAddress } from "@/shared/lib/connection-target";
import { studioSession } from "@/shared/lib/session-storage";
import { formatRelativeTime } from "@/shared/lib/utils";
import { useStudioStore } from "@/shared/store/studio-store";
import { PROVIDERS } from "@/shared/types/provider";
import { Menu, MenuContent, MenuGroup, MenuItem, MenuSeparator } from "@/shared/ui/menu";
import { ProviderMark } from "@/shared/ui/provider-mark";
import { useToast } from "@/shared/ui/toast";

const RECENT = 5;

/** One half of the top bar's context control; its chevron turns while the menu is open. */
export const HALF =
  "group/half flex h-full min-w-0 cursor-pointer items-center gap-2 rounded-segment pr-2 pl-2.25 transition-colors duration-150 " +
  "hover:bg-hover focus-visible:outline-2 focus-visible:outline-accent data-popup-open:bg-hover";
export const CHEVRON =
  "size-3.5 shrink-0 text-fg-subtle transition-transform duration-150 group-data-popup-open/half:rotate-180 group-data-popup-open/half:text-fg";

const providerLabel = (id: string) => PROVIDERS.find((p) => p.id === id)?.label ?? id;

/** The open project: where it points, other recent projects to switch to, and the way out. */
export function ProjectMenu() {
  const router = useRouter();
  const mounted = useMounted();
  const name = useStudioStore((s) => s.projectName);
  const provider = useStudioStore((s) => s.provider);
  const projects = useProjects().data?.projects ?? [];
  const connect = useConnect();
  const disconnect = useDisconnect();
  const toast = useToast();

  // The session lives in sessionStorage, which the server never sees.
  const id = mounted ? studioSession.projectId() : null;
  const current = projects.find((p) => p.id === id);
  const target = current ? connectionTarget(current.displayUri) : null;
  const recent = projects
    .filter((p) => p.id !== id)
    .sort((a, b) => b.lastOpenedAt.localeCompare(a.lastOpenedAt))
    .slice(0, RECENT);

  return (
    <Menu.Root>
      <Menu.Trigger title={mounted ? name : undefined} className={HALF}>
        {mounted && <ProviderMark provider={provider} size={16} />}
        <span className="max-w-56 truncate text-body font-semibold">{mounted ? name : ""}</span>
        <ChevronDown aria-hidden className={CHEVRON} />
      </Menu.Trigger>
      <MenuContent className="w-85">
        <div className="mb-1 flex items-center gap-2.5 rounded-control border border-line bg-sunk px-2.5 py-2.5">
          {mounted && <ProviderMark provider={provider} size={22} />}
          <div className="min-w-0 flex-1">
            <p className="truncate text-body font-semibold">{name}</p>
            <p translate="no" className="truncate font-mono text-label text-fg-subtle">
              {target ? targetAddress(target) : providerLabel(provider)}
            </p>
          </div>
          <span className="shrink-0 rounded-full bg-relation-tint px-2 py-0.5 text-caption font-medium text-relation">Connected</span>
        </div>
        {recent.length > 0 && (
          <MenuGroup label="Recent projects">
            {recent.map((p) => (
              <MenuItem
                key={p.id}
                brandIcon
                icon={<ProviderMark provider={p.provider} size={15} />}
                hint={`${providerLabel(p.provider)} · ${formatRelativeTime(p.lastOpenedAt)}`}
                disabled={connect.isPending}
                onClick={() =>
                  connect.mutate(
                    { projectId: p.id, name: p.name },
                    {
                      onError: (err) =>
                        toast({ title: `Could not open ${p.name}`, description: err instanceof Error ? err.message : undefined, tone: "danger" }),
                    },
                  )
                }>
                <span className="block max-w-40 truncate">{p.name}</span>
              </MenuItem>
            ))}
          </MenuGroup>
        )}
        <MenuSeparator />
        <MenuItem icon={<FolderOpen aria-hidden />} onClick={() => router.push("/projects")}>
          All projects
        </MenuItem>
        <MenuItem icon={<Plus aria-hidden />} onClick={() => router.push("/")}>
          New connection
        </MenuItem>
        <MenuSeparator />
        <MenuItem icon={<Unplug aria-hidden />} onClick={() => disconnect.mutate()} disabled={disconnect.isPending}>
          Disconnect
        </MenuItem>
      </MenuContent>
    </Menu.Root>
  );
}
