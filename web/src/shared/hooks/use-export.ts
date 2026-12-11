import { queryOptions } from "@tanstack/react-query";
import { api } from "@/shared/api/client";
import { queryKeys } from "@/shared/api/query-keys";

export const exportFormatsQueryOptions = () =>
  queryOptions({
    queryKey: queryKeys.exportFormats,
    queryFn: async () => (await api.export.formats()).formats,
    staleTime: Infinity,
  });

export const exportQueryOptions = (format: string | null, enabled: boolean, tables: string[] = []) =>
  queryOptions({
    queryKey: queryKeys.export(format, tables),
    queryFn: () => api.export.render(format ?? "", tables),
    enabled: enabled && !!format,
    staleTime: Infinity,
  });

/** Rows each table starts with in the SQL data preview; the download holds them all. */
export const DUMP_PREVIEW_ROWS = 20;

// Rows change under the studio, so the preview is read again when the view comes back.
export const dumpPreviewQueryOptions = (tables: string[], schema: boolean, enabled: boolean) =>
  queryOptions({
    queryKey: queryKeys.dump(schema, tables),
    queryFn: () => api.dump.preview({ tables, schema, limit: DUMP_PREVIEW_ROWS }),
    enabled,
  });

/** One table's DDL, rendered by the server from the introspected schema. */
export const tableDdlQueryOptions = (table: string, enabled: boolean) =>
  queryOptions({
    queryKey: queryKeys.tableDdl(table),
    queryFn: async () => (await api.tables.ddl(table)).ddl,
    enabled: enabled && !!table,
  });
