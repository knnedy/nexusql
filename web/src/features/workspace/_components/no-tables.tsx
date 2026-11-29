import { Database, SquareTerminal } from "lucide-react";
import { Button } from "@/shared/ui/button";
import { EmptyState } from "@/shared/ui/empty-state";

/** What Diagram, Data and Structure show for a database without tables. */
export function NoTables({ onOpenSql }: { onOpenSql: () => void }) {
  return (
    <div className="grid h-full place-items-center">
      <EmptyState
        icon={<Database aria-hidden />}
        title="This database has no tables yet"
        action={
          <Button onClick={onOpenSql}>
            <SquareTerminal aria-hidden />
            Open the SQL console
          </Button>
        }>
        Create them with SQL, or run your app&rsquo;s migrations. They show up here as soon as they exist.
      </EmptyState>
    </div>
  );
}
