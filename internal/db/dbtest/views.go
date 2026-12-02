package dbtest

import (
	"context"
	"strings"
	"testing"
)

// testViews: a view is read as a view, with its columns and definition, never as a table.
func testViews(t *testing.T, h Harness) {
	p := h.Open(t)
	mustExec(t, p, `CREATE TABLE books (id INTEGER PRIMARY KEY, title VARCHAR(80) NOT NULL, price INTEGER NOT NULL)`)
	mustExec(t, p, `CREATE VIEW cheap_books AS SELECT id, title FROM books WHERE price < 10`)
	sch, err := p.IntrospectSchema(context.Background(), p.DefaultSchema())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := sch.Table("cheap_books"); ok {
		t.Errorf("cheap_books is listed as a table")
	}
	if len(sch.Views) != 1 {
		t.Fatalf("views = %+v, want cheap_books", sch.Views)
	}
	v := sch.Views[0]
	var cols []string
	for _, f := range v.Fields {
		cols = append(cols, f.Name)
	}
	if v.Name != "cheap_books" || strings.Join(cols, ",") != "id,title" {
		t.Errorf("view %s has columns %v, want cheap_books with id,title", v.Name, cols)
	}
	if def := strings.ToLower(v.Definition); !strings.HasPrefix(strings.TrimSpace(def), "select") || !strings.Contains(def, "price") {
		t.Errorf("definition = %q, want the SELECT", v.Definition)
	}
	if own := p.DefaultSchema(); own != "" && strings.Contains(v.Definition, own) {
		t.Errorf("definition %q names schema %s, so it only works there", v.Definition, own)
	}
}
