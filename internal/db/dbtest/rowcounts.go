package dbtest

import (
	"context"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
)

func testRowCounts(t *testing.T, h Harness) {
	ctx := context.Background()
	p := setup(t, h)
	// Doubled to 131,072 rows: past every provider's exact-count limit.
	mustExec(t, p, "CREATE TABLE heap (n int)")
	mustExec(t, p, "INSERT INTO heap VALUES (1)")
	for range 17 {
		mustExec(t, p, "INSERT INTO heap SELECT n FROM heap")
	}
	schema, err := p.IntrospectSchema(ctx, p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}

	got, err := p.RowCounts(ctx, schema.Tables)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"users", "posts"} {
		res, err := Script(ctx, p, "SELECT COUNT(*) FROM "+name, 0)
		if err != nil {
			t.Fatal(err)
		}
		if c := got[name]; c.Kind != db.CountExact || str(c.Rows) != str(res.Rows[0][0]) {
			t.Errorf("%s = %+v, want exactly %v", name, c, res.Rows[0][0])
		}
	}
	if c := got["heap"]; c.Kind == db.CountExact || c.Rows < 10_000 {
		t.Errorf("heap = %+v, want an estimate or a floor, not a full scan", c)
	}
}
