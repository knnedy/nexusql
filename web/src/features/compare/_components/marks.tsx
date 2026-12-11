import type { ReactNode } from "react";

/** This project: coral, "you are here". */
export const HereDot = () => <span aria-hidden className="inline-block size-2 shrink-0 rounded-full bg-accent" />;
/** The other project: a hollow ring. */
export const ThereDot = () => <span aria-hidden className="inline-block size-2 shrink-0 rounded-full border-2 border-fg-subtle" />;

/** A value that differs between the two sides. */
export const Mark = ({ children }: { children: ReactNode }) => <mark className="rounded-sm bg-warn-tint px-0.5 text-fg">{children}</mark>;
