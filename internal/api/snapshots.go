package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/knnedy/nexusql/internal/db"
)

func (h *handler) handleListSnapshots(w http.ResponseWriter, r *http.Request) {
	list, err := h.studio.Snapshots(chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"snapshots": list})
}

// handleTakeSnapshot saves the open project's schema now (POST {name}).
func (h *handler) handleTakeSnapshot(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	snap, err := h.studio.TakeSnapshot(r.Context(), chi.URLParam(r, "id"), req.Name)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, snap)
}

func (h *handler) handleDeleteSnapshot(w http.ResponseWriter, r *http.Request) {
	if err := h.studio.DeleteSnapshot(chi.URLParam(r, "id"), chi.URLParam(r, "snapID")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleCompareSnapshot diffs the open schema now against one of its snapshots.
func (h *handler) handleCompareSnapshot(w http.ResponseWriter, r *http.Request) {
	res, err := h.studio.CompareSnapshot(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "snapID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	res.Schemas = []db.SchemaName{} // a snapshot holds one schema
	writeJSON(w, http.StatusOK, res)
}

// handleMatchSnapshot writes the SQL that goes back to a snapshot (GET), or runs it (POST
// {sql}) when sql is still what it writes.
func (h *handler) handleMatchSnapshot(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SQL string `json:"sql"`
	}
	run := r.Method == http.MethodPost
	if run && !decodeJSON(w, r, &body) {
		return
	}
	res, err := h.studio.MatchSnapshot(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "snapID"), run, body.SQL)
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

// handleMigrationSnapshot writes the SQL that goes back to a snapshot and the SQL that undoes it.
func (h *handler) handleMigrationSnapshot(w http.ResponseWriter, r *http.Request) {
	res, err := h.studio.MigrationSnapshot(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "snapID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
