package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db/dbtest"
)

func TestDumpStreamsRows(t *testing.T) {
	h := newAPI(t)
	if w := call(h, "GET", "/dump", ""); w.Code == http.StatusOK {
		t.Fatalf("dump before connecting: %d %s", w.Code, w.Body)
	}
	uri := dbtest.SQLiteFile(t, "d.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	call(h, "POST", "/query", `{"sql":"CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT); INSERT INTO pets (name) VALUES ('Rex'), ('Tom'); CREATE TABLE vets (id INTEGER PRIMARY KEY)","confirmed":true}`)

	w := call(h, "GET", "/dump?tables=pets&limit=1", "")
	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, "'Rex'") || strings.Contains(body, "'Tom'") || strings.Contains(body, "CREATE TABLE") || strings.Contains(body, "vets") {
		t.Fatalf("preview: %d\n%s", w.Code, body)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/sql") {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := w.Header().Get("Content-Disposition"); cd != "" {
		t.Errorf("a preview is not an attachment: %q", cd)
	}

	w = call(h, "GET", "/dump?schema=1&download=1", "")
	body = w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, "'Tom'") || !strings.Contains(body, `CREATE TABLE "vets"`) {
		t.Fatalf("download: %d\n%s", w.Code, body)
	}
	if cd := w.Header().Get("Content-Disposition"); cd != `attachment; filename="data.sql"` {
		t.Errorf("Content-Disposition = %q", cd)
	}

	for _, q := range []string{"tables=nope", "limit=-1", "limit=x", "schema=maybe"} {
		if w := call(h, "GET", "/dump?"+q, ""); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", q, w.Code, w.Body)
		}
	}
}
