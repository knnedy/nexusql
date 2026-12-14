package api_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/api"
	"github.com/knnedy/nexusql/internal/lifecycle"
	"github.com/knnedy/nexusql/internal/projects"
	"github.com/knnedy/nexusql/internal/session"
	"github.com/knnedy/nexusql/internal/studio"
)

type fakeApp struct {
	err   error
	check bool
	quit  bool
}

func (f *fakeApp) Status(context.Context) lifecycle.Status {
	return lifecycle.Status{Version: "1.2.0", Latest: "1.3.0", Update: true, Check: f.check}
}
func (f *fakeApp) Update(context.Context) error { return f.err }
func (f *fakeApp) SetCheck(on bool) error       { f.check = on; return nil }
func (f *fakeApp) Quit()                        { f.quit = true }

func TestAppRoutes(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	proj, err := projects.NewStore(nil)
	if err != nil {
		t.Fatal(err)
	}
	app := &fakeApp{check: true}
	h := api.Router(studio.New(session.NewStore(), proj, studio.Config{}), api.Config{Version: "1.2.0", App: app})

	if w := call(h, "GET", "/app", ""); !strings.Contains(w.Body.String(), `"latest":"1.3.0"`) || !strings.Contains(w.Body.String(), `"managed":true`) {
		t.Errorf("status: %s", w.Body)
	}
	if w := call(h, "PUT", "/app/checks", `{"check":false}`); w.Code != http.StatusOK || app.check {
		t.Errorf("checks: %d %s", w.Code, w.Body)
	}
	for err, code := range map[error]int{nil: http.StatusOK, lifecycle.ErrUpdating: http.StatusConflict, errors.New("no network"): http.StatusBadGateway} {
		app.err = err
		if w := call(h, "POST", "/app/update", ""); w.Code != code {
			t.Errorf("update with %v: %d %s", err, w.Code, w.Body)
		}
	}
	if w := call(h, "POST", "/app/quit", ""); w.Code != http.StatusOK || !app.quit {
		t.Errorf("quit: %d", w.Code)
	}
}

// An exposed server is someone else's to stop.
func TestAppWithoutControl(t *testing.T) {
	h := newAPI(t)
	if w := call(h, "GET", "/app", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"managed":false`) {
		t.Errorf("status: %d %s", w.Code, w.Body)
	}
	for _, path := range []string{"/app/update", "/app/quit"} {
		if w := call(h, "POST", path, ""); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}
