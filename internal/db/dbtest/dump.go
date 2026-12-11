package dbtest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/dump"
)

// Dump is a dialect's additions to the dump round trip.
type Dump struct {
	Setup []string // rows of the dialect's own kinds (identity, arrays)
	// Stored are expressions on vals that read the same in the loaded copy: storage the rows hide.
	Stored []string
}

// testDump: a dump with the schema loads into an empty database with the same rows, keys
// numbered on past the ones written; a limited dump stops each table and says how many it left.
func testDump(t *testing.T, h Harness) {
	ctx := context.Background()
	p := setup(t, h)
	for _, stmt := range append(append(append([]string{}, h.Keys.Setup...), h.Values.Setup...), h.Dump.Setup...) {
		mustExec(t, p, stmt)
	}
	mustExec(t, p, `CREATE TABLE gen (id INTEGER PRIMARY KEY, price INTEGER NOT NULL, qty INTEGER NOT NULL,
		total INTEGER GENERATED ALWAYS AS (price * qty) STORED)`)
	mustExec(t, p, `INSERT INTO gen (id, price, qty) VALUES (1, 3, 4)`)
	// the first row points at the last, which comes in a later INSERT
	mustExec(t, p, `CREATE TABLE staff (id INTEGER PRIMARY KEY, boss INTEGER, FOREIGN KEY (boss) REFERENCES staff (id))`)
	mustExec(t, p, `INSERT INTO staff (id, boss) VALUES (2, NULL), (3, NULL), (1, 3)`)
	mustExec(t, p, `CREATE TABLE loose (v INTEGER)`) // no key: read by offset
	mustExec(t, p, `INSERT INTO loose (v) VALUES (1), (2), (3)`)
	odd := `o'brien\x@example.com`
	if _, err := p.InsertRow(ctx, tableOf(t, p, "users"), []db.ColumnValue{{Field: fieldOf(t, tableOf(t, p, "users"), "email"), Value: &odd}}); err != nil {
		t.Fatal(err)
	}
	sch, err := p.IntrospectSchema(ctx, p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	exp, err := db.ExporterFor(p.Kind())
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := dump.Write(ctx, &out, p, sch, exp, dump.Options{Schema: true, Batch: 2}); err != nil {
		t.Fatal(err)
	}
	q := h.Open(t)
	if _, err := Script(ctx, q, out.String(), 0); err != nil {
		t.Fatalf("load the dump: %v\n%s", err, out.String())
	}
	for _, tbl := range sch.Tables {
		if got, want := allRows(t, q, tbl.Name), allRows(t, p, tbl.Name); got != want {
			t.Errorf("%s after loading:\n got %s\nwant %s", tbl.Name, got, want)
		}
	}
	for _, expr := range h.Dump.Stored {
		q1 := "SELECT " + expr + " AS v FROM vals"
		a, errA := Script(ctx, p, q1, 0)
		b, errB := Script(ctx, q, q1, 0)
		if errA != nil || errB != nil || fmt.Sprint(a.Rows) != fmt.Sprint(b.Rows) {
			t.Errorf("%s: %v (%v) before, %v (%v) after loading", expr, a.Rows, errA, b.Rows, errB)
		}
	}
	// numbering goes on past the keys the dump wrote
	mustExec(t, q, `INSERT INTO users (email) VALUES ('new@example.com')`)
	mustExec(t, q, `INSERT INTO posts (user_id, title) VALUES (1, 'Fourth')`)

	var preview bytes.Buffer
	if err := dump.Write(ctx, &preview, p, sch, exp, dump.Options{Limit: 1}); err != nil {
		t.Fatal(err)
	}
	s := preview.String()
	if !strings.Contains(s, "ada@example.com") || strings.Contains(s, "bob@example.com") || !strings.Contains(s, "-- 3 more rows in the download") {
		t.Errorf("limited to a row a table:\n%s", s)
	}
	if strings.Contains(s, "CREATE TABLE") {
		t.Errorf("data only, yet the schema is written:\n%s", s)
	}
}

// allRows is every row of table, in key order, as JSON.
func allRows(t *testing.T, p db.Provider, table string) string {
	t.Helper()
	tbl := tableOf(t, p, table)
	req := db.RowsRequest{Table: tbl, Limit: 1000}
	if len(tbl.Fields) > 0 {
		req.Sort = &tbl.Fields[0]
	}
	_, rows, err := p.FetchRows(context.Background(), req)
	if err != nil {
		t.Fatalf("%s: %v", table, err)
	}
	b, _ := json.Marshal(rows)
	return string(b)
}
