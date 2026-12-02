package dbtest

import (
	"context"
	"testing"
)

// Collation creates table sorted (id, code, plain) where only code has a collation other than
// its default, Want.
type Collation struct {
	Setup []string
	Want  string
}

// testCollation checks a column's own collation is read, and a default one is not.
func testCollation(t *testing.T, h Harness) {
	if len(h.Collation.Setup) == 0 {
		t.Skip("the dialect's collations are not read")
	}
	p := h.Open(t)
	for _, stmt := range h.Collation.Setup {
		mustExec(t, p, stmt)
	}
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	tbl, ok := sch.Table("sorted")
	if !ok {
		t.Fatalf("sorted missing from %+v", sch.Tables)
	}
	for col, want := range map[string]string{"code": h.Collation.Want, "plain": "", "id": ""} {
		if f, _ := tbl.Field(col); f.Collation != want {
			t.Errorf("%s.Collation = %q, want %q", col, f.Collation, want)
		}
	}
}
