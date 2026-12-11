package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// handleCompareRows pairs the open project's rows with a saved project's. Reading big tables
// takes a while, so the write deadline is lifted as for a dump.
func (h *handler) handleCompareRows(w http.ResponseWriter, r *http.Request) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
	res, err := h.studio.CompareRowsWith(r.Context(), chi.URLParam(r, "id"), r.URL.Query().Get("schema"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	for i := range res.Tables { // lists, never null
		t := &res.Tables[i]
		t.Key, t.Columns, t.NotCompared = orEmpty(t.Key), orEmpty(t.Columns), orEmpty(t.NotCompared)
		t.Changed, t.OnlyHere, t.OnlyThere = orEmpty(t.Changed), orEmpty(t.OnlyHere), orEmpty(t.OnlyThere)
	}
	res.Tables = orEmpty(res.Tables)
	writeJSON(w, http.StatusOK, res)
}

// handleMatchRows writes the SQL that gives the open project a saved project's rows (GET), or
// runs it (POST {schema, sql}) when sql is still what it writes.
func (h *handler) handleMatchRows(w http.ResponseWriter, r *http.Request) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
	var body struct {
		Schema string `json:"schema"`
		SQL    string `json:"sql"`
	}
	run := r.Method == http.MethodPost
	if run {
		if !decodeJSON(w, r, &body) {
			return
		}
	} else {
		body.Schema = r.URL.Query().Get("schema")
	}
	res, err := h.studio.MatchRowsWith(r.Context(), chi.URLParam(r, "id"), body.Schema, run, body.SQL)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	status := http.StatusOK
	if run {
		status = http.StatusCreated
	}
	writeJSON(w, status, res)
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
