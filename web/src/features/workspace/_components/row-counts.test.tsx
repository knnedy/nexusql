import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import type { RowCounts, Table } from "@/shared/types/schema";
import { TooltipProvider } from "@/shared/ui/tooltip";
import { StructureView } from "./structure-view";
import { TablesSidebar } from "./tables-sidebar";

const table = (name: string): Table => ({ name, schema: "", fields: [] });
const tables = [table("orders"), table("refunds"), table("unknown")];
const counts: RowCounts = { orders: { rows: 1_200_000, kind: "estimate" }, refunds: { rows: 0, kind: "exact" } };

it("shows each table's size in the sidebar, and nothing for one not counted", () => {
  render(
    <TooltipProvider>
      <TablesSidebar tables={tables} relations={[]} counts={counts} selected={null} onSelect={() => {}} collapsed={false} onToggle={() => {}} />
    </TooltipProvider>,
  );
  expect(screen.getByRole("button", { name: /orders.*About 1,200,000 rows/ })).toHaveTextContent("~1.2M");
  expect(screen.getByRole("button", { name: /refunds.*No rows/ })).toHaveTextContent("empty");
  expect(screen.getByRole("button", { name: "unknown" })).toBeInTheDocument();
});

it("lists rows for every table in the structure overview", () => {
  render(<StructureView table={null} tables={tables} relations={[]} counts={counts} onSelectTable={() => {}} onOpenData={() => {}} hrefFor={(t) => `?table=${t}`} />);
  expect(screen.getByRole("columnheader", { name: "Rows" })).toBeInTheDocument();
  expect(screen.getByRole("row", { name: /orders ~1\.2M/ })).toBeInTheDocument();
  expect(screen.getByRole("row", { name: /unknown –/ })).toBeInTheDocument();
});
