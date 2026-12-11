// Package dbtest is the conformance suite every db.Provider must pass.
// Each dialect runs it from its own _test.go file with a Harness.
package dbtest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/knnedy/nexusql/internal/db"
	"github.com/knnedy/nexusql/internal/sqlscan"
)

// Harness adapts one dialect to the suite.
type Harness struct {
	// Open connects to a fresh, empty database and registers cleanup on t.
	Open func(t *testing.T) db.Provider
	// Schema is the dialect's DDL for the fixture tables described in fixture.go.
	Schema []string
	// Values exercises how column values are encoded for the browser.
	Values Values
	// Keys exercises composite and auto-generated key introspection.
	Keys Keys
	// Seed exercises the seeder on constrained tables.
	Seed Seed
	// Columns pins declared types and default expressions.
	Columns Columns
	// Filters adds an enum-valued table to the row-filter tests.
	Filters Filters
	// Export is the schema whose exports are compared with testdata/.
	Export Export
	// Comments creates table noted (id, title) with noteComment on title; none when the
	// dialect has no column comments.
	Comments []string
	// OnUpdate creates table stamped (id, made, changed, precise), where changed and precise are
	// set to the current time on every update; none when the dialect cannot.
	OnUpdate []string
	// Materialized creates materialized view top_books (id, title) over books (id, title, price),
	// with unique index top_books_id on id, and empty_books, never populated; none when the
	// dialect has none.
	Materialized []string
	// RowStatements are statements on users that return rows though they do not start with SELECT.
	RowStatements []string
	// Collation exercises a column collation other than the default; none when not read.
	Collation Collation
	Triggers  Triggers
	Sequences Sequences
	Schemas   Schemas
	Dump      Dump
	Plans     Plans
	// URI names a fresh, empty database for outside tools; Connect opens one.
	URI     func(t *testing.T) string
	Connect func(t *testing.T, uri string) db.Provider
}

// Run executes every conformance test against the harness.
func Run(t *testing.T, h Harness) {
	t.Run("Introspection", func(t *testing.T) { testIntrospection(t, h) })
	t.Run("Rows", func(t *testing.T) { testRows(t, h) })
	t.Run("Filters", func(t *testing.T) { testFilters(t, h) })
	t.Run("Paging", func(t *testing.T) { testPaging(t, h) })
	t.Run("Update", func(t *testing.T) { testUpdate(t, h) })
	t.Run("Insert", func(t *testing.T) { testInsert(t, h) })
	t.Run("Delete", func(t *testing.T) { testDelete(t, h) })
	t.Run("Query", func(t *testing.T) { testQuery(t, h) })
	t.Run("Seed", func(t *testing.T) { testSeed(t, h) })
	t.Run("SeedConstraints", func(t *testing.T) { testSeedConstraints(t, h) })
	t.Run("SeedChosenTables", func(t *testing.T) { testSeedChosenTables(t, h) })
	t.Run("SeedCancelled", func(t *testing.T) { testSeedCancelled(t, h) })
	t.Run("RowCounts", func(t *testing.T) { testRowCounts(t, h) })
	t.Run("SeedLinks", func(t *testing.T) { testSeedLinks(t, h) })
	t.Run("Export", func(t *testing.T) { testExport(t, h) })
	t.Run("Quoting", func(t *testing.T) { testQuoting(t, h) })
	t.Run("Values", func(t *testing.T) { testValues(t, h) })
	t.Run("Keys", func(t *testing.T) { testKeys(t, h) })
	t.Run("Columns", func(t *testing.T) { testColumns(t, h) })
	t.Run("Checks", func(t *testing.T) { testChecks(t, h) })
	t.Run("Generated", func(t *testing.T) { testGenerated(t, h) })
	t.Run("Views", func(t *testing.T) { testViews(t, h) })
	t.Run("MaterializedViews", func(t *testing.T) { testMaterialized(t, h) })
	t.Run("Comments", func(t *testing.T) { testComments(t, h) })
	t.Run("OnUpdate", func(t *testing.T) { testOnUpdate(t, h) })
	t.Run("Collation", func(t *testing.T) { testCollation(t, h) })
	t.Run("Triggers", func(t *testing.T) { testTriggers(t, h) })
	t.Run("ViewTriggers", func(t *testing.T) { testViewTriggers(t, h) })
	t.Run("Sequences", func(t *testing.T) { testSequences(t, h) })
	t.Run("Schemas", func(t *testing.T) { testSchemas(t, h) })
	t.Run("Editing", func(t *testing.T) { testEditing(t, h) })
	t.Run("Match", func(t *testing.T) { testMatch(t, h) })
	t.Run("MatchLimits", func(t *testing.T) { testMatchLimits(t, h) })
	t.Run("Rebuild", func(t *testing.T) { testRebuild(t, h) })
	t.Run("RebuildRefused", func(t *testing.T) { testRebuildRefused(t, h) })
	t.Run("RebuildBrokenKey", func(t *testing.T) { testRebuildBrokenKey(t, h) })
	t.Run("MatchKeys", func(t *testing.T) { testMatchKeys(t, h) })
	t.Run("MatchComputed", func(t *testing.T) { testMatchComputed(t, h) })
	t.Run("Dump", func(t *testing.T) { testDump(t, h) })
	t.Run("Plans", func(t *testing.T) { testPlans(t, h) })
}

// setup opens a fresh database with the fixture schema and rows loaded.
func setup(t *testing.T, h Harness) db.Provider {
	t.Helper()
	p := h.Open(t)
	for _, stmt := range append(append([]string{}, h.Schema...), fixtureRows...) {
		mustExec(t, p, stmt)
	}
	return p
}

func mustExec(t *testing.T, p db.Provider, sql string) {
	t.Helper()
	if _, err := Script(context.Background(), p, sql, 0); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

// Script runs console SQL the way studio does: split with the provider's syntax.
func Script(ctx context.Context, p db.Provider, sql string, maxRows int) (db.QueryResult, error) {
	return p.ExecuteScript(ctx, sqlscan.Split(sql, p.Syntax()), db.ScriptOptions{MaxRows: maxRows})
}

// str renders a scanned value dialect-neutrally (int32 vs int64, []byte vs string).
func str(v any) string {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return fmt.Sprint(v)
}

// tableOf introspects p and returns the named table, as studio resolves it.
func tableOf(t *testing.T, p db.Provider, name string) db.Table {
	t.Helper()
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	tbl, ok := sch.Table(name)
	if !ok {
		t.Fatalf("table %q not introspected", name)
	}
	return tbl
}

// fieldOf returns the named column of tbl.
func fieldOf(t *testing.T, tbl db.Table, name string) db.Field {
	t.Helper()
	f, ok := tbl.Field(name)
	if !ok {
		t.Fatalf("column %q not in %s", name, tbl.Name)
	}
	return f
}

// page fetches rows of a named table, sorted by sortCol when it is non-empty.
func page(t *testing.T, p db.Provider, table string, limit, offset int, sortCol string, dir db.SortDir, search string) ([]string, []map[string]any, int64, error) {
	t.Helper()
	tbl := tableOf(t, p, table)
	req := db.RowsRequest{Table: tbl, Limit: limit, Offset: offset, SortDir: dir, Search: search}
	if sortCol != "" {
		f := fieldOf(t, tbl, sortCol)
		req.Sort = &f
	}
	cols, rows, err := p.FetchRows(context.Background(), req)
	if err != nil {
		return nil, nil, 0, err
	}
	total, err := p.CountRows(context.Background(), req)
	return cols, rows, total, err
}

// lookup fetches the rows of a named table whose field equals value.
func lookup(t *testing.T, p db.Provider, table, field, value string) ([]string, []map[string]any, error) {
	t.Helper()
	tbl := tableOf(t, p, table)
	return p.FetchRows(context.Background(), db.RowsRequest{Table: tbl, Limit: 100,
		Filters: []db.Filter{{Field: fieldOf(t, tbl, field), Op: db.FilterEq, Values: []string{value}}}})
}

// update runs UpdateRow on named identifiers.
func update(t *testing.T, p db.Provider, table, pk, pkValue, target, value string) error {
	t.Helper()
	tbl := tableOf(t, p, table)
	key := []db.KeyValue{{Field: fieldOf(t, tbl, pk), Value: pkValue}}
	return p.UpdateRow(context.Background(), tbl, key, fieldOf(t, tbl, target), &value)
}

// SQLiteFile returns the URI of a new, empty SQLite database file (a zero-byte
// file is one), since connecting never creates a file unless asked to.
func SQLiteFile(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return "sqlite://" + path
}
