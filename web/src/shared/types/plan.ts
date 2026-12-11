/** One step of a plan; numbers are absent when the database does not tell them. */
export interface PlanStep {
  op: string;
  table?: string;
  alias?: string;
  index?: string;
  filter?: string;
  detail?: string[];
  fullScan?: boolean;
  /** Rows the database expected, per run. */
  rows?: number;
  cost?: number;
  /** Rows there were, per run; measured plans only. */
  actual?: number;
  loops?: number;
  /** Milliseconds, over all runs. */
  time?: number;
  children?: PlanStep[];
}

export interface Advice {
  kind: "index" | "stale" | "small";
  /** Path to the step, from the first root. */
  step: number[];
  table: string;
  column?: string;
  /** The fix, written into the editor; never run by Explain. */
  sql?: string;
  /** The step's own share of the cost (or time, measured), 0 to 1; 0 when unknown. */
  share?: number;
  tableRows?: number;
  rows?: number;
  guess?: number;
  got?: number;
}

export interface PlanResult {
  steps: PlanStep[];
  /** The plan as the database writes it. */
  raw: string;
  costs: boolean;
  measured: boolean;
  /** Milliseconds the measured run took. */
  time?: number;
  advice?: Advice;
  canMeasure: boolean;
}

export interface ExplainRequest {
  sql: string;
  measure?: boolean;
}
