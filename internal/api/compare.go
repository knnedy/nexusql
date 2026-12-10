package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/knnedy/nexusql/internal/db"
)

// handleCompare diffs the open schema against a saved project's; ?schema= picks which of its schemas.
func (h *handler) handleCompare(w http.ResponseWriter, r *http.Request) {
	res, err := h.studio.CompareWith(r.Context(), chi.URLParam(r, "id"), r.URL.Query().Get("schema"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if res.Schemas == nil { // one schema per connection: nothing to pick
		res.Schemas = []db.SchemaName{}
	}
	writeJSON(w, http.StatusOK, res)
}

// handleMatch writes the SQL that makes the open schema match a saved project's (GET), or runs
// it (POST {schema, sql}) when sql is still what it writes.
func (h *handler) handleMatch(w http.ResponseWriter, r *http.Request) {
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
	res, err := h.studio.MatchWith(r.Context(), chi.URLParam(r, "id"), body.Schema, run, body.SQL)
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

// handleMigration writes the SQL to match another project's schema and the SQL that undoes it.
func (h *handler) handleMigration(w http.ResponseWriter, r *http.Request) {
	res, err := h.studio.MigrationWith(r.Context(), chi.URLParam(r, "id"), r.URL.Query().Get("schema"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
