package api

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/knnedy/nexusql/internal/studio"
)

// handleDump streams the rows as SQL; download=1 makes it a file. A failure part way is
// written as the last line, since the status has gone.
func (h *handler) handleDump(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	dq := studio.DumpQuery{Tables: q["tables"]}
	var err error
	if v := q.Get("schema"); v != "" {
		if dq.Schema, err = strconv.ParseBool(v); err != nil {
			writeError(w, http.StatusBadRequest, "schema must be true or false")
			return
		}
	}
	if v := q.Get("limit"); v != "" {
		if dq.Limit, err = strconv.Atoi(v); err != nil || dq.Limit < 0 {
			writeError(w, http.StatusBadRequest, "limit must be a whole number, 0 or more")
			return
		}
	}
	write, err := h.studio.Dump(r.Context(), dq)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	// A large dump takes longer than the server's write timeout; each read keeps its own.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
	w.Header().Set("Content-Type", "application/sql; charset=utf-8")
	if q.Get("download") == "1" {
		w.Header().Set("Content-Disposition", `attachment; filename="data.sql"`)
	}
	if err := write(w); err != nil {
		msg := strings.Join(strings.Fields(err.Error()), " ") // one line, so it stays a comment
		_, _ = io.WriteString(w, fmt.Sprintf("\n-- NexusQL stopped here, the dump is not whole: %s\n", msg))
	}
}
