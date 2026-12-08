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
