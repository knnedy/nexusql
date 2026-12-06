export interface QueryRequest {
  sql: string;
  confirmed?: boolean;
}

/** The active connection's access mode; read-only is enforced by the database. */
export interface ReadOnlyState {
  readOnly: boolean;
}

export interface QueryResponse {
  columns: string[];
  /** Per column, as the database names it (lower case); "" when it can't tell. */
  columnTypes: string[];
  /** Values in column order; two columns may share a name. */
  rows: unknown[][];
  rowsAffected: number;
  isWrite: boolean;
  /** The server stopped at its row cap; more rows matched than are listed. */
  truncated: boolean;
  /** Statements run; rows and columns come from the last one. */
  statements: number;
  requiresConfirmation: boolean;
  /** The last statement's further result sets (a MySQL CALL), after the one above. */
  more: ResultSet[];
}

/** One further result set; capped on its own. */
export interface ResultSet {
  columns: string[];
  columnTypes: string[];
  rows: unknown[][];
  truncated: boolean;
}
