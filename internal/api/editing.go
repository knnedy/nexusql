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

// handleTableEditing says which columns can't be deleted and which tables point to this one.
func (h *handler) handleTableEditing(w http.ResponseWriter, r *http.Request) {
	info, err := h.studio.TableEditing(r.Context(), chi.URLParam(r, "tableName"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

// handleChanges previews (.../preview) or runs a table's renames, deletes and adds.
func (h *handler) handleChanges(w http.ResponseWriter, r *http.Request) {
	var spec studio.ChangeSpec
	if !decodeJSON(w, r, &spec) {
		return
	}
	run := !strings.HasSuffix(r.URL.Path, "/preview")
	sql, err := h.studio.AlterTable(r.Context(), chi.URLParam(r, "tableName"), spec, run)
	writeDDL(w, sql, err, run)
}

// handleDropTable previews (.../preview) or runs DROP TABLE.
func (h *handler) handleDropTable(w http.ResponseWriter, r *http.Request) {
	run := !strings.HasSuffix(r.URL.Path, "/preview")
	sql, err := h.studio.DropTable(r.Context(), chi.URLParam(r, "tableName"), run)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"sql": sql})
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
