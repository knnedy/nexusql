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

// POST /query sends every result set a MySQL CALL returns, the first as today.
func TestQuerySendsEveryResultSet(t *testing.T) {
	h := newAPI(t)
	if w := call(h, "POST", "/connect", `{"uri":"`+dbtest.MySQLDB(t)+`","name":"sets"}`); w.Code != http.StatusOK {
		t.Fatalf("connect: %d %s", w.Code, w.Body)
	}
	sql := "CREATE PROCEDURE two() BEGIN SELECT 1 AS a; SELECT 2 AS b, 3 AS c; END; CALL two()"
	w := call(h, "POST", "/query", `{"sql":`+strconv.Quote(sql)+`,"confirmed":true}`)
	var res struct {
		Columns []string
		More    []struct {
			Columns, ColumnTypes []string
			Rows                 [][]any
			Truncated            bool
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || w.Code != http.StatusOK {
		t.Fatalf("POST /query: %d %s", w.Code, w.Body)
	}
	if len(res.Columns) != 1 || res.Columns[0] != "a" || len(res.More) != 1 {
		t.Fatalf("got %s, want a then one more set", w.Body)
	}
	if m := res.More[0]; len(m.Columns) != 2 || m.Columns[1] != "c" || len(m.ColumnTypes) != 2 || len(m.Rows) != 1 || m.Truncated {
		t.Fatalf("more[0] = %+v, want b, c with one row", m)
	}
}
