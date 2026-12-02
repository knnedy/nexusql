import { describe, expect, it } from "vitest";
import { viewReads } from "./view-reads";

describe("viewReads", () => {
  const names = ["books", "authors", "book", "books_in_stock", "orders"];
  it("lists the tables and views a query names, as whole words, in name order", () => {
    const def = 'SELECT b.id, a.name AS author FROM "books" b JOIN Authors a ON a.id = b.author_id';
    expect(viewReads("books_in_stock", def, names)).toEqual(["authors", "books"]);
  });
  it("leaves out the view itself and names inside longer words", () => {
    expect(viewReads("books_in_stock", "SELECT 1 AS books_in_stock FROM orders_2024, book_list", names)).toEqual([]);
  });
});
