"use client";

import {
  useId,
  useRef,
  useState,
  useSyncExternalStore,
  type ReactNode,
} from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import {
  ArrowRight,
  File as FileIcon,
  FolderOpen,
  Link2,
  Loader2,
} from "lucide-react";
import { AppBar } from "@/components/app-bar";
import { LocalNotes } from "@/components/local-notes";
import { ApiError } from "@/shared/api/client";
import { useProjects } from "@/shared/hooks/use-projects";
import { studioSession } from "@/shared/lib/session-storage";
import { formatRelativeTime } from "@/shared/lib/utils";
import {
  asConnectionString,
  connectionTarget,
  shortPath,
  suggestedName,
  targetDetail,
  type ConnectionTarget,
} from "@/shared/lib/connection-target";
import type { Project } from "@/shared/types/project";
import { PROVIDERS } from "@/shared/types/provider";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { PlaceTag } from "@/shared/ui/place-tag";
import { ProviderMark } from "@/shared/ui/provider-mark";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { SampleCard, SampleLink } from "./_components/sample-card";
import { useConnect } from "./hooks/use-connect";
import { useOpenFromLink } from "./hooks/use-open-from-link";
import {
  explainConnectError,
  pathBeside,
  uniqueLines,
} from "./lib/connect-error";
import { copyPathHint } from "./lib/copy-path-hint";
import {
  validateConnection,
  type ConnectionErrors,
} from "./lib/connection-form";

const EXAMPLES = [
  {
    label: "Postgres in Docker",
    uri: "postgres://postgres:postgres@localhost:5432/postgres",
  },
  { label: "MySQL", uri: "mysql://root:password@127.0.0.1:3306/app" },
  { label: "SQLite file", uri: "sqlite:///absolute/path/to/app.db" },
];

/** What the connection string points at, as soon as it parses; never the password. */
function TargetLine({ target }: { target: ConnectionTarget }) {
  const label = PROVIDERS.find((p) => p.id === target.provider)!.label;
  const parts: ReactNode[] = [];
  if (target.place === "memory")
    parts.push("in memory, gone when you disconnect");
  else if (target.path) {
    const cut = target.path.lastIndexOf("/");
    parts.push(
      <>
        file{" "}
        <span className="font-mono text-fg">{target.path.slice(cut + 1)}</span>{" "}
        in{" "}
        <span className="font-mono break-all whitespace-normal">
          {shortPath(target.path.slice(0, cut) || "/")}
        </span>
      </>,
    );
  } else {
    parts.push(
      <span className="font-mono">
        {target.host
          ? `${target.host}${target.port ? `:${target.port}` : ""}`
          : "local socket"}
      </span>,
    );
    if (target.database)
      parts.push(
        <>
          database <span className="font-mono text-fg">{target.database}</span>
        </>,
      );
    if (target.user)
      parts.push(
        <>
          user <span className="font-mono">{target.user}</span>
        </>,
      );
  }
  return (
    <p
      translate="no"
      className="flex items-start gap-2.5 rounded-control border border-line bg-sunk px-3 py-2 text-label text-fg-muted">
      <ProviderMark provider={target.provider} size={16} className="mt-px" />
      <span className="min-w-0 wrap-break-word">
        <span className="font-medium text-fg">{label}</span>
        {parts.map((part, i) => (
          <span key={i} className="whitespace-nowrap">
            {" "}
            <span aria-hidden className="text-fg-subtle">
              ·
            </span>{" "}
            {part}
          </span>
        ))}
      </span>
    </p>
  );
}

// The newer field says Android where the older one says Linux; neither exists on the server.
const platform = () =>
  (navigator as Navigator & { userAgentData?: { platform?: string } })
    .userAgentData?.platform || navigator.platform;
const noChanges = () => () => {};

function ConnectFailure({
  error,
  onPick,
}: {
  error: unknown;
  onPick: (file: string) => void;
}) {
  const message = uniqueLines(
    error instanceof Error ? error.message : "Could not connect.",
  );
  const known = explainConnectError(
    error instanceof ApiError ? error.reason : undefined,
  );
  const nearby = error instanceof ApiError ? error.nearby : [];
  return (
    <div
      role="alert"
      className="rounded-control border border-danger/40 bg-danger-tint px-3 py-2 text-label text-fg">
      {known ? (
        <>
          <p className="font-semibold text-danger">{known.title}</p>
          <p className="mt-0.5">{known.hint}</p>
          {nearby.length > 0 && (
            <div className="mt-2">
              <p id="nearby-heading" className="text-fg-muted">
                Database files in that folder
              </p>
              <ul
                aria-labelledby="nearby-heading"
                className="mt-1 flex flex-wrap gap-1.5">
                {nearby.map((file) => (
                  <li key={file} className="min-w-0">
                    <button
                      type="button"
                      translate="no"
                      onClick={() => onPick(file)}
                      className="inline-flex h-6 max-w-full cursor-pointer items-center gap-1 rounded-full border border-line-strong bg-panel px-2 font-mono text-caption text-fg transition-colors hover:border-accent-line hover:text-accent focus-visible:outline-2 focus-visible:outline-accent active:scale-97">
                      <FileIcon aria-hidden className="size-3 shrink-0" />
                      <span className="truncate">{file}</span>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          )}
          <details className="mt-1.5 text-fg-muted">
            <summary className="cursor-pointer rounded-sm hover:text-fg focus-visible:outline-2 focus-visible:outline-accent">
              What the driver said
            </summary>
            <p
              translate="no"
              className="mt-1 font-mono text-caption wrap-break-word whitespace-pre-wrap">
              {message}
            </p>
          </details>
        </>
      ) : (
        <p
          translate="no"
          className="wrap-break-word whitespace-pre-wrap text-danger">
          {message}
        </p>
      )}
    </div>
  );
}

function Field({
  label,
  error,
  hint,
  children,
}: {
  label: string;
  error?: string;
  hint?: ReactNode;
  children: (ids: { id: string; describedBy?: string }) => ReactNode;
}) {
  const id = useId();
  const note = `${id}-note`;
  return (
    <div>
      <label
        htmlFor={id}
        className="mb-1.5 block text-label font-medium text-fg-muted">
        {label}
      </label>
      {children({ id, describedBy: error || hint ? note : undefined })}
      {error ? (
        <p
          id={note}
          aria-live="polite"
          className="mt-1.5 text-label text-danger">
          {error}
        </p>
      ) : (
        hint && (
          <p id={note} className="mt-1.5 text-label text-fg-subtle">
            {hint}
          </p>
        )
      )}
    </div>
  );
}

/** A saved project: what and where it opens, and when it was last used. */
function RecentRow({
  project,
  onOpen,
}: {
  project: Project;
  onOpen: () => void;
}) {
  const target = connectionTarget(project.displayUri);
  const detail = target ? targetDetail(target) : project.displayUri;
  return (
    <button
      type="button"
      onClick={onOpen}
      className="grid w-full cursor-pointer grid-cols-[1.25rem_minmax(0,1fr)_auto] items-center gap-3 px-3.5 py-3 text-left transition-colors duration-150 hover:bg-hover focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent">
      <ProviderMark provider={project.provider} />
      <span className="min-w-0">
        <span className="block truncate text-title font-medium">
          <span className="sr-only">
            {PROVIDERS.find((p) => p.id === project.provider)?.label}{" "}
          </span>
          {project.name}
        </span>
        <span className="mt-1 flex min-w-0 items-center gap-2">
          {target && <PlaceTag target={target} />}
          {detail && (
            <span
              translate="no"
              className="min-w-0 truncate font-mono text-caption text-fg-subtle">
              {detail}
            </span>
          )}
        </span>
      </span>
      <span className="self-start pt-0.5 text-label text-fg-subtle tabular-nums">
        {formatRelativeTime(project.lastOpenedAt)}
      </span>
    </button>
  );
}

export default function ConnectView() {
  const [uri, setUri] = useState("");
  // The name follows the connection string until the user types their own.
  const [ownName, setOwnName] = useState<string | null>(null);
  const [errors, setErrors] = useState<ConnectionErrors>({});
  const [createNew, setCreateNew] = useState(false);
  const nameRef = useRef<HTMLInputElement>(null);
  const uriRef = useRef<HTMLInputElement>(null);
  const connect = useConnect();
  const { data, isLoading } = useProjects();
  // `nexusql ./app.db` opens the browser on /?open=<project id>.
  useOpenFromLink(useSearchParams().get("open"), data?.projects, connect.mutate);
  const projects = data?.projects ?? [];
  const recent = [...projects]
    .sort((a, b) => Date.parse(b.lastOpenedAt) - Date.parse(a.lastOpenedAt))
    .slice(0, 5);
  const target = connectionTarget(asConnectionString(uri));
  const name = ownName ?? (target ? suggestedName(target) : "");

  function changeUri(value: string) {
    setUri(value);
    setErrors((e) => ({ ...e, uri: undefined }));
  }

  function submit(e: React.FormEvent) {
    e.preventDefault();
    const found = validateConnection({ name, uri });
    setErrors(found);
    if (found.uri) return uriRef.current?.focus();
    if (found.name || !target) return nameRef.current?.focus();
    studioSession.setProjectName(name.trim());
    const file = target.place === "file";
    connect.mutate({
      uri: asConnectionString(uri),
      provider: target.provider,
      name: name.trim(),
      ...(file && createNew && { create: true }),
    });
  }

  // A file listed beside a missing one: open it as if it had been pasted.
  function openBeside(file: string) {
    const next = pathBeside(uri, file);
    const nextTarget = next && connectionTarget(asConnectionString(next));
    if (!next || !nextTarget) return;
    changeUri(next);
    const nextName = (ownName ?? suggestedName(nextTarget)).trim();
    studioSession.setProjectName(nextName);
    connect.mutate({
      uri: asConnectionString(next),
      provider: nextTarget.provider,
      name: nextName,
    });
  }

  const pathHint = copyPathHint(
    useSyncExternalStore(noChanges, platform, () => null),
  );
  const returning = projects.length > 0;
  const examples = (
    <>
      Often in your app&apos;s{" "}
      <code className="font-mono text-caption">.env</code> as{" "}
      <code className="font-mono text-caption">DATABASE_URL</code>.
      <br />
      Examples:{" "}
      {EXAMPLES.map((ex, i) => (
        <span key={ex.label}>
          {i > 0 && <span aria-hidden> · </span>}
          <button
            type="button"
            onClick={() => {
              changeUri(ex.uri);
              uriRef.current?.focus();
            }}
            className="cursor-pointer rounded-sm text-fg-muted underline decoration-line-strong underline-offset-3 hover:text-fg hover:decoration-fg-subtle focus-visible:outline-2 focus-visible:outline-accent">
            {ex.label}
          </button>
        </span>
      ))}
      {pathHint && (
        <>
          <br />
          {pathHint}
        </>
      )}
    </>
  );

  return (
    <TooltipProvider>
      <div className="min-h-screen bg-ground text-body text-fg">
        <AppBar>
          {projects.length > 0 && (
            <Link
              href="/projects"
              className="inline-flex h-7.5 items-center gap-1.75 rounded-control px-3 text-body font-medium text-fg-muted hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent">
              <FolderOpen aria-hidden className="size-3.75" />
              Projects
            </Link>
          )}
        </AppBar>

        {/* Saved projects decide the layout: wait for them rather than flash the first-visit one. */}
        {!isLoading && (
          <main id="main" className="mx-auto w-full max-w-232 px-4 pt-16 pb-16">
            <h1 className="text-display font-semibold tracking-tight text-balance">
              {returning ? "Welcome back" : "Connect a database"}
            </h1>
            <p className="mt-2 mb-8 max-w-110 text-title text-fg-muted">
              {returning
                ? "Open a recent project, or connect another database."
                : "Paste a connection string. NexusQL reads the schema and draws how the tables relate; nothing leaves this machine."}
            </p>

            <div className="grid items-start gap-x-8 gap-y-10 md:grid-cols-2">
              {returning && (
                <section aria-labelledby="recent-heading" className="min-w-0">
                  <div className="mb-2.5 flex items-baseline justify-between gap-3 px-0.5">
                    <h2
                      id="recent-heading"
                      className="text-title font-semibold">
                      Recent projects
                    </h2>
                    <Link
                      href="/projects"
                      className="rounded-sm text-label font-medium text-accent underline-offset-3 hover:underline focus-visible:outline-2 focus-visible:outline-accent">
                      All {projects.length} projects
                    </Link>
                  </div>
                  <ul className="overflow-hidden rounded-panel border border-line bg-panel shadow-card">
                    {recent.map((p) => (
                      <li
                        key={p.id}
                        className="border-t border-line first:border-t-0">
                        <RecentRow
                          project={p}
                          onOpen={() =>
                            connect.mutate({ projectId: p.id, name: p.name })
                          }
                        />
                      </li>
                    ))}
                  </ul>
                </section>
              )}

              <section
                aria-labelledby={returning ? "new-heading" : undefined}
                className="min-w-0">
                {returning && (
                  <h2
                    id="new-heading"
                    className="mb-2.5 px-0.5 text-title font-semibold">
                    New connection
                  </h2>
                )}

                <form
                  noValidate
                  onSubmit={submit}
                  aria-label="New connection"
                  className="grid grid-cols-1 gap-4 rounded-panel border border-line-strong bg-panel p-5 shadow-card">
                  <div className="grid grid-cols-1 gap-2.5">
                    {/* Once the string parses, what it points at takes the examples' place. */}
                    <Field
                      label="Connection string"
                      error={errors.uri}
                      hint={!target && examples}>
                      {({ id, describedBy }) => (
                        <Input
                          ref={uriRef}
                          id={id}
                          name="connection-uri"
                          aria-describedby={describedBy}
                          aria-invalid={!!errors.uri}
                          wrapperClassName="h-10"
                          className="font-mono text-label"
                          leading={<Link2 aria-hidden />}
                          placeholder="postgres://… mysql://… or a file path"
                          spellCheck={false}
                          autoComplete="off"
                          value={uri}
                          onChange={(e) => changeUri(e.target.value)}
                        />
                      )}
                    </Field>
                    <div aria-live="polite">
                      {target && !errors.uri && <TargetLine target={target} />}
                    </div>
                  </div>

                  {target && (
                    <Field label="Project name" error={errors.name}>
                      {({ id, describedBy }) => (
                        <Input
                          ref={nameRef}
                          id={id}
                          name="project-name"
                          autoComplete="off"
                          aria-describedby={describedBy}
                          aria-invalid={!!errors.name}
                          wrapperClassName="h-8.5"
                          value={name}
                          onChange={(e) => {
                            setOwnName(e.target.value);
                            setErrors((er) => ({ ...er, name: undefined }));
                          }}
                        />
                      )}
                    </Field>
                  )}

                  {target?.place === "file" && (
                    // Opening never creates a file, so a mistyped path cannot start an empty database.
                    <label className="flex cursor-pointer items-start gap-2.5 text-body">
                      <input
                        type="checkbox"
                        checked={createNew}
                        onChange={(e) => setCreateNew(e.target.checked)}
                        className="mt-0.5 size-3.75 accent-(--nx-accent-fill)"
                      />
                      <span>
                        Create a new database file
                        <span className="block text-label text-fg-subtle">
                          Off: the file must already exist, so a typo can&apos;t
                          start an empty database.
                        </span>
                      </span>
                    </label>
                  )}

                  {connect.isError && (
                    <ConnectFailure error={connect.error} onPick={openBeside} />
                  )}

                  <Button
                    type="submit"
                    variant="primary"
                    className="h-9 text-title"
                    disabled={connect.isPending}>
                    {connect.isPending ? (
                      <Loader2 aria-hidden className="animate-spin" />
                    ) : null}
                    {connect.isPending ? "Connecting…" : "Connect"}
                    {!connect.isPending && <ArrowRight aria-hidden />}
                  </Button>
                </form>
                {returning && <SampleLink />}
              </section>

              {!returning && <SampleCard />}
            </div>

            <LocalNotes />
          </main>
        )}
      </div>
    </TooltipProvider>
  );
}
