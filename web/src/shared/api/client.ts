import {
  ConnectRequest,
  ConnectResponse,
  ExportFormatsResponse,
  ExportResponse,
  HealthResponse,
} from "@/shared/types/health";
import {
  CreateProjectRequest,
  CreateProjectResponse,
  ProjectsResponse,
} from "@/shared/types/project";
import {
  QueryRequest,
  QueryResponse,
  ReadOnlyState,
} from "@/shared/types/query";
import type { ExplainRequest, PlanResult } from "@/shared/types/plan";
import {
  CsvImportOptions,
  CsvImportResponse,
  CsvPreview,
  DeleteRowsResponse,
  InsertRowRequest,
  InsertRowResponse,
  RowsResponse,
  UpdateRowRequest,
  UpdateRowResponse,
} from "@/shared/types/rows";
import { SchemaResponse, RowCounts, type SchemaList } from "@/shared/types/schema";
import type { Comparison, Matching, Migration, RowComparison, RowMatching, Snapshot } from "@/shared/types/compare";
import type { SeedRequest, SeedResponse, SeedSample } from "@/shared/types/seed";
import type { AppStatus } from "@/shared/types/app";
import type { SavedQuery } from "@/shared/types/queries";
import type { ChangeSpec, EditingInfo, TableEditing, TableSpec } from "@/shared/types/editing";

const BASE_URL = process.env.NEXT_PUBLIC_API_URL ?? "";

/** A failed request; reason is the server's machine-readable cause, when it sends one. */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly reason?: string,
    /** A missing SQLite file: the database files beside where it was looked for. */
    readonly nearby: string[] = [],
  ) {
    super(message);
  }
}

function errorReason(body: string): string | undefined {
  try {
    const parsed: unknown = JSON.parse(body);
    return parsed && typeof parsed === "object" && "reason" in parsed && typeof parsed.reason === "string" ? parsed.reason : undefined;
  } catch {
    return undefined;
  }
}

function errorNearby(body: string): string[] {
  try {
    const parsed: unknown = JSON.parse(body);
    if (parsed && typeof parsed === "object" && "nearby" in parsed && Array.isArray(parsed.nearby)) {
      return parsed.nearby.filter((n): n is string => typeof n === "string");
    }
  } catch {
    // not JSON: nothing nearby
  }
  return [];
}

/** The server's {"error": "..."} message, or the raw body when it has none. */
function errorMessage(body: string): string {
  try {
    const parsed: unknown = JSON.parse(body);
    if (
      parsed &&
      typeof parsed === "object" &&
      "error" in parsed &&
      typeof parsed.error === "string"
    ) {
      return parsed.error;
    }
  } catch {
    // not JSON: use the body as it is
  }
  return body.trim();
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${BASE_URL}${path}`, {
    headers: { "Content-Type": "application/json" },
    ...options,
  });

  if (!response.ok) {
    const body = await response.text();
    throw new ApiError(errorMessage(body) || `Request failed with status ${response.status}`, errorReason(body), errorNearby(body));
  }

  return response.json() as Promise<T>;
}

export interface DumpOptions {
  tables: string[];
  schema: boolean;
  limit?: number;
  download?: boolean;
}

export const api = {
  health(): Promise<HealthResponse> {
    return request<HealthResponse>("/api/health");
  },

  /** NexusQL itself: its version, updating it, stopping it. */
  app: {
    status(): Promise<AppStatus> {
      return request<AppStatus>("/api/app");
    },
    /** Answers once the new version is in place and the server is about to restart. */
    update(): Promise<{ restarting: boolean }> {
      return request("/api/app/update", { method: "POST" });
    },
    setCheck(check: boolean): Promise<AppStatus> {
      return request<AppStatus>("/api/app/checks", { method: "PUT", body: JSON.stringify({ check }) });
    },
    quit(): Promise<{ stopped: boolean }> {
      return request("/api/app/quit", { method: "POST" });
    },
  },

  connect(body: ConnectRequest): Promise<ConnectResponse> {
    return request<ConnectResponse>("/api/connect", {
      method: "POST",
      body: JSON.stringify(body),
    });
  },

  /** Opens the sample bookshop, building it on first use. */
  openSample(): Promise<ConnectResponse> {
    return request<ConnectResponse>("/api/sample", { method: "POST" });
  },

  disconnect(): Promise<void> {
    return request<void>("/api/disconnect", { method: "POST" });
  },

  rowCounts(): Promise<{ counts: RowCounts }> {
    return request<{ counts: RowCounts }>("/api/schema/row-counts");
  },

  schema(): Promise<SchemaResponse> {
    return request<SchemaResponse>("/api/schema");
  },

  schemas: {
    list(): Promise<SchemaList> {
      return request<SchemaList>("/api/schemas");
    },

    setActive(name: string): Promise<SchemaList> {
      return request<SchemaList>("/api/schemas/active", {
        method: "PUT",
        body: JSON.stringify({ name }),
      });
    },
  },

  rows(
    tableName: string,
    page = 1,
    pageSize = 50,
    sortCol = "",
    sortDir: "asc" | "desc" = "asc",
    search = "",
    filters = "",
    after: string[] | null = null,
  ): Promise<RowsResponse> {
    const params = new URLSearchParams({
      page: String(page),
      pageSize: String(pageSize),
    });
    if (sortCol) {
      params.set("sort", sortCol);
      params.set("dir", sortDir);
    }
    if (search) {
      params.set("search", search);
    }
    if (filters) {
      params.set("filters", filters); // JSON, as serializeFilters writes it
    }
    if (after) {
      params.set("after", JSON.stringify(after));
    }
    return request<RowsResponse>(
      `/api/rows/${encodeURIComponent(tableName)}?${params.toString()}`,
    );
  },

  rowCount(tableName: string, search = "", filters = ""): Promise<{ total: number }> {
    const params = new URLSearchParams();
    if (search) params.set("search", search);
    if (filters) params.set("filters", filters);
    return request<{ total: number }>(
      `/api/rows/${encodeURIComponent(tableName)}/count?${params.toString()}`,
    );
  },


  insertRow(tableName: string, body: InsertRowRequest): Promise<InsertRowResponse> {
    return request<InsertRowResponse>(`/api/rows/${encodeURIComponent(tableName)}`, { method: "POST", body: JSON.stringify(body) });
  },

  /** Deletes every row named by its full key, or none when one is already gone. */
  deleteRows(tableName: string, keys: Record<string, string>[]): Promise<DeleteRowsResponse> {
    return request<DeleteRowsResponse>(`/api/rows/${encodeURIComponent(tableName)}/delete`, { method: "POST", body: JSON.stringify({ keys }) });
  },

  editing(): Promise<EditingInfo> {
    return request<EditingInfo>("/api/schema/editing");
  },

  /** The CREATE TABLE spec makes; runs it unless preview. */
  createTable(spec: TableSpec, preview = false): Promise<{ sql: string }> {
    return request<{ sql: string }>(`/api/schema/tables${preview ? "/preview" : ""}`, { method: "POST", body: JSON.stringify(spec) });
  },

  /** Which columns of table can't be deleted, and which tables point to it. */
  tableEditing(table: string): Promise<TableEditing> {
    return request<TableEditing>(`/api/schema/tables/${encodeURIComponent(table)}/editing`);
  },

  /** The ALTER TABLE statements spec makes; runs them unless preview. */
  alterTable(table: string, spec: ChangeSpec, preview = false): Promise<{ sql: string }> {
    const path = `/api/schema/tables/${encodeURIComponent(table)}/changes${preview ? "/preview" : ""}`;
    return request<{ sql: string }>(path, { method: "POST", body: JSON.stringify(spec) });
  },

  /** DROP TABLE for table; runs it unless preview. */
  dropTable(table: string, preview = false): Promise<{ sql: string }> {
    return request<{ sql: string }>(`/api/schema/tables/${encodeURIComponent(table)}/drop${preview ? "/preview" : ""}`, { method: "POST" });
  },

  savedQueries(projectId: string): Promise<{ queries: SavedQuery[] }> {
    return request<{ queries: SavedQuery[] }>(`/api/projects/${encodeURIComponent(projectId)}/queries`);
  },

  /** Adds a saved query, or changes the one with id. */
  saveQuery(projectId: string, body: { name: string; sql: string }, id?: string): Promise<SavedQuery> {
    const path = `/api/projects/${encodeURIComponent(projectId)}/queries${id ? `/${encodeURIComponent(id)}` : ""}`;
    return request<SavedQuery>(path, { method: id ? "PUT" : "POST", body: JSON.stringify(body) });
  },

  async deleteQuery(projectId: string, id: string): Promise<void> {
    const res = await fetch(`${BASE_URL}/api/projects/${encodeURIComponent(projectId)}/queries/${encodeURIComponent(id)}`, { method: "DELETE" });
    if (!res.ok) throw new ApiError(errorMessage(await res.text()) || `Request failed with status ${res.status}`);
  },

  /** Reads a CSV file for import; an empty delimiter lets the server find it. */
  previewCsv(tableName: string, file: Blob, delimiter = ""): Promise<CsvPreview> {
    const q = delimiter ? `?delimiter=${encodeURIComponent(delimiter)}` : "";
    return request<CsvPreview>(`/api/rows/${encodeURIComponent(tableName)}/import/preview${q}`, {
      method: "POST",
      headers: { "Content-Type": "text/csv" },
      body: file,
    });
  },

  /** Adds every row of a CSV file, all or none. */
  importCsv(tableName: string, file: Blob, options: CsvImportOptions): Promise<CsvImportResponse> {
    const form = new FormData();
    form.append("options", JSON.stringify(options)); // the server reads this part first
    form.append("file", file);
    // no Content-Type: the browser sets multipart's boundary
    return request<CsvImportResponse>(`/api/rows/${encodeURIComponent(tableName)}/import`, { method: "POST", headers: {}, body: form });
  },

  updateRow(
    tableName: string,
    body: UpdateRowRequest,
  ): Promise<UpdateRowResponse> {
    return request<UpdateRowResponse>(
      `/api/rows/${encodeURIComponent(tableName)}`,
      {
        method: "PATCH",
        body: JSON.stringify(body),
      },
    );
  },

  /** How the database runs one statement; measuring runs it, for reads only. */
  explain(body: ExplainRequest): Promise<PlanResult> {
    return request<PlanResult>("/api/explain", {
      method: "POST",
      body: JSON.stringify(body),
    });
  },

  query(body: QueryRequest): Promise<QueryResponse> {
    return request<QueryResponse>("/api/query", {
      method: "POST",
      body: JSON.stringify(body),
    });
  },

  readOnly: {
    get(): Promise<ReadOnlyState> {
      return request<ReadOnlyState>("/api/connection/read-only");
    },

    set(body: ReadOnlyState): Promise<ReadOnlyState> {
      return request<ReadOnlyState>("/api/connection/read-only", {
        method: "PUT",
        body: JSON.stringify(body),
      });
    },
  },

  seed(body: SeedRequest, signal?: AbortSignal): Promise<SeedResponse> {
    return request<SeedResponse>("/api/seed", {
      method: "POST",
      body: JSON.stringify(body),
      signal,
    });
  },

  seedPlan(): Promise<{ order: string[] }> {
    return request<{ order: string[] }>("/api/seed/plan");
  },

  seedSample(body: { table: string; rows: number; nullChance: number }): Promise<SeedSample> {
    return request<SeedSample>("/api/seed/sample", { method: "POST", body: JSON.stringify(body) });
  },

  /** The open schema against another saved project's; schema picks one of its schemas. */
  compare(projectId: string, schema?: string): Promise<Comparison> {
    const q = schema ? `?schema=${encodeURIComponent(schema)}` : "";
    return request<Comparison>(`/api/projects/${encodeURIComponent(projectId)}/compare${q}`);
  },

  /** The SQL that makes the open schema match another project's. */
  match(projectId: string, schema?: string): Promise<Matching> {
    const q = schema ? `?schema=${encodeURIComponent(schema)}` : "";
    return request<Matching>(`/api/projects/${encodeURIComponent(projectId)}/match${q}`);
  },

  /** The SQL to match another project's schema, and the SQL that undoes it. */
  migration(projectId: string, schema?: string): Promise<Migration> {
    const q = schema ? `?schema=${encodeURIComponent(schema)}` : "";
    return request<Migration>(`/api/projects/${encodeURIComponent(projectId)}/migration${q}`);
  },

  /** Runs sql, refused unless it is still the SQL match writes. */
  runMatch(projectId: string, schema: string | undefined, sql: string): Promise<Matching> {
    return request<Matching>(`/api/projects/${encodeURIComponent(projectId)}/match`, { method: "POST", body: JSON.stringify({ schema: schema ?? "", sql }) });
  },

  /** The open project's rows against another saved project's. */
  compareRows(projectId: string, schema?: string): Promise<RowComparison> {
    const q = schema ? `?schema=${encodeURIComponent(schema)}` : "";
    return request<RowComparison>(`/api/projects/${encodeURIComponent(projectId)}/compare/rows${q}`);
  },

  /** The SQL that gives the open project another project's rows. */
  matchRows(projectId: string, schema?: string): Promise<RowMatching> {
    const q = schema ? `?schema=${encodeURIComponent(schema)}` : "";
    return request<RowMatching>(`/api/projects/${encodeURIComponent(projectId)}/match/rows${q}`);
  },

  /** Runs sql, refused unless it is still the SQL matchRows writes. */
  runMatchRows(projectId: string, schema: string | undefined, sql: string): Promise<RowMatching> {
    return request<RowMatching>(`/api/projects/${encodeURIComponent(projectId)}/match/rows`, { method: "POST", body: JSON.stringify({ schema: schema ?? "", sql }) });
  },

  snapshots: {
    list(projectId: string): Promise<{ snapshots: Snapshot[] }> {
      return request(`/api/projects/${encodeURIComponent(projectId)}/snapshots`);
    },
    /** Saves the open project's schema now under name. */
    take(projectId: string, name: string): Promise<Snapshot> {
      return request(`/api/projects/${encodeURIComponent(projectId)}/snapshots`, { method: "POST", body: JSON.stringify({ name }) });
    },
    async delete(projectId: string, id: string): Promise<void> {
      const res = await fetch(`${BASE_URL}/api/projects/${encodeURIComponent(projectId)}/snapshots/${encodeURIComponent(id)}`, { method: "DELETE" });
      if (!res.ok) throw new ApiError(errorMessage(await res.text()) || `Request failed with status ${res.status}`);
    },
    /** The open schema now against the snapshot. */
    compare(projectId: string, id: string): Promise<Comparison> {
      return request(`/api/projects/${encodeURIComponent(projectId)}/snapshots/${encodeURIComponent(id)}/compare`);
    },
    /** The SQL that puts the open schema back as the snapshot has it. */
    match(projectId: string, id: string): Promise<Matching> {
      return request(`/api/projects/${encodeURIComponent(projectId)}/snapshots/${encodeURIComponent(id)}/match`);
    },
    /** The SQL that goes back to the snapshot, and the SQL that undoes it. */
    migration(projectId: string, id: string): Promise<Migration> {
      return request(`/api/projects/${encodeURIComponent(projectId)}/snapshots/${encodeURIComponent(id)}/migration`);
    },
    runMatch(projectId: string, id: string, sql: string): Promise<Matching> {
      return request(`/api/projects/${encodeURIComponent(projectId)}/snapshots/${encodeURIComponent(id)}/match`, { method: "POST", body: JSON.stringify({ sql }) });
    },
  },

  projects: {
    list(): Promise<ProjectsResponse> {
      return request<ProjectsResponse>("/api/projects");
    },

    create(body: CreateProjectRequest): Promise<CreateProjectResponse> {
      return request<CreateProjectResponse>("/api/projects", {
        method: "POST",
        body: JSON.stringify(body),
      });
    },

    rename(id: string, name: string): Promise<void> {
      return request<void>(`/api/projects/${encodeURIComponent(id)}`, {
        method: "PATCH",
        body: JSON.stringify({ name }),
      });
    },

    remove(id: string): Promise<void> {
      return request<void>(`/api/projects/${encodeURIComponent(id)}`, {
        method: "DELETE",
      });
    },

    updateLastOpened(id: string): Promise<void> {
      return request<void>(`/api/projects/${encodeURIComponent(id)}/opened`, {
        method: "PATCH",
      });
    },
  },

  tables: {
    ddl(table: string): Promise<{ ddl: string }> {
      return request<{ ddl: string }>(`/api/tables/${encodeURIComponent(table)}/ddl`);
    },
  },

  export: {
    formats(): Promise<ExportFormatsResponse> {
      return request<ExportFormatsResponse>("/api/export");
    },

    /** No tables means the whole schema. */
    render(format: string, tables: string[] = []): Promise<ExportResponse> {
      const query = tables.length ? `?${new URLSearchParams(tables.map((t) => ["tables", t]))}` : "";
      return request<ExportResponse>(`/api/export/${encodeURIComponent(format)}${query}`);
    },
  },

  dump: {
    /** Where the rows stream from as SQL; a limit caps each table, download makes it a file. */
    url(o: DumpOptions): string {
      const q = new URLSearchParams(o.tables.map((t) => ["tables", t]));
      if (o.schema) q.set("schema", "true");
      if (o.limit) q.set("limit", String(o.limit));
      if (o.download) q.set("download", "1");
      return `${BASE_URL}/api/dump?${q}`;
    },

    async preview(o: DumpOptions): Promise<string> {
      const res = await fetch(api.dump.url(o));
      if (!res.ok) throw new ApiError(errorMessage(await res.text()) || `Request failed with status ${res.status}`);
      return res.text();
    },
  },
} as const;
