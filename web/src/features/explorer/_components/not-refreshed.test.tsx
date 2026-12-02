import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { NotRefreshed } from "./not-refreshed";

it("says a never-refreshed materialized view has no rows yet, and what fills it", () => {
  render(<NotRefreshed view="pricey_books" />);
  expect(screen.getByText("No rows yet")).toBeInTheDocument();
  expect(screen.getByText("REFRESH MATERIALIZED VIEW pricey_books;").closest("p")).toHaveTextContent(
    "pricey_books has never been refreshed, so the database has no rows to show. Fill it from the SQL console with REFRESH MATERIALIZED VIEW pricey_books;",
  );
});
