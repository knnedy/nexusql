package api

import (
	"net/http"

	"github.com/knnedy/nexusql/internal/db"
)

func (h *handler) handleSchemas(w http.ResponseWriter, r *http.Request) {
	list, err := h.studio.Schemas(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if list.Schemas == nil { // one schema per connection: nothing to switch between
		list.Schemas = []db.SchemaName{}
	}
	writeJSON(w, http.StatusOK, list)
}

type activeSchemaBody struct {
	Name string `json:"name"`
}

func (h *handler) handleSetSchema(w http.ResponseWriter, r *http.Request) {
	var body activeSchemaBody
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if err := h.studio.SetSchema(r.Context(), body.Name); err != nil {
		writeServiceError(w, err)
		return
	}
	h.handleSchemas(w, r)
}
