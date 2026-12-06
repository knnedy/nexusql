"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Check, ChevronDown, MoreHorizontal, Network, Pencil, Plus, Search, Table2, Trash2, X } from "lucide-react";
import { AppBar } from "@/components/app-bar";
import { LocalNotes } from "@/components/local-notes";
import { useConnect } from "@/features/connect/hooks/use-connect";
import { useDeleteProject, useProjects, useRenameProject } from "@/shared/hooks/use-projects";
import { connectionTarget, targetDetail } from "@/shared/lib/connection-target";
import { studioSession } from "@/shared/lib/session-storage";
import { formatRelativeTime } from "@/shared/lib/utils";
import type { Project } from "@/shared/types/project";
import { PROVIDERS } from "@/shared/types/provider";
import { Button, IconButton } from "@/shared/ui/button";
import { Dialog, DialogContent } from "@/shared/ui/dialog";
import { EmptyState } from "@/shared/ui/empty-state";
import { Input } from "@/shared/ui/input";
import { Kbd } from "@/shared/ui/kbd";
import { Segmented } from "@/shared/ui/segmented";
import { Menu, MenuContent, MenuItem, MenuRadioItem, MenuSeparator } from "@/shared/ui/menu";
import { PlaceTag } from "@/shared/ui/place-tag";
import { ProviderMark } from "@/shared/ui/provider-mark";
import { Skeleton } from "@/shared/ui/surface";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { countByPlace, countByProvider, visibleProjects, type PlaceFilter, type ProviderFilter } from "./lib/project-list";

const FILTERS: { id: ProviderFilter; label: string }[] = [{ id: "all", label: "All databases" }, ...PROVIDERS.map((p) => ({ id: p.id, label: p.label }))];
const PLACES: { id: PlaceFilter; label: string }[] = [
  { id: "all", label: "All" },
  { id: "this-machine", label: "This machine" },
  { id: "other-machine", label: "Other machines" },
];
const label = (p: Project) => PROVIDERS.find((x) => x.id === p.provider)?.label ?? p.provider;

function ProjectRow({ project, connected, onDelete }: { project: Project; connected: boolean; onDelete: (p: Project) => void }) {
  const router = useRouter();
  const connect = useConnect();
  const rename = useRenameProject();
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(project.name);
  const target = connectionTarget(project.displayUri);
  // The database (and who connects) or the file; the full address stays out of the way.
  const detail = !target ? project.displayUri : [targetDetail(target), target.user && `user ${target.user}`].filter(Boolean).join(" · ");

  function open(view: "diagram" | "data") {
    connect.mutate({ projectId: project.id, name: project.name }, { onSuccess: () => router.push(`/studio/?view=${view}`) });
  }
  function save() {
    const next = draft.trim();
    if (!next || next === project.name) {
      setEditing(false);
      setDraft(project.name);
      return;
    }
    rename.mutate({ id: project.id, name: next }, { onSuccess: () => setEditing(false) });
  }

  return (
    <li
      className="group relative grid min-h-17 grid-cols-[2.25rem_minmax(0,1fr)_6rem] items-center gap-3.5 max-sm:grid-cols-[2.25rem_minmax(0,1fr)_auto] max-sm:gap-3 pointer-coarse:grid-cols-[2.25rem_minmax(0,1fr)_auto_auto] border-t border-line py-3 pr-3 pl-3.5 first:border-t-0 focus-within:bg-hover hover:bg-hover">
      <span className="grid size-9 place-items-center rounded-card border border-line bg-sunk">
        <ProviderMark provider={project.provider} size={20} />
      </span>

      <div className="min-w-0">
        {editing ? (
          <div className="flex items-center gap-1">
            <Input
              aria-label="Project name"
              autoFocus
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") save();
                if (e.key === "Escape") {
                  setEditing(false);
                  setDraft(project.name);
                }
              }}
              wrapperClassName="h-7.5 max-w-72"
            />
            <IconButton label="Save name" size="sm" onClick={save} disabled={rename.isPending}>
              <Check aria-hidden />
            </IconButton>
            <IconButton
              label="Cancel"
              size="sm"
              onClick={() => {
                setEditing(false);
                setDraft(project.name);
              }}>
              <X aria-hidden />
            </IconButton>
          </div>
        ) : (
          // The name opens the diagram; the row's other buttons sit outside it.
          <button
            type="button"
            onClick={() => open("diagram")}
            className="block max-w-full cursor-pointer text-left focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent after:absolute after:inset-0">
            {/* The badge wraps under a name that needs the room. */}
            <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
              <span className="min-w-0 truncate text-title font-semibold">
                <span className="sr-only">{label(project)} </span>
                {project.name}
              </span>
              {connected && (
                <span className="inline-flex h-5 shrink-0 items-center gap-1.25 rounded-full bg-relation-tint px-1.75 text-caption font-medium text-relation">
                  <span aria-hidden className="size-1.5 rounded-full bg-relation-line" />
                  Connected
                </span>
              )}
            </span>
            <span className="mt-1.5 flex min-w-0 items-center gap-2">
              {target && <PlaceTag target={target} />}
              <span translate="no" className="min-w-0 truncate font-mono text-label text-fg-subtle">
                {detail}
              </span>
            </span>
          </button>
        )}
      </div>

      <span className="text-right text-label text-fg-subtle tabular-nums">{formatRelativeTime(project.lastOpenedAt)}</span>

      {/* Over the date column, shown on hover or focus; a touchscreen has no hover, so there
          the More menu always shows in its own column and a tap on the name opens the diagram. */}
      <div className="absolute top-1/2 right-3 z-10 flex -translate-y-1/2 items-center gap-1 bg-panel bg-[linear-gradient(var(--nx-hover),var(--nx-hover))] pl-3 opacity-0 transition-opacity duration-150 group-focus-within:opacity-100 group-hover:opacity-100 has-data-popup-open:opacity-100 pointer-coarse:relative pointer-coarse:inset-auto pointer-coarse:translate-y-0 pointer-coarse:bg-none pointer-coarse:pl-0 pointer-coarse:opacity-100">
        <Button size="sm" variant="ghost" className="pointer-coarse:hidden" onClick={() => open("diagram")} disabled={connect.isPending}>
          <Network aria-hidden />
          Diagram
        </Button>
        <Button size="sm" variant="ghost" className="pointer-coarse:hidden" onClick={() => open("data")} disabled={connect.isPending}>
          <Table2 aria-hidden />
          Data
        </Button>
        <Menu.Root>
          <Menu.Trigger
            aria-label={`More for ${project.name}`}
            className="grid size-7 cursor-pointer place-items-center rounded-control text-fg-muted pointer-coarse:size-9 hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent data-popup-open:bg-hover">
            <MoreHorizontal aria-hidden className="size-3.75" />
          </Menu.Trigger>
          <MenuContent align="end">
            <MenuItem icon={<Pencil aria-hidden />} onClick={() => setEditing(true)}>
              Rename
            </MenuItem>
            <MenuSeparator />
            <MenuItem danger icon={<Trash2 aria-hidden />} onClick={() => onDelete(project)}>
              Delete…
            </MenuItem>
          </MenuContent>
        </Menu.Root>
      </div>
      {connect.isError && (
        <p role="alert" className="col-span-full -mt-1 mb-2.5 text-label text-danger">
          {connect.error instanceof Error ? connect.error.message : "Could not open this project."}
        </p>
      )}
    </li>
  );
}

export default function ProjectsView() {
  const { data, isLoading } = useProjects();
  const remove = useDeleteProject();
  const router = useRouter();
  const params = useSearchParams();
  // The filter lives in the URL, so a reload or a shared link keeps it.
  const [search, setSearch] = useState(params.get("q") ?? "");
  const db = params.get("db");
  const provider: ProviderFilter = FILTERS.some((f) => f.id === db) ? (db as ProviderFilter) : "all";
  const at = params.get("at");
  const place: PlaceFilter = PLACES.some((f) => f.id === at) ? (at as PlaceFilter) : "all";
  function setUrl(q: string, next: ProviderFilter, nextPlace: PlaceFilter = place) {
    const sp = new URLSearchParams();
    if (q.trim()) sp.set("q", q);
    if (nextPlace !== "all") sp.set("at", nextPlace);
    if (next !== "all") sp.set("db", next);
    router.replace(`/projects/${sp.size ? `?${sp}` : ""}`, { scroll: false });
  }
  const [deleting, setDeleting] = useState<Project | null>(null);
  const filterRef = useRef<HTMLInputElement>(null);
  const all = useMemo(() => data?.projects ?? [], [data]);
  const shown = useMemo(() => visibleProjects(all, search, provider, place), [all, search, provider, place]);
  const counts = countByProvider(all);
  const places = countByPlace(all);
  const connectedId = studioSession.projectId();

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      const t = e.target as HTMLElement;
      if (e.key === "/" && !["INPUT", "TEXTAREA"].includes(t.tagName)) {
        e.preventDefault();
        filterRef.current?.focus();
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <TooltipProvider>
      <div className="min-h-screen bg-ground text-body text-fg">
        <AppBar />
        <main id="main" className="mx-auto w-full max-w-220 px-4 pt-9 pb-16 sm:px-8">
          <section aria-labelledby="projects-title" className="min-w-0">
            <div className="mb-4.5 flex flex-wrap items-end gap-3">
              <div className="flex-1">
                <h1 id="projects-title" className="text-display font-semibold tracking-tight text-balance">
                  Projects
                  {all.length > 0 && <span className="ml-2 text-subheading font-medium text-fg-subtle tabular-nums">{all.length}</span>}
                </h1>
                <p className="mt-1 text-body text-fg-muted">Saved connections. Pick one to open its diagram.</p>
              </div>
              <Link
                href="/"
                className="inline-flex h-7.5 items-center gap-1.75 rounded-control bg-accent-fill px-3 text-body font-medium text-on-accent transition-transform duration-150 ease-out-strong hover:bg-accent-fill/90 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent active:scale-97">
                <Plus aria-hidden className="size-3.75" />
                New connection
              </Link>
            </div>

            {all.length > 0 && (
              <div className="mb-3 flex flex-wrap items-center gap-2.5">
                <Input
                  ref={filterRef}
                  aria-label="Filter projects"
                  placeholder="Filter by name, host or database"
                  value={search}
                  onChange={(e) => {
                    setSearch(e.target.value);
                    setUrl(e.target.value, provider);
                  }}
                  leading={<Search aria-hidden />}
                  trailing={<Kbd>/</Kbd>}
                  wrapperClassName="min-w-56 flex-1 bg-panel"
                />
                <Segmented
                  label="Where"
                  value={place}
                  onChange={(id) => setUrl(search, provider, id)}
                  segments={PLACES.map((f) => ({
                    value: f.id,
                    label: (
                      <>
                        {f.label}
                        <span className="font-normal text-fg-subtle tabular-nums">{places[f.id]}</span>
                      </>
                    ),
                  }))}
                />
                <Menu.Root>
                  <Menu.Trigger
                    aria-label={`Database: ${FILTERS.find((f) => f.id === provider)?.label}`}
                    className="inline-flex h-7.5 cursor-pointer items-center gap-1.5 rounded-card border border-line bg-panel px-2.5 text-label font-medium whitespace-nowrap text-fg-muted hover:border-line-strong hover:text-fg focus-visible:outline-2 focus-visible:outline-accent data-popup-open:border-line-strong data-popup-open:text-fg">
                    {provider !== "all" && <ProviderMark provider={provider} size={14} />}
                    {FILTERS.find((f) => f.id === provider)?.label}
                    <ChevronDown aria-hidden className="size-3.5 text-fg-subtle" />
                  </Menu.Trigger>
                  <MenuContent align="end">
                    <Menu.RadioGroup value={provider} onValueChange={(v) => setUrl(search, v as ProviderFilter)}>
                      {FILTERS.map((f) => (
                        <MenuRadioItem key={f.id} value={f.id}>
                          <span className="flex-1">{f.label}</span>
                          <span className="text-label text-fg-subtle tabular-nums">{counts[f.id]}</span>
                        </MenuRadioItem>
                      ))}
                    </Menu.RadioGroup>
                  </MenuContent>
                </Menu.Root>
              </div>
            )}

            {isLoading ? (
              <div className="grid gap-2">
                <Skeleton className="h-16" />
                <Skeleton className="h-16" />
              </div>
            ) : all.length === 0 ? (
              <EmptyState
                className="rounded-panel border border-dashed border-line-strong py-14"
                title="No projects yet"
                action={
                  <Link href="/" className="text-body font-medium text-accent hover:underline">
                    Connect a database
                  </Link>
                }>
                A project is a saved connection. Connect once and it appears here.
              </EmptyState>
            ) : shown.length === 0 ? (
              <p className="rounded-panel border border-line bg-panel px-4 py-8 text-center text-body text-fg-subtle">
                No project matches{search.trim() ? ` “${search.trim()}”` : ""}
                {provider !== "all" ? ` among ${FILTERS.find((f) => f.id === provider)?.label} projects` : ""}
                {place !== "all" ? ` on ${place === "this-machine" ? "this machine" : "other machines"}` : ""}.
              </p>
            ) : (
              <>
                <ul aria-label="Projects" className="overflow-hidden rounded-panel border border-line-strong bg-panel">
                  {shown.map((p) => (
                    <ProjectRow key={p.id} project={p} connected={p.id === connectedId} onDelete={setDeleting} />
                  ))}
                </ul>
                <p className="mt-2.5 px-1 text-label text-fg-subtle">Most recently opened first.</p>
              </>
            )}
          </section>

          <LocalNotes />
        </main>

        <Dialog.Root open={!!deleting} onOpenChange={(o) => !o && setDeleting(null)}>
          <DialogContent
            title={`Delete ${deleting?.name ?? "project"}?`}
            description="This removes the saved connection from NexusQL. The database and its data are not touched."
            footer={
              <>
                <Dialog.Close render={<Button variant="secondary" />}>Cancel</Dialog.Close>
                <Button
                  variant="danger"
                  disabled={remove.isPending}
                  onClick={() => deleting && remove.mutate(deleting.id, { onSuccess: () => setDeleting(null) })}>
                  Delete project
                </Button>
              </>
            }
          />
        </Dialog.Root>
      </div>
    </TooltipProvider>
  );
}
