package api

import (
	"net/http"
)

// handleSchema sends the schema whole, so a field added to db.Schema reaches the client.
func (h *handler) handleSchema(w http.ResponseWriter, r *http.Request) {
	result, err := h.studio.Schema(r.Context(), r.URL.Query().Get("schema"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *handler) handleRowCounts(w http.ResponseWriter, r *http.Request) {
	counts, err := h.studio.RowCounts(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"counts": counts})
}
