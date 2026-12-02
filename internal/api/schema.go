package api

import (
	"net/http"

	"github.com/knnedy/nexusql/internal/db"
)

type schemaResponse struct {
	Tables    []db.Table    `json:"tables"`
	Relations []db.Relation `json:"relations"`
	Enums     []db.EnumType `json:"enums"`
	Views     []db.View     `json:"views,omitempty"`
}

func (h *handler) handleSchema(w http.ResponseWriter, r *http.Request) {
	result, err := h.studio.Schema(r.Context(), r.URL.Query().Get("schema"))
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, schemaResponse{
		Tables:    result.Tables,
		Relations: result.Relations,
		Enums:     result.Enums,
		Views:     result.Views,
	})
}

func (h *handler) handleRowCounts(w http.ResponseWriter, r *http.Request) {
	counts, err := h.studio.RowCounts(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"counts": counts})
}
