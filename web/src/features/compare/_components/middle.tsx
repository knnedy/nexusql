import { Check } from "lucide-react";
import type { ReactNode } from "react";

/** A state that fills the view: a title, its explanation, and what to do. */
export function Middle({ title, icon, children }: { title: string; icon?: boolean; children: ReactNode }) {
  return (
    <div className="mx-auto mt-20 flex max-w-md flex-col items-center text-center text-body text-fg-muted max-sm:mt-12">
      {icon && (
        <span className="mb-3 grid size-9 place-items-center rounded-full bg-relation-tint text-relation">
          <Check aria-hidden className="size-4" />
        </span>
      )}
      <h2 className="mb-1.5 text-subheading font-semibold text-fg text-balance">{title}</h2>
      {children}
    </div>
  );
}
