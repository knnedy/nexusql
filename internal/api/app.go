package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/knnedy/nexusql/internal/lifecycle"
)

// App is the running program, as its own page controls it.
type App interface {
	Status(ctx context.Context) lifecycle.Status
	Update(ctx context.Context) error
	SetCheck(on bool) error
	Quit()
}

// appResponse says whether this page may update and quit NexusQL; never when exposed.
type appResponse struct {
	lifecycle.Status
	Managed bool `json:"managed"`
}

func (h *handler) handleApp(w http.ResponseWriter, r *http.Request) {
	if h.app == nil {
		writeJSON(w, http.StatusOK, appResponse{Status: lifecycle.Status{Version: h.version}})
		return
	}
	writeJSON(w, http.StatusOK, appResponse{Status: h.app.Status(r.Context()), Managed: true})
}

func (h *handler) handleAppUpdate(w http.ResponseWriter, r *http.Request) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{}) // a slow download outlasts it
	switch err := h.app.Update(r.Context()); {
	case errors.Is(err, lifecycle.ErrUpdating), errors.Is(err, lifecycle.ErrStopping):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusBadGateway, err.Error())
	default:
		writeJSON(w, http.StatusOK, map[string]bool{"restarting": true})
	}
}

func (h *handler) handleAppChecks(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Check bool `json:"check"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := h.app.SetCheck(body.Check); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.handleApp(w, r)
}

func (h *handler) handleAppQuit(w http.ResponseWriter, _ *http.Request) {
	h.app.Quit() // shutdown waits for this answer to go out
	writeJSON(w, http.StatusOK, map[string]bool{"stopped": true})
}
