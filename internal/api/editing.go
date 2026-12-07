package api

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/knnedy/nexusql/internal/studio"
)

func (h *handler) handleEditing(w http.ResponseWriter, r *http.Request) {
	info, err := h.studio.Editing()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

// handleCreateTable previews (.../preview) or runs CREATE TABLE, answering with its SQL.
func (h *handler) handleCreateTable(w http.ResponseWriter, r *http.Request) {
	var spec studio.TableSpec
	if !decodeJSON(w, r, &spec) {
		return
	}
	run := !strings.HasSuffix(r.URL.Path, "/preview")
	sql, err := h.studio.CreateTable(r.Context(), spec, run)
	writeDDL(w, sql, err, run)
}

// handleAddColumn previews (.../preview) or runs ADD COLUMN, answering with its SQL.
func (h *handler) handleAddColumn(w http.ResponseWriter, r *http.Request) {
	var spec studio.ColumnSpec
	if !decodeJSON(w, r, &spec) {
		return
	}
	run := !strings.HasSuffix(r.URL.Path, "/preview")
	sql, err := h.studio.AddColumn(r.Context(), chi.URLParam(r, "tableName"), spec, run)
	writeDDL(w, sql, err, run)
}

func writeDDL(w http.ResponseWriter, sql string, err error, ran bool) {
	if err != nil {
		writeServiceError(w, err)
		return
	}
	status := http.StatusOK
	if ran {
		status = http.StatusCreated
	}
	writeJSON(w, status, map[string]string{"sql": sql})
}
