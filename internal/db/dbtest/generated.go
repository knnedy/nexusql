package dbtest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/seed"
)

// testGenerated: a generated column is read with its expression, and seeding leaves it to
// the database, which refuses values for it.
func testGenerated(t *testing.T, h Harness) {
	ctx := context.Background()
	p := h.Open(t)
	mustExec(t, p, `CREATE TABLE gen (id INTEGER PRIMARY KEY, price INTEGER NOT NULL, qty INTEGER NOT NULL,
		total INTEGER GENERATED ALWAYS AS (price * qty) STORED)`)
	sch, err := p.IntrospectSchema(ctx, p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	tbl, _ := sch.Table("gen")
	total, ok := tbl.Field("total")
	if !ok {
		t.Fatalf("total missing from %+v", tbl.Fields)
	}
	if g := total.Generated; g == nil || !g.Stored || !strings.Contains(g.Expr, "price") || !strings.Contains(g.Expr, "qty") {
		t.Errorf("total.Generated = %+v, want stored price * qty", g)
	}
	if price, _ := tbl.Field("price"); price.Generated != nil {
		t.Errorf("price.Generated = %+v, want nil", price.Generated)
	}
	if !h.NoVirtualGenerated {
		mustExec(t, p, `CREATE TABLE gen2 (id INTEGER PRIMARY KEY, qty INTEGER, twice INTEGER GENERATED ALWAYS AS (qty * 2) VIRTUAL)`)
		sch, err := p.IntrospectSchema(ctx, p.DefaultSchema())
		if err != nil {
			t.Fatal(err)
		}
		tb, _ := sch.Table("gen2")
		if f, _ := tb.Field("twice"); f.Generated == nil || f.Generated.Stored {
			t.Errorf("twice.Generated = %+v, want virtual", f.Generated)
		}
	}

	res, err := seed.Run(ctx, p, sch, seed.Options{RowsPerTable: 10, Tables: map[string]int{"gen": 10}})
	if err != nil || res.RowsInserted["gen"] != 10 {
		t.Fatalf("seeded %d of 10 rows (err %v, problem %q)", res.RowsInserted["gen"], err, res.Problems["gen"])
	}
	_, rows, err := p.FetchRows(ctx, db.RowsRequest{Table: tbl, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if fmt.Sprint(r["total"]) != fmt.Sprint(toInt(r["price"])*toInt(r["qty"])) {
			t.Fatalf("row %v: total is not price * qty", r)
		}
	}
}

func toInt(v any) int64 {
	var n int64
	fmt.Sscan(fmt.Sprint(v), &n)
	return n
}
