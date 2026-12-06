package dbtest

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// Schemas creates schema app holding table invoices (id, total) with one row, beside the default
// schema, and an empty schema bare. Only dialects with several schemas per connection set it.
type Schemas struct {
	Setup []string
}

// testSchemas checks the schemas worth showing are listed, and that one other than the default
// reads, browses and runs console SQL as its own, without the console's choice outliving its run.
func testSchemas(t *testing.T, h Harness) {
	ctx := context.Background()
	p := h.Open(t)
	if len(h.Schemas.Setup) == 0 {
		got, err := p.Schemas(ctx)
		if err != nil || got != nil {
			t.Fatalf("Schemas = %v (err %v), want none: one schema per connection", got, err)
		}
		return
	}
	for _, stmt := range h.Schemas.Setup {
		mustExec(t, p, stmt)
	}
	got, err := p.Schemas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(got))
	for i, s := range got {
		names[i] = s.Name
	}
	if !slices.Contains(names, p.DefaultSchema()) || slices.Contains(names, "bare") || !slices.Contains(names, "app") {
		t.Fatalf("Schemas = %+v, want the default and app, not the empty bare", got)
	}
	for _, s := range got {
		if s.Name == "app" && s.Tables != 1 {
			t.Errorf("app has %d tables, want 1", s.Tables)
		}
		if slices.Contains([]string{"information_schema", "pg_catalog", "mysql", "performance_schema", "sys"}, s.Name) || strings.HasPrefix(s.Name, "pg_") {
			t.Errorf("system schema %s listed", s.Name)
		}
	}

	sch, err := p.IntrospectSchema(ctx, "app")
	if err != nil {
		t.Fatal(err)
	}
	inv, ok := sch.Table("invoices")
	if !ok || len(sch.Tables) != 1 || inv.Schema != "app" {
		t.Fatalf("app tables %+v, want invoices alone", sch.Tables)
	}
	if _, rows, err := p.FetchRows(ctx, db.RowsRequest{Table: inv, Limit: 10}); err != nil || len(rows) != 1 {
		t.Fatalf("browse app.invoices: %d rows (err %v), want 1", len(rows), err)
	}

	if counts, err := p.RowCounts(ctx, []db.Table{inv}); err != nil || counts["invoices"].Rows != 1 {
		t.Fatalf("row count of app.invoices = %+v (err %v), want 1", counts, err)
	}

	run := func(schema, sql string) error {
		_, err := p.ExecuteScript(ctx, sqlscan.Split(sql, p.Syntax()), db.ScriptOptions{Schema: schema})
		return err
	}
	if err := run("app", "SELECT COUNT(*) FROM invoices"); err != nil {
		t.Fatalf("console in app: %v", err)
	}
	for range 3 { // a pooled session must not keep app first on its search path
		if err := run("", "SELECT COUNT(*) FROM invoices"); err == nil {
			t.Fatal("console in the default schema still sees app's invoices")
		}
	}
}
