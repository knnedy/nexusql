package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/studio"
)

type rowsResponse struct {
	TableName string           `json:"tableName"`
	Columns   []string         `json:"columns"`
	Rows      []map[string]any `json:"rows"`
	HasMore   bool             `json:"hasMore"`
	Cursor    []string         `json:"cursor"` // send back as after= for the next page
	Page      int              `json:"page"`
	PageSize  int              `json:"pageSize"`
	SortCol   string           `json:"sortCol"`
	SortDir   string           `json:"sortDir"`
	Search    string           `json:"search"`
}

// rowFilter is one element of the rows endpoint's filters parameter (JSON).
type rowFilter struct {
	Column string   `json:"column"`
	Op     string   `json:"op"`
	Values []string `json:"values"`
}

// updateRowRequest edits one cell; value is required and null writes NULL.
type updateRowRequest struct {
	Key    map[string]string `json:"key"`
	Column string            `json:"column"`
	Value  json.RawMessage   `json:"value"`
}

// insertRowRequest is a new row: column to text, null for NULL; columns left out take their default.
type insertRowRequest struct {
	Values map[string]*string `json:"values"`
}

// deleteRowsRequest names each row by its full primary key.
type deleteRowsRequest struct {
	Keys []map[string]string `json:"keys"`
}

func (h *handler) handleRows(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "tableName")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, "tableName is required")
		return
	}

	pageSize := 50
	page := 1

	if ps := r.URL.Query().Get("pageSize"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v > 0 && v <= 500 {
			pageSize = v
		}
	}

	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}

	sortDir := db.SortAsc
	if r.URL.Query().Get("dir") == "desc" {
		sortDir = db.SortDesc
	}

	filters, ok := parseFilters(w, r)
	if !ok {
		return
	}
	var after []string
	if raw := r.URL.Query().Get("after"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &after); err != nil {
			writeError(w, http.StatusBadRequest, "after must be a JSON array of strings")
			return
		}
	}

	q := studio.RowsQuery{
		Table:   tableName,
		Limit:   pageSize,
		Offset:  (page - 1) * pageSize,
		SortCol: r.URL.Query().Get("sort"),
		SortDir: sortDir,
		Search:  r.URL.Query().Get("search"),
		Filters: filters,
		After:   after,
	}

	res, err := h.studio.Rows(r.Context(), q)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, rowsResponse{
		TableName: tableName,
		Columns:   res.Columns,
		Rows:      res.Rows,
		HasMore:   res.HasMore,
		Cursor:    res.Cursor,
		Page:      page,
		PageSize:  pageSize,
		SortCol:   q.SortCol,
		SortDir:   string(sortDir),
		Search:    q.Search,
	})
}

// parseFilters reads the filters query parameter, writing a 400 when it is malformed.
func parseFilters(w http.ResponseWriter, r *http.Request) ([]studio.RowFilter, bool) {
	raw := r.URL.Query().Get("filters")
	if raw == "" {
		return nil, true
	}
	var in []rowFilter
	if err := json.Unmarshal([]byte(raw), &in); err != nil {
		writeError(w, http.StatusBadRequest, "filters must be a JSON array of {column, op, values}")
		return nil, false
	}
	out := make([]studio.RowFilter, len(in))
	for i, f := range in {
		out[i] = studio.RowFilter{Column: f.Column, Op: f.Op, Values: f.Values}
	}
	return out, true
}

// handleRowCount counts the rows the same search and filters page through.
func (h *handler) handleRowCount(w http.ResponseWriter, r *http.Request) {
	filters, ok := parseFilters(w, r)
	if !ok {
		return
	}
	n, err := h.studio.Count(r.Context(), studio.CountQuery{
		Table:   chi.URLParam(r, "tableName"),
		Search:  r.URL.Query().Get("search"),
		Filters: filters,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"total": n})
}

func (h *handler) handleUpdateRow(w http.ResponseWriter, r *http.Request) {
	tableName := chi.URLParam(r, "tableName")
	if tableName == "" {
		writeError(w, http.StatusBadRequest, "tableName is required")
		return
	}

	var req updateRowRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.Column == "" || len(req.Value) == 0 {
		writeError(w, http.StatusBadRequest, "column and value are required (value may be null)")
		return
	}
	var value *string
	if err := json.Unmarshal(req.Value, &value); err != nil {
		writeError(w, http.StatusBadRequest, "value must be a string or null")
		return
	}

	err := h.studio.UpdateRow(r.Context(), studio.RowUpdate{
		Table:  tableName,
		Key:    req.Key,
		Column: req.Column,
		Value:  value,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) handleInsertRow(w http.ResponseWriter, r *http.Request) {
	var req insertRowRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	key, err := h.studio.InsertRow(r.Context(), studio.RowInsert{Table: chi.URLParam(r, "tableName"), Values: req.Values})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"key": key})
}

func (h *handler) handleDeleteRows(w http.ResponseWriter, r *http.Request) {
	var req deleteRowsRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.studio.DeleteRows(r.Context(), studio.RowDelete{Table: chi.URLParam(r, "tableName"), Keys: req.Keys}); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"deleted": len(req.Keys)})
}

// maxImport caps an imported CSV file.
const maxImport = 64 << 20

// importOptions is the import form's first part.
type importOptions struct {
	Delimiter string   `json:"delimiter"`
	Columns   []string `json:"columns"`
}

// handlePreviewImport reads a CSV file sent as the request body.
func (h *handler) handlePreviewImport(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	p, err := h.studio.PreviewCSV(r.Context(), chi.URLParam(r, "tableName"), r.URL.Query().Get("delimiter"), http.MaxBytesReader(w, r.Body, maxImport))
	if err != nil {
		writeImportError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// handleImport takes a multipart form: an "options" part (JSON), then the "file" part.
func (h *handler) handleImport(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImport)
	defer r.Body.Close()
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "send the file as multipart/form-data")
		return
	}
	var opts importOptions
	part, err := mr.NextPart()
	if err != nil || part.FormName() != "options" || json.NewDecoder(part).Decode(&opts) != nil {
		writeError(w, http.StatusBadRequest, "the form starts with an options part of JSON")
		return
	}
	file, err := mr.NextPart()
	if err != nil || file.FormName() != "file" {
		writeError(w, http.StatusBadRequest, "the form's second part is the file")
		return
	}
	n, err := h.studio.ImportCSV(r.Context(), studio.CSVImport{Table: chi.URLParam(r, "tableName"), Delimiter: opts.Delimiter, Columns: opts.Columns}, file)
	if err != nil {
		writeImportError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int{"imported": n})
}

// writeImportError says when the file was over the limit, else reports err as usual.
func writeImportError(w http.ResponseWriter, err error) {
	if _, tooBig := errors.AsType[*http.MaxBytesError](err); tooBig {
		writeError(w, http.StatusRequestEntityTooLarge, "the file is over 64 MiB")
		return
	}
	writeServiceError(w, err)
}
