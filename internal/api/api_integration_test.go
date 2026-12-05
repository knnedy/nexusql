//go:build integration

package api_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/knnedy/nexusql/internal/db/dbtest"
)

// GET /schema sends everything read from the database, keys into other schemas included.
func TestSchemaSendsKeysIntoOtherSchemas(t *testing.T) {
	h := newAPI(t)
	uri := dbtest.PostgresDB(t)
	if w := call(h, "POST", "/connect", `{"uri":"`+uri+`","name":"outside"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	sql := `CREATE SCHEMA billing; CREATE TABLE billing.users (id integer PRIMARY KEY);
CREATE SEQUENCE order_no; CREATE TABLE orders (id integer PRIMARY KEY, buyer integer REFERENCES billing.users (id))`
	if w := call(h, "POST", "/query", `{"sql":`+strconv.Quote(sql)+`,"confirmed":true}`); w.Code != http.StatusOK {
		t.Fatalf("setup: %d %s", w.Code, w.Body)
	}
	var res struct {
		Outside   []struct{ SourceTable, TargetSchema, TargetTable string }
		Sequences []struct{ Name string }
	}
	w := call(h, "GET", "/schema", "")
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("GET /schema: %d %s", w.Code, w.Body)
	}
	if len(res.Outside) != 1 || res.Outside[0].TargetSchema != "billing" || res.Outside[0].TargetTable != "users" {
		t.Errorf("outside = %+v, want orders -> billing.users", res.Outside)
	}
	if len(res.Sequences) != 1 || res.Sequences[0].Name != "order_no" {
		t.Errorf("sequences = %+v, want order_no", res.Sequences)
	}
}
