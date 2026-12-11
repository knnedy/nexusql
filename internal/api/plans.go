package api

import (
	"net/http"

	"github.com/knnedy/nexusql/internal/studio"
)

type explainRequest struct {
	SQL     string `json:"sql"`
	Measure bool   `json:"measure"`
}

func (h *handler) handleExplain(w http.ResponseWriter, r *http.Request) {
	var req explainRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.studio.Explain(r.Context(), studio.ExplainQuery{SQL: req.SQL, Measure: req.Measure})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
