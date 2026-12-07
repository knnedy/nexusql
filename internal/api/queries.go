package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// saveQueryRequest is a saved query's name and SQL.
type saveQueryRequest struct {
	Name string `json:"name"`
	SQL  string `json:"sql"`
}

func (h *handler) handleListQueries(w http.ResponseWriter, r *http.Request) {
	list, err := h.studio.SavedQueries(chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"queries": list})
}

// handleSaveQuery adds a query (POST) or changes one (PUT .../{queryID}).
func (h *handler) handleSaveQuery(w http.ResponseWriter, r *http.Request) {
	var req saveQueryRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	id := chi.URLParam(r, "queryID")
	q, err := h.studio.SaveQuery(chi.URLParam(r, "id"), id, req.Name, req.SQL)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	status := http.StatusOK
	if id == "" {
		status = http.StatusCreated
	}
	writeJSON(w, status, q)
}

func (h *handler) handleDeleteQuery(w http.ResponseWriter, r *http.Request) {
	if err := h.studio.DeleteQuery(chi.URLParam(r, "id"), chi.URLParam(r, "queryID")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
