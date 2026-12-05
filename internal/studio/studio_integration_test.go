//go:build integration

package studio_test

import (
	"context"
	"testing"

	"github.com/knnedy/nexusql/internal/db/dbtest"
	_ "github.com/knnedy/nexusql/internal/db/mysql"
	"github.com/knnedy/nexusql/internal/studio"
)

func TestPostgres(t *testing.T) { testDialect(t, dbtest.PostgresDB(t), `SELECT pg_sleep(30)`) }
func TestMySQL(t *testing.T)    { testDialect(t, dbtest.MySQLDB(t), `SELECT SLEEP(30)`) }

// A database whose tables live outside public opens on them; everything follows the chosen
// schema, and only listed schemas can be chosen.
func TestPostgresSchemas(t *testing.T) {
	s := newService(t)
	ctx := context.Background()
	uri := dbtest.PostgresDB(t)
	if _, err := s.Connect(ctx, uri, "schemas"); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`CREATE SCHEMA app`,
		`CREATE TABLE app.invoices (id integer PRIMARY KEY, total numeric)`,
		`INSERT INTO app.invoices VALUES (1, 9.5)`,
	} {
		if _, err := s.Query(ctx, sql, true); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	// Reconnect: the choice is made when the connection opens.
	if _, err := s.Connect(ctx, uri, "schemas"); err != nil {
		t.Fatal(err)
	}
	list, err := s.Schemas(ctx)
	if err != nil || list.Active != "app" || len(list.Schemas) != 2 {
		t.Fatalf("Schemas = %+v (err %v), want public and app, app active since public is empty", list, err)
	}
	sch, err := s.Schema(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := sch.Table("invoices"); !ok {
		t.Fatalf("active schema tables %+v, want invoices", sch.Tables)
	}
	if page, err := s.Rows(ctx, studio.RowsQuery{Table: "invoices", Limit: 10}); err != nil || len(page.Rows) != 1 {
		t.Fatalf("rows: %+v (err %v)", page.Rows, err)
	}
	if _, err := s.Query(ctx, `SELECT COUNT(*) FROM invoices`, false); err != nil {
		t.Fatalf("console in app: %v", err)
	}

	if _, err := s.Query(ctx, `CREATE TABLE public.items (id integer PRIMARY KEY)`, true); err != nil {
		t.Fatal(err)
	}
	if list, err = s.Schemas(ctx); err != nil || list.Active != "app" { // a write keeps the choice
		t.Fatalf("after console DDL: %+v (err %v), want app still active", list, err)
	}
	if err := s.SetSchema(ctx, "public"); err != nil {
		t.Fatal(err)
	}
	if sch, err = s.Schema(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := sch.Table("items"); !ok || len(sch.Tables) != 1 {
		t.Fatalf("after switching to public: %+v, want items alone", sch.Tables)
	}
	if _, err := s.Rows(ctx, studio.RowsQuery{Table: "invoices", Limit: 10}); err == nil {
		t.Fatal("invoices still browsable from public")
	}
	for _, bad := range []string{"nope", "pg_catalog", "information_schema", ""} {
		if err := s.SetSchema(ctx, bad); err == nil {
			t.Errorf("SetSchema(%q) accepted", bad)
		}
	}

	// With tables in public, a new connection opens there.
	if _, err := s.Connect(ctx, uri, "schemas"); err != nil {
		t.Fatal(err)
	}
	if list, err = s.Schemas(ctx); err != nil || list.Active != "public" {
		t.Fatalf("Schemas = %+v (err %v), want public active", list, err)
	}
}
