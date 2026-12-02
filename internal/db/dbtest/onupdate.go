package dbtest

import (
	"context"
	"testing"
)

// testOnUpdate checks a column the database sets on every update is read: stamped.changed is
// set to CURRENT_TIMESTAMP, stamped.made only defaults to it.
func testOnUpdate(t *testing.T, h Harness) {
	if len(h.OnUpdate) == 0 {
		t.Skip("the dialect has no ON UPDATE columns")
	}
	p := h.Open(t)
	for _, stmt := range h.OnUpdate {
		mustExec(t, p, stmt)
	}
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	tbl, ok := sch.Table("stamped")
	if !ok {
		t.Fatalf("stamped missing from %+v", sch.Tables)
	}
	for col, want := range map[string]string{"changed": "CURRENT_TIMESTAMP", "precise": "CURRENT_TIMESTAMP(3)", "made": ""} {
		if f, _ := tbl.Field(col); f.OnUpdate != want {
			t.Errorf("%s.OnUpdate = %q, want %q", col, f.OnUpdate, want)
		}
	}
}
