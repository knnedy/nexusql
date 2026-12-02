import { DatabaseZap } from "lucide-react";
import { EmptyState } from "@/shared/ui/empty-state";

/** A materialized view created WITH NO DATA cannot be read until it is refreshed. */
export function NotRefreshed({ view }: { view: string }) {
  const name = /^[a-z_][a-z0-9_]*$/.test(view) ? view : `"${view.replaceAll('"', '""')}"`;
  return (
    <div className="grid flex-1 place-items-center">
      <EmptyState icon={<DatabaseZap aria-hidden />} title="No rows yet">
        <span translate="no">{view}</span> has never been refreshed, so the database has no rows to show. Fill it from the SQL console with{" "}
        <code translate="no" className="font-mono text-label text-fg">{`REFRESH MATERIALIZED VIEW ${name};`}</code>
      </EmptyState>
    </div>
  );
}
