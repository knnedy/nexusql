package dbtest

import (
	"context"
	"reflect"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/export"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// Sequences creates standalone sequences, Want once read, and table numbered (id, no): id has
// its own sequence (serial or AUTO_INCREMENT), no's default draws from the sequence Draws.
type Sequences struct {
	Setup []string
	Want  []db.Sequence
	Draws string
}

// testSequences checks standalone sequences are read with their settings, and a column's own
// sequence is not listed.
func testSequences(t *testing.T, h Harness) {
	if h.Sequences.Setup == nil {
		t.Skip("the dialect has no sequences")
	}
	p := h.Open(t)
	for _, stmt := range h.Sequences.Setup {
		mustExec(t, p, stmt)
	}
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sch.Sequences, h.Sequences.Want) {
		t.Errorf("sequences\n got %+v\nwant %+v", sch.Sequences, h.Sequences.Want)
	}
	tbl, ok := sch.Table("numbered")
	if !ok {
		t.Fatalf("numbered missing; tables %+v", sch.Tables)
	}
	for col, want := range map[string]string{"id": "", "no": h.Sequences.Draws} {
		if f, _ := tbl.Field(col); f.Sequence != want {
			t.Errorf("%s.Sequence = %q, want %q", col, f.Sequence, want)
		}
	}
	for _, other := range sch.Tables {
		for _, s := range h.Sequences.Want {
			if other.Name == s.Name {
				t.Errorf("sequence %s is listed as a table", s.Name)
			}
		}
	}

	// The SQL export recreates them with the column still drawing from its sequence.
	dialect, err := db.ExporterFor(p.Kind())
	if err != nil {
		t.Fatal(err)
	}
	fresh := h.Open(t)
	for _, s := range sqlscan.Split(export.SQL(export.Build(sch, dialect)), fresh.Syntax()) {
		mustExec(t, fresh, s.Text)
	}
	again, err := fresh.IntrospectSchema(context.Background(), fresh.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again.Sequences, h.Sequences.Want) {
		t.Errorf("recreated sequences\n got %+v\nwant %+v", again.Sequences, h.Sequences.Want)
	}
	if tbl, _ := again.Table("numbered"); func() string { f, _ := tbl.Field("no"); return f.Sequence }() != h.Sequences.Draws {
		t.Errorf("recreated numbered.no no longer draws from %s", h.Sequences.Draws)
	}
}
