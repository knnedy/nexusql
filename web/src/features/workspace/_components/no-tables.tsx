import { Database, Plus, SquareTerminal } from "lucide-react";
import { Button } from "@/shared/ui/button";
import { EmptyState } from "@/shared/ui/empty-state";

/** What Diagram, Data and Structure show for a database without tables. */
export function NoTables({ onOpenSql, onNewTable }: { onOpenSql: () => void; onNewTable?: () => void }) {
  return (
    <div className="grid h-full place-items-center">
      <EmptyState
        icon={<Database aria-hidden />}
        title="This database has no tables yet"
        action={
          <div className="flex flex-wrap justify-center gap-2">
            {onNewTable && (
              <Button variant="primary" onClick={onNewTable}>
                <Plus aria-hidden />
                New table
              </Button>
            )}
            <Button onClick={onOpenSql}>
              <SquareTerminal aria-hidden />
              Open the SQL console
            </Button>
          </div>
        }>
        Create one here or with SQL, or run your app&rsquo;s migrations. They show up here as soon as they exist.
      </EmptyState>
    </div>
  );
}
