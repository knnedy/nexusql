"use client";

import type { ButtonHTMLAttributes, ComponentProps, ReactNode } from "react";
import { cx } from "@/shared/lib/cx";
import { Tooltip } from "./tooltip";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "ghost-danger" | "danger";
export type ButtonSize = "sm" | "md";

const BASE =
  "inline-flex shrink-0 cursor-pointer items-center justify-center gap-1.75 whitespace-nowrap rounded-control text-body font-medium select-none " +
  "transition-[transform,background-color,border-color,color] duration-150 ease-out-strong active:scale-97 " +
  "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent " +
  "disabled:pointer-events-none disabled:opacity-50 [&_svg]:size-3.75 [&_svg]:shrink-0";

const VARIANTS: Record<ButtonVariant, string> = {
  primary: "bg-accent-fill text-on-accent hover:bg-accent-fill/90",
  secondary: "border border-line-strong bg-panel text-fg hover:border-fg-subtle",
  ghost: "text-fg-muted hover:bg-hover hover:text-fg",
  "ghost-danger": "text-danger hover:bg-danger-tint",
  danger: "border border-danger/40 bg-danger-tint text-danger hover:border-danger",
};

const SIZES: Record<ButtonSize, string> = {
  sm: "h-7 px-2.5",
  md: "h-7.5 px-3",
};

export interface ButtonProps extends ComponentProps<"button"> {
  variant?: ButtonVariant;
  size?: ButtonSize;
}

/** A button's look, for a link that acts as one. */
export const buttonClass = (variant: ButtonVariant = "secondary", size: ButtonSize = "md") => cx(BASE, VARIANTS[variant], SIZES[size]);

/** A text button; defaults to type="button" so it never submits a form by accident. */
export function Button({ variant = "secondary", size = "md", type = "button", className, ...rest }: ButtonProps) {
  return <button type={type} className={cx(BASE, VARIANTS[variant], SIZES[size], className)} {...rest} />;
}

export interface IconButtonProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, "aria-label"> {
  label: string;
  size?: ButtonSize;
  children: ReactNode;
}

/** An icon-only button; `label` is its accessible name and its tooltip. */
/** The look of a ghost icon button, for triggers that render their own element. */
export const ICON_BUTTON = cx(BASE, VARIANTS.ghost, "size-8");

export function IconButton({ label, size = "md", type = "button", className, ...rest }: IconButtonProps) {
  return (
    <Tooltip label={label}>
      <button
        type={type}
        aria-label={label}
        className={cx(BASE, VARIANTS.ghost, size === "sm" ? "size-7" : "size-8", className)}
        {...rest}
      />
    </Tooltip>
  );
}
