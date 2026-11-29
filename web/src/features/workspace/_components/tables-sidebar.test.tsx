import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { TablesSidebar } from "./tables-sidebar";

const sidebar = (loading: boolean) =>
  render(
    <TooltipProvider>
      <TablesSidebar tables={[]} relations={[]} loading={loading} selected={null} onSelect={() => {}} collapsed={false} onToggle={() => {}} />
    </TooltipProvider>,
  );

it("says it is loading, not that there are no tables, until the schema arrives", () => {
  sidebar(true);
  expect(screen.getByRole("status")).toHaveTextContent("Loading tables…");
  expect(screen.queryByText(/no tables yet/)).not.toBeInTheDocument();
  expect(screen.queryByText("0")).not.toBeInTheDocument();
});

it("says so when the database has no tables", () => {
  sidebar(false);
  expect(screen.getByText("This database has no tables yet.")).toBeInTheDocument();
});
