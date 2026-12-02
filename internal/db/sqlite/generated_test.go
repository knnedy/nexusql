package sqlite

import (
	"maps"
	"testing"
)

func TestGeneratedExprs(t *testing.T) {
	got := generatedExprs(`CREATE TABLE items (
		id INTEGER PRIMARY KEY,
		price REAL NOT NULL DEFAULT (CAST('1' AS REAL)),
		"Line Total" REAL GENERATED ALWAYS AS (price * (qty + 1)) STORED,
		label TEXT AS ('#' || id),
		qty INTEGER CHECK (CAST(qty AS INTEGER) > 0),
		twice INTEGER CHECK (twice IN (2, 4)) GENERATED ALWAYS AS (qty * 2) VIRTUAL)`)
	want := map[string]string{"line total": "price * (qty + 1)", "label": "'#' || id", "twice": "qty * 2"}
	if !maps.Equal(got, want) {
		t.Fatalf("generatedExprs = %q, want %q", got, want)
	}
}

// An FTS5 table's hidden columns (its own name, rank) are not columns to show or seed.
func TestVirtualTableHidesItsHiddenColumns(t *testing.T) {
	conn, err := Connect(t.Context(), "sqlite://:memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Close)
	p := conn.(*provider)
	if _, err := p.conn.Exec(`CREATE VIRTUAL TABLE docs USING fts5(body)`); err != nil {
		t.Skip("no fts5:", err)
	}
	cols, err := p.tableInfo(t.Context(), "docs")
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 1 || cols[0].name != "body" {
		t.Fatalf("columns %+v, want body only", cols)
	}
}

func TestViewSelect(t *testing.T) {
	for in, want := range map[string]string{
		`CREATE VIEW v AS SELECT 1`:                                         "SELECT 1",
		`CREATE VIEW IF NOT EXISTS "as" (a, b) AS select x AS a, y FROM t;`: "select x AS a, y FROM t",
		"CREATE TEMP VIEW v\nAS\n  SELECT CAST(x AS INT) FROM t":            "SELECT CAST(x AS INT) FROM t",
	} {
		if got := viewSelect(in); got != want {
			t.Errorf("viewSelect(%q) = %q, want %q", in, got, want)
		}
	}
}
