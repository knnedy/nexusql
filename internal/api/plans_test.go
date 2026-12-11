package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/knnedy/nexusql/internal/db/dbtest"
)

func TestExplainReturnsThePlan(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.SQLiteFile(t, "p.db")
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	call(h, "POST", "/query", `{"sql":"CREATE TABLE pets (id INTEGER PRIMARY KEY, name TEXT)","confirmed":true}`)

	w := call(h, "POST", "/explain", `{"sql":"SELECT * FROM pets WHERE name = 'Rex'"}`)
	var out struct {
		Steps []struct {
			Op, Table string
			FullScan  bool
		}
		Raw        string
		CanMeasure bool
		Advice     *struct{ Kind, Table string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != http.StatusOK {
		t.Fatalf("explain: %d %s", w.Code, w.Body)
	}
	if len(out.Steps) != 1 || out.Steps[0].Table != "pets" || !out.Steps[0].FullScan || out.Raw == "" || out.CanMeasure {
		t.Errorf("plan %+v", out)
	}
	if out.Advice == nil || out.Advice.Kind != "small" {
		t.Errorf("advice %+v", out.Advice)
	}
	for _, body := range []string{`{"sql":"SELECT * FROM pets","measure":true}`, `{"sql":"SELECT 1; SELECT 2"}`, `{"sql":`} {
		if w := call(h, "POST", "/explain", body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", body, w.Code, w.Body)
		}
	}
}
