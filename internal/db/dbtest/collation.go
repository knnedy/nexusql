package dbtest

import (
	"context"
	"testing"
)

// Collation creates table sorted (id, code, plain) where only code has a collation other than
// the database default, Want. Table, when set, creates ledger (id, note) whose own default
// collation, TableWant, differs from the database's.
type Collation struct {
	Setup     []string
	Want      string
	Table     []string
	TableWant string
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
	if tbl.Collation != "" {
		t.Errorf("sorted.Collation = %q, want the database default (none)", tbl.Collation)
	}
	if len(h.Collation.Table) == 0 {
		return
	}
	// A column taking its table's collation still has it: every export format must keep it.
	for _, stmt := range h.Collation.Table {
		mustExec(t, p, stmt)
	}
	if sch, err = p.IntrospectSchema(context.Background(), p.DefaultSchema()); err != nil {
		t.Fatal(err)
	}
	ledger, ok := sch.Table("ledger")
	if !ok {
		t.Fatal("ledger missing")
	}
	note, _ := ledger.Field("note")
	if ledger.Collation != h.Collation.TableWant || note.Collation != h.Collation.TableWant {
		t.Errorf("ledger collation %q, note %q, want both %q", ledger.Collation, note.Collation, h.Collation.TableWant)
	}
}
