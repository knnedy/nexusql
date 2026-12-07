export interface RowsResponse {
  tableName: string;
  columns: string[];
  rows: Record<string, unknown>[];
  /** More rows follow this page. */
  hasMore: boolean;
  /** Send back as `after` for the next page; null when the order cannot use one. */
  cursor: string[] | null;
  page: number;
  pageSize: number;
  sortCol: string;
  sortDir: "asc" | "desc";
  search: string;
}

/** Edits one cell. key holds every primary-key column; value null writes NULL. */
export interface UpdateRowRequest {
  key: Record<string, string>;
  column: string;
  value: string | null;
}

export interface UpdateRowResponse {
  ok: boolean;
}

/** A new row: column to text; columns left out take their default. */
export interface InsertRowRequest {
  values: Record<string, string | null>;
}

export interface InsertRowResponse {
  /** The new row's primary-key columns as the database stored them; empty without a key. */
  key: Record<string, unknown>;
}

export interface DeleteRowsResponse {
  deleted: number;
}

/** A CSV file read before importing it. */
export interface CsvPreview {
  delimiter: string;
  headers: string[];
  /** The first rows, as text. */
  sample: string[][];
  rows: number;
  /** The table column suggested for each CSV column, "" for none. */
  columns: string[];
}

export interface CsvImportOptions {
  /** One character; "" lets the server find it. */
  delimiter: string;
  /** The target of each CSV column in order; "" skips it. */
  columns: string[];
}

export interface CsvImportResponse {
  imported: number;
}
