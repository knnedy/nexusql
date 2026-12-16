"use client";

import { Popover } from "@base-ui/react/popover";
import { Switch } from "@base-ui/react/switch";
import {
  Check,
  ChevronDown,
  Copy,
  Download,
  ExternalLink,
  Loader2,
  Power,
} from "lucide-react";
import { useState } from "react";
import { useApp } from "@/shared/hooks/use-app";
import { progressText, releaseUrl, versionNote } from "@/shared/lib/app-status";
import { cx } from "@/shared/lib/cx";
import { Button, buttonClass } from "@/shared/ui/button";
import { POPUP } from "@/shared/ui/popup";

const Dot = () => (
  <span
    aria-hidden
    className="size-1.75 shrink-0 rounded-full bg-relation-line"
  />
);

/** Marks a control that leads to an update. */
export const UpdateTag = ({ updating }: { updating: boolean }) => (
  <span className="rounded-full bg-accent-tint px-1.75 py-px text-caption font-semibold text-accent">
    {updating ? "Updating…" : "Update"}
  </span>
);

/** Where NexusQL runs; opened, its version, updates and Quit. */
export function AppMenu({ host }: { host: string }) {
  const { app, phase, error, update, quit, setCheck, isSettingCheck } =
    useApp();
  if (!app) {
    return (
      <span className="hidden items-center gap-1.75 text-label text-fg-muted sm:inline-flex">
        <Dot />
        Running on {host}
      </span>
    );
  }
  const updating = phase === "updating";
  return (
    <Popover.Root>
      <Popover.Trigger
        aria-label={`NexusQL ${app.version}, running on ${host}${app.update ? ", update available" : ""}`}
        className="flex h-8 cursor-pointer items-center gap-1.75 rounded-control px-2.5 text-label text-fg-muted transition-colors duration-150 hover:bg-hover hover:text-fg focus-visible:outline-2 focus-visible:outline-accent data-popup-open:bg-hover data-popup-open:text-fg">
        <Dot />
        <span className="max-sm:hidden">Running on {host}</span>
        {app.update && <UpdateTag updating={updating} />}
        <ChevronDown aria-hidden className="size-3.5 text-fg-subtle" />
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Positioner
          sideOffset={6}
          align="end"
          className="z-50 outline-none">
          <Popover.Popup
            className={cx(POPUP, "w-[min(20rem,calc(100vw-1rem))]")}>
            <div className="px-2.5 pt-2 pb-2.5">
              <Popover.Title className="text-title font-semibold">
                {updating
                  ? `Updating to ${app.latest}`
                  : app.update
                    ? `NexusQL ${app.latest} is out`
                    : `NexusQL ${app.version}`}
              </Popover.Title>
              {updating ? (
                <Updating progress={app.progress} />
              ) : app.update ? (
                <Offer
                  version={app.version}
                  latest={app.latest ?? ""}
                  command={app.canInstall ? undefined : app.command}
                  onUpdate={update}
                />
              ) : (
                <p className="mt-0.5 text-label text-pretty text-fg-muted">
                  {versionNote(app)}
                </p>
              )}
              {error && (
                <p
                  role="alert"
                  className="mt-2 rounded-control bg-danger-tint px-2.5 py-1.5 text-label text-danger wrap-anywhere">
                  That didn&apos;t work, and nothing was changed: {error}
                </p>
              )}
            </div>
            <hr className="mx-1.5 my-1 border-line" />
            <label className="flex h-8 cursor-pointer items-center gap-2.5 rounded-control px-2.5 hover:bg-hover">
              <span className="flex-1">Check for updates once a day</span>
              <Switch.Root
                checked={app.check}
                disabled={isSettingCheck}
                onCheckedChange={(on) => setCheck(on)}
                className="flex h-4 w-7 cursor-pointer rounded-full bg-line-strong p-0.5 transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent data-checked:bg-fg">
                <Switch.Thumb className="size-3 rounded-full bg-raised transition-transform duration-150 ease-out-strong data-checked:translate-x-3" />
              </Switch.Root>
            </label>
            <hr className="mx-1.5 my-1 border-line" />
            <Button
              variant="ghost"
              onClick={quit}
              disabled={updating}
              className="h-8 w-full justify-start gap-2.5 px-2.5 font-normal text-fg [&_svg]:text-fg-subtle">
              <Power aria-hidden />
              Quit NexusQL
            </Button>
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  );
}

function Offer({
  version,
  latest,
  command,
  onUpdate,
}: {
  version: string;
  latest: string;
  command?: string;
  onUpdate: () => void;
}) {
  const [copied, setCopied] = useState(false);
  const news = (
    <a
      href={releaseUrl(latest)}
      target="_blank"
      rel="noreferrer"
      className={buttonClass("ghost")}>
      What’s new
      <ExternalLink aria-hidden />
    </a>
  );
  if (!command) {
    return (
      <>
        <p className="mt-0.5 text-label text-fg-muted">You have {version}.</p>
        <div className="mt-2.5 flex gap-1.5">
          <Button variant="primary" onClick={onUpdate}>
            <Download aria-hidden />
            Update and restart
          </Button>
          {news}
        </div>
      </>
    );
  }
  async function copy() {
    try {
      await navigator.clipboard.writeText(command ?? "");
      setCopied(true);
      setTimeout(() => setCopied(false), 1600);
    } catch {
      // the command stays on screen to select
    }
  }
  return (
    <>
      <p className="mt-0.5 text-label text-pretty text-fg-muted">
        You have {version}. Its folder is the whole computer’s, so updating
        needs an administrator. Run this in a terminal, then start NexusQL
        again:
      </p>
      <div className="mt-2 flex items-center rounded-control border border-line bg-sunk py-0.5 pr-0.5 pl-2.5">
        <code translate="no" className="flex-1 font-mono text-label">
          {command}
        </code>
        <Button
          size="sm"
          variant="ghost"
          onClick={copy}
          aria-label="Copy the command">
          {copied ? <Check aria-hidden /> : <Copy aria-hidden />}
        </Button>
        <span role="status" className="sr-only">
          {copied ? "Copied" : ""}
        </span>
      </div>
      <div className="mt-1.5 -ml-3">{news}</div>
    </>
  );
}

function Updating({
  progress,
}: {
  progress?: { done: number; total: number };
}) {
  const share = progress?.total
    ? Math.min(1, progress.done / progress.total)
    : 0;
  return (
    <>
      <p className="mt-1 flex items-center gap-1.5 text-label text-fg-muted tabular-nums">
        <Loader2 aria-hidden className="size-3.5 motion-safe:animate-spin" />
        {progressText(progress)}
      </p>
      <div
        role="progressbar"
        aria-label="Download"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(share * 100)}
        className="mt-2 h-1 overflow-hidden rounded-full bg-line">
        <div
          className="h-full origin-left bg-fg transition-transform duration-300 ease-out-strong"
          style={{ transform: `scaleX(${share})` }}
        />
      </div>
      <p className="mt-2 text-label text-pretty text-fg-muted">
        NexusQL restarts by itself and this page comes back.
      </p>
    </>
  );
}
